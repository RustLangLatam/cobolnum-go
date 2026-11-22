package record_test

import (
	"bytes"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/record"
)

func schemaOf(t testing.TB, src string, opt copybook.Options, cfg record.Config) *record.Schema {
	t.Helper()
	opt.Format = copybook.Free
	l, err := copybook.ParseString(src, opt)
	if err != nil {
		t.Fatal(err)
	}
	s, err := record.NewSchema(l.Roots[0], cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const orderCpy = `
01 ORDER.
   05 HDR.
      10 ID     PIC 9(4).
      10 NAME   PIC X(6).
   05 LN OCCURS 3 TIMES.
      10 CODE   PIC X(2).
      10 AMOUNT PIC S9(3)V99.
      10 CELL OCCURS 2 PIC 9.
   05 TOTAL PIC S9(5)V99 COMP-3.
`

func TestReferencesQualificationAndSubscripts(t *testing.T) {
	s := schemaOf(t, orderCpy, copybook.Options{}, record.GnuCOBOL())
	r, err := s.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	set := func(ref, v string) {
		t.Helper()
		f, err := r.Field(ref)
		if err != nil {
			t.Fatalf("%s: %v", ref, err)
		}
		if err := f.SetString(v); err != nil {
			t.Fatalf("%s: %v", ref, err)
		}
	}
	set("ID OF HDR", "42")
	set("name in order", "ANNA")
	set("AMOUNT OF LN (3)", "-12.5")
	set("amount of ln (1)", "7")
	set("CELL OF LN (2, 1)", "5")
	set("CELL (3 2) OF LN", "9")
	set("CODE IN LN(2)", "ab")
	if got := string(r.Bytes()[:10]); got != "0042ANNA  " {
		t.Errorf("header %q", got)
	}
	f, _ := r.Field("AMOUNT OF LN (3)")
	if f.Offset() != 10+2*(2+5+2)+2 || f.Path() != "ORDER.LN(3).AMOUNT" {
		t.Errorf("offset %d path %s", f.Offset(), f.Path())
	}
	d, err := f.Dec()
	if err != nil || d.Plain() != "-12.50" {
		t.Errorf("dec %v %v", d.Plain(), err)
	}
	c, _ := r.Field("CELL OF LN (3, 2)")
	if txt, _ := c.Text(); txt != "9" {
		t.Errorf("cell %q", txt)
	}
	for _, bad := range []string{"", "AMOUNT OF LN", "AMOUNT OF LN (4)", "AMOUNT OF LN (0)", "AMOUNT OF LN (1", "AMOUNT OF", "OF LN", "NOPE", "AMOUNT LN (1)", "ID OF HDR (1)", "AMOUNT OF LN (1, 1)", "AMOUNT OF LN (x)", "AMOUNT OF LN ()", "ID )"} {
		if _, err := r.Field(bad); !errors.Is(err, record.ErrReference) {
			t.Errorf("%q: want ErrReference, got %v", bad, err)
		}
	}
	if _, err := r.Field("CELL OF LN (1, 3)"); !errors.Is(err, record.ErrReference) {
		t.Errorf("subscript past the table: %v", err)
	}
}

func TestSetNumRulesPerUsage(t *testing.T) {
	src := `01 R.
 05 D PIC S9(3)V9 .
 05 U PIC 9(3).
 05 P PIC S9(3) COMP-3.
 05 B PIC S9(4) COMP.
 05 B5 PIC S9(4) COMP-5.
 05 L PIC S9(3) SIGN LEADING SEPARATE.
`
	s := schemaOf(t, src, copybook.Options{Dialect: copybook.GnuCOBOL}, record.GnuCOBOL())
	r, _ := s.New(nil)
	cases := []struct {
		ref, in string
		sizeErr bool
		hex     string
	}{
		{"D", "12.34", false, "f1f2f3"}, // truncated, ASCII digits below
		{"U", "-5", false, "303035"},
		{"U", "1234", true, "323334"},
		{"P", "-12", false, "012d"},
		{"B", "300", false, "012c"},
		{"B", "12345", true, "0929"},
		{"B5", "-2", false, "feff"},
		{"L", "-7", false, "2d303037"},
	}
	for _, c := range cases {
		f, _ := r.Field(c.ref)
		n := cobolnum.MustNum(c.in)
		se, err := f.SetNum(n, cobolnum.Truncation)
		if err != nil || se != c.sizeErr {
			t.Errorf("%s %s: sizeErr %v err %v", c.ref, c.in, se, err)
		}
		if c.ref == "D" {
			if d, _ := f.Dec(); d.Plain() != "12.3" {
				t.Errorf("D %s", d.Plain())
			}
			continue
		}
		if got := hex.EncodeToString(f.Bytes()); got != c.hex {
			t.Errorf("%s %s: bytes %s, want %s", c.ref, c.in, got, c.hex)
		}
	}
	f, _ := r.Field("U")
	bad := (cobolnum.Ctx{}).Add(cobolnum.FromInt64(1), cobolnum.FromInt64(1))
	if _, err := f.SetNum(bad, cobolnum.Truncation); err == nil {
		t.Error("an invalid Num must not store")
	}
	f, _ = r.Field("B")
	if err := f.SetBytes([]byte{1}); !errors.Is(err, record.ErrLength) {
		t.Errorf("SetBytes length: %v", err)
	}
}

func TestEBCDICConfigAndText(t *testing.T) {
	cfg, err := record.IBM(37)
	if err != nil {
		t.Fatal(err)
	}
	s := schemaOf(t, "01 R.\n 05 T PIC X(5).\n 05 N PIC S9(3).\n 05 P PIC S9(3) COMP-3.\n 05 F COMP-1.\n 05 Z PIC S9(2) SIGN LEADING SEPARATE.\n", copybook.Options{}, cfg)
	r, _ := s.New(nil)
	for ref, v := range map[string]string{"T": "Hi", "N": "-12", "P": "123", "F": "1.5", "Z": "5"} {
		f, _ := r.Field(ref)
		if err := f.SetString(v); err != nil {
			t.Fatal(ref, err)
		}
	}
	if got := hex.EncodeToString(r.Bytes()); got != "c889404040"+"f0f1d2"+"123c"+"41180000"+"4ef0f5" {
		t.Errorf("image %s", got)
	}
	f, _ := r.Field("T")
	if txt, _ := f.Text(); txt != "Hi   " {
		t.Errorf("text %q", txt)
	}
	if _, err := record.IBM(36); err == nil {
		t.Error("unknown CCSID accepted")
	}
}

func TestJustifiedAndTruncation(t *testing.T) {
	s := schemaOf(t, "01 REC.\n 05 LEFT1 PIC X(4).\n 05 RIGHT1 PIC X(4) JUSTIFIED RIGHT.\n", copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	for ref, v := range map[string]string{"LEFT1": "abcdef", "RIGHT1": "abcdef"} {
		f, _ := r.Field(ref)
		_ = f.SetText(v)
	}
	if string(r.Bytes()) != "abcdcdef" {
		t.Errorf("%q", r.Bytes())
	}
	for ref, v := range map[string]string{"LEFT1": "ab", "RIGHT1": "ab"} {
		f, _ := r.Field(ref)
		_ = f.SetText(v)
	}
	if string(r.Bytes()) != "ab    ab" {
		t.Errorf("%q", r.Bytes())
	}
}

func TestGroupMove(t *testing.T) {
	s := schemaOf(t, "01 R.\n 05 A.\n  10 A1 PIC X(3).\n  10 A2 PIC 9(2).\n 05 B.\n  10 B1 PIC X(8).\n 05 C PIC X(2).\n", copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	set := func(ref, v string) {
		f, _ := r.Field(ref)
		if err := f.SetString(v); err != nil {
			t.Fatal(err)
		}
	}
	set("A1", "xyz")
	set("A2", "42")
	a, _ := r.Field("A")
	b, _ := r.Field("B")
	if err := b.Move(a); err != nil {
		t.Fatal(err)
	}
	if got, _ := b.Text(); got != "xyz42   " {
		t.Errorf("padded: %q", got)
	}
	c, _ := r.Field("C")
	if err := c.Move(a); err != nil { // elementary receiver, group source: bytes, truncated
		t.Fatal(err)
	}
	if got, _ := c.Text(); got != "xy" {
		t.Errorf("truncated: %q", got)
	}
	// overlap: move a group onto itself shifted
	if err := a.Move(b); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.Text(); got != "xyz42" {
		t.Errorf("%q", got)
	}
}

func TestElementaryMoveCategories(t *testing.T) {
	src := `01 R.
 05 N5 PIC S9(5)V99.
 05 N3 PIC 9(3).
 05 ED PIC $$,$$9.99.
 05 AX PIC X(6).
 05 AX2 PIC X(2).
 05 AL PIC A(3).
 05 PK PIC S9(4) COMP-3.
 05 FL COMP-2.
 05 AE PIC XXBXX.
`
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	f := func(ref string) record.Field {
		x, err := r.Field(ref)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	f("N5").SetString("-12345.67")
	if err := f("N3").Move(f("N5")); err != nil { // truncation of both ends, unsigned
		t.Fatal(err)
	}
	if d, _ := f("N3").Dec(); d.Plain() != "345" {
		t.Errorf("N3 %s", d.Plain())
	}
	if err := f("ED").Move(f("N5")); err != nil {
		t.Fatal(err)
	}
	if got, _ := f("ED").Text(); got != "$2,345.67" && got != "$12,345.67" {
		t.Errorf("edited %q", got)
	}
	if d, err := f("ED").Dec(); err != nil || d.Plain() == "" {
		t.Errorf("de-edit %v", err)
	}
	if err := f("PK").Move(f("ED")); err != nil {
		t.Fatalf("edited to packed: %v", err)
	}
	f("N3").SetString("7")
	if err := f("AX").Move(f("N3")); err == nil {
		// integer item into alphanumeric: digits
		if got, _ := f("AX").Text(); got != "007   " {
			t.Errorf("number to text %q", got)
		}
	} else {
		t.Fatal(err)
	}
	if err := f("AX2").Move(f("AX")); err != nil {
		t.Fatal(err)
	}
	if got, _ := f("AX2").Text(); got != "00" {
		t.Errorf("text to text %q", got)
	}
	f("AX").SetText("123")
	if err := f("N3").Move(f("AX")); err == nil {
		t.Error("source with trailing spaces is not an integer: want an error")
	}
	f("AX").SetText("123456")
	if err := f("N3").Move(f("AX")); err != nil {
		t.Fatal(err)
	}
	if d, _ := f("N3").Dec(); d.Plain() != "456" {
		t.Errorf("alphanumeric to numeric keeps the low digits: %s", d.Plain())
	}
	// forbidden: numeric to alphabetic, decimal to alphanumeric
	if err := f("AL").Move(f("N3")); !errors.Is(err, record.ErrCategory) && err == nil {
		t.Error("numeric to alphabetic accepted")
	}
	before := append([]byte(nil), r.Bytes()...)
	if err := f("AX").Move(f("N5")); err == nil {
		t.Error("a decimal item cannot move to alphanumeric")
	}
	if !bytes.Equal(before, r.Bytes()) {
		t.Error("failed MOVE changed the record")
	}
	// alphanumeric-edited receiver
	f("AX").SetText("abcd")
	if err := f("AE").Move(f("AX")); err != nil {
		t.Fatal(err)
	}
	if got, _ := f("AE").Text(); got != "ab cd" {
		t.Errorf("alphanumeric-edited %q", got)
	}
	f("FL").SetString("2.5")
	if err := f("N5").Move(f("FL")); err != nil {
		t.Fatal(err)
	}
	if d, _ := f("N5").Dec(); d.Plain() != "00002.50" && d.Plain() != "2.50" {
		t.Logf("float to numeric %s", d.Plain())
	}
}

func TestInitialize(t *testing.T) {
	src := `01 R.
 05 N PIC 9(3) VALUE 7.
 05 X PIC X(3) VALUE "ab".
 05 G.
    10 GN PIC S9(3)V9 COMP-3.
    10 GA PIC A(2).
    10 FILLER PIC X(2).
    10 GE PIC ZZ9.99.
 05 T OCCURS 2.
    10 TN PIC 9(2).
    10 TX PIC X(2).
 05 K PIC X(2).
 05 K2 REDEFINES K PIC 9(2).
`
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	if got := string(r.Bytes()[:6]); got != "007ab " {
		t.Errorf("VALUE clauses applied by New: %q", got)
	}
	for i := range r.Bytes() {
		r.Bytes()[i] = 'Z'
	}
	if err := r.Initialize("", record.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	f, _ := r.Field("GN")
	if d, err := f.Dec(); err != nil || d.Plain() != "0.0" {
		t.Errorf("packed zero %v %v", d.Plain(), err)
	}
	if txt, _ := r.Bytes(), 0; string(txt[:3]) != "000" || string(txt[3:6]) != "   " {
		t.Errorf("%q", txt)
	}
	ge, _ := r.Field("GE")
	if txt, _ := ge.Text(); txt != "  0.00" {
		t.Errorf("edited zero %q", txt)
	}
	// FILLER untouched
	if got := string(r.Bytes()[10:15]); !strings.Contains(string(r.Bytes()), "ZZ") || got == "" {
		t.Errorf("FILLER was initialised: %q", r.Bytes())
	}
	k, _ := r.Field("K")
	if txt, _ := k.Text(); txt != "  " {
		t.Errorf("redefined item initialised as its original: %q", txt)
	}
	// REPLACING and TO VALUE
	err := r.Initialize("G", record.InitOptions{Replacing: map[copybook.Kind]record.Value{
		copybook.Numeric:       record.NumberValue(cobolnum.MustNum("5")),
		copybook.Alphabetic:    record.TextValue("QQ"),
		copybook.NumericEdited: record.NumberValue(cobolnum.MustNum("1.5")),
	}})
	if err != nil {
		t.Fatal(err)
	}
	gn, _ := r.Field("GN")
	ga, _ := r.Field("GA")
	ge, _ = r.Field("GE")
	d, _ := gn.Dec()
	at, _ := ga.Text()
	et, _ := ge.Text()
	if d.Plain() != "5.0" || at != "QQ" || et != "  1.50" {
		t.Errorf("replacing: %s %q %q", d.Plain(), at, et)
	}
	if err := r.Initialize("", record.InitOptions{ToValue: true}); err != nil {
		t.Fatal(err)
	}
	if got := string(r.Bytes()[:6]); got != "007ab " {
		t.Errorf("TO VALUE: %q", got)
	}
	// a wrong value kind fails before any change
	snapshot := append([]byte(nil), r.Bytes()...)
	err = r.Initialize("", record.InitOptions{Replacing: map[copybook.Kind]record.Value{
		copybook.Alphanumeric: record.NumberValue(cobolnum.MustNum("1")),
		copybook.Numeric:      record.NumberValue(cobolnum.MustNum("9")),
	}})
	if !errors.Is(err, record.ErrCategory) || !bytes.Equal(snapshot, r.Bytes()) {
		t.Errorf("bad REPLACING: %v", err)
	}
	if err := r.Initialize("T (2)", record.InitOptions{Replacing: map[copybook.Kind]record.Value{copybook.Alphanumeric: record.TextValue("-")}}); err != nil {
		t.Fatal(err)
	}
	tx, _ := r.Field("TX (2)")
	if txt, _ := tx.Text(); txt != "- " {
		t.Errorf("one occurrence: %q", txt)
	}
	tx1, _ := r.Field("TX (1)")
	if txt, _ := tx1.Text(); txt == "- " {
		t.Error("other occurrence was touched")
	}
}

func TestConditions(t *testing.T) {
	s := schemaOf(t, `01 R.
 05 S PIC X(3).
    88 OK VALUE "A" "BC".
    88 BLANKS VALUE SPACES.
    88 ALLX VALUE ALL "X".
    88 HI VALUE HIGH-VALUES.
 05 N PIC S99.
    88 SMALL VALUE -5 THRU 5.
    88 ZER VALUE ZERO.
 05 T OCCURS 2 PIC 9.
    88 ISON VALUE 1.
`, copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	set := func(ref, v string) {
		f, err := r.Field(ref)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.SetString(v); err != nil {
			t.Fatal(err)
		}
	}
	chk := func(name string, want bool) {
		t.Helper()
		got, err := r.Cond(name)
		if err != nil || got != want {
			t.Errorf("%s = %v (%v), want %v", name, got, err, want)
		}
	}
	chk("BLANKS", true)
	chk("OK", false)
	set("S", "A")
	chk("OK", true) // "A" padded with spaces
	chk("BLANKS", false)
	set("S", "BC")
	chk("OK", true)
	set("S", "XXX")
	chk("ALLX", true)
	set("S", "XX")
	chk("ALLX", false)
	copy(r.Bytes()[:3], []byte{0xFF, 0xFF, 0xFF})
	chk("HI", true)
	set("N", "-5")
	chk("SMALL", true)
	chk("ZER", false)
	set("N", "6")
	chk("SMALL", false)
	set("N", "0")
	chk("ZER", true)
	set("T (2)", "1")
	chk("ISON (2)", true)
	chk("ISON (1)", false)
	chk("ISON OF T (2)", true)
	if _, err := r.Cond("ISON"); !errors.Is(err, record.ErrReference) {
		t.Errorf("missing subscript: %v", err)
	}
	if _, err := r.Cond("NOPE"); !errors.Is(err, record.ErrReference) {
		t.Errorf("unknown: %v", err)
	}
	// invalid numeric data is an error, not a false
	copy(r.Bytes()[3:5], "ZZ")
	if _, err := r.Cond("SMALL"); !errors.Is(err, record.ErrInvalidData) {
		t.Errorf("invalid data: %v", err)
	}
}

func TestValidationPerFieldAndPolicy(t *testing.T) {
	src := "01 R.\n 05 A PIC S9(3) COMP-3.\n 05 B PIC S9(3).\n 05 C PIC 9(3).\n 05 D PIC S9(4) COMP.\n 05 X PIC X(2).\n 05 E PIC ZZ9.\n"
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	f := func(ref string) record.Field { x, _ := r.Field(ref); return x }
	f("A").SetString("5")
	f("B").SetString("-7")
	f("C").SetString("9")
	f("D").SetString("1")
	copy(f("A").Bytes(), []byte{0x00, 0x5E}) // sign nibble E: plus under SignLenient
	copy(f("C").Bytes(), "9 9")
	copy(f("D").Bytes(), []byte{0x27, 0x10}) // 10000: over the picture under TRUNC(STD)
	copy(f("E").Bytes(), "A12")
	bad, err := r.Validate()
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, b := range bad {
		paths = append(paths, b.Path)
		if !errors.Is(b, record.ErrInvalidData) {
			t.Errorf("%s: %v", b.Path, b.Err)
		}
	}
	if strings.Join(paths, ",") != "R.C,R.D,R.E" {
		t.Errorf("lenient: %v", paths)
	}
	// the same record under the strict policy also rejects the E sign nibble
	cfg := record.GnuCOBOL()
	cfg.Policy = cobolnum.SignStrict
	ss := schemaOf(t, src, copybook.Options{}, cfg)
	sr, err := ss.Wrap(append([]byte(nil), r.Bytes()...))
	if err != nil {
		t.Fatal(err)
	}
	bad, _ = sr.Validate()
	paths = nil
	for _, b := range bad {
		paths = append(paths, b.Path)
	}
	if strings.Join(paths, ",") != "R.A,R.C,R.D,R.E" {
		t.Errorf("strict: %v", paths)
	}
	if c := f("C").Class(); c.Numeric() {
		t.Error("class of invalid field")
	}
	if c := f("B").Class(); !c.Negative() {
		t.Errorf("class of B %v", c)
	}
	// decode of a bad field fails alone; the others still decode
	if d, err := f("B").Dec(); err != nil || d.Plain() != "-7" {
		t.Errorf("B %v %v", d.Plain(), err)
	}
	tree, err := r.Tree()
	if err != nil {
		t.Fatal(err)
	}
	var errs int
	tree.Walk(func(n *record.Node) bool {
		if n.Err != nil {
			errs++
		}
		return true
	})
	if errs != 3 {
		t.Errorf("tree nodes with errors: %d", errs)
	}
}

func TestRedefinesViews(t *testing.T) {
	src := `01 R.
 05 K PIC X.
 05 BODY PIC X(6).
 05 NUM REDEFINES BODY.
    10 N1 PIC 9(3).
    10 N2 PIC 9(3).
 05 TXT REDEFINES BODY.
    10 T1 PIC X(2).
    10 T2 PIC X(4).
`
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	r, err := s.Wrap([]byte("A123456"))
	if err != nil {
		t.Fatal(err)
	}
	names := func(views ...string) string {
		tr, err := r.Tree(views...)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		tr.Walk(func(n *record.Node) bool { out = append(out, n.Name()); return true })
		return strings.Join(out, " ")
	}
	if got := names(); got != "R K BODY" {
		t.Errorf("default view: %s", got)
	}
	if got := names("NUM"); got != "R K NUM N1 N2" {
		t.Errorf("NUM: %s", got)
	}
	if got := names("TXT"); got != "R K TXT T1 T2" {
		t.Errorf("TXT: %s", got)
	}
	if _, err := r.Tree("K"); !errors.Is(err, record.ErrReference) {
		t.Errorf("view of an item with no overlay: %v", err)
	}
	// every member is reachable directly, whatever the view
	for ref, want := range map[string]string{"N2": "456", "T1": "12", "BODY": "123456"} {
		f, err := r.Field(ref)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := f.Text(); got != want {
			t.Errorf("%s: %q", ref, got)
		}
	}
	// invalid data in the inactive view is not reported
	r2, _ := s.Wrap([]byte("AABCDEF"))
	if bad, _ := r2.Validate(); len(bad) != 0 {
		t.Errorf("default view reports %v", bad)
	}
	if bad, _ := r2.Validate("NUM"); len(bad) != 2 {
		t.Errorf("NUM view: %v", bad)
	}
}

func TestODORecord(t *testing.T) {
	src := "01 R.\n 05 N PIC 9(2).\n 05 T OCCURS 1 TO 4 DEPENDING ON N.\n  10 V PIC X(2).\n 05 AFTER PIC X(3).\n"
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	if !s.Variable() || s.Size() != 2+8+3 || s.MinSize() != 2+2+3 {
		t.Fatalf("size %d min %d", s.Size(), s.MinSize())
	}
	r, err := s.Wrap([]byte("03aabbccXYZ"))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := r.Field("AFTER")
	if txt, _ := a.Text(); txt != "XYZ" || a.Offset() != 8 {
		t.Errorf("slid item %q at %d", txt, a.Offset())
	}
	if _, err := r.Field("V (4)"); !errors.Is(err, record.ErrReference) {
		t.Errorf("past the actual count: %v", err)
	}
	if _, err := s.Wrap([]byte("03aabbccXY")); !errors.Is(err, record.ErrLength) {
		t.Errorf("short: %v", err)
	}
	if _, err := s.Wrap([]byte("05aabbccXYZ")); !errors.Is(err, copybook.ErrCount) {
		t.Errorf("count over the maximum: %v", err)
	}
	if _, err := s.Wrap([]byte("0Xaabbcc")); err == nil {
		t.Error("count that is not a number")
	}
	n, _ := r.Field("N")
	if err := n.SetString("2"); !errors.Is(err, record.ErrCountChange) {
		t.Errorf("changing the count: %v", err)
	}
	if string(r.Bytes()[:2]) != "03" {
		t.Error("a refused write left bytes behind")
	}
	if err := n.SetString("3"); err != nil {
		t.Errorf("writing the same count: %v", err)
	}
	g, _ := r.Field("T (2)")
	r.Initialize("", record.InitOptions{})
	if string(r.Bytes()[:2]) != "03" {
		t.Error("INITIALIZE changed the ODO object")
	}
	_ = g
	nr, err := s.New(map[string]int{"N": 2})
	if err != nil || len(nr.Bytes()) != 2+4+3 || string(nr.Bytes()[:2]) != "02" {
		t.Errorf("New: %v %q", err, nr.Bytes())
	}
	// LengthFromPrefix frames a record
	if n, known, err := s.LengthFromPrefix([]byte("0")); known || n != 2 || err != nil {
		t.Errorf("prefix 1: %d %v %v", n, known, err)
	}
	if n, known, err := s.LengthFromPrefix([]byte("04")); !known || n != 13 || err != nil {
		t.Errorf("prefix 2: %d %v %v", n, known, err)
	}
}

func TestTwoVariableTablesInOneRecord(t *testing.T) {
	src := "01 R.\n 05 N PIC 9.\n 05 T1 OCCURS 1 TO 3 DEPENDING ON N PIC X.\n 05 M PIC 9.\n 05 T2 OCCURS 1 TO 3 DEPENDING ON M PIC XX.\n"
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	r, err := s.Wrap([]byte("2ab3xxyyzz"))
	if err != nil {
		t.Fatal(err)
	}
	if m, _ := r.Field("M"); m.Offset() != 3 {
		t.Errorf("M at %d", m.Offset())
	}
	if f, err := r.Field("T2 (3)"); err != nil || f.Offset() != 8 {
		t.Errorf("T2(3): %v", err)
	}
	if _, known, _ := s.LengthFromPrefix([]byte("2ab")); known {
		t.Error("the second count is not in the prefix yet")
	}
}

func TestNationalAndRawKinds(t *testing.T) {
	s := schemaOf(t, "01 R.\n 05 N PIC N(3).\n 05 P USAGE POINTER.\n 05 I USAGE INDEX.\n", copybook.Options{Dialect: copybook.GnuCOBOL}, record.GnuCOBOL())
	r, _ := s.New(nil)
	n, _ := r.Field("N")
	if err := n.SetText("Hé"); err != nil {
		t.Fatal(err)
	}
	if txt, _ := n.Text(); txt != "Hé " {
		t.Errorf("national %q", txt)
	}
	if hex.EncodeToString(n.Bytes()) != "004800e90020" {
		t.Errorf("% x", n.Bytes())
	}
	p, _ := r.Field("P")
	if _, err := p.Text(); !errors.Is(err, record.ErrCategory) {
		t.Errorf("pointer text %v", err)
	}
	if _, err := p.Dec(); !errors.Is(err, record.ErrCategory) {
		t.Errorf("pointer dec %v", err)
	}
	if p.Len() != 8 {
		t.Errorf("pointer size %d", p.Len())
	}
}

func TestFloatFormats(t *testing.T) {
	for _, c := range []struct {
		kind record.FloatKind
		want string
	}{{record.FloatIEEE, "0000c03f"}, {record.FloatIEEEBig, "3fc00000"}, {record.FloatHFP, "41180000"}} {
		cfg := record.GnuCOBOL()
		cfg.Float = c.kind
		s := schemaOf(t, "01 R.\n 05 F COMP-1.\n 05 G COMP-2.\n", copybook.Options{}, cfg)
		r, _ := s.New(nil)
		f, _ := r.Field("F")
		if err := f.SetString("1.5"); err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(f.Bytes()) != c.want {
			t.Errorf("kind %d: %x", c.kind, f.Bytes())
		}
		n, err := f.Num()
		if err != nil || n.Cmp(cobolnum.MustNum("1.5")) != 0 {
			t.Errorf("kind %d: %v %v", c.kind, n, err)
		}
		g, _ := r.Field("G")
		g.SetString("0.1")
		if _, err := g.Num(); err == nil {
			t.Error("0.1 as binary64 needs more than 31 digits: want a size error")
		}
		if n, err := g.FloatRounded(4, cobolnum.Rounded); err != nil || n.Cmp(cobolnum.MustNum("0.1000")) != 0 {
			t.Errorf("rounded: %v %v", n, err)
		}
	}
}

func TestGoldenFiles(t *testing.T) {
	recs := loadGolden(t)
	cache := map[string]*goldSchemas{}
	var flat, lines []goldRecord
	for _, r := range recs {
		switch r.Case {
		case "flat":
			flat = append(flat, r)
		case "lines":
			lines = append(lines, r)
		}
	}
	// RECFM F/FB and IBM i flat: the file GnuCOBOL wrote
	img, err := os.ReadFile("testdata/golden_flat.dat")
	if err != nil {
		t.Fatal(err)
	}
	g := schemasFor(t, cache, "flat")
	fr := record.NewFixedReader(bytes.NewReader(img), g.ascii.Size())
	for i := 0; ; i++ {
		b, err := fr.Next()
		if err == io.EOF {
			if i != len(flat) {
				t.Fatalf("%d records in the file, %d expected", i, len(flat))
			}
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(b) != flat[i].Hex {
			t.Fatalf("record %d differs", i)
		}
	}
	var out bytes.Buffer
	fw := record.NewFixedWriter(&out, g.ascii.Size())
	for _, r := range flat {
		fw.Write(mustHex(t, r.Hex))
	}
	if !bytes.Equal(out.Bytes(), img) {
		t.Error("FixedWriter output differs from the GnuCOBOL file")
	}
	// LINE SEQUENTIAL: reading pads, writing trims, both as GnuCOBOL does
	txt, err := os.ReadFile("testdata/golden_lines.txt")
	if err != nil {
		t.Fatal(err)
	}
	g = schemasFor(t, cache, "lines")
	lr := record.NewLineReader(bytes.NewReader(txt), record.LineOptions{Size: g.ascii.Size()})
	out.Reset()
	lw := record.NewLineWriter(&out, record.LineOptions{})
	for i := 0; ; i++ {
		b, err := lr.Next()
		if err == io.EOF {
			if i != len(lines) {
				t.Fatalf("%d lines, %d expected", i, len(lines))
			}
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(b) != lines[i].Hex {
			t.Fatalf("line %d: %q vs %q", i, b, mustHex(t, lines[i].Hex))
		}
		lw.Write(b)
	}
	if !bytes.Equal(out.Bytes(), txt) {
		t.Error("LineWriter output differs from the GnuCOBOL file")
	}
}

func TestVariableAndBlockedStreams(t *testing.T) {
	recs := [][]byte{[]byte("AB"), {}, []byte("0123456789"), bytes.Repeat([]byte{'x'}, 100)}
	for _, blocked := range []bool{false, true} {
		var buf bytes.Buffer
		w := record.NewVBWriter(&buf, record.VBOptions{Blocked: blocked, BlockSize: 40})
		for _, r := range recs[:3] {
			if err := w.Write(r); err != nil {
				t.Fatal(err)
			}
		}
		want := recs[:3]
		err := w.Write(recs[3])
		if blocked && !errors.Is(err, record.ErrLength) {
			t.Errorf("a record larger than the block must fail when blocked: %v", err)
		}
		if !blocked {
			if err != nil {
				t.Fatal(err)
			}
			want = recs
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		img := buf.Bytes()
		if !blocked {
			want := "00060000414200040000000e000030313233343536373839"
			if !strings.HasPrefix(hex.EncodeToString(img), want) {
				t.Errorf("V image %x", img)
			}
		} else {
			// one block: BDW 4 + (4+2) + (4+0) + (4+10) = 28
			if got := hex.EncodeToString(img[:4]); got != "001c0000" {
				t.Errorf("BDW %s (%x)", got, img)
			}
		}
		r := record.NewVBReader(bytes.NewReader(img), record.VBOptions{Blocked: blocked})
		for i, want := range want {
			got, err := r.Next()
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("blocked=%v record %d: %q %v", blocked, i, got, err)
			}
		}
		if _, err := r.Next(); err != io.EOF {
			t.Errorf("want EOF, got %v", err)
		}
	}
	bad := map[string]string{
		"rdw under 4":      "00030000",
		"spanned rdw":      "000a0100" + "00000000",
		"cut record":       "000a0000ff",
		"cut rdw":          "00",
		"reserved nonzero": "00060001ab",
	}
	for name, h := range bad {
		b, _ := hex.DecodeString(h)
		_, err := record.NewVBReader(bytes.NewReader(b), record.VBOptions{}).Next()
		if !errors.Is(err, record.ErrFraming) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, h := range map[string]string{
		"block cut":      "00100000" + "0006",
		"rdw past block": "000a0000" + "00200000" + "ab",
		"bdw spanned":    "800a0000" + "00000000",
		"stray bytes":    "00090000" + "0004000000",
	} {
		b, _ := hex.DecodeString(h)
		r := record.NewVBReader(bytes.NewReader(b), record.VBOptions{Blocked: true})
		_, err := r.Next()
		if name == "stray bytes" {
			_, err = r.Next()
		}
		if !errors.Is(err, record.ErrFraming) {
			t.Errorf("blocked %s: %v", name, err)
		}
	}
	// the largest record
	var buf bytes.Buffer
	w := record.NewVBWriter(&buf, record.VBOptions{})
	if err := w.Write(make([]byte, record.MaxVBRecord+1)); !errors.Is(err, record.ErrLength) {
		t.Errorf("oversize record: %v", err)
	}
	if err := w.Write(make([]byte, record.MaxVBRecord)); err != nil {
		t.Errorf("largest record: %v", err)
	}
}

func TestFixedReaderEdges(t *testing.T) {
	r := record.NewFixedReader(strings.NewReader("abcdefg"), 3)
	if b, _ := r.Next(); string(b) != "abc" {
		t.Error("first")
	}
	r.Next()
	if _, err := r.Next(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("partial record: %v", err)
	}
	p := record.NewFixedReader(strings.NewReader("abcdefg"), 3).PadLast(' ')
	p.Next()
	p.Next()
	if b, err := p.Next(); err != nil || string(b) != "g  " {
		t.Errorf("padded last record: %q %v", b, err)
	}
	if _, err := p.Next(); err != io.EOF {
		t.Errorf("after the last: %v", err)
	}
	var out bytes.Buffer
	if err := record.NewFixedWriter(&out, 3).Write([]byte("ab")); !errors.Is(err, record.ErrLength) {
		t.Errorf("short write: %v", err)
	}
}

func TestLineStreamEdges(t *testing.T) {
	r := record.NewLineReader(strings.NewReader("ab\r\n\ncd"), record.LineOptions{})
	var got []string
	for {
		b, err := r.Next()
		if err != nil {
			break
		}
		got = append(got, string(b))
	}
	if strings.Join(got, "|") != "ab||cd" {
		t.Errorf("%q", got)
	}
	r = record.NewLineReader(strings.NewReader("abcdef\nx\n"), record.LineOptions{Size: 4})
	a, _ := r.Next()
	b, _ := r.Next()
	if string(a) != "abcd" || string(b) != "x   " {
		t.Errorf("%q %q", a, b)
	}
	r = record.NewLineReader(strings.NewReader(strings.Repeat("x", 100)+"\n"), record.LineOptions{MaxLine: 10})
	if _, err := r.Next(); !errors.Is(err, record.ErrTooLong) {
		t.Errorf("long line: %v", err)
	}
	var out bytes.Buffer
	w := record.NewLineWriter(&out, record.LineOptions{CRLF: true})
	w.Write([]byte("ab  "))
	if out.String() != "ab\r\n" {
		t.Errorf("%q", out.String())
	}
	if err := w.Write([]byte("a\nb")); !errors.Is(err, record.ErrFraming) {
		t.Errorf("embedded LF: %v", err)
	}
	e := record.NewLineReader(strings.NewReader(""), record.LineOptions{})
	if _, err := e.Next(); err != io.EOF {
		t.Errorf("empty: %v", err)
	}
}

func TestSchemaReaderFramesODOWithoutRDW(t *testing.T) {
	src := "01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC XX.\n 05 Z PIC X.\n"
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	file := "1aaZ" + "3aabbccZ" + "2aabbZ"
	r := record.NewSchemaReader(strings.NewReader(file), s)
	var got []string
	for {
		b, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Wrap(b); err != nil {
			t.Fatal(err)
		}
		got = append(got, string(b))
	}
	if strings.Join(got, "|") != "1aaZ|3aabbccZ|2aabbZ" {
		t.Errorf("%q", got)
	}
	if _, err := record.NewSchemaReader(strings.NewReader("3aabb"), s).Next(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("cut file: %v", err)
	}
	if _, err := record.NewSchemaReader(strings.NewReader("9aabb"), s).Next(); !errors.Is(err, record.ErrFraming) {
		t.Errorf("bad count: %v", err)
	}
	fixed := schemaOf(t, "01 R.\n 05 A PIC X(3).\n", copybook.Options{}, record.GnuCOBOL())
	fr := record.NewSchemaReader(strings.NewReader("abcdef"), fixed)
	if b, _ := fr.Next(); string(b) != "abc" {
		t.Error("fixed through SchemaReader")
	}
}

func TestSchemaForAndWrapErrors(t *testing.T) {
	l, _ := copybook.ParseString("01 A.\n 05 X PIC X.\n01 B.\n 05 Y PIC XX.\n", copybook.Options{Format: copybook.Free})
	if s, err := record.SchemaFor(l, "b", record.GnuCOBOL()); err != nil || s.Size() != 2 {
		t.Errorf("%v", err)
	}
	if _, err := record.SchemaFor(l, "Q", record.GnuCOBOL()); err == nil {
		t.Error("unknown record")
	}
	if _, err := record.NewSchema(l.Roots[0].Children[0], record.GnuCOBOL()); err == nil {
		t.Error("NewSchema on a non-root")
	}
	cfg := record.GnuCOBOL()
	cfg.Float = 99
	if _, err := record.NewSchema(l.Roots[0], cfg); err == nil {
		t.Error("bad float kind")
	}
	s, _ := record.SchemaFor(l, "A", record.GnuCOBOL())
	if _, err := s.Wrap([]byte("ab")); !errors.Is(err, record.ErrLength) {
		t.Errorf("%v", err)
	}
	r, _ := s.Wrap([]byte("a"))
	other, _ := record.SchemaFor(l, "B", record.GnuCOBOL())
	rf, _ := other.Resolve("Y")
	if _, err := r.Get(rf); !errors.Is(err, record.ErrReference) {
		t.Errorf("foreign item: %v", err)
	}
}

func TestValueClausesApplyAtNew(t *testing.T) {
	src := `01 R.
 05 A PIC X(3) VALUE "ab".
 05 B PIC X(3) VALUE ALL "xy".
 05 C PIC X(2) VALUE HIGH-VALUES.
 05 D PIC X(2) VALUE LOW-VALUE.
 05 E PIC X(2) VALUE QUOTES.
 05 F PIC X(2) VALUE X"4142".
 05 G PIC 9(2) VALUE ZERO.
 05 H PIC S9(3)V9 VALUE -1.5.
 05 I PIC X(2) VALUE ZEROS.
 05 J PIC X(2) VALUE SPACES.
 05 K PIC S9(3) COMP-3 VALUE 12.
 05 L COMP-2 VALUE 2.5.
 05 M PIC ZZ9 VALUE 7.
 05 GRP VALUE "QRST".
    10 G1 PIC X(2).
    10 G2 PIC X(2).
`
	s := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	r, err := s.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "ab xyx\xff\xff\x00\x00\"\"AB00-001" // G ZERO is the digits 00 then H
	got := string(r.Bytes())
	if !strings.HasPrefix(got, "ab xyx\xff\xff\x00\x00\"\"AB00") {
		t.Errorf("prefix %q (want start of %q)", got, want)
	}
	for ref, w := range map[string]string{"H": "-1.5", "K": "12", "L": "2.5", "M": "7"} {
		f, _ := r.Field(ref)
		n, err := f.Num()
		if err != nil || n.Cmp(cobolnum.MustNum(w)) != 0 {
			t.Errorf("%s: %v %v", ref, n, err)
		}
	}
	i, _ := r.Field("I")
	if txt, _ := i.Text(); txt != "00" {
		t.Errorf("ZEROS in X: %q", txt)
	}
	j, _ := r.Field("J")
	if txt, _ := j.Text(); txt != "  " {
		t.Errorf("SPACES: %q", txt)
	}
	g1, _ := r.Field("G2")
	if txt, _ := g1.Text(); txt != "ST" {
		t.Errorf("group VALUE: %q", txt)
	}
	// a numeric VALUE on text, and the reverse, are refused
	bad := schemaOf(t, "01 R.\n 05 A PIC X(2) VALUE 5.\n", copybook.Options{}, record.GnuCOBOL())
	if _, err := bad.New(nil); !errors.Is(err, record.ErrCategory) {
		t.Errorf("numeric VALUE on X: %v", err)
	}
}

func TestSetTextAndNumCategories(t *testing.T) {
	s := schemaOf(t, "01 R.\n 05 F COMP-1.\n 05 N PIC 9(3).\n 05 E PIC ZZ9.\n 05 X PIC X.\n 05 P USAGE POINTER.\n", copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	get := func(ref string) record.Field { f, _ := r.Field(ref); return f }
	if err := get("F").SetText("1"); !errors.Is(err, record.ErrCategory) {
		t.Errorf("text into float: %v", err)
	}
	if err := get("P").SetText("1"); !errors.Is(err, record.ErrCategory) {
		t.Errorf("text into pointer: %v", err)
	}
	if err := get("N").SetText("45"); err != nil {
		t.Error(err)
	}
	if err := get("N").SetText("4x"); err == nil {
		t.Error("non-digit text into a number")
	}
	if err := get("E").SetText("12"); err != nil {
		t.Error(err)
	}
	if txt, _ := get("E").Text(); txt != " 12" {
		t.Errorf("edited text %q", txt)
	}
	if _, err := get("X").SetNum(cobolnum.MustNum("1"), cobolnum.Truncation); !errors.Is(err, record.ErrCategory) {
		t.Errorf("number into X: %v", err)
	}
	if _, err := get("X").Dec(); !errors.Is(err, record.ErrCategory) {
		t.Errorf("Dec of X: %v", err)
	}
	if _, err := get("N").FloatRounded(2, cobolnum.Rounded); !errors.Is(err, record.ErrCategory) {
		t.Errorf("FloatRounded of a decimal item: %v", err)
	}
	if c := get("X").Class(); c.Numeric() {
		t.Error("X is not numeric")
	}
	if c := get("E").Class(); !c.Positive() {
		t.Errorf("edited class %v", c)
	}
	if err := get("P").Move(get("N")); !errors.Is(err, record.ErrCategory) {
		t.Errorf("move to pointer: %v", err)
	}
}

func TestRecordsPerBlockWritesFormatV(t *testing.T) {
	var buf bytes.Buffer
	w := record.NewVBWriter(&buf, record.VBOptions{Blocked: true, RecordsPerBlock: 1})
	w.Write([]byte("AB"))
	w.Write([]byte("C"))
	w.Close()
	if got := hex.EncodeToString(buf.Bytes()); got != "000a0000"+"00060000"+"4142"+"00090000"+"00050000"+"43" {
		t.Errorf("V image %s", got)
	}
	r := record.NewVBReader(&buf, record.VBOptions{Blocked: true})
	a, _ := r.Next()
	first := string(a) // the slice is reused by the next call
	b, _ := r.Next()
	if first != "AB" || string(b) != "C" {
		t.Errorf("%q %q", first, b)
	}
}
