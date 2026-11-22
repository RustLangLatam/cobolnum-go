//go:build cobc

package record_test

// Regenerates testdata/golden_record.jsonl and the file images with GnuCOBOL
// (never part of CI):
//
//	COBC_BIN=/path/to/cobc go test -tags cobc -run TestGenerateRecordGolden ./record
//
// COBC_INCLUDE and COBC_LIB add -I and -L. The cases are seeded, so a rerun
// writes the same programs. Each case is one COBOL program that declares a
// copybook, fills the fields of seeded records with MOVE, and prints the bytes
// of every record in decimal. The EBCDIC images are made by this module's own
// encoders from the same field values.

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/record"
)

const recordSeed = 20261124

type goldCase struct {
	name    string
	records int
	flags   string
	views   []string // REDEFINES members to fill, "" is the default
	file    string   // "fixed" or "line": also WRITE a file
}

var goldCases = []goldCase{
	{name: "flat", records: 60, file: "fixed"},
	{name: "edited", records: 50},
	{name: "nested", records: 25},
	{name: "occurs", records: 25},
	{name: "odo", records: 40},
	{name: "odo_slide", records: 40, flags: "-fodoslide"},
	{name: "redefines", records: 40, views: []string{"", "R-NUM", "R-TXT"}},
	{name: "sync", records: 30},
	{name: "cond88", records: 60},
	{name: "renames", records: 15},
	{name: "lines", records: 20, file: "line"},
	// OCCURS 0 TO n: a count of 0 makes the children of the table disappear
	{name: "odo0_end", records: 40},
	{name: "odo0_mid_long", records: 40, flags: "-fodoslide"},
	{name: "odo0_mid_short", records: 40, flags: "-fodoslide"},
	{name: "odo0_two", records: 50, flags: "-fodoslide"},
}

func TestGenerateRecordGolden(t *testing.T) {
	if os.Getenv("COBC_BIN") == "" {
		t.Skip("COBC_BIN not set")
	}
	rng := rand.New(rand.NewSource(recordSeed))
	var out []goldRecord
	for _, gc := range goldCases {
		recs := generateCase(t, rng, gc)
		out = append(out, recs...)
		t.Logf("%s: %d records", gc.name, len(recs))
	}
	var buf bytes.Buffer
	for _, r := range out {
		b, _ := json.Marshal(r)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	if err := os.WriteFile("testdata/golden_record.jsonl", buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func loadCase(t *testing.T, name string) ([]byte, *copybook.Item) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", name+".cpy"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := copybook.Parse(src, copybook.Options{Dialect: copybook.GnuCOBOL})
	if err != nil {
		t.Fatal(err)
	}
	return src, l.Roots[0]
}

// refOf builds an unambiguous COBOL reference for an item occurrence.
func refOf(root *copybook.Item, it *copybook.Item, subs []int) string {
	names := []string{it.Name}
	for a := it.Parent; ; a = a.Parent {
		if _, err := root.Lookup(names...); err == nil {
			break
		}
		if a == nil {
			break
		}
		if a.Name != "" {
			names = append(names, a.Name)
		}
	}
	ref := strings.Join(names, " OF ")
	if len(subs) > 0 {
		s := make([]string, len(subs))
		for i, v := range subs {
			s[i] = fmt.Sprint(v)
		}
		ref += " (" + strings.Join(s, ", ") + ")"
	}
	return ref
}

func generateCase(t *testing.T, rng *rand.Rand, gc goldCase) []goldRecord {
	src, root := loadCase(t, gc.name)
	cfg := record.GnuCOBOL()
	schema, err := record.NewSchema(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	ebcdicCfg, _ := record.IBM(37)
	ebcdicCfg.Float = record.FloatIEEEBig
	eschema, _ := record.NewSchema(root, ebcdicCfg)
	views := gc.views
	if views == nil {
		views = []string{""}
	}
	var recs []goldRecord
	var condOrder [][]string
	var prog strings.Builder
	for i := 0; i < gc.records; i++ {
		view := views[i%len(views)]
		counts := map[string]int{}
		for _, d := range root.ODOs {
			counts[d.Occurs.Object.Name] = d.Occurs.Min + rng.Intn(d.Occurs.Max-d.Occurs.Min+1)
		}
		rec, err := schema.New(counts)
		if err != nil {
			t.Fatal(err)
		}
		var vs []string
		if view != "" {
			vs = []string{view}
		}
		tree, err := rec.Tree(vs...)
		if err != nil {
			t.Fatal(err)
		}
		gr := goldRecord{Case: gc.name, View: view}
		if len(counts) > 0 {
			gr.Counts = counts
		}
		fmt.Fprintf(&prog, "    MOVE SPACES TO %s\n", root.Name)
		for _, d := range root.ODOs {
			fmt.Fprintf(&prog, "    MOVE %d TO %s\n", counts[d.Occurs.Object.Name], d.Occurs.Object.Name)
		}
		var condRefs []string
		tree.Walk(func(n *record.Node) bool {
			it := n.Item
			if len(it.Conditions) > 0 {
				for _, c := range it.Conditions {
					condRefs = append(condRefs, refOfCond(root, c, n.Subs))
				}
			}
			if len(n.Children) > 0 || it.Name == "" || it.Kind == copybook.Group || it.Kind == copybook.Pointer ||
				it.Kind == copybook.Index || it.Kind == copybook.National {
				return true
			}
			for _, d := range root.ODOs {
				if d.Occurs.Object == it {
					return true
				}
			}
			f := genField(rng, it)
			f.Ref = refOf(root, it, n.Subs)
			gr.Fields = append(gr.Fields, f)
			fmt.Fprintf(&prog, "    MOVE %s TO %s\n", cobolLiteral(it, f.V), f.Ref)
			return true
		})
		prog.WriteString(dumpStmt("R:", root.Name))
		if len(condRefs) > 0 {
			prog.WriteString("    DISPLAY \"C:\" WITH NO ADVANCING\n")
			for _, c := range condRefs {
				fmt.Fprintf(&prog, "    IF %s DISPLAY \"Y\" WITH NO ADVANCING ELSE DISPLAY \"N\" WITH NO ADVANCING END-IF\n", c)
			}
			prog.WriteString("    DISPLAY \" \"\n")
		}
		for _, rn := range root.Renamings {
			prog.WriteString(dumpStmt("N:"+rn.Name+":", rn.Name))
		}
		if gc.file != "" {
			fmt.Fprintf(&prog, "    MOVE %s TO OUT-REC\n    WRITE OUT-REC\n", root.Name)
		}
		recs = append(recs, gr)
		condOrder = append(condOrder, condRefs)
	}
	lines, file := runGold(t, gc, src, root, prog.String())
	attach(t, gc, recs, condOrder, lines, root)
	// EBCDIC images from this module's encoders.
	for i := range recs {
		r := &recs[i]
		counts := r.Counts
		rec, err := eschema.New(counts)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range r.Fields {
			fl, err := rec.Field(f.Ref)
			if err != nil {
				t.Fatal(err)
			}
			if err := fl.SetString(f.V); err != nil {
				t.Fatalf("%s %s %q: %v", gc.name, f.Ref, f.V, err)
			}
		}
		r.EBCDIC = hex.EncodeToString(rec.Bytes())
	}
	if file != nil {
		name := "golden_" + gc.name + map[string]string{"fixed": ".dat", "line": ".txt"}[gc.file]
		if err := os.WriteFile(filepath.Join("testdata", name), file, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return recs
}

func refOfCond(root *copybook.Item, c *copybook.Condition, subs []int) string {
	ref := c.Name
	if len(subs) > 0 {
		s := make([]string, len(subs))
		for i, v := range subs {
			s[i] = fmt.Sprint(v)
		}
		ref += " (" + strings.Join(s, ", ") + ")"
	}
	return ref
}

func dumpStmt(tag, name string) string {
	return fmt.Sprintf(`    DISPLAY "%s" WITH NO ADVANCING
    MOVE FUNCTION LENGTH(%s) TO WS-N
    PERFORM VARYING WS-I FROM 1 BY 1 UNTIL WS-I > WS-N
      COMPUTE WS-O = FUNCTION ORD(%s(WS-I:1)) - 1
      DISPLAY WS-O " " WITH NO ADVANCING
    END-PERFORM
    DISPLAY " "
`, tag, name, name)
}

// attach reads the program output: per record an "R:" line of decimal byte
// values, a "C:" line of Y and N for the condition names, and one "N:" line
// for each RENAMES item.
func attach(t *testing.T, gc goldCase, recs []goldRecord, condOrder [][]string, lines []string, root *copybook.Item) {
	t.Helper()
	li := 0
	next := func(prefix string) string {
		for li < len(lines) && !strings.HasPrefix(lines[li], prefix) {
			li++
		}
		if li >= len(lines) {
			t.Fatalf("%s: output ends before %q", gc.name, prefix)
		}
		s := lines[li][len(prefix):]
		li++
		return s
	}
	toHex := func(s string) string {
		var b []byte
		for _, f := range strings.Fields(s) {
			v, err := strconv.Atoi(f)
			if err != nil {
				t.Fatal(err)
			}
			b = append(b, byte(v))
		}
		return hex.EncodeToString(b)
	}
	for i := range recs {
		recs[i].Hex = toHex(next("R:"))
		if len(condOrder[i]) > 0 {
			ys := strings.TrimSpace(next("C:"))
			recs[i].Conds = map[string]bool{}
			for k, c := range condOrder[i] {
				recs[i].Conds[c] = ys[k] == 'Y'
			}
		}
		for _, rn := range root.Renamings {
			if recs[i].Renames == nil {
				recs[i].Renames = map[string]string{}
			}
			recs[i].Renames[rn.Name] = toHex(next("N:" + rn.Name + ":"))
		}
	}
}

func runGold(t *testing.T, gc goldCase, cpy []byte, root *copybook.Item, proc string) ([]string, []byte) {
	t.Helper()
	var src strings.Builder
	src.WriteString(">>SOURCE FORMAT IS FREE\nIDENTIFICATION DIVISION.\nPROGRAM-ID. GOLD.\n")
	if gc.file != "" {
		org := "SEQUENTIAL"
		if gc.file == "line" {
			org = "LINE SEQUENTIAL"
		}
		fmt.Fprintf(&src, "ENVIRONMENT DIVISION.\nINPUT-OUTPUT SECTION.\nFILE-CONTROL.\n    SELECT OUT-FILE ASSIGN TO \"out.bin\" ORGANIZATION IS %s.\n", org)
	}
	src.WriteString("DATA DIVISION.\n")
	if gc.file != "" {
		fmt.Fprintf(&src, "FILE SECTION.\nFD OUT-FILE.\n01 OUT-REC PIC X(%d).\n", root.Size)
	}
	src.WriteString("WORKING-STORAGE SECTION.\n01 WS-I PIC 9(5).\n01 WS-N PIC 9(5).\n01 WS-O PIC 999.\n")
	for _, ln := range strings.Split(string(cpy), "\n") {
		if len(ln) > 6 && ln[6] == '*' {
			continue
		}
		src.WriteString(ln + "\n")
	}
	src.WriteString("PROCEDURE DIVISION.\n")
	if gc.file != "" {
		src.WriteString("    OPEN OUTPUT OUT-FILE\n")
	}
	src.WriteString(proc)
	if gc.file != "" {
		src.WriteString("    CLOSE OUT-FILE\n")
	}
	src.WriteString("    STOP RUN.\n")
	dir := t.TempDir()
	cob, bin := filepath.Join(dir, "g.cob"), filepath.Join(dir, "g")
	if err := os.WriteFile(cob, []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-x", "-free"}
	if gc.flags != "" {
		args = append(args, gc.flags)
	}
	if inc := os.Getenv("COBC_INCLUDE"); inc != "" {
		args = append(args, "-I"+inc, "-L"+os.Getenv("COBC_LIB"))
	}
	args = append(args, "-o", bin, cob)
	if o, err := exec.Command(os.Getenv("COBC_BIN"), args...).CombinedOutput(); err != nil {
		t.Fatalf("cobc %s: %v\n%s\n%s", gc.name, err, o, src.String())
	}
	cmd := exec.Command(bin)
	cmd.Dir = dir
	o, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v", gc.name, err)
	}
	var file []byte
	if gc.file != "" {
		file, _ = os.ReadFile(filepath.Join(dir, "out.bin"))
	}
	return strings.Split(string(o), "\n"), file
}

// conditionValue picks a value that one of the item's condition names lists.
func conditionValue(rng *rand.Rand, it *copybook.Item) (string, bool) {
	c := it.Conditions[rng.Intn(len(it.Conditions))]
	vr := c.Values[rng.Intn(len(c.Values))]
	l := vr.From
	if vr.Thru != nil && rng.Intn(2) == 0 {
		l = *vr.Thru
	}
	switch {
	case l.Kind == copybook.LitNumber:
		return l.Text, true
	case l.Kind == copybook.LitFigurative && l.Text == "ZERO":
		return "0", true
	case l.Kind == copybook.LitFigurative && l.Text == "SPACE":
		return "", true
	case l.Kind == copybook.LitString:
		return l.Text, true
	}
	return "", false
}

func genField(rng *rand.Rand, it *copybook.Item) goldField {
	if len(it.Conditions) > 0 && rng.Intn(10) < 6 {
		if v, ok := conditionValue(rng, it); ok {
			f := goldField{V: v}
			if it.Kind != copybook.Numeric {
				f.Want = fitText(v, it.Edit.Size(), it.JustifiedRight)
			}
			return f
		}
	}
	switch it.Kind {
	case copybook.Numeric, copybook.NumericEdited:
		return goldField{V: genNumber(rng, it.Pic)}
	case copybook.Float:
		return goldField{V: genDyadic(rng)}
	}
	n := it.Edit.Size()
	size := n
	if it.Kind == copybook.AlphanumericEdited {
		return goldField{V: genText(rng, 1+rng.Intn(4), false)}
	}
	l := rng.Intn(size + 3)
	letters := it.Kind == copybook.Alphabetic
	v := genText(rng, l, letters)
	return goldField{V: v, Want: fitText(v, size, it.JustifiedRight)}
}

func fitText(v string, size int, right bool) string {
	switch {
	case len(v) == size:
		return v
	case len(v) > size && right:
		return v[len(v)-size:]
	case len(v) > size:
		return v[:size]
	case right:
		return strings.Repeat(" ", size-len(v)) + v
	}
	return v + strings.Repeat(" ", size-len(v))
}

func genText(rng *rand.Rand, n int, lettersOnly bool) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const mixed = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 "
	b := make([]byte, n)
	for i := range b {
		if lettersOnly {
			b[i] = letters[rng.Intn(len(letters))]
		} else {
			b[i] = mixed[rng.Intn(len(mixed))]
		}
	}
	return string(b)
}

func genNumber(rng *rand.Rand, p cobolnum.Pic) string {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(p.Digits)), nil)
	max.Sub(max, big.NewInt(1))
	var u *big.Int
	switch rng.Intn(6) {
	case 0:
		u = new(big.Int)
	case 1:
		u = new(big.Int).Set(max)
	case 2:
		u = big.NewInt(int64(rng.Intn(10)))
	default:
		bits := 1 + rng.Intn(p.Digits*4)
		u = new(big.Int).Rand(rng, new(big.Int).Lsh(big.NewInt(1), uint(bits)))
		u.Mod(u, new(big.Int).Add(max, big.NewInt(1)))
	}
	if p.Signed && u.Sign() != 0 && rng.Intn(2) == 0 {
		u.Neg(u)
	}
	return plainOf(u, p.Scale)
}

// plainOf renders unscaled digits with scale decimals ("-12.30"); a negative
// scale appends zeros (trailing P positions).
func plainOf(u *big.Int, scale int) string {
	s := new(big.Int).Abs(u).String()
	switch {
	case scale > 0:
		if len(s) <= scale {
			s = strings.Repeat("0", scale-len(s)+1) + s
		}
		s = s[:len(s)-scale] + "." + s[len(s)-scale:]
	case scale < 0 && u.Sign() != 0:
		s += strings.Repeat("0", -scale)
	}
	if u.Sign() < 0 {
		s = "-" + s
	}
	return s
}

func genDyadic(rng *rand.Rand) string {
	fr := []string{"", ".5", ".25", ".125", ".0625", ".75"}
	s := fmt.Sprint(rng.Intn(5000)) + fr[rng.Intn(len(fr))]
	if rng.Intn(3) == 0 {
		s = "-" + s
	}
	if s == "-0" {
		s = "0"
	}
	return s
}

func cobolLiteral(it *copybook.Item, v string) string {
	switch it.Kind {
	case copybook.Numeric, copybook.NumericEdited, copybook.Float:
		return v
	}
	return `"` + v + `"`
}
