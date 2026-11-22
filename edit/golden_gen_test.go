//go:build cobc

package edit

// Regenerates testdata/golden_edit.jsonl and testdata/pictures.jsonl with
// GnuCOBOL (never part of CI):
//
//	COBC_BIN=/path/to/cobc go test -tags cobc -run TestGenerateGolden .
//
// cobc needs its own library and config environment (LD_LIBRARY_PATH,
// COB_CONFIG_DIR ...) set by the caller; COBC_INCLUDE and COBC_LIB add -I and
// -L. The case list is seeded, so a rerun reproduces the same programs. Cases
// cobc rejects are dropped and counted, never edited by hand.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

const goldenSeed = 20261122

// envGroup is a set of SPECIAL-NAMES clauses; one program is built per group.
type envGroup struct {
	dpc bool
	cur string
}

var envGroups = []envGroup{{false, ""}, {false, ""}, {false, ""}, {false, "#"}, {false, "@"}, {true, ""}, {true, "#"}}

// forGroup rewrites a picture written with '$' and '.' for an environment.
func (g envGroup) forGroup(pic string) string {
	if g.dpc {
		pic = strings.Map(func(r rune) rune {
			switch r {
			case '.':
				return ','
			case ',':
				return '.'
			}
			return r
		}, pic)
	}
	if g.cur != "" {
		pic = strings.ReplaceAll(pic, "$", g.cur)
	}
	return pic
}

func (g envGroup) header() string {
	var b strings.Builder
	b.WriteString(">>SOURCE FORMAT IS FREE\nIDENTIFICATION DIVISION.\nPROGRAM-ID. GOLD.\n")
	if g.dpc || g.cur != "" {
		b.WriteString("ENVIRONMENT DIVISION.\nCONFIGURATION SECTION.\nSPECIAL-NAMES.\n")
		if g.cur != "" {
			fmt.Fprintf(&b, "    CURRENCY SIGN IS %q\n", g.cur)
		}
		if g.dpc {
			b.WriteString("    DECIMAL-POINT IS COMMA\n")
		}
		b.WriteString("    .\n")
	}
	b.WriteString("DATA DIVISION.\nWORKING-STORAGE SECTION.\n")
	return b.String()
}

func (g envGroup) key() string { return strconv.FormatBool(g.dpc) + "/" + g.cur }

type line struct {
	text string
	id   int
}

// program assembles header, data lines and procedure lines and records which
// source line belongs to which case.
func program(g envGroup, data, proc []line) (string, map[int]int) {
	src := g.header()
	n := strings.Count(src, "\n")
	owner := map[int]int{}
	var b strings.Builder
	b.WriteString(src)
	for _, l := range data {
		n++
		owner[n] = l.id
		b.WriteString(l.text + "\n")
	}
	n++
	b.WriteString("PROCEDURE DIVISION.\n")
	for _, l := range proc {
		n++
		owner[n] = l.id
		b.WriteString(l.text + "\n")
	}
	b.WriteString("STOP RUN.\n")
	return b.String(), owner
}

var errLine = regexp.MustCompile(`:(\d+): error:`)

type cobcRunner struct {
	t    *testing.T
	cobc string
	dir  string
	seq  int
}

func (c *cobcRunner) compile(src string) (bin string, errLines []int) {
	c.seq++
	cob := filepath.Join(c.dir, fmt.Sprintf("p%d.cob", c.seq))
	bin = filepath.Join(c.dir, fmt.Sprintf("p%d", c.seq))
	if err := os.WriteFile(cob, []byte(src), 0o600); err != nil {
		c.t.Fatal(err)
	}
	args := []string{"-x", "-free", "-fmax-errors=1000000", "-o", bin, cob}
	if inc := os.Getenv("COBC_INCLUDE"); inc != "" {
		args = append([]string{"-I" + inc, "-L" + os.Getenv("COBC_LIB")}, args...)
	}
	out, _ := exec.Command(c.cobc, args...).CombinedOutput()
	for _, m := range errLine.FindAllStringSubmatch(string(out), -1) {
		n, _ := strconv.Atoi(m[1])
		errLines = append(errLines, n)
	}
	return bin, errLines
}

// acceptance compiles one declaration per picture and returns which compiled.
func (c *cobcRunner) acceptance(g envGroup, pics []string) map[string]bool {
	var data []line
	for i, p := range pics {
		data = append(data, line{fmt.Sprintf("01 P%d PIC %s.", i, g.forGroup(p)), i})
	}
	_, errs := c.compile(mustProgram(g, data, nil))
	bad := map[int]bool{}
	hdr := strings.Count(g.header(), "\n")
	for _, n := range errs {
		if i := n - hdr - 1; i >= 0 && i < len(pics) {
			bad[i] = true
		} else {
			c.t.Fatalf("error outside the declarations at line %d", n)
		}
	}
	ok := map[string]bool{}
	for i, p := range pics {
		ok[p] = !bad[i]
	}
	return ok
}

func mustProgram(g envGroup, data, proc []line) string {
	s, _ := program(g, data, proc)
	return s
}

// ---- random pictures -------------------------------------------------------

func between(r *rand.Rand, lo, hi int) int { return lo + r.Intn(hi-lo+1) }

func pick(r *rand.Rand, xs ...string) string { return xs[r.Intn(len(xs))] }

// intPart writes n digit symbols, with a comma after every third from the
// right when sep is set.
func intPart(sym string, n int, sep bool) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(sym)
		if rem := n - 1 - i; sep && rem > 0 && rem%3 == 0 {
			b.WriteString(",")
		}
	}
	return b.String()
}

func compress(r *rand.Rand, s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] == s[i] {
			j++
		}
		if n := j - i; n >= 3 && strings.IndexByte("9Z*$+-0", s[i]) >= 0 && r.Intn(3) == 0 {
			fmt.Fprintf(&b, "%c(%d)", s[i], n)
		} else {
			b.WriteString(s[i:j])
		}
		i = j
	}
	return b.String()
}

func genEditedPic(r *rand.Rand) string {
	lead := pick(r, "", "", "", "+", "-", "$", "+$", "-$", "$+", "B$")
	trail := pick(r, "", "", "", "+", "-", "CR", "DB", "cr", "CR")
	sep := r.Intn(3) == 0
	frac := func(sym string) string {
		if r.Intn(2) == 0 {
			return ""
		}
		return pick(r, ".", ".", "V") + strings.Repeat(sym, between(r, 1, 4))
	}
	var body string
	switch r.Intn(7) {
	case 0:
		body = intPart("9", between(r, 1, 8), sep) + frac("9")
	case 1:
		body = intPart("Z", between(r, 1, 7), sep) + strings.Repeat("9", r.Intn(3))
		if strings.HasSuffix(body, "9") {
			body += frac("9")
		} else {
			body += pick(r, "", "", ".ZZ", "9") + frac("9")[:0]
		}
	case 2:
		body = intPart("*", between(r, 1, 7), sep) + strings.Repeat("9", r.Intn(3))
		if strings.HasSuffix(body, "9") {
			body += frac("9")
		} else {
			body += pick(r, "", "", ".**")
		}
	case 3:
		sym := pick(r, "$", "$", "+", "-")
		body = intPart(sym, between(r, 2, 7), sep) + strings.Repeat("9", r.Intn(3)) + frac("9")
	case 4:
		sym := pick(r, "$", "+", "-")
		body = strings.Repeat(sym, between(r, 2, 5)) + pick(r, ".", "V") + strings.Repeat(sym, between(r, 1, 3))
	case 5:
		body = strings.Repeat("9", between(r, 1, 3)) + pick(r, "B", "0", "/", ",") + strings.Repeat("9", between(r, 1, 3)) + frac("9")
		body += pick(r, "", "", "/"+strings.Repeat("9", 2))
	default:
		body = strings.Repeat("Z", between(r, 1, 4)) + "9" + pick(r, "", "", "PP", "P")
	}
	pic := lead + body + trail
	if r.Intn(8) == 0 { // an insertion character somewhere
		i := r.Intn(len(pic) + 1)
		pic = pic[:i] + pick(r, "B", "0", "/", ",") + pic[i:]
	}
	if r.Intn(9) == 0 { // noise
		b := []byte(pic)
		b[r.Intn(len(b))] = "9Z*$+-.,B0/VPCRDS"[r.Intn(17)]
		pic = string(b)
	}
	return compress(r, pic)
}

// ---- random values ---------------------------------------------------------

func randDigits(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + r.Intn(10))
	}
	return string(b)
}

// randValue writes a value that fits p exactly, as plain text with a '.'.
func randValue(r *rand.Rand, p cobolnum.Pic) string {
	var ds string
	switch k := r.Intn(10); {
	case k < 1:
		ds = strings.Repeat("0", p.Digits)
	case k < 2:
		ds = strings.Repeat("9", p.Digits)
	case k < 4:
		ds = strings.Repeat("0", p.Digits-1) + string(byte('1'+r.Intn(9)))
	case k < 5 && p.Scale > 0:
		ds = strings.Repeat("0", p.Digits-1) + string(byte('1'+r.Intn(9)))
		ds = ds[:p.Digits]
	default:
		ds = randDigits(r, p.Digits)
		if k == 5 { // leading zeros
			ds = strings.Repeat("0", r.Intn(p.Digits)) + ds[:p.Digits-r.Intn(p.Digits)]
			ds = (strings.Repeat("0", p.Digits) + ds)[len(ds):]
		}
	}
	if p.Scale > 0 {
		ds = ds[:p.Digits-p.Scale] + "." + ds[p.Digits-p.Scale:]
	}
	if p.Signed && r.Intn(2) == 0 {
		ds = "-" + ds
	}
	return ds
}

func picText(p cobolnum.Pic) string {
	var b strings.Builder
	if p.Signed {
		b.WriteString("S")
	}
	if ip := p.Digits - p.Scale; ip > 0 {
		fmt.Fprintf(&b, "9(%d)", ip)
	}
	if p.Scale > 0 {
		fmt.Fprintf(&b, "V9(%d)", p.Scale)
	}
	return b.String()
}

func randSrcPic(r *rand.Rand, ip, dp int) cobolnum.Pic {
	for {
		a, b := ip+r.Intn(4)-1, dp+r.Intn(4)-1
		if a < 0 || b < 0 || a+b < 1 || a+b > 18 {
			continue
		}
		return cobolnum.Pic{Digits: a + b, Scale: b, Signed: r.Intn(10) < 7}
	}
}

// ---- case construction -----------------------------------------------------

type candidate struct {
	c goldenCase
	g envGroup
}

// editCases draws a few EDIT cases for one picture accepted in environment g.
func editCases(r *rand.Rand, pic string, g envGroup) []candidate {
	rp, err := Parse(g.forGroup(pic), Options{DecimalPointIsComma: g.dpc, Currency: g.cur})
	if err != nil || rp.Category() != NumericEdited {
		return nil
	}
	np, _ := rp.NumericPic()
	ip, dp := np.Digits-np.Scale, np.Scale
	if rp.pscl > 0 {
		ip, dp = np.Digits, 0
	}
	var out []candidate
	for k, n := 0, between(r, 1, 3); k < n; k++ {
		sp := randSrcPic(r, ip, dp)
		to := cobolnum.Pic{Digits: ip + dp, Scale: dp, Signed: true}
		if rp.pscl > 0 || r.Intn(2) == 0 {
			to = randSrcPic(r, ip, dp)
		}
		c := goldenCase{Op: "DEEDIT", Pic: g.forGroup(pic), Src: picText(sp), Val: randValue(r, sp), To: picText(to)}
		// a picture that ends in , or . cannot carry a clause: the separator
		// would end the PICTURE string
		c.Blank = !rp.star && r.Intn(8) == 0 && !strings.HasSuffix(c.Pic, ",") && !strings.HasSuffix(c.Pic, ".")
		if c.Blank && r.Intn(2) == 0 {
			c.Val = strings.Map(func(r rune) rune {
				if r >= '1' && r <= '9' {
					return '0'
				}
				return r
			}, c.Val)
		}
		c.Dpc, c.Cur = g.dpc, g.cur
		out = append(out, candidate{c, g})
	}
	return out
}

// textCases draws the alphanumeric, alphabetic and numeric category MOVEs.
func textCases(r *rand.Rand, n int) []candidate {
	var out []candidate
	for i := 0; i < n; i++ {
		op := [...]string{"A2A", "A2A", "A2A", "N2A", "N2A", "A2N", "A2N", "A2E", "A2E"}[r.Intn(9)]
		out = append(out, candidate{textCase(r, op), envGroup{}})
	}
	return out
}

// classicCases runs the pictures found in real programs with a fixed set of
// amounts, in the default environment and with DECIMAL-POINT IS COMMA.
func classicCases() []candidate {
	pics := []string{"$$$,$$9.99", "$$$,$$$,$$9.99", "ZZZ,ZZ9.99", "ZZ,ZZ9.99-", "ZZ,ZZ9.99CR", "ZZ,ZZ9.99+", "***,***,**9.99",
		"**,**9.99-", "+++,++9.99", "---,--9.99", "+9(5).99", "-9(5).99", "9(5).99+", "$9(5).99", "9(7).99", "99/99/99",
		"Z(7)9.99", "ZZZZZZ9", "$ZZZ,ZZ9.99", "$***,**9.99", "9,999,999.99", "ZZZ,ZZZ,ZZ9", "$$$,$$9.99CR", "$$$,$$9.99-",
		"ZZ9.99-", "99B99B99", "$$$$$$9", "ZZZ9.ZZ", "***9", "ZZ9PP", "9(5)V99", "-ZZ,ZZ9.99", "+ZZ,ZZ9.99", "ZZ,ZZ9.99DB"}
	vals := []string{"0", "1.5", "12345.67", "-0.01", "999999.99", "-999999.99", "-1234567.89", "0.05", "-42", "7"}
	var out []candidate
	for _, g := range []envGroup{{false, ""}, {true, ""}, {false, "#"}} {
		for _, p := range pics {
			if strings.Contains(p, "9(5)V99") {
				continue
			}
			for _, v := range vals {
				c := goldenCase{Op: "DEEDIT", Pic: g.forGroup(p), Src: "S9(7)V99", Val: v, To: "S9(9)V99"}
				c.Dpc, c.Cur = g.dpc, g.cur
				out = append(out, candidate{c, g})
			}
		}
	}
	return out
}

// nondigitProbes are alphanumeric sources that are not plain digits: the
// standard calls them an unsigned integer, GnuCOBOL reads them as numbers.
func nondigitProbes() []candidate {
	var out []candidate
	for _, v := range []string{"+12", "-12", "1.5", " 12", "12 ", "1 2", "12A", "A", "1,000", "+1.5", "--1", "1.2.3", "-0", "  ", "0x1"} {
		for _, to := range []string{"S9(3)V99", "9(5)", "S9(5)"} {
			out = append(out, candidate{goldenCase{Op: "A2N", Pic: to, Src: fmt.Sprintf("X(%d)", len(v)), Val: v}, envGroup{}})
		}
		out = append(out, candidate{goldenCase{Op: "A2E", Pic: "ZZ9.99", Src: fmt.Sprintf("X(%d)", len(v)), Val: v}, envGroup{}})
	}
	return out
}

func textPic(r *rand.Rand, edited bool) string {
	var b strings.Builder
	n := between(r, 1, 4)
	for i := 0; i < n; i++ {
		sym := pick(r, "X", "X", "X", "A", "9")
		if edited {
			sym = pick(r, "X", "X", "A", "9", "B", "0", "/")
		}
		fmt.Fprintf(&b, "%s(%d)", sym, between(r, 1, 4))
	}
	s := b.String()
	if !strings.ContainsAny(s, "XA") {
		s += "X"
	}
	return s
}

func textCase(r *rand.Rand, op string) goldenCase {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789  "
	c := goldenCase{Op: op}
	switch op {
	case "A2A":
		c.Pic = textPic(r, r.Intn(3) == 0)
		if strings.ContainsAny(c.Pic, "B0/") {
			c.Just = false
		} else {
			c.Just = r.Intn(3) == 0
		}
		n := between(r, 1, 14)
		b := make([]byte, n)
		for i := range b {
			b[i] = chars[r.Intn(len(chars))]
		}
		c.Src, c.Val = fmt.Sprintf("X(%d)", n), string(b)
	case "N2A":
		c.Pic = textPic(r, r.Intn(2) == 0)
		if strings.Trim(c.Pic, "A()0123456789") == "" {
			c.Pic += "X"
		}
		if !strings.ContainsAny(c.Pic, "B0/") {
			c.Just = r.Intn(3) == 0
		}
		sp := randSrcPic(r, 3, 0)
		if r.Intn(3) > 0 {
			sp.Scale, sp.Digits = 0, between(r, 1, 12)
		} else {
			sp = randSrcPic(r, 4, 2) // a non-integer source, illegal in the standard
		}
		c.Src, c.Val = picText(sp), randValue(r, sp)
	case "A2N":
		to := randSrcPic(r, 4, 2)
		c.Pic = picText(to)
		n := between(r, 1, 12)
		c.Src, c.Val = fmt.Sprintf("X(%d)", n), randDigits(r, n)
	default: // A2E
		c.Pic = pick(r, "ZZ,ZZ9.99", "$$$,$$9.99", "99/99/99", "***,**9", "-ZZ9", "+999", "9(4)CR", "$$$$9", "ZZ9.99-", "B99B99", "Z(5)")
		n := between(r, 1, 9)
		c.Src, c.Val = fmt.Sprintf("X(%d)", n), randDigits(r, n)
	}
	return c
}

// declarations and statements of one case.
func (c goldenCase) cobol(id int) (data, proc []line) {
	d := func(f string, a ...interface{}) { data = append(data, line{fmt.Sprintf(f, a...), id}) }
	p := func(f string, a ...interface{}) { proc = append(proc, line{fmt.Sprintf(f, a...), id}) }
	val := c.Val
	if c.Dpc {
		val = strings.Replace(val, ".", ",", 1)
	}
	if strings.HasPrefix(c.Src, "X") {
		d("01 S%d PIC %s VALUE %q.", id, c.Src, val)
	} else {
		d("01 S%d PIC %s VALUE %s.", id, c.Src, val)
	}
	opts := ""
	if c.Blank {
		opts += " BLANK WHEN ZERO"
	}
	if c.Just {
		opts += " JUSTIFIED RIGHT"
	}
	switch c.Op {
	case "A2N":
		d("01 R%d PIC %s.", id, c.Pic)
		p("MOVE S%d TO R%d", id, id)
		p("DISPLAY R%d", id)
	default:
		d("01 E%d PIC %s%s.", id, c.Pic, opts)
		p("MOVE S%d TO E%d", id, id)
		if c.Op == "DEEDIT" {
			d("01 R%d PIC %s.", id, c.To)
			p("MOVE E%d TO R%d", id, id)
			p("DISPLAY \"[\" E%d \"]\" \"[\" R%d \"]\"", id, id)
		} else {
			p("DISPLAY \"[\" E%d \"]\"", id)
		}
	}
	return data, proc
}

func writeJSONL(t *testing.T, path string, rows []interface{}) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	for _, r := range rows {
		b, _ := json.Marshal(r)
		w.Write(b)
		w.WriteByte('\n')
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	f.Close()
}

func TestGenerateGolden(t *testing.T) {
	cobc := os.Getenv("COBC_BIN")
	if cobc == "" {
		t.Skip("COBC_BIN not set")
	}
	r := rand.New(rand.NewSource(goldenSeed))
	run := &cobcRunner{t: t, cobc: cobc, dir: t.TempDir()}

	// 1. Pictures: every candidate in one random environment, accepted or not.
	seen := map[string]bool{}
	var cands []string
	for len(cands) < 1600 {
		if p := genEditedPic(r); !seen[p] {
			seen[p] = true
			cands = append(cands, p)
		}
	}
	assign := map[string]envGroup{}
	byGroup := map[envGroup][]string{}
	for _, p := range cands {
		g := envGroups[r.Intn(len(envGroups))]
		assign[p] = g
		byGroup[g] = append(byGroup[g], p)
	}
	gnuOK := map[string]bool{}
	for g, pics := range byGroup {
		for p, ok := range run.acceptance(g, pics) {
			gnuOK[p] = ok
		}
	}
	var pictures []interface{}
	var cases []candidate
	both := 0
	for _, p := range cands {
		g := assign[p]
		pictures = append(pictures, pictureCase{Pic: g.forGroup(p), Dpc: g.dpc, Cur: g.cur, Gnu: gnuOK[p]})
		if gnuOK[p] {
			if _, err := Parse(g.forGroup(p), Options{DecimalPointIsComma: g.dpc, Currency: g.cur}); err == nil {
				both++
				cases = append(cases, editCases(r, p, g)...)
			}
		}
	}
	t.Logf("%d candidate pictures, %d accepted by both", len(cands), both)
	writeJSONL(t, "testdata/pictures.jsonl", pictures)

	// 2. Cases; cobc rejections (statement level) are dropped and counted.
	cases = append(cases, classicCases()...)
	cases = append(cases, textCases(r, 330)...)
	cases = append(cases, nondigitProbes()...)
	for _, to := range []string{"A(5)", "A(2)A(3)"} { // numeric to alphabetic
		cases = append(cases, candidate{goldenCase{Op: "N2A", Pic: to, Src: "9(3)", Val: "123"}, envGroup{}})
	}
	dropped := 0
	var rejected []interface{}
	for pass := 0; ; pass++ {
		if pass > 4 {
			t.Fatal("cobc keeps rejecting cases")
		}
		out, bad := compileAndRun(t, run, cases)
		if len(bad) > 0 {
			var keep []candidate
			for i, c := range cases {
				if bad[i] {
					dropped++
					c.c.ID = len(rejected) + 1
					rejected = append(rejected, c.c)
				} else {
					keep = append(keep, c)
				}
			}
			cases = keep
			continue
		}
		writeResults(t, cases, out)
		writeJSONL(t, "testdata/rejected.jsonl", rejected)
		t.Logf("cobc rejected %d cases at compile time", len(rejected))
		return
	}
}

// writeResults compares GnuCOBOL's output with this package case by case. A
// DEEDIT case is two checks, the edit and the de-edit; each lands in the golden
// file when GnuCOBOL and this package agree and in the divergence file, with
// its class, when they do not. A disagreement with no known class fails the
// run: it is either a bug here or a GnuCOBOL behaviour still to be documented.
func writeResults(t *testing.T, cases []candidate, out []string) {
	var golden, diverge []interface{}
	classes := map[string]int{}
	push := func(c goldenCase, want string, class string) {
		c.Want = want
		if class == "" {
			c.ID = len(golden) + 1
			golden = append(golden, c)
			return
		}
		c.ID = len(diverge) + 1
		classes[class]++
		diverge = append(diverge, divergenceCase{c, class})
	}
	for i, cd := range cases {
		c, want := cd.c, out[i]
		if c.Op != "DEEDIT" {
			push(c, want, check(t, c, want))
			continue
		}
		first := c
		first.Op, first.To = "EDIT", ""
		half := want[:strings.Index(want, "][")+1]
		class := check(t, first, half)
		push(first, half, class)
		if class != "" {
			continue
		}
		p, _ := c.rcvPicture()
		got := mustRun(t, c)
		switch {
		case got == want:
			push(c, want, "")
		case deeditClass(p) != "":
			push(c, want, deeditClass(p))
		default:
			t.Errorf("unclassified de-edit disagreement: PIC %s src %s=%s -> GnuCOBOL %q, here %q", c.Pic, c.Src, c.Val, want, got)
		}
	}
	writeJSONL(t, "testdata/golden_edit.jsonl", golden)
	writeJSONL(t, "testdata/divergence.jsonl", diverge)
	t.Logf("wrote %d golden cases and %d divergences %v", len(golden), len(diverge), classes)
}

func mustRun(t *testing.T, c goldenCase) string {
	got, err := c.run()
	if err != nil {
		t.Errorf("%s PIC %s src %s=%s: %v", c.Op, c.Pic, c.Src, c.Val, err)
	}
	return got
}

// check returns "" when this package gives what GnuCOBOL printed, the class of
// the known GnuCOBOL behaviour when it does not, and fails the run otherwise.
func check(t *testing.T, c goldenCase, want string) string {
	got, err := c.run()
	if err != nil && divergenceClass(c) != "nondigit-source" {
		t.Errorf("%s PIC %s src %s=%s: %v", c.Op, c.Pic, c.Src, c.Val, err)
	}
	if err == nil && got == want {
		return ""
	}
	if class := divergenceClass(c); class != "" {
		return class
	}
	t.Errorf("unclassified disagreement: %s PIC %s (dpc=%v cur=%q blank=%v just=%v) src %s=%s\n got  %q\n want %q",
		c.Op, c.Pic, c.Dpc, c.Cur, c.Blank, c.Just, c.Src, c.Val, got, want)
	return "unclassified"
}

// compileAndRun builds one program per environment group, runs them and returns
// the output of every case in order, or the set of case indexes cobc rejected.
func compileAndRun(t *testing.T, run *cobcRunner, cases []candidate) ([]string, map[int]bool) {
	out := make([]string, len(cases))
	bad := map[int]bool{}
	done := map[envGroup]bool{}
	for _, g0 := range envGroups {
		if done[g0] {
			continue
		}
		done[g0] = true
		var idx []int
		var data, proc []line
		for i, c := range cases {
			if c.g == g0 {
				idx = append(idx, i)
				d, p := c.c.cobol(i)
				data, proc = append(data, d...), append(proc, p...)
			}
		}
		if len(idx) == 0 {
			continue
		}
		src, owner := program(g0, data, proc)
		bin, errs := run.compile(src)
		for _, n := range errs {
			id, ok := owner[n]
			if !ok {
				t.Fatalf("cobc error on line %d outside any case", n)
			}
			bad[id] = true
		}
		if len(errs) > 0 {
			continue
		}
		raw, err := exec.Command(bin).Output()
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
		if len(lines) != len(idx) {
			t.Fatalf("group %v: %d output lines for %d cases", g0, len(lines), len(idx))
		}
		for k, i := range idx {
			out[i] = lines[k]
		}
	}
	return out, bad
}
