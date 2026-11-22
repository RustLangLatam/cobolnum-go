package copybook

import (
	"encoding/hex"
	"strconv"
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

// ParseString is Parse for a string.
func ParseString(src string, opt Options) (*Layout, error) { return Parse([]byte(src), opt) }

// Parse reads a copybook or a DATA DIVISION record description and returns
// its layout. Every error is an *Error with a line and column; no input makes
// Parse panic. COPY statements are not expanded: expand them first (and apply
// REPLACING with ApplyReplacing), then parse the result.
//
// Entries that are not data descriptions are skipped: DATA DIVISION and
// SECTION headers, FD and SD entries, and EJECT, SKIP1, SKIP2 and SKIP3.
func Parse(src []byte, opt Options) (*Layout, error) {
	toks, err := lex(src, opt.Format)
	if err != nil {
		return nil, err
	}
	p := &parser{opt: opt}
	var cur []token
	for _, t := range toks {
		if t.kind == tPeriod {
			if err := p.sentence(cur, t); err != nil {
				return nil, err
			}
			cur = cur[:0]
			continue
		}
		if len(cur) == 0 && t.kind == tWord && isSkipWord([]token{t}) {
			continue
		}
		cur = append(cur, t)
	}
	if len(cur) > 0 {
		last := cur[len(cur)-1]
		if isSkipWord(cur) {
			cur = nil
		} else {
			return nil, errAt(last.line, last.col, "missing period at the end of the entry")
		}
	}
	for _, r := range p.roots {
		if err := p.finishRoot(r); err != nil {
			return nil, err
		}
	}
	return &Layout{Roots: p.roots, Options: opt}, nil
}

type parser struct {
	opt     Options
	roots   []*Item
	stack   []*Item
	last    *Item // last non-88 item
	pending []pendingRename
	count   int
}

func isSkipWord(s []token) bool {
	if len(s) != 1 {
		return false
	}
	switch strings.ToUpper(s[0].text) {
	case "EJECT", "SKIP1", "SKIP2", "SKIP3":
		return true
	}
	return false
}

func up(t token) string { return strings.ToUpper(t.text) }

func isNumber(s string) bool {
	if s == "" || len(s) > 9 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (p *parser) sentence(s []token, period token) error {
	if len(s) == 0 {
		return errAt(period.line, period.col, "empty entry")
	}
	if isSkipWord(s) {
		return nil
	}
	first := up(s[0])
	if !isNumber(s[0].text) {
		switch {
		case first == "COPY":
			return errAt(s[0].line, s[0].col, "COPY is not expanded by Parse: expand it first (see ApplyReplacing)")
		case first == "FD" || first == "SD" || first == "EXEC":
			if first == "EXEC" {
				return errAt(s[0].line, s[0].col, "EXEC is not supported")
			}
			return nil
		case len(s) >= 2 && (up(s[len(s)-1]) == "SECTION" || up(s[len(s)-1]) == "DIVISION"):
			return nil
		}
		return errAt(s[0].line, s[0].col, "expected a level number, found %q", s[0].text)
	}
	lvl, _ := strconv.Atoi(s[0].text)
	if p.count++; p.count > MaxItems {
		return errAt(s[0].line, s[0].col, "more than MaxItems entries")
	}
	switch {
	case lvl == 88:
		return p.condition(s)
	case lvl == 66:
		return p.renames(s)
	case lvl == 77 || lvl == 1:
		return p.entry(s, lvl, nil)
	case lvl >= 2 && lvl <= 49:
		return p.entry(s, lvl, p.parentFor(lvl, s[0]))
	}
	return errAt(s[0].line, s[0].col, "invalid level number %s", s[0].text)
}

// parentFor pops the open groups down to the parent of a level. A nil result
// with no error means no parent is open (an implicit root is made).
func (p *parser) parentFor(lvl int, t token) *Item {
	for len(p.stack) > 0 && p.stack[len(p.stack)-1].Level >= lvl {
		p.stack = p.stack[:len(p.stack)-1]
	}
	if len(p.stack) == 0 {
		return nil
	}
	return p.stack[len(p.stack)-1]
}

func (p *parser) entry(s []token, lvl int, parent *Item) error {
	e := &entryParser{toks: s, i: 1, zeroMin: p.opt.OmittedMinZero}
	it := &Item{Level: lvl, Line: s[0].line, Col: s[0].col}
	if parent == nil && lvl >= 2 && lvl <= 49 {
		if len(p.roots) == 0 || !p.roots[len(p.roots)-1].Implicit {
			imp := &Item{Level: 1, Implicit: true, Line: s[0].line, Col: s[0].col}
			imp.Root = imp
			p.roots = append(p.roots, imp)
			p.stack = []*Item{imp}
		}
		parent = p.roots[len(p.roots)-1]
		p.stack = []*Item{parent}
	}
	if err := e.header(it); err != nil {
		return err
	}
	if err := e.clauses(it); err != nil {
		return err
	}
	if (lvl == 1 || lvl == 77) && it.Occurs != nil {
		return errAt(it.Line, it.Col, "OCCURS is not allowed on level %02d", lvl)
	}
	if lvl == 1 || lvl == 77 {
		it.Root = it
		p.roots = append(p.roots, it)
		p.stack = []*Item{it}
	} else {
		if len(p.stack) >= MaxDepth {
			return errAt(it.Line, it.Col, "group nesting deeper than MaxDepth")
		}
		if n := len(parent.Children); n > 0 && parent.Children[0].Level != lvl {
			return errAt(it.Line, it.Col, "level %02d does not match the level %02d of its sibling", lvl, parent.Children[0].Level)
		}
		it.Parent, it.Root = parent, parent.Root
		parent.Children = append(parent.Children, it)
		p.stack = append(p.stack, it)
	}
	p.last = it
	if lvl == 77 {
		p.stack = nil
	}
	return nil
}

type entryParser struct {
	toks    []token
	i       int
	zeroMin bool
}

func (e *entryParser) more() bool { return e.i < len(e.toks) }
func (e *entryParser) peek() token {
	if e.i < len(e.toks) {
		return e.toks[e.i]
	}
	return token{}
}
func (e *entryParser) peekUp() string {
	if e.i < len(e.toks) {
		return strings.ToUpper(e.toks[e.i].text)
	}
	return ""
}
func (e *entryParser) next() token { t := e.peek(); e.i++; return t }
func (e *entryParser) skipIs() {
	if e.peekUp() == "IS" {
		e.i++
	}
}
func (e *entryParser) skipWord(w string) bool {
	if e.peekUp() == w {
		e.i++
		return true
	}
	return false
}
func (e *entryParser) here() (int, int) {
	if e.i < len(e.toks) {
		return e.toks[e.i].line, e.toks[e.i].col
	}
	t := e.toks[len(e.toks)-1]
	return t.line, t.col + len(t.text)
}
func (e *entryParser) fail(format string, args ...interface{}) *Error {
	l, c := e.here()
	return errAt(l, c, format, args...)
}

var clauseWords = map[string]bool{
	"REDEFINES": true, "PIC": true, "PICTURE": true, "USAGE": true, "SIGN": true, "SYNC": true, "SYNCHRONIZED": true,
	"JUST": true, "JUSTIFIED": true, "BLANK": true, "VALUE": true, "VALUES": true, "OCCURS": true, "GLOBAL": true,
	"EXTERNAL": true, "LEADING": true, "TRAILING": true, "SEPARATE": true, "COMP": true, "COMPUTATIONAL": true,
	"COMP-1": true, "COMP-2": true, "COMP-3": true, "COMP-4": true, "COMP-5": true, "COMPUTATIONAL-1": true,
	"COMPUTATIONAL-2": true, "COMPUTATIONAL-3": true, "COMPUTATIONAL-4": true, "COMPUTATIONAL-5": true,
	"BINARY": true, "PACKED-DECIMAL": true, "DISPLAY": true, "INDEX": true, "POINTER": true, "POINTER-32": true,
	"PROCEDURE-POINTER": true, "FUNCTION-POINTER": true, "NATIONAL": true, "DISPLAY-1": true,
	"DEPENDING": true, "ASCENDING": true, "DESCENDING": true, "INDEXED": true, "TIMES": true, "TO": true,
	"IS": true, "RENAMES": true, "THRU": true, "THROUGH": true, "ON": true, "BY": true,
}

func (e *entryParser) header(it *Item) error {
	if !e.more() {
		return nil
	}
	w := e.peekUp()
	switch {
	case w == "FILLER":
		it.Filler = true
		e.i++
	case !clauseWords[w]:
		t := e.next()
		it.Name = strings.ToUpper(t.text)
		if t.kind != tWord || strings.ContainsAny(t.text, "()'\"") {
			return errAt(t.line, t.col, "invalid data name %q", t.text)
		}
	default:
		it.Filler = true
	}
	return nil
}

var usageOf = map[string]Usage{
	"DISPLAY": UsageDisplay, "COMP": UsageBinary, "COMPUTATIONAL": UsageBinary, "COMP-4": UsageBinary,
	"COMPUTATIONAL-4": UsageBinary, "BINARY": UsageBinary, "COMP-5": UsageComp5, "COMPUTATIONAL-5": UsageComp5,
	"COMP-3": UsagePacked, "COMPUTATIONAL-3": UsagePacked, "PACKED-DECIMAL": UsagePacked,
	"COMP-1": UsageComp1, "COMPUTATIONAL-1": UsageComp1, "COMP-2": UsageComp2, "COMPUTATIONAL-2": UsageComp2,
	"POINTER": UsagePointer, "POINTER-32": UsagePointer, "PROCEDURE-POINTER": UsagePointer, "FUNCTION-POINTER": UsagePointer,
	"INDEX": UsageIndex, "NATIONAL": UsageNational, "DISPLAY-1": UsageNational,
}

func (e *entryParser) clauses(it *Item) error {
	var seen = map[string]bool{}
	once := func(name string) error {
		if seen[name] {
			return e.fail("%s clause specified twice", name)
		}
		seen[name] = true
		return nil
	}
	for e.more() {
		t := e.peek()
		w := up(t)
		switch w {
		case "REDEFINES":
			if err := once("REDEFINES"); err != nil {
				return err
			}
			e.i++
			n := e.next()
			if n.text == "" || n.kind != tWord {
				return e.fail("REDEFINES needs a data name")
			}
			it.redefName = strings.ToUpper(n.text)
		case "PIC", "PICTURE":
			if err := once("PICTURE"); err != nil {
				return err
			}
			e.i++
			e.skipIs()
			n := e.next()
			if n.text == "" || n.kind != tWord {
				return errAt(t.line, t.col, "PICTURE needs a picture string")
			}
			it.Picture, it.picTok = n.text, n
		case "USAGE":
			e.i++
			e.skipIs()
			u, ok := usageOf[e.peekUp()]
			if !ok {
				return e.fail("unsupported USAGE %q", e.peek().text)
			}
			if err := e.setUsage(it, u, once); err != nil {
				return err
			}
			e.i++
		case "SIGN":
			e.i++
			e.skipIs()
			if err := e.sign(it, once); err != nil {
				return err
			}
		case "LEADING", "TRAILING":
			if err := e.sign(it, once); err != nil {
				return err
			}
		case "SYNC", "SYNCHRONIZED":
			e.i++
			it.Sync = true
			if w := e.peekUp(); w == "LEFT" || w == "RIGHT" {
				e.i++
			}
		case "JUST", "JUSTIFIED":
			e.i++
			e.skipWord("RIGHT")
			it.JustifiedRight = true
		case "BLANK":
			e.i++
			e.skipWord("WHEN")
			if w := e.peekUp(); w != "ZERO" && w != "ZEROS" && w != "ZEROES" {
				return e.fail("expected ZERO after BLANK WHEN")
			}
			e.i++
			it.BlankWhenZero = true
		case "VALUE", "VALUES":
			if err := once("VALUE"); err != nil {
				return err
			}
			e.i++
			vals, err := e.values(t)
			if err != nil {
				return err
			}
			if len(vals) != 1 || vals[0].Thru != nil {
				return errAt(t.line, t.col, "VALUE of a data item takes one literal")
			}
			lit := vals[0].From
			it.Value = &lit
		case "OCCURS":
			if err := once("OCCURS"); err != nil {
				return err
			}
			e.i++
			if err := e.occurs(it); err != nil {
				return err
			}
		case "GLOBAL", "EXTERNAL":
			e.i++
		default:
			if u, ok := usageOf[w]; ok {
				if err := e.setUsage(it, u, once); err != nil {
					return err
				}
				e.i++
				continue
			}
			return errAt(t.line, t.col, "unexpected %q in a data description entry", t.text)
		}
	}
	return nil
}

func (e *entryParser) setUsage(it *Item, u Usage, once func(string) error) error {
	if err := once("USAGE"); err != nil {
		return err
	}
	it.Usage, it.usageSet = u, true
	return nil
}

func (e *entryParser) sign(it *Item, once func(string) error) error {
	if err := once("SIGN"); err != nil {
		return err
	}
	switch e.peekUp() {
	case "LEADING":
		it.SignLeading = true
	case "TRAILING":
	default:
		return e.fail("expected LEADING or TRAILING")
	}
	e.i++
	it.signSet = true
	if e.skipWord("SEPARATE") {
		it.SignSeparate = true
		e.skipWord("CHARACTER")
	}
	return nil
}

func (e *entryParser) integer(what string) (int, error) {
	t := e.next()
	if !isNumber(t.text) {
		l, c := t.line, t.col
		if t.text == "" {
			l, c = e.here()
		}
		return 0, errAt(l, c, "%s must be an unsigned integer", what)
	}
	n, _ := strconv.Atoi(t.text)
	return n, nil
}

func (e *entryParser) occurs(it *Item) error {
	o := &Occurs{}
	l, c := e.here()
	n, err := e.integer("OCCURS count")
	if err != nil {
		return err
	}
	o.Min, o.Max = n, n
	to := false
	if e.skipWord("TO") {
		to = true
		if o.Max, err = e.integer("OCCURS maximum"); err != nil {
			return err
		}
	}
	e.skipWord("TIMES")
	if e.skipWord("DEPENDING") {
		e.skipWord("ON")
		ref, err := e.reference()
		if err != nil {
			return err
		}
		o.DependingOn = ref
		if !to {
			o.Min = 1 // OCCURS n DEPENDING ON: minimum assumed 1 (Documented, ADR-023)
			if e.zeroMin {
				o.Min = 0
			}
		}
	} else if to {
		return errAt(l, c, "OCCURS n TO m needs DEPENDING ON")
	}
	if o.Max > MaxOccurs || o.Max < 1 || o.Min > o.Max || (o.Min < 1 && !o.Variable()) {
		return errAt(l, c, "OCCURS counts %d to %d outside 1 to %d", o.Min, o.Max, MaxOccurs)
	}
	for e.more() {
		switch w := e.peekUp(); w {
		case "ASCENDING", "DESCENDING":
			e.i++
			e.skipWord("KEY")
			e.skipIs()
			names, err := e.names()
			if err != nil {
				return err
			}
			for _, n := range names {
				o.Keys = append(o.Keys, Key{Name: n, Descending: w == "DESCENDING"})
			}
		case "INDEXED":
			e.i++
			e.skipWord("BY")
			names, err := e.names()
			if err != nil {
				return err
			}
			o.Indexes = append(o.Indexes, names...)
		default:
			it.Occurs = o
			return nil
		}
	}
	it.Occurs = o
	return nil
}

// names reads one or more data names, dropping OF/IN qualification.
func (e *entryParser) names() ([]string, error) {
	var out []string
	for e.more() && !clauseWords[e.peekUp()] {
		t := e.next()
		out = append(out, strings.ToUpper(t.text))
		for e.peekUp() == "OF" || e.peekUp() == "IN" {
			e.i += 2
		}
	}
	if len(out) == 0 {
		return nil, e.fail("a data name is expected")
	}
	return out, nil
}

// reference reads "name [OF|IN name]..." innermost first.
func (e *entryParser) reference() ([]string, error) {
	t := e.next()
	if t.kind != tWord || t.text == "" {
		l, c := t.line, t.col
		if t.text == "" {
			l, c = e.here()
		}
		return nil, errAt(l, c, "a data name is expected")
	}
	ref := []string{strings.ToUpper(t.text)}
	for e.peekUp() == "OF" || e.peekUp() == "IN" {
		e.i++
		q := e.next()
		if q.kind != tWord || q.text == "" {
			return nil, errAt(q.line, q.col, "a qualifier is expected")
		}
		ref = append(ref, strings.ToUpper(q.text))
	}
	return ref, nil
}

var figuratives = map[string]string{
	"ZERO": "ZERO", "ZEROS": "ZERO", "ZEROES": "ZERO", "SPACE": "SPACE", "SPACES": "SPACE",
	"HIGH-VALUE": "HIGH-VALUE", "HIGH-VALUES": "HIGH-VALUE", "LOW-VALUE": "LOW-VALUE", "LOW-VALUES": "LOW-VALUE",
	"QUOTE": "QUOTE", "QUOTES": "QUOTE", "NULL": "NULL", "NULLS": "NULL",
}

// literalStarts reports whether the next token can begin a literal.
func (e *entryParser) literalStarts() bool {
	t := e.peek()
	if t.text == "" {
		return false
	}
	if t.kind == tLit {
		return true
	}
	w := strings.ToUpper(t.text)
	if _, ok := figuratives[w]; ok || w == "ALL" {
		return true
	}
	c := t.text[0]
	return c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'
}

// values reads "[IS|ARE] value [THRU value] ..." for VALUE.
func (e *entryParser) values(at token) ([]ValueRange, error) {
	e.skipIs()
	e.skipWord("ARE")
	var out []ValueRange
	for e.literalStarts() {
		if len(out) >= MaxValues {
			return nil, e.fail("more than MaxValues values")
		}
		lit, err := e.literal()
		if err != nil {
			return nil, err
		}
		vr := ValueRange{From: lit}
		if w := e.peekUp(); w == "THRU" || w == "THROUGH" {
			e.i++
			th, err := e.literal()
			if err != nil {
				return nil, err
			}
			vr.Thru = &th
		}
		out = append(out, vr)
	}
	if len(out) == 0 {
		return nil, errAt(at.line, at.col, "VALUE needs a literal")
	}
	return out, nil
}

func (e *entryParser) literal() (Literal, error) {
	t := e.next()
	lit := Literal{Line: t.line, Col: t.col}
	if t.text == "" {
		l, c := e.here()
		return lit, errAt(l, c, "a literal is expected")
	}
	w := strings.ToUpper(t.text)
	if w == "ALL" {
		inner, err := e.literal()
		if err != nil {
			return lit, err
		}
		if inner.Kind == LitNumber {
			return lit, errAt(t.line, t.col, "ALL needs a string or a figurative constant")
		}
		inner.All = true
		inner.Line, inner.Col = t.line, t.col
		return inner, nil
	}
	if f, ok := figuratives[w]; ok && t.kind == tWord {
		lit.Kind, lit.Text = LitFigurative, f
		return lit, nil
	}
	if t.kind == tLit {
		pre, body := literalParts(t.text)
		switch pre {
		case "", "N", "G", "NX", "GX", "Z":
			lit.Kind, lit.Text = LitString, body
			if pre == "Z" {
				lit.Text += "\x00"
			}
		case "X", "H":
			b, err := hex.DecodeString(body)
			if err != nil {
				return lit, errAt(t.line, t.col, "invalid hexadecimal literal")
			}
			lit.Kind, lit.Text = LitHex, string(b)
		default:
			return lit, errAt(t.line, t.col, "unsupported literal prefix %s", pre)
		}
		return lit, nil
	}
	n, err := cobolnum.ParseNum(t.text)
	if err != nil {
		return lit, errAt(t.line, t.col, "invalid literal %q", t.text)
	}
	lit.Kind, lit.Num, lit.Text = LitNumber, n, t.text
	return lit, nil
}

func (p *parser) condition(s []token) error {
	if p.last == nil {
		return errAt(s[0].line, s[0].col, "level 88 entry without a data item")
	}
	e := &entryParser{toks: s, i: 1}
	if !e.more() || clauseWords[e.peekUp()] {
		return e.fail("a condition name is expected")
	}
	nt := e.next()
	c := &Condition{Name: strings.ToUpper(nt.text), Parent: p.last, Line: s[0].line, Col: s[0].col}
	if w := e.peekUp(); w != "VALUE" && w != "VALUES" {
		return e.fail("expected VALUE")
	}
	at := e.next()
	vals, err := e.values(at)
	if err != nil {
		return err
	}
	if e.more() {
		return e.fail("unexpected %q after the values", e.peek().text)
	}
	c.Values = vals
	p.last.Conditions = append(p.last.Conditions, c)
	return nil
}

func (p *parser) renames(s []token) error {
	if len(p.roots) == 0 || p.roots[len(p.roots)-1].Level == 77 {
		return errAt(s[0].line, s[0].col, "level 66 entry without a record")
	}
	root := p.roots[len(p.roots)-1]
	e := &entryParser{toks: s, i: 1}
	it := &Item{Level: 66, Line: s[0].line, Col: s[0].col, Kind: Renames, Parent: root, Root: root}
	if err := e.header(it); err != nil {
		return err
	}
	if it.Filler {
		return e.fail("a RENAMES entry needs a name")
	}
	if !e.skipWord("RENAMES") {
		return e.fail("expected RENAMES")
	}
	rn := &Renamed{}
	from, err := e.reference()
	if err != nil {
		return err
	}
	var thru []string
	if w := e.peekUp(); w == "THRU" || w == "THROUGH" {
		e.i++
		if thru, err = e.reference(); err != nil {
			return err
		}
	}
	if e.more() {
		return e.fail("unexpected %q", e.peek().text)
	}
	it.Renames = rn
	root.Renamings = append(root.Renamings, it)
	p.pending = append(p.pending, pendingRename{it, from, thru})
	return nil
}
