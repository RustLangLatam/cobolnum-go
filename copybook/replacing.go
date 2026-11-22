package copybook

import (
	"strings"
)

// Match says how a Replacement compares its From text with the source.
type Match int

const (
	// Whole replaces a run of text-words equal to From (REPLACING ==a== BY
	// ==b==). Words compare without regard to case; literals compare by
	// content and prefix, not by their delimiter.
	Whole Match = iota
	// Leading replaces the leading characters of a word (REPLACING LEADING
	// ==a== BY ==b==). It is a COBOL 2002 and IBM feature that older
	// compilers lack, so this module treats it as an extension: From and To
	// must each be a single word.
	Leading
	// Trailing is Leading for the trailing characters of a word.
	Trailing
)

// Replacement is one pair of a COPY ... REPLACING phrase. From and To are the
// text between the pseudo-text delimiters (or a single word or literal), as
// free-format text. To may be empty, which deletes the matched text.
type Replacement struct {
	From, To string
	Match    Match
}

// ApplyReplacing applies a REPLACING phrase to library text, as a COPY
// statement does, and returns the result in free format.
//
// The rules (ADR-021):
//
//   - It works on text-words, never on substrings: "A" does not match inside
//     "AB" and "==A B==" matches the words A and B on one line or on two.
//   - At each position the pairs are tried in the order they are declared and
//     the first one that matches wins.
//   - It is a single pass: replacement text is never scanned again.
//   - Comment lines, the sequence area and the columns after 72 of a fixed
//     source are dropped; continuation lines are joined. The output keeps one
//     output line for each source line that carries a token, so the line of
//     an error found by Parse in the output is the line of the source. Columns
//     differ when a replacement changes the length of a line.
//   - The result depends only on the arguments.
func ApplyReplacing(src []byte, format Format, reps []Replacement) (string, error) {
	if len(reps) > MaxReplacements {
		return "", &Error{Msg: "too many replacement pairs"}
	}
	toks, err := lexMode(src, format, true)
	if err != nil {
		return "", err
	}
	if len(toks)*(len(reps)+1) > 1<<26 {
		return "", &Error{Msg: "source and REPLACING phrase too large"}
	}
	cs := make([]compiled, len(reps))
	for i, r := range reps {
		if cs[i], err = compile(r); err != nil {
			return "", err
		}
	}
	type piece struct {
		text string
		line int
		sp   bool
	}
	var out []piece
	for i := 0; i < len(toks); {
		hit := false
		for k := range cs {
			if n, text, ok := cs[k].match(toks, i); ok {
				if text != "" {
					out = append(out, piece{text: text, line: toks[i].line, sp: toks[i].sp})
				}
				i += n
				hit = true
				break
			}
		}
		if !hit {
			out = append(out, piece{toks[i].text, toks[i].line, toks[i].sp})
			i++
		}
	}
	var b strings.Builder
	line, start := 1, true
	for _, p := range out {
		for line < p.line {
			b.WriteByte('\n')
			line++
			start = true
		}
		if !start && p.sp {
			b.WriteByte(' ')
		}
		b.WriteString(p.text)
		start = false
	}
	b.WriteByte('\n')
	return b.String(), nil
}

type compiled struct {
	mode Match
	from []token
	to   []token
}

// hasCommentOrDirective reports text that the lexer would drop: a "*>" outside
// a literal, a line that starts with '*' or a line that starts with ">>".
func hasCommentOrDirective(s string) bool {
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "*") || strings.HasPrefix(strings.TrimLeft(line, " \t"), ">>") {
			return true
		}
		var q byte
		for i := 0; i < len(line); i++ {
			c := line[i]
			switch {
			case q != 0:
				if c == q {
					q = 0
				}
			case c == '"' || c == '\'':
				q = c
			case c == '*' && i+1 < len(line) && line[i+1] == '>':
				return true
			}
		}
	}
	return false
}

func compile(r Replacement) (compiled, error) {
	if hasCommentOrDirective(r.From) || hasCommentOrDirective(r.To) {
		return compiled{}, &Error{Msg: "REPLACING text contains a comment or a compiler directive"}
	}
	// LEADING and TRAILING take one word, with its colons and parentheses.
	split := r.Match == Whole
	from, err := lexMode([]byte(r.From), Free, split)
	if err != nil {
		return compiled{}, err
	}
	to, err := lexMode([]byte(r.To), Free, split)
	if err != nil {
		return compiled{}, err
	}
	if len(from) == 0 {
		return compiled{}, &Error{Msg: "REPLACING: empty From text"}
	}
	if r.Match != Whole {
		if len(from) != 1 || from[0].kind != tWord || len(to) > 1 || (len(to) == 1 && to[0].kind != tWord) {
			return compiled{}, &Error{Msg: "REPLACING LEADING and TRAILING take a single word on each side"}
		}
	}
	return compiled{r.Match, from, to}, nil
}

// match tries the pair at toks[i]. It returns how many source tokens it
// consumed and the replacement text.
func (c *compiled) match(toks []token, i int) (int, string, bool) {
	if c.mode == Whole {
		if i+len(c.from) > len(toks) {
			return 0, "", false
		}
		for k, f := range c.from {
			if !sameToken(f, toks[i+k]) {
				return 0, "", false
			}
		}
		var b strings.Builder
		for k, t := range c.to {
			if k > 0 && t.sp {
				b.WriteByte(' ')
			}
			b.WriteString(t.text)
		}
		return len(c.from), b.String(), true
	}
	// A partial replacement works on a whole glued word, such as :TAG:-ID,
	// which the lexer split at the colons.
	if i > 0 && !toks[i].sp && toks[i-1].kind == tWord {
		return 0, "", false
	}
	n, word := 0, ""
	for j := i; j < len(toks) && toks[j].kind == tWord && (j == i || !toks[j].sp); j++ {
		word += toks[j].text
		n++
	}
	w := c.from[0].text
	if n == 0 || len(word) < len(w) {
		return 0, "", false
	}
	to := ""
	if len(c.to) == 1 {
		to = c.to[0].text
	}
	if c.mode == Leading && strings.EqualFold(word[:len(w)], w) {
		return n, to + word[len(w):], true
	}
	if c.mode == Trailing && strings.EqualFold(word[len(word)-len(w):], w) {
		return n, word[:len(word)-len(w)] + to, true
	}
	return 0, "", false
}

func sameToken(a, b token) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case tWord:
		return strings.EqualFold(a.text, b.text)
	case tLit:
		pa, ca := literalParts(a.text)
		pb, cb := literalParts(b.text)
		return pa == pb && ca == cb
	}
	return true
}

// literalParts splits a literal token into its upper-case prefix and its
// content with the delimiters removed and doubled quotes folded.
func literalParts(s string) (prefix, content string) {
	q := strings.IndexAny(s, `"'`)
	if q < 0 {
		return "", s
	}
	d := s[q]
	body := s[q+1 : len(s)-1]
	return strings.ToUpper(s[:q]), strings.Replace(body, string([]byte{d, d}), string([]byte{d}), -1)
}

// ParseReplacing reads the text of a REPLACING phrase, with or without the
// leading word REPLACING and a closing period, into pairs:
//
//	==:TAG:== BY ==ORD== LEADING ==X== BY ==Y== OLD BY NEW
//
// Each operand is pseudo-text between "==", a literal or a word.
func ParseReplacing(clause string) ([]Replacement, error) {
	p := &repParser{s: clause, line: 1, col: 1}
	var out []Replacement
	if w, _ := p.peekWord(); strings.EqualFold(w, "REPLACING") {
		p.word()
	}
	for {
		p.skip()
		if p.i >= len(p.s) || (p.s[p.i] == '.' && strings.TrimSpace(p.s[p.i+1:]) == "") {
			break
		}
		if len(out) >= MaxReplacements {
			return nil, p.err("too many replacement pairs")
		}
		r := Replacement{}
		if w, _ := p.peekWord(); strings.EqualFold(w, "LEADING") || strings.EqualFold(w, "TRAILING") {
			p.word()
			r.Match = Leading
			if strings.EqualFold(w, "TRAILING") {
				r.Match = Trailing
			}
		}
		var err error
		if r.From, err = p.operand(); err != nil {
			return nil, err
		}
		if strings.TrimSpace(r.From) == "" {
			return nil, p.err("the text to replace is empty")
		}
		if w, _ := p.peekWord(); !strings.EqualFold(w, "BY") {
			return nil, p.err("expected BY")
		}
		p.word()
		if r.To, err = p.operand(); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil, p.err("REPLACING phrase has no pairs")
	}
	return out, nil
}

type repParser struct {
	s         string
	i         int
	line, col int
}

func (p *repParser) err(msg string) *Error { return errAt(p.line, p.col, "%s", msg) }

func (p *repParser) advance(n int) {
	for ; n > 0 && p.i < len(p.s); n-- {
		if p.s[p.i] == '\n' {
			p.line++
			p.col = 1
		} else {
			p.col++
		}
		p.i++
	}
}

func (p *repParser) skip() {
	for p.i < len(p.s) && (isBlank(p.s[p.i]) || p.s[p.i] == '\n') {
		p.advance(1)
	}
}

func (p *repParser) peekWord() (string, int) {
	save := *p
	w := p.word()
	*p = save
	return w, 0
}

func (p *repParser) word() string {
	p.skip()
	j := p.i
	for j < len(p.s) && !isBlank(p.s[j]) && p.s[j] != '\n' {
		j++
	}
	w := p.s[p.i:j]
	p.advance(j - p.i)
	return w
}

func (p *repParser) operand() (string, error) {
	p.skip()
	if p.i >= len(p.s) {
		return "", p.err("operand expected")
	}
	switch {
	case strings.HasPrefix(p.s[p.i:], "=="):
		end := strings.Index(p.s[p.i+2:], "==")
		if end < 0 {
			return "", p.err("unterminated pseudo-text")
		}
		text := p.s[p.i+2 : p.i+2+end]
		p.advance(end + 4)
		return text, nil
	case p.s[p.i] == '"' || p.s[p.i] == '\'':
		q := p.s[p.i]
		j := p.i + 1
		for j < len(p.s) {
			if p.s[j] == q {
				if j+1 < len(p.s) && p.s[j+1] == q {
					j += 2
					continue
				}
				break
			}
			j++
		}
		if j >= len(p.s) {
			return "", p.err("unterminated literal")
		}
		text := p.s[p.i : j+1]
		p.advance(j + 1 - p.i)
		return text, nil
	}
	return p.word(), nil
}
