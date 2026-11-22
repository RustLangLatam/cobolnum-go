package copybook

import (
	"strings"
)

// Format is the source format of a copybook.
type Format int

const (
	// Fixed is the reference format: columns 1-6 are the sequence area,
	// column 7 the indicator, columns 8-72 the text. Columns after 72 are
	// ignored. The indicator '*' or '/' marks a comment line, 'D' a debugging
	// line (treated as a comment, as if WITH DEBUGGING MODE were off), '-' a
	// continuation line and a space a normal line. A tab counts as one
	// column and is white space.
	Fixed Format = iota
	// Free is free format: the whole line is text, "*>" starts a comment
	// that runs to the end of the line, and a line that starts with '*' in
	// column 1 is a comment. A literal cannot continue on the next line.
	Free
)

type tokKind int

const (
	tWord tokKind = iota
	tLit
	tPeriod
)

// token is a COBOL text-word: a word, a literal with its delimiters and
// prefix, or the separator period.
type token struct {
	kind      tokKind
	text      string
	line, col int
	// sp reports white space before the token, which the replacement
	// output keeps so that glued words such as 9(5)V99 stay glued.
	sp bool
}

type lexer struct {
	format Format
	toks   []token
	// open literal carried to the next line (fixed format only)
	openLit bool
	quote   byte
	gap     bool
	// split makes '(', ')' and ':' tokens of their own (used by ApplyReplacing,
	// where they are separators, so X(:LEN:) and REC-:TAG: can be replaced).
	split bool
}

// literalPrefixes are the letters that may precede the opening quote.
var literalPrefixes = map[string]bool{"X": true, "H": true, "N": true, "NX": true, "Z": true, "B": true, "BX": true, "G": true, "GX": true}

func (lx *lexer) emit(t token) {
	t.sp = lx.gap
	lx.gap = false
	lx.toks = append(lx.toks, t)
}

func isBlank(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\f' }

// lex splits src into tokens. It is the only place that knows about columns.
func lex(src []byte, format Format) ([]token, error) { return lexMode(src, format, false) }

func lexMode(src []byte, format Format, split bool) ([]token, error) {
	if len(src) > MaxSource {
		return nil, &Error{Msg: "source larger than MaxSource"}
	}
	lx := &lexer{format: format, split: split}
	// one allocation instead of repeated growth: a token is rarely shorter
	// than 3 bytes with its separator
	capHint := len(src)/3 + 16
	if capHint > MaxTokens+1 {
		capHint = MaxTokens + 1
	}
	lx.toks = make([]token, 0, capHint)
	lineNo := 0
	rest := string(src)
	for len(rest) > 0 {
		var line string
		if i := strings.IndexByte(rest, '\n'); i >= 0 {
			line, rest = rest[:i], rest[i+1:]
		} else {
			line, rest = rest, ""
		}
		lineNo++
		line = strings.TrimSuffix(line, "\r")
		if err := lx.line(line, lineNo); err != nil {
			return nil, err
		}
	}
	if lx.openLit {
		last := lx.toks[len(lx.toks)-1]
		return nil, errAt(last.line, last.col, "unterminated literal")
	}
	return lx.toks, nil
}

func (lx *lexer) line(line string, no int) error {
	area, base := line, 1
	continuation := false
	if d := strings.TrimLeft(line, " \t"); strings.HasPrefix(d, ">>") && !lx.openLit {
		lx.directive(d)
		return nil
	}
	if lx.format == Fixed {
		if len(line) < 7 {
			if lx.openLit {
				return errAt(no, 1, "continuation line expected for an open literal")
			}
			return nil
		}
		switch line[6] {
		case '*', '/', 'D', 'd':
			if lx.openLit {
				return errAt(no, 7, "continuation line expected for an open literal")
			}
			return nil
		case '-':
			continuation = true
		case ' ':
		default:
			return errAt(no, 7, "invalid indicator %q in column 7", line[6])
		}
		end := len(line)
		if end > 72 {
			end = 72
		}
		area, base = line[7:end], 8
		if lx.openLit && !continuation {
			if strings.TrimSpace(area) == "" {
				return nil
			}
			return errAt(no, 7, "literal is open: a continuation line must have '-' in column 7")
		}
	} else if strings.HasPrefix(line, "*") {
		return nil
	}
	trimmed := strings.TrimLeft(area, " \t")
	if strings.HasPrefix(trimmed, ">>") {
		lx.directive(trimmed)
		return nil
	}
	return lx.scan(area, no, base, continuation)
}

// directive handles ">>SOURCE FORMAT IS FREE" and "... FIXED"; any other
// directive is ignored.
func (lx *lexer) directive(s string) {
	f := strings.Fields(strings.ToUpper(s[2:]))
	if len(f) >= 2 && f[0] == "SOURCE" {
		switch f[len(f)-1] {
		case "FREE":
			lx.format = Free
		case "FIXED":
			lx.format = Fixed
		}
	}
}

func (lx *lexer) scan(s string, no, base int, continuation bool) error {
	i := 0
	if !lx.openLit {
		lx.gap = true
	}
	// A literal left open on the previous line: the continuation line must
	// start with the quote that opened it.
	if lx.openLit {
		for i < len(s) && isBlank(s[i]) {
			i++
		}
		if i >= len(s) || s[i] != lx.quote {
			return errAt(no, base+i, "continuation of a literal must start with %c", lx.quote)
		}
		i++
		tok := &lx.toks[len(lx.toks)-1]
		j, closed, err := lx.litBody(s, i, tok, no, base)
		if err != nil {
			return err
		}
		i = j
		lx.openLit = !closed
		if !closed {
			return lx.padOpen(s, tok, base)
		}
	} else if continuation {
		// Continuation of a word: the first token joins the previous one.
		for i < len(s) && isBlank(s[i]) {
			i++
		}
		if i < len(s) && len(lx.toks) > 0 && lx.toks[len(lx.toks)-1].kind == tWord && lx.lastEndsAtMargin() {
			j := i
			for j < len(s) && !isBlank(s[j]) && s[j] != '"' && s[j] != '\'' {
				j++
			}
			lx.toks[len(lx.toks)-1].text += s[i:j]
			i = j
		}
	}
	for i < len(s) {
		c := s[i]
		switch {
		case isBlank(c):
			lx.gap = true
			i++
		case lx.format == Free && c == '*' && i+1 < len(s) && s[i+1] == '>':
			return nil
		case (c == ',' || c == ';') && (i+1 >= len(s) || isBlank(s[i+1])):
			lx.gap = true
			i++
		case lx.split && (c == '(' || c == ')' || c == ':'):
			lx.emit(token{kind: tWord, text: s[i : i+1], line: no, col: base + i})
			i++
		case c == '.' && (i+1 >= len(s) || isBlank(s[i+1])):
			lx.emit(token{kind: tPeriod, text: ".", line: no, col: base + i})
			i++
		default:
			var err error
			if i, err = lx.word(s, i, no, base); err != nil {
				return err
			}
		}
		if len(lx.toks) > MaxTokens {
			return errAt(no, base+i, "too many tokens")
		}
	}
	return nil
}

// lastEndsAtMargin reports whether the last token ended at column 72 of its
// line, the only case in which a word can be continued.
func (lx *lexer) lastEndsAtMargin() bool {
	t := lx.toks[len(lx.toks)-1]
	return lx.format == Fixed && t.col+len(t.text)-1 == 72
}

// word scans one word or literal starting at s[i].
func (lx *lexer) word(s string, i, no, base int) (int, error) {
	start := i
	for i < len(s) && !isBlank(s[i]) {
		if s[i] == '"' || s[i] == '\'' {
			return lx.literal(s, start, i, no, base)
		}
		if s[i] == ',' || s[i] == ';' {
			if i+1 >= len(s) || isBlank(s[i+1]) {
				break
			}
		}
		if lx.split && (s[i] == '(' || s[i] == ')' || s[i] == ':') {
			break
		}
		i++
	}
	text := s[start:i]
	if len(text) > MaxTokenLen {
		return i, errAt(no, base+start, "token longer than MaxTokenLen")
	}
	period := false
	if strings.HasSuffix(text, ".") && len(text) > 1 && (i >= len(s) || isBlank(s[i]) || s[i] == ',' || s[i] == ';') {
		text, period = text[:len(text)-1], true
	}
	lx.emit(token{kind: tWord, text: text, line: no, col: base + start})
	if period {
		lx.emit(token{kind: tPeriod, text: ".", line: no, col: base + i - 1})
	}
	return i, nil
}

// literal scans a literal whose quote is at s[q]; s[start:q] is its prefix.
func (lx *lexer) literal(s string, start, q, no, base int) (int, error) {
	if q > start && !literalPrefixes[strings.ToUpper(s[start:q])] {
		// a quote glued to other characters: the word ends before it
		lx.emit(token{kind: tWord, text: s[start:q], line: no, col: base + start})
		start = q
	}
	tok := token{kind: tLit, text: s[start : q+1], line: no, col: base + start}
	lx.emit(tok)
	p := &lx.toks[len(lx.toks)-1]
	lx.quote = s[q]
	j, closed, err := lx.litBody(s, q+1, p, no, base)
	if err != nil {
		return j, err
	}
	if !closed {
		if lx.format == Free {
			return j, errAt(no, base+start, "unterminated literal")
		}
		lx.openLit = true
		return len(s), lx.padOpen(s, p, base)
	}
	return j, nil
}

// litBody appends literal text from s[i:] to tok. It returns the index after
// the closing quote and whether the literal closed on this line.
func (lx *lexer) litBody(s string, i int, tok *token, no, base int) (int, bool, error) {
	q := lx.quote
	var b strings.Builder
	b.WriteString(tok.text)
	for i < len(s) {
		c := s[i]
		b.WriteByte(c)
		i++
		if c == q {
			if i < len(s) && s[i] == q {
				b.WriteByte(q)
				i++
				continue
			}
			tok.text = b.String()
			if len(tok.text) > MaxTokenLen {
				return i, false, errAt(tok.line, tok.col, "token longer than MaxTokenLen")
			}
			return i, true, nil
		}
		if b.Len() > MaxTokenLen+2 {
			return i, false, errAt(tok.line, tok.col, "token longer than MaxTokenLen")
		}
	}
	tok.text = b.String()
	return i, false, nil
}

// padOpen pads an open literal to column 72, as the standard says a line that
// ends inside a literal is padded with spaces.
func (lx *lexer) padOpen(s string, tok *token, base int) error {
	if lx.format == Fixed {
		if n := 72 - (base - 1) - len(s); n > 0 {
			tok.text += strings.Repeat(" ", n)
		}
	}
	return nil
}
