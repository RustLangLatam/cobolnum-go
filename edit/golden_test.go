package edit

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

// The fixtures under testdata are produced by GnuCOBOL 3.1.2 (golden_gen_test.go,
// build tag cobc) and replayed here without a COBOL compiler.

// goldenCase is one MOVE (or two, for DEEDIT) run through GnuCOBOL.
type goldenCase struct {
	ID    int    `json:"id"`
	Op    string `json:"op"`              // EDIT DEEDIT N2A A2A A2N A2E
	Pic   string `json:"pic"`             // receiver picture
	Dpc   bool   `json:"dpc,omitempty"`   // DECIMAL-POINT IS COMMA
	Cur   string `json:"cur,omitempty"`   // CURRENCY SIGN, "" is "$"
	Blank bool   `json:"blank,omitempty"` // BLANK WHEN ZERO
	Just  bool   `json:"just,omitempty"`  // JUSTIFIED RIGHT
	Src   string `json:"src"`             // source picture, for example S9(3)V99 or X(5)
	Val   string `json:"val"`             // source value, plain text with a '.' point
	To    string `json:"to,omitempty"`    // DEEDIT: numeric receiver of the de-editing MOVE
	Want  string `json:"want"`            // what GnuCOBOL DISPLAYed
}

type pictureCase struct {
	Pic string `json:"pic"`
	Dpc bool   `json:"dpc,omitempty"`
	Cur string `json:"cur,omitempty"`
	Gnu bool   `json:"gnu"` // GnuCOBOL accepted the picture
}

func readJSONL(t testing.TB, path string, each func(line []byte)) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		each(sc.Bytes())
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}

func (c goldenCase) options() Options {
	return Options{DecimalPointIsComma: c.Dpc, Currency: c.Cur, BlankWhenZero: c.Blank, JustifiedRight: c.Just}
}

// displayNum is how GnuCOBOL DISPLAYs a numeric DISPLAY item: a sign for
// signed pictures and the decimal point at the V position.
func displayNum(d cobolnum.Dec, point byte) string {
	digits, neg := digitsOf(d)
	pic := d.Pic()
	if pic.Scale > 0 {
		digits = digits[:len(digits)-pic.Scale] + string(point) + digits[len(digits)-pic.Scale:]
	}
	if pic.Signed {
		if neg {
			return "-" + digits
		}
		return "+" + digits
	}
	return digits
}

// sourceDec builds the source item of a case: a numeric picture and its value.
func (c goldenCase) sourceDec() (cobolnum.Dec, error) {
	sp, err := Parse(c.Src, Options{})
	if err != nil {
		return cobolnum.Dec{}, err
	}
	np, ok := sp.NumericPic()
	if !ok {
		return cobolnum.Dec{}, fmt.Errorf("source %q is not numeric", c.Src)
	}
	d, _, err := np.ParseDec(c.Val, cobolnum.Truncation)
	return d, err
}

// run replays a case with this package and returns the text GnuCOBOL printed.
func (c goldenCase) run() (string, error) {
	rcv, err := Parse(c.Pic, c.options())
	if err != nil {
		return "", err
	}
	var text string
	switch c.Op {
	case "EDIT", "DEEDIT", "N2A":
		d, err := c.sourceDec()
		if err != nil {
			return "", err
		}
		if text, err = rcv.MoveDec(d); err != nil {
			return "", err
		}
	case "A2A", "A2E":
		if text, err = rcv.MoveText(c.Val); err != nil {
			return "", err
		}
	case "A2N":
		np, _ := rcv.NumericPic()
		d, err := ToNumeric(c.Val, np)
		if err != nil {
			return "", err
		}
		return displayNum(d, pointChar(c.Dpc)), nil
	default:
		return "", fmt.Errorf("unknown op %q", c.Op)
	}
	out := "[" + text + "]"
	if c.Op == "DEEDIT" {
		d, err := rcv.Deedit(text)
		if err != nil {
			return "", err
		}
		tp, err := Parse(c.To, Options{})
		if err != nil {
			return "", err
		}
		np, _ := tp.NumericPic()
		r, _ := np.Store(d.Num(), cobolnum.Truncation)
		out += "[" + displayNum(r, pointChar(c.Dpc)) + "]"
	}
	return out, nil
}

func pointChar(dpc bool) byte {
	if dpc {
		return ','
	}
	return '.'
}

func TestGoldenEdit(t *testing.T) {
	counts := map[string]int{}
	n := 0
	readJSONL(t, "testdata/golden_edit.jsonl", func(line []byte) {
		var c goldenCase
		if err := json.Unmarshal(line, &c); err != nil {
			t.Fatal(err)
		}
		n++
		counts[c.Op]++
		got, err := c.run()
		if err != nil {
			t.Errorf("case %d %+v: %v", c.ID, c, err)
			return
		}
		if got != c.Want {
			t.Errorf("case %d %s PIC %s (dpc=%v cur=%q blank=%v just=%v) src %s=%s:\n got  %q\n want %q",
				c.ID, c.Op, c.Pic, c.Dpc, c.Cur, c.Blank, c.Just, c.Src, c.Val, got, c.Want)
		}
	})
	if n < 500 {
		t.Fatalf("only %d golden cases", n)
	}
	t.Logf("%d golden cases %v", n, counts)
}

// gnuRejects is the one family of pictures this package accepts and GnuCOBOL
// 3.1.2 rejects: a floating string that reaches past the decimal point and
// either is followed by a trailing sign, CR or DB ($$.$$-), or has a single
// symbol before the point ($.$). See the book page.
func gnuRejects(p Picture) bool { return p.floatPast && (p.trailSign || p.ip == 0) }

func mustParse(t *testing.T, c pictureCase) Picture {
	p, err := Parse(c.Pic, Options{DecimalPointIsComma: c.Dpc, Currency: c.Cur})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGoldenPictures(t *testing.T) {
	n, divergent := 0, 0
	readJSONL(t, "testdata/pictures.jsonl", func(line []byte) {
		var c pictureCase
		if err := json.Unmarshal(line, &c); err != nil {
			t.Fatal(err)
		}
		n++
		_, err := Parse(c.Pic, Options{DecimalPointIsComma: c.Dpc, Currency: c.Cur})
		switch {
		case err == nil && !c.Gnu && gnuRejects(mustParse(t, c)):
			divergent++
		case (err == nil) != c.Gnu:
			t.Errorf("PIC %s (dpc=%v cur=%q): GnuCOBOL accepts=%v, Parse error=%v", c.Pic, c.Dpc, c.Cur, c.Gnu, err)
		}
	})
	if n < 300 {
		t.Fatalf("only %d picture cases", n)
	}
	t.Logf("%d picture cases, %d known divergences", n, divergent)
}

// divergenceCase is a case on which GnuCOBOL 3.1.2 and this package disagree,
// with the class of the disagreement. See the book page for each class.
type divergenceCase struct {
	goldenCase
	Class string `json:"class"`
}

func (c goldenCase) rcvPicture() (Picture, error) { return Parse(c.Pic, c.options()) }

// divergenceClass names the documented GnuCOBOL behaviour that explains a
// disagreement on c, or "" when there is none.
func divergenceClass(c goldenCase) string {
	p, err := c.rcvPicture()
	if err != nil {
		return ""
	}
	if c.Op == "N2A" && c.Just {
		return "justified-numeric-source"
	}
	if (c.Op == "A2N" || c.Op == "A2E") && strings.Trim(c.Val, "0123456789") != "" {
		return "nondigit-source"
	}
	if c.Op != "EDIT" && c.Op != "DEEDIT" && c.Op != "A2E" {
		return ""
	}
	var src cobolnum.Dec
	if c.Op == "A2E" {
		src, _, err = cobolnum.Pic{Digits: len(c.Val)}.ParseDec(c.Val, cobolnum.Truncation)
	} else {
		src, err = c.sourceDec()
	}
	if err != nil {
		return ""
	}
	hasCur, signLead := false, false
	for _, ps := range p.pos {
		hasCur = hasCur || ps.k == kCur
		signLead = signLead || ps.k == kSignLead
	}
	switch {
	case signLead && (hasCur || (p.fsym != "" && !p.fsign)):
		return "sign-then-currency"
	case signLead && highDropped(src, p):
		return "leading-sign-overflow"
	case p.fsym != "" && !hasDigitPosition(p) && signTrailPlusMinus(p):
		return "trailing-sign-after-floating-only"
	case hasCur && p.fsign:
		return "currency-then-floating-sign"
	case (p.fsym != "" || hasCur) && highDropped(src, p):
		return "currency-digit-overflow"
	case p.star && p.pos[0].k == kIns && p.pos[0].ch != '0' && p.pos[0].ch != '/':
		return "leading-insertion-asterisk"
	case signTrail(p) && lowDropped(src, p):
		return "trailing-sign-dropped-digit"
	case c.Dpc && groupAfterPoint(p):
		return "decimal-comma-grouping-after-point"
	}
	return ""
}

func hasDigitPosition(p Picture) bool {
	for _, ps := range p.pos {
		if ps.k == kNine || ps.k == kZ || ps.k == kStar {
			return true
		}
	}
	return false
}

func signTrailPlusMinus(p Picture) bool { return signTrail(p) }

func signTrail(p Picture) bool {
	for _, ps := range p.pos {
		if ps.k == kSignTrail {
			return true
		}
	}
	return false
}

// highDropped reports a non-zero digit above the receiver's integer positions.
func highDropped(src cobolnum.Dec, p Picture) bool {
	_, lost := p.pic.Store(src.Num(), cobolnum.Truncation)
	return lost
}

// lowDropped reports a non-zero digit below the receiver's last decimal position.
func lowDropped(src cobolnum.Dec, p Picture) bool {
	digits, _ := digitsOf(src)
	if cut := src.Pic().Scale - p.pic.Scale; cut > 0 && cut <= len(digits) {
		return strings.Trim(digits[len(digits)-cut:], "0") != ""
	}
	return false
}

func groupAfterPoint(p Picture) bool {
	after := false
	for _, ps := range p.pos {
		after = after || ps.k == kPoint
		if after && ps.k == kIns && ps.ch == '.' {
			return true
		}
	}
	return false
}

// deeditClass names why GnuCOBOL de-edits this picture differently.
func deeditClass(p Picture) string {
	zeroIns, db := false, false
	for _, ps := range p.pos {
		zeroIns = zeroIns || (ps.k == kIns && ps.ch == '0')
		db = db || ps.k == kDB
	}
	pointNoDecimals := false
	for _, ps := range p.pos {
		pointNoDecimals = pointNoDecimals || (ps.k == kPoint && p.dp == 0)
	}
	switch {
	case p.hasV:
		return "deedit-v"
	case pointNoDecimals:
		return "deedit-trailing-point"
	case zeroIns:
		return "deedit-zero-insertion"
	case db:
		return "deedit-db"
	}
	return ""
}

func TestGoldenDivergence(t *testing.T) {
	counts := map[string]int{}
	readJSONL(t, "testdata/divergence.jsonl", func(line []byte) {
		var d divergenceCase
		if err := json.Unmarshal(line, &d); err != nil {
			t.Fatal(err)
		}
		counts[d.Class]++
		got, err := d.run()
		if d.Class == "nondigit-source" {
			if !errors.Is(err, ErrSource) {
				t.Errorf("case %d: %q should be rejected with ErrSource, got %q, %v", d.ID, d.Val, got, err)
			}
		} else if err != nil {
			t.Errorf("case %d: %v", d.ID, err)
			return
		}
		if err == nil && got == d.Want {
			t.Errorf("case %d %s PIC %s: now agrees with GnuCOBOL (%q), class %s is stale", d.ID, d.Op, d.Pic, got, d.Class)
		}
		var want string
		if d.Op == "DEEDIT" {
			p, _ := d.rcvPicture()
			want = deeditClass(p)
		} else {
			want = divergenceClass(d.goldenCase)
		}
		if want != d.Class {
			t.Errorf("case %d %s PIC %s: class %q, predicate says %q", d.ID, d.Op, d.Pic, d.Class, want)
		}
	})
	t.Logf("divergences by class: %v", counts)
}

// TestGoldenRejected replays the cases cobc refuses to compile: this package
// must refuse them as well.
func TestGoldenRejected(t *testing.T) {
	n := 0
	readJSONL(t, "testdata/rejected.jsonl", func(line []byte) {
		var c goldenCase
		if err := json.Unmarshal(line, &c); err != nil {
			t.Fatal(err)
		}
		n++
		if got, err := c.run(); err == nil {
			t.Errorf("%s PIC %s from %s=%s: cobc rejects it, this package returned %q", c.Op, c.Pic, c.Src, c.Val, got)
		}
	})
	if n == 0 {
		t.Fatal("no rejected cases")
	}
	t.Logf("%d cases rejected by cobc and by this package", n)
}
