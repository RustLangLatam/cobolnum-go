package cobolnum

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The golden fixture testdata/golden.jsonl is produced by GnuCOBOL 3.1.2 (see
// golden_gen_test.go, build tag cobc) and replayed here WITHOUT cobc: the Go
// package must reproduce the COBOL DISPLAY output byte for byte.

type goldenOperand struct {
	Pic   Pic    `json:"pic"`
	Value string `json:"v"`
}

type goldenCase struct {
	ID    int             `json:"id"`
	Op    string          `json:"op"` // ADD SUB MUL DIV DIVR COMP PACK ZONE BIN
	T     Pic             `json:"t"`
	TInit string          `json:"tinit"`
	Mode  string          `json:"mode"` // "" = no ROUNDED, "ROUNDED", or "ROUNDED MODE x"
	SE    bool            `json:"se"`   // ON SIZE ERROR present
	Ops   []goldenOperand `json:"ops"`
	Expr  string          `json:"expr,omitempty"`
	R     Pic             `json:"r,omitempty"`
	Want  string          `json:"want,omitempty"`
}

var goldenModes = map[string]Rounding{
	"":                                    Truncation,
	"ROUNDED":                             NearestAwayFromZero,
	"ROUNDED MODE NEAREST-AWAY-FROM-ZERO": NearestAwayFromZero,
	"ROUNDED MODE AWAY-FROM-ZERO":         AwayFromZero,
	"ROUNDED MODE NEAREST-EVEN":           NearestEven,
	"ROUNDED MODE NEAREST-TOWARD-ZERO":    NearestTowardZero,
	"ROUNDED MODE TOWARD-GREATER":         TowardGreater,
	"ROUNDED MODE TOWARD-LESSER":          TowardLesser,
	"ROUNDED MODE TRUNCATION":             Truncation,
}

// goldenExprs maps an expression id to its COBOL text, the operand indexes that
// act as divisors (must be non-zero) and the equivalent cobolnum evaluation.
var goldenExprs = map[string]struct {
	cobol    string
	divisors []int
	eval     func(c Ctx, v []Num) Num
}{
	"e1": {"A * B + C", nil, func(c Ctx, v []Num) Num { return c.Add(c.Mul(v[0], v[1]), v[2]) }},
	"e2": {"A / B * C", []int{1}, func(c Ctx, v []Num) Num { return c.Mul(c.Div(v[0], v[1]), v[2]) }},
	"e3": {"(A + B) * C - D", nil, func(c Ctx, v []Num) Num { return c.Sub(c.Mul(c.Add(v[0], v[1]), v[2]), v[3]) }},
	"e4": {"A * B / C", []int{2}, func(c Ctx, v []Num) Num { return c.Div(c.Mul(v[0], v[1]), v[2]) }},
	"e5": {"A - B * C", nil, func(c Ctx, v []Num) Num { return c.Sub(v[0], c.Mul(v[1], v[2])) }},
	"e6": {"A / B + C / D", []int{1, 3}, func(c Ctx, v []Num) Num { return c.Add(c.Div(v[0], v[1]), c.Div(v[2], v[3])) }},
}

// gnuDisplay renders a Dec the way GnuCOBOL DISPLAYs a numeric DISPLAY item:
// sign char for signed pictures, decimal point at the V position.
// (IBM DISPLAY differs: it prints the stored bytes, overpunched sign, no point.)
func gnuDisplay(d Dec) string {
	ds := d.digitString()
	if d.pic.Scale > 0 {
		ds = ds[:len(ds)-d.pic.Scale] + "." + ds[len(ds)-d.pic.Scale:]
	}
	if d.pic.Signed {
		if d.unscaledOrZero().Sign() < 0 {
			return "-" + ds
		}
		return "+" + ds
	}
	return ds
}

func (c goldenCase) operands() ([]Dec, error) {
	out := make([]Dec, len(c.Ops))
	for i, o := range c.Ops {
		d, _, err := o.Pic.ParseDec(o.Value, Truncation)
		if err != nil {
			return nil, err
		}
		out[i] = d
	}
	return out, nil
}

func bytesDecimal(b []byte) string {
	parts := make([]string, len(b))
	for i, x := range b {
		parts[i] = fmt.Sprintf("%03d", x)
	}
	return strings.Join(parts, " ")
}

// evalGolden computes the expected COBOL output text for a case with cobolnum.
func evalGolden(c goldenCase) (string, error) { return evalGoldenIn(c, false) }

// goldenCtx is the evaluation context of a case: GnuCOBOL-style exact intermediates,
// or IBM with the statement's dmax (receiver, ROUNDED guard digit, non-divisor operands).
func goldenCtx(c goldenCase, ops []Dec, rounded, ibm bool) Ctx {
	if !ibm {
		return GnuExtend
	}
	var nonDivisor []Num
	divisor := map[int]bool{}
	switch c.Op {
	case "DIV":
		divisor[0] = true
	case "DIVZ":
		divisor[1] = true
	case "COMP":
		for _, d := range goldenExprs[c.Expr].divisors {
			divisor[d] = true
		}
	}
	for i, o := range ops {
		if !divisor[i] {
			nonDivisor = append(nonDivisor, o.Num())
		}
	}
	return IBMExtend.Stmt(Dmax([]Pic{c.T}, rounded, nonDivisor...))
}

func evalGoldenIn(c goldenCase, ibm bool) (string, error) {
	ops, err := c.operands()
	if err != nil {
		return "", err
	}
	mode, ok := goldenModes[c.Mode]
	if !ok {
		return "", fmt.Errorf("unknown mode %q", c.Mode)
	}
	t, err := c.T.zeroOrInit(c.TInit)
	if err != nil {
		return "", err
	}
	num := func(i int) Num { return ops[i].Num() }
	ctx := goldenCtx(c, ops, mode != Truncation, ibm)
	var res Num
	switch c.Op {
	case "ADD":
		res = ctx.Add(t.Num(), num(0))
	case "SUB":
		res = ctx.Sub(t.Num(), num(0))
	case "MUL":
		res = ctx.Mul(num(0), num(1))
	case "DIV": // DIVIDE A INTO B GIVING T
		res = ctx.Div(num(1), num(0))
	case "DIVZ": // COMPUTE T = A / 0
		res = ctx.Div(num(0), num(1))
	case "COMP":
		ns := make([]Num, len(ops))
		for i := range ops {
			ns[i] = num(i)
		}
		res = goldenExprs[c.Expr].eval(ctx, ns)
	case "PACK", "ZONE", "BIN":
		res = num(0)
	case "DIVR":
		q, rem, qse := Divide(num(1), num(0), c.T)
		r, rse := c.R.Store(rem, Truncation)
		if qse {
			// IBM: quotient and remainder unchanged on a quotient size error.
			// GnuCOBOL still stores the remainder (documented divergence), so the
			// remainder column is masked in the comparison.
			return fmt.Sprintf("%s|*|1", gnuDisplay(t)), nil
		}
		if rse {
			return fmt.Sprintf("%s|%s|1", gnuDisplay(q), gnuDisplay(c.R.Zero())), nil
		}
		return fmt.Sprintf("%s|%s|0", gnuDisplay(q), gnuDisplay(r)), nil
	default:
		return "", fmt.Errorf("unknown op %q", c.Op)
	}
	v, se := t.Set(res, mode, c.SE)
	switch c.Op {
	case "PACK":
		return bytesDecimal(v.Packed()), nil
	case "ZONE":
		return bytesDecimal(v.Zoned(ASCII)), nil
	}
	return fmt.Sprintf("%s|%d", gnuDisplay(v), b2i(se && c.SE)), nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (p Pic) zeroOrInit(s string) (Dec, error) {
	if s == "" {
		return p.Zero(), nil
	}
	d, _, err := p.ParseDec(s, Truncation)
	return d, err
}

func loadGolden(t testing.TB) []goldenCase {
	t.Helper()
	f, err := os.Open("testdata/golden.jsonl")
	if err != nil {
		t.Fatalf("golden fixture missing: %v", err)
	}
	defer f.Close()
	var cases []goldenCase
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var c goldenCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		cases = append(cases, c)
	}
	return cases
}

// TestGoldenIBMMode replays every golden case in IBM mode. The arithmetic cases
// (ADD, SUB, MUL, DIV, DIVZ, COMP) must equal golden_ibm.jsonl, the expected text
// derived from the IBM rules by the independent script gen_golden_ibm.py
// (Documented rule, not a compiler oracle). The other cases (DIVR, PACK, ZONE,
// BIN) must still equal GnuCOBOL's output. The two dialects differ when a
// quotient is truncated to the carried decimals before a further operation or
// before a directed ROUNDED mode sees it.
func TestGoldenIBMMode(t *testing.T) {
	want := map[int]string{}
	f, err := os.Open("testdata/golden_ibm.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r struct {
			ID   int    `json:"id"`
			Want string `json:"want"`
		}
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		want[r.ID] = r.Want
	}
	differs := 0
	kinds := map[string]int{}
	for _, c := range loadGolden(t) {
		got, err := evalGoldenIn(c, true)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		exp := strings.TrimRight(c.Want, " ")
		if w, ok := want[c.ID]; ok {
			if w != exp {
				differs++
				kinds[c.Op]++
			}
			exp = w
		} else if c.Op == "COMP" || c.Op == "ADD" || c.Op == "SUB" || c.Op == "MUL" || c.Op == "DIV" || c.Op == "DIVZ" {
			t.Fatalf("case %d missing from golden_ibm.jsonl", c.ID)
		} else if strings.Contains(got, "|*|") {
			parts := strings.Split(exp, "|")
			parts[1] = "*"
			exp = strings.Join(parts, "|")
		}
		if got != exp {
			b, _ := json.Marshal(c)
			t.Errorf("case %d IBM mode mismatch\n got  %q\n want %q\n %s", c.ID, got, exp, b)
		}
	}
	// The dialects must actually differ on multi-step COMPUTEs, or the mode is dead code.
	if differs < 5 {
		t.Fatalf("IBM and GnuCOBOL expectations differ on only %d COMPUTE cases", differs)
	}
	t.Logf("%d cases where the IBM rules differ from GnuCOBOL: %v", differs, kinds)
}

func TestGoldenAgainstGnuCOBOL(t *testing.T) {
	cases := loadGolden(t)
	if len(cases) < 500 {
		t.Fatalf("golden fixture too small: %d cases", len(cases))
	}
	kinds := map[string]int{}
	for _, c := range cases {
		kinds[c.Op]++
		got, err := evalGolden(c)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		want := strings.TrimRight(c.Want, " ")
		if strings.Contains(got, "|*|") {
			parts := strings.Split(want, "|")
			parts[1] = "*"
			want = strings.Join(parts, "|")
		}
		if got != want {
			b, _ := json.Marshal(c)
			t.Errorf("case %d mismatch\n got  %q\n want %q\n %s", c.ID, got, want, b)
		}
	}
	t.Logf("replayed %d cases: %v", len(cases), kinds)
}
