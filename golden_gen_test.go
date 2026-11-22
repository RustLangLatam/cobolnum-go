//go:build cobc

package cobolnum

// Regenerates testdata/golden.jsonl with GnuCOBOL (never part of CI):
//
//	COBC_BIN=/path/to/cobc go test -tags cobc -run TestGenerateGolden .
//
// cobc needs its own library/config env (LD_LIBRARY_PATH, COB_CONFIG_DIR ...) set
// by the caller. The case list is seeded, so a rerun reproduces the same program.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const goldenSeed = 20261122

var modeNames = func() []string {
	var m []string
	for k := range goldenModes {
		m = append(m, k)
	}
	sort.Strings(m)
	return m
}()

func randPic(r *rand.Rand, maxDigits int, signed bool) Pic {
	d := 1 + r.Intn(maxDigits)
	if r.Intn(10) == 0 && maxDigits >= 18 {
		d = 18 + r.Intn(maxDigits-17)
	}
	return Pic{Digits: d, Scale: r.Intn(d + 1), Signed: signed}
}

func randValue(r *rand.Rand, p Pic, nonZero bool) string {
	for {
		n := 1 + r.Intn(p.Digits)
		var b strings.Builder
		for i := 0; i < n; i++ {
			b.WriteByte(byte('0' + r.Intn(10)))
		}
		u := strings.TrimLeft(b.String(), "0")
		if u == "" && nonZero {
			continue
		}
		if u == "" {
			u = "0"
		}
		for len(u) <= p.Scale {
			u = "0" + u
		}
		s := u[:len(u)-p.Scale]
		if p.Scale > 0 {
			s += "." + u[len(u)-p.Scale:]
		}
		if p.Signed && r.Intn(2) == 0 && strings.Trim(u, "0") != "" {
			s = "-" + s
		}
		return s
	}
}

func buildCases(r *rand.Rand) []goldenCase {
	var cases []goldenCase
	exprIDs := []string{"e1", "e2", "e3", "e4", "e5", "e6"}
	add := func(c goldenCase) { c.ID = len(cases) + 1; cases = append(cases, c) }
	for i := 0; i < 700; i++ {
		c := goldenCase{}
		c.Mode = modeNames[r.Intn(len(modeNames))]
		if r.Intn(3) == 0 {
			c.Mode = ""
		}
		c.SE = r.Intn(2) == 0
		c.T = randPic(r, 12, r.Intn(3) != 0)
		c.TInit = randValue(r, c.T, false)
		nOps := 1
		switch k := r.Intn(9); k {
		case 0:
			c.Op = "ADD"
		case 1:
			c.Op = "SUB"
		case 2:
			c.Op, nOps = "MUL", 2
		case 3:
			c.Op, nOps = "DIV", 2
		case 4:
			c.Op, nOps = "DIVR", 2
			c.SE, c.Mode = true, ""
			c.R = randPic(r, 12, true)
		case 5, 6:
			c.Op, c.Expr = "COMP", exprIDs[r.Intn(len(exprIDs))]
			nOps = 4
		case 7:
			c.Op = [...]string{"PACK", "ZONE", "BIN"}[r.Intn(3)]
			c.Mode, c.SE = "", false
		default:
			c.Op = "ADD"
		}
		div := map[int]bool{}
		if c.Op == "DIV" || c.Op == "DIVR" {
			div[0] = true
		}
		if c.Expr != "" {
			for _, d := range goldenExprs[c.Expr].divisors {
				div[d] = true
			}
		}
		for j := 0; j < nOps; j++ {
			p := randPic(r, 9, r.Intn(3) != 0)
			if c.Op == "MUL" && r.Intn(8) == 0 {
				p = Pic{Digits: 15, Scale: r.Intn(16), Signed: true}
			}
			c.Ops = append(c.Ops, goldenOperand{Pic: p, Value: randValue(r, p, div[j] && !(r.Intn(15) == 0 && c.SE))})
		}
		if c.Op == "BIN" {
			c.T = Pic{Digits: 1 + r.Intn(9), Signed: r.Intn(2) == 0}
			c.TInit = ""
		}
		if c.Op == "PACK" || c.Op == "ZONE" {
			c.T = randPic(r, 18, r.Intn(3) != 0)
			c.TInit = ""
		}
		add(c)
	}
	// Division by zero: the receiver must never change (GnuCOBOL-verified), with
	// or without ON SIZE ERROR. Appended so the cases above keep their stream.
	for i := 0; i < 40; i++ {
		c := goldenCase{Op: "DIVZ", SE: i%2 == 0}
		c.T = randPic(r, 12, r.Intn(3) != 0)
		c.TInit = randValue(r, c.T, false)
		p := randPic(r, 9, true)
		c.Ops = []goldenOperand{{Pic: p, Value: randValue(r, p, false)}, {Pic: p, Value: "0"}}
		add(c)
	}
	return cases
}

func picClause(p Pic) string {
	var b strings.Builder
	if p.Signed {
		b.WriteString("S")
	}
	ip := p.Digits - p.Scale
	if ip > 0 {
		fmt.Fprintf(&b, "9(%d)", ip)
	}
	if p.Scale > 0 {
		fmt.Fprintf(&b, "V9(%d)", p.Scale)
	}
	return b.String()
}

func cobolSource(cases []goldenCase) string {
	var data, proc strings.Builder
	proc.WriteString("PROCEDURE DIVISION.\n")
	for _, c := range cases {
		id := c.ID
		usage := ""
		switch c.Op {
		case "PACK":
			usage = " COMP-3"
		case "BIN":
			usage = " COMP"
		}
		fmt.Fprintf(&data, "01 T%d PIC %s%s VALUE %s.\n", id, picClause(c.T), usage, valueOrZero(c.TInit))
		if c.Op == "PACK" || c.Op == "ZONE" {
			fmt.Fprintf(&data, "01 X%d REDEFINES T%d PIC X(%d).\n", id, id, len(c.expectedBytes()))
		}
		fmt.Fprintf(&data, "01 F%d PIC 9 VALUE 0.\n", id)
		if c.Op == "DIVR" {
			fmt.Fprintf(&data, "01 R%d PIC %s VALUE 0.\n", id, picClause(c.R))
		}
		for j, o := range c.Ops {
			fmt.Fprintf(&data, "01 %c%d PIC %s VALUE %s.\n", 'A'+j, id, picClause(o.Pic), o.Value)
		}
		v := func(j int) string { return fmt.Sprintf("%c%d", 'A'+j, id) }
		t := fmt.Sprintf("T%d", id)
		rnd := ""
		if c.Mode != "" {
			rnd = " " + c.Mode
		}
		se := ""
		if c.SE {
			se = fmt.Sprintf(" ON SIZE ERROR MOVE 1 TO F%d", id)
		}
		var stmt string
		switch c.Op {
		case "ADD":
			stmt = fmt.Sprintf("ADD %s TO %s%s%s END-ADD", v(0), t, rnd, se)
		case "SUB":
			stmt = fmt.Sprintf("SUBTRACT %s FROM %s%s%s END-SUBTRACT", v(0), t, rnd, se)
		case "MUL":
			stmt = fmt.Sprintf("MULTIPLY %s BY %s GIVING %s%s%s END-MULTIPLY", v(0), v(1), t, rnd, se)
		case "DIV":
			stmt = fmt.Sprintf("DIVIDE %s INTO %s GIVING %s%s%s END-DIVIDE", v(0), v(1), t, rnd, se)
		case "DIVR":
			stmt = fmt.Sprintf("DIVIDE %s INTO %s GIVING %s REMAINDER R%d%s END-DIVIDE", v(0), v(1), t, id, se)
		case "DIVZ":
			stmt = fmt.Sprintf("COMPUTE %s = %s / %s%s END-COMPUTE", t, v(0), v(1), se)
		case "COMP":
			expr := goldenExprs[c.Expr].cobol
			for j := range c.Ops {
				expr = strings.ReplaceAll(expr, string(rune('A'+j)), v(j))
			}
			stmt = fmt.Sprintf("COMPUTE %s%s = %s%s END-COMPUTE", t, rnd, expr, se)
		default:
			stmt = fmt.Sprintf("COMPUTE %s = %s", t, v(0))
		}
		proc.WriteString(stmt + "\n")
		switch c.Op {
		case "PACK", "ZONE":
			n := len(c.expectedBytes())
			fmt.Fprintf(&proc, "PERFORM VARYING I FROM 1 BY 1 UNTIL I > %d\n  COMPUTE OV = FUNCTION ORD(X%d(I:1)) - 1\n  DISPLAY OV \" \" WITH NO ADVANCING\nEND-PERFORM\nDISPLAY \"\"\n", n, id)
		case "DIVR":
			fmt.Fprintf(&proc, "DISPLAY T%d \"|\" R%d \"|\" F%d\n", id, id, id)
		default:
			fmt.Fprintf(&proc, "DISPLAY T%d \"|\" F%d\n", id, id)
		}
	}
	proc.WriteString("STOP RUN.\n")
	return ">>SOURCE FORMAT IS FREE\nIDENTIFICATION DIVISION.\nPROGRAM-ID. GOLD.\nDATA DIVISION.\nWORKING-STORAGE SECTION.\n01 I PIC 99.\n01 OV PIC 999.\n" + data.String() + proc.String()
}

func (c goldenCase) expectedBytes() []byte {
	z := c.T.Zero()
	if c.Op == "PACK" {
		return z.Packed()
	}
	return z.Zoned(ASCII)
}

func valueOrZero(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

func TestGenerateGolden(t *testing.T) {
	cobc := os.Getenv("COBC_BIN")
	if cobc == "" {
		t.Skip("COBC_BIN not set")
	}
	cases := buildCases(rand.New(rand.NewSource(goldenSeed)))
	dir := t.TempDir()
	src, bin := filepath.Join(dir, "gold.cob"), filepath.Join(dir, "gold")
	if err := os.WriteFile(src, []byte(cobolSource(cases)), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-x", "-free", "-o", bin, src}
	if inc := os.Getenv("COBC_INCLUDE"); inc != "" {
		args = append([]string{"-I" + inc, "-L" + os.Getenv("COBC_LIB")}, args...)
	}
	if out, err := exec.Command(cobc, args...).CombinedOutput(); err != nil {
		t.Fatalf("cobc: %v\n%s", err, out)
	}
	out, err := exec.Command(bin).Output()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) != len(cases) {
		t.Fatalf("got %d output lines for %d cases", len(lines), len(cases))
	}
	f, err := os.Create("testdata/golden.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	for i, c := range cases {
		c.Want = lines[i]
		b, _ := json.Marshal(c)
		w.Write(b)
		w.WriteByte('\n')
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	t.Logf("wrote %d cases", len(cases))
}
