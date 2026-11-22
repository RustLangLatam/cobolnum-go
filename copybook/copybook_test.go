package copybook

import (
	"errors"
	"strings"
	"testing"
)

// pf parses free-format test text unless the test sets a format itself.
func pf(src string, opt Options) (*Layout, error) {
	if opt.Format == Fixed {
		opt.Format = Free
	}
	return ParseString(src, opt)
}

func mustParse(t *testing.T, src string, opt Options) *Layout {
	t.Helper()
	l, err := pf(src, opt)
	if err != nil {
		t.Fatalf("parse: %v\n%s", err, src)
	}
	return l
}

func find(t *testing.T, l *Layout, names ...string) *Item {
	t.Helper()
	it, err := l.Roots[0].Lookup(names...)
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func TestOffsetsAndSizes(t *testing.T) {
	l := mustParse(t, `
       01 REC.
          05 ID        PIC 9(5).
          05 NAME      PIC X(10).
          05 AMT       PIC S9(7)V99 COMP-3.
          05 CNT       PIC S9(4) COMP.
          05 BIG       PIC S9(9) COMP.
          05 HUGE      PIC S9(18) COMP.
          05 F1        COMP-1.
          05 F2        COMP-2.
          05 SGN       PIC S9(3) SIGN LEADING SEPARATE.
          05 TRL       PIC S9(3).
          05 ED        PIC ZZ,ZZ9.99-.
          05 FILLER    PIC X(3).
          05 NAT       PIC N(4).
          05 PTR       USAGE POINTER.
          05 IDX       USAGE INDEX.
`, Options{})
	want := []struct {
		name         string
		off, size, k int
	}{
		{"ID", 0, 5, 0}, {"NAME", 5, 10, 0}, {"AMT", 15, 5, 0}, {"CNT", 20, 2, 0}, {"BIG", 22, 4, 0},
		{"HUGE", 26, 8, 0}, {"F1", 34, 4, 0}, {"F2", 38, 8, 0}, {"SGN", 46, 4, 0}, {"TRL", 50, 3, 0},
		{"ED", 53, 10, 0}, {"NAT", 66, 8, 0}, {"PTR", 74, 4, 0}, {"IDX", 78, 4, 0},
	}
	for _, w := range want {
		it := find(t, l, w.name)
		if it.Offset != w.off || it.Size != w.size {
			t.Errorf("%s: offset %d size %d, want %d %d", w.name, it.Offset, it.Size, w.off, w.size)
		}
	}
	if got := l.Roots[0].Size; got != 82 {
		t.Errorf("record size %d, want 82", got)
	}
	if !l.Roots[0].Children[11].Filler {
		t.Error("FILLER not flagged")
	}
}

func TestGnuCOBOLSizes(t *testing.T) {
	l := mustParse(t, "01 R.\n 05 A PIC S9(2) COMP.\n 05 B PIC S9(4) COMP.\n 05 P USAGE POINTER.\n", Options{Dialect: GnuCOBOL})
	if find(t, l, "A").Size != 1 || find(t, l, "B").Size != 2 || find(t, l, "P").Size != 8 {
		t.Fatalf("sizes %d %d %d", find(t, l, "A").Size, find(t, l, "B").Size, find(t, l, "P").Size)
	}
}

func TestRepeatedPictureAndEdited(t *testing.T) {
	l := mustParse(t, "01 R.\n 05 A PIC X(3)X(2).\n 05 B PIC 9(2)V9(3).\n 05 C PIC $$$,$$9.99CR.\n 05 D PIC 99/99/99.\n", Options{})
	for n, sz := range map[string]int{"A": 5, "B": 5, "C": 12, "D": 8} {
		if got := find(t, l, n).Size; got != sz {
			t.Errorf("%s size %d, want %d", n, got, sz)
		}
	}
	if find(t, l, "C").Kind != NumericEdited || find(t, l, "D").Kind != NumericEdited || find(t, l, "A").Kind != Alphanumeric {
		t.Error("kinds")
	}
}

func TestRedefinesOverlay(t *testing.T) {
	l := mustParse(t, `
 01 REC.
    05 KIND PIC X.
    05 BODY PIC X(20).
    05 AS-NUM REDEFINES BODY.
       10 N1 PIC 9(5).
       10 N2 PIC 9(5).
    05 AS-TXT REDEFINES BODY PIC X(10).
    05 TAIL PIC X(4).
`, Options{})
	if find(t, l, "AS-NUM").Offset != 1 || find(t, l, "AS-TXT").Offset != 1 || find(t, l, "N2").Offset != 6 {
		t.Error("overlay offsets")
	}
	if find(t, l, "TAIL").Offset != 21 || l.Roots[0].Size != 25 {
		t.Errorf("tail offset %d size %d", find(t, l, "TAIL").Offset, l.Roots[0].Size)
	}
	if find(t, l, "AS-TXT").Redefines != find(t, l, "BODY") {
		t.Error("redefines link")
	}
}

func TestRedefinesErrors(t *testing.T) {
	for name, src := range map[string]string{
		"odo":          "01 R.\n 05 N PIC 9.\n 05 A PIC X(4).\n 05 B REDEFINES A.\n  10 C OCCURS 1 TO 2 DEPENDING ON N PIC X.\n",
		"object occ":   "01 R.\n 05 A OCCURS 2 PIC X.\n 05 B REDEFINES A PIC XX.\n",
		"not prior":    "01 R.\n 05 A PIC X.\n 05 C PIC X.\n 05 B REDEFINES A PIC X.\n",
		"missing":      "01 R.\n 05 B REDEFINES Z PIC X.\n",
		"01 larger ok": "",
	} {
		if src == "" {
			continue
		}
		if _, err := pf(src, Options{}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// IBM accepts a larger redefining item (CardDemo does); GnuCOBOL refuses it.
	src := "01 R.\n 05 A PIC X(2).\n 05 B REDEFINES A PIC X(3).\n 05 C PIC X.\n"
	l := mustParse(t, src, Options{})
	if find(t, l, "B").Size != 3 || find(t, l, "C").Offset != 2 || l.Roots[0].Size != 3 {
		t.Errorf("IBM larger REDEFINES: C at %d size %d", find(t, l, "C").Offset, l.Roots[0].Size)
	}
	if _, err := pf(src, Options{Dialect: GnuCOBOL}); err == nil {
		t.Error("GnuCOBOL larger REDEFINES accepted")
	}
	if _, err := pf("01 R.\n 05 A PIC X OCCURS 2.\n 05 B REDEFINES A PIC XX.\n", Options{Dialect: GnuCOBOL}); err != nil {
		t.Errorf("GnuCOBOL object with OCCURS: %v", err)
	}
	// a level 01 REDEFINES may be larger
	l = mustParse(t, "01 A PIC X(2).\n01 B REDEFINES A PIC X(9).\n", Options{})
	if l.Roots[1].Redefines != l.Roots[0] || l.Roots[1].Size != 9 {
		t.Error("01 redefines")
	}
}

func TestOccursNested(t *testing.T) {
	l := mustParse(t, `
 01 ORD.
    05 LINE OCCURS 3 TIMES.
       10 QTY PIC 9(3).
       10 CELL OCCURS 2 PIC X(2).
`, Options{})
	line := find(t, l, "LINE")
	if line.Size != 7 || line.Total != 21 || find(t, l, "CELL").Offset != 3 || find(t, l, "CELL").Total != 4 {
		t.Errorf("line %d/%d cell %d/%d", line.Size, line.Total, find(t, l, "CELL").Offset, find(t, l, "CELL").Total)
	}
}

func TestODO(t *testing.T) {
	l := mustParse(t, `
 01 REC.
    05 N PIC 9(2).
    05 ITEMS OCCURS 1 TO 5 TIMES DEPENDING ON N.
       10 V PIC X(3).
    05 AFTER PIC X(2).
`, Options{})
	r := l.Roots[0]
	if r.Size != 2+15+2 || r.MinSize != 2+3+2 || len(r.ODOs) != 1 {
		t.Fatalf("size %d min %d odos %d", r.Size, r.MinSize, len(r.ODOs))
	}
	c := func(n int) Counts { return func(*Item) (int, error) { return n, nil } }
	after := find(t, l, "AFTER")
	if off, _ := after.ActualOffset(c(2)); off != 2+6 {
		t.Errorf("after offset at 2: %d", off)
	}
	if n, _ := r.RecordSize(c(2)); n != 2+6+2 {
		t.Errorf("record size at 2: %d", n)
	}
	if v := find(t, l, "V"); true {
		if off, _ := v.ActualOffset(c(2)); off != 2 {
			t.Errorf("table item does not move: %d", off)
		}
	}
	if _, err := r.RecordSize(c(9)); !errors.Is(err, ErrCount) {
		t.Errorf("out of range count: %v", err)
	}
}

func TestODOErrors(t *testing.T) {
	for name, src := range map[string]string{
		"nested":       "01 R.\n 05 N PIC 9.\n 05 T OCCURS 2.\n  10 U OCCURS 1 TO 3 DEPENDING ON N PIC X.\n",
		"object after": "01 R.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n 05 N PIC 9.\n",
		"not numeric":  "01 R.\n 05 N PIC X.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n",
		"unknown":      "01 R.\n 05 T OCCURS 1 TO 3 DEPENDING ON Q PIC X.\n",
		"to no odo":    "01 R.\n 05 T OCCURS 1 TO 3 PIC X.\n",
		"zero":         "01 R.\n 05 T OCCURS 0 PIC X.\n",
	} {
		if _, err := pf(src, Options{}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestCondition88AndRenames(t *testing.T) {
	l := mustParse(t, `
 01 REC.
    05 ST PIC X.
       88 ACTIVE VALUE 'A' 'B'.
       88 DONE VALUES ARE 'X' THRU 'Z'.
    05 CODE PIC 99.
       88 LOW VALUE 1 THRU 9, 20.
       88 ZEROED VALUE ZERO.
       88 HEX VALUE X'FF'.
    05 B PIC X(2).
    05 C PIC X(3).
 66 BC RENAMES B THRU C.
 66 STAT RENAMES ST.
`, Options{})
	r := l.Roots[0]
	c, err := r.LookupCondition("ACTIVE")
	if err != nil || len(c.Values) != 2 || c.Parent.Name != "ST" {
		t.Fatalf("ACTIVE: %v %+v", err, c)
	}
	c, _ = r.LookupCondition("DONE")
	if c.Values[0].Thru == nil || c.Values[0].Thru.Text != "Z" {
		t.Error("THRU")
	}
	c, _ = r.LookupCondition("LOW")
	if len(c.Values) != 2 || c.Values[0].Thru == nil || c.Values[1].From.Num.Sign() != 1 {
		t.Errorf("LOW %+v", c.Values)
	}
	if c, _ := r.LookupCondition("HEX"); c.Values[0].From.Kind != LitHex || c.Values[0].From.Text != "\xff" {
		t.Error("hex")
	}
	bc := r.Renamings[0]
	if bc.Offset != 3 || bc.Size != 5 || bc.Renames.Thru == nil {
		t.Errorf("BC %d %d", bc.Offset, bc.Size)
	}
	if st := r.Renamings[1]; st.Kind != Alphanumeric || st.Size != 1 {
		t.Errorf("STAT %v %d", st.Kind, st.Size)
	}
	if _, err := r.Lookup("BC"); err != nil {
		t.Error(err)
	}
}

func TestLookupQualification(t *testing.T) {
	l := mustParse(t, `
 01 REC.
    05 A.
       10 X PIC 9.
    05 B.
       10 X PIC 9.
    05 C.
       10 D.
          15 Y PIC 9.
`, Options{})
	r := l.Roots[0]
	if _, err := r.Lookup("X"); !errors.Is(err, ErrAmbiguous) {
		t.Errorf("want ambiguous: %v", err)
	}
	x, err := r.Lookup("x", "b")
	if err != nil || x.Parent.Name != "B" {
		t.Errorf("x of b: %v", err)
	}
	if _, err := r.Lookup("Y", "REC", "C"); err == nil {
		t.Error("qualifiers out of order must fail")
	}
	if y, err := r.Lookup("Y", "C", "REC"); err != nil || y.Name != "Y" {
		t.Error(err)
	}
	if _, err := r.Lookup("NOPE"); !errors.Is(err, ErrNotFound) {
		t.Error("not found")
	}
}

func TestUsageInheritance(t *testing.T) {
	l := mustParse(t, `
 01 REC USAGE COMP-3.
    05 A PIC 9(5).
    05 B PIC S9(3).
 01 SG SIGN IS LEADING SEPARATE.
    05 C PIC S9(3).
    05 D PIC S9(3) SIGN TRAILING.
`, Options{})
	if a := l.Roots[0].Children[0]; a.Usage != UsagePacked || a.Size != 3 {
		t.Errorf("A %v %d", a.Usage, a.Size)
	}
	if c := l.Roots[1].Children[0]; !c.SignLeading || !c.SignSeparate || c.Size != 4 {
		t.Errorf("C %+v", c)
	}
	if d := l.Roots[1].Children[1]; d.SignLeading || d.SignSeparate || d.Size != 3 {
		t.Errorf("D")
	}
	for _, src := range []string{
		"01 R USAGE COMP-3.\n 05 A PIC 9 COMP.\n",
		"01 R USAGE COMP.\n 05 A PIC X.\n",
	} {
		if _, err := pf(src, Options{}); err == nil {
			t.Errorf("no error: %q", src)
		}
	}
}

func TestSyncIBM(t *testing.T) {
	// The Language Reference example: 1 + 1 byte, then S9(4) COMP SYNC needs 0 slack
	// at offset 2, S9(3) COMP SYNC at 8 (record of the manual's table example).
	l := mustParse(t, `
 01 W.
    05 CODE1 PIC X.
    05 TBL OCCURS 10 TIMES.
       10 TYPE1 PIC X.
       10 PAY PIC S9(4)V99 COMP SYNC.
       10 HRS PIC S9(3) COMP SYNC.
       10 NM PIC X(5).
`, Options{})
	pay, hrs, tbl := find(t, l, "PAY"), find(t, l, "HRS"), find(t, l, "TBL")
	if pay.Slack != 2 || pay.Offset != 4 || pay.Size != 4 {
		t.Errorf("PAY slack %d off %d", pay.Slack, pay.Offset)
	}
	if hrs.Offset != 8 || hrs.Slack != 0 || hrs.Size != 2 {
		t.Errorf("HRS off %d slack %d", hrs.Offset, hrs.Slack)
	}
	// 1 + (1+2+4+2+5 = 14) per element, padded to a multiple of 4 = 16.
	if tbl.Size != 16 || l.Roots[0].Size != 1+160 {
		t.Errorf("table size %d record %d", tbl.Size, l.Roots[0].Size)
	}
	// IBM alignment: 5 to 18 digits is a fullword, COMP-2 a doubleword.
	l = mustParse(t, "01 R.\n 05 A PIC X.\n 05 B PIC S9(18) COMP SYNC.\n 05 C PIC X.\n 05 D COMP-2 SYNC.\n", Options{})
	if find(t, l, "B").Offset != 4 || find(t, l, "D").Offset != 16 {
		t.Errorf("B %d D %d", find(t, l, "B").Offset, find(t, l, "D").Offset)
	}
	// SYNC on a level 01 group applies to the items below.
	l = mustParse(t, "01 R SYNC.\n 05 A PIC X.\n 05 B PIC S9(4) COMP.\n", Options{})
	if find(t, l, "B").Offset != 2 {
		t.Error("group SYNC not inherited under IBM")
	}
	l = mustParse(t, "01 R SYNC.\n 05 A PIC X.\n 05 B PIC S9(4) COMP.\n", Options{Dialect: GnuCOBOL})
	if find(t, l, "B").Offset != 1 {
		t.Error("group SYNC must not be inherited under GnuCOBOL")
	}
}

func TestFormats(t *testing.T) {
	fixed := "000100 01 REC.                                                           SEQ00001\n" +
		"000200* a comment line\n" +
		"000300     05 A   PIC X(4).                                                 \n" +
		"000400     05 B   PIC X(2)  VALUE 'AB\n" +
		"000500-    'CD'.                                                           \n" +
		"000600     05 C   PIC 9(9)\n" +
		"000700-     COMP.\n"
	l, err := ParseString(fixed, Options{})
	if err != nil {
		t.Fatal(err)
	}
	b := find(t, l, "B")
	if b.Value == nil || !strings.HasPrefix(b.Value.Text, "AB") {
		t.Fatalf("continued literal: %+v", b.Value)
	}
	if find(t, l, "C").Usage != UsageBinary {
		t.Error("continued word")
	}
	free := ">>SOURCE FORMAT IS FREE\n01 REC. *> trailing comment\n  05 A PIC X(4).\n* star line\n  05 B PIC 9(3) COMP-3.\n"
	l, err = ParseString(free, Options{Format: Fixed})
	if err != nil {
		t.Fatal(err)
	}
	if l.Roots[0].Size != 4+2 {
		t.Errorf("free via directive: %d", l.Roots[0].Size)
	}
	l = mustParse(t, "01 R.\n 05 A PIC X. *> c\n", Options{Format: Free})
	if l.Roots[0].Size != 1 {
		t.Error("free")
	}
}

func TestFixedLiteralKeepsTrailingBlanksToColumn72(t *testing.T) {
	line1 := "       01 R. 05 X PIC X(80) VALUE '" // 29 chars, literal open
	pad := strings.Repeat(" ", 72-len(line1))
	src := line1 + pad + "\n      -    'END'.\n"
	l, err := ParseString(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	v := find(t, l, "X").Value.Text
	if len(v) != len(pad)+3 || !strings.HasSuffix(v, "END") {
		t.Errorf("literal %q", v)
	}
}

func TestSkippedEntries(t *testing.T) {
	src := "DATA DIVISION.\nFILE SECTION.\nFD F1 RECORD CONTAINS 10 CHARACTERS.\nEJECT\n01 R.\n 05 A PIC X.\nSKIP1\n"
	l := mustParse(t, src, Options{Format: Free})
	if len(l.Roots) != 1 || l.Roots[0].Size != 1 {
		t.Error("skipped entries")
	}
}

func TestImplicitRoot(t *testing.T) {
	l := mustParse(t, " 05 A PIC X(2).\n 05 B PIC X(3).\n", Options{})
	if !l.Roots[0].Implicit || l.Roots[0].Size != 5 {
		t.Error("implicit root")
	}
}

func TestErrorsCarryPosition(t *testing.T) {
	cases := []struct {
		src       string
		line, col int
		opt       Options
	}{
		{"01 R.\n 05 A PIC Q(3).\n", 2, 11, Options{Format: Free}},
		{"01 R.\n 05 A PIC X(3)\n", 2, 11, Options{Format: Free}},
		{"01 R.\n 05 A PIC X\n    PIC X.\n", 3, 5, Options{Format: Free}},
		{"01 R.\n   COPY FOO.\n", 2, 4, Options{Format: Free}},
		{"01 R.\n 05 A FROB.\n", 2, 7, Options{Format: Free}},
		{"01 R.\n 05 A PIC X VALUE 'abc.\n", 2, 19, Options{Format: Free}},
		{"01 R.\n 05 A OCCURS X.\n", 2, 14, Options{Format: Free}},
		{"01 R.\n 05 A PIC X.\n 88 B VALUE.\n", 3, 7, Options{Format: Free}},
		{"01 R.\n 05 A PIC X.\n   03 B PIC X.\n", 3, 4, Options{Format: Free}},
	}
	for _, c := range cases {
		_, err := ParseString(c.src, c.opt)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: error %v", c.src, err)
			continue
		}
		if e.Line != c.line || e.Col != c.col {
			t.Errorf("%q: got line %d col %d (%s), want line %d col %d", c.src, e.Line, e.Col, e.Msg, c.line, c.col)
		}
	}
}

func TestLimits(t *testing.T) {
	big := "01 R.\n 05 A OCCURS 1000 PIC X(1000).\n 05 B OCCURS 1000 PIC X(1000).\n"
	if _, err := pf(big, Options{}); err != nil {
		t.Fatalf("2 MB record must be fine: %v", err)
	}
	for name, src := range map[string]string{
		"record size":  "01 R.\n 05 A OCCURS 1000000 PIC X(100).\n",
		"product":      "01 R.\n 05 A OCCURS 5000.\n 10 B OCCURS 5000 PIC X.\n",
		"occurs count": "01 R.\n 05 A OCCURS 2000000 PIC X.\n",
		"pic repeat":   "01 R.\n 05 A PIC X(99999999).\n",
	} {
		_, err := pf(src, Options{})
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%s: want *Error, got %v", name, err)
		}
	}
	var sb strings.Builder
	sb.WriteString("01 R.\n")
	for i := 0; i < MaxItems+10; i++ {
		sb.WriteString(" 05 A PIC X.\n")
	}
	if _, err := pf(sb.String(), Options{}); err == nil {
		t.Error("MaxItems not enforced")
	}
}

func TestPathAndWalk(t *testing.T) {
	l := mustParse(t, "01 R.\n 05 G.\n  10 A PIC X.\n  10 PIC X.\n", Options{})
	var paths []string
	l.Roots[0].Walk(func(i *Item) bool { paths = append(paths, i.Path()); return true })
	if strings.Join(paths, ",") != "R,R.G,R.G.A,R.G.FILLER" {
		t.Errorf("%v", paths)
	}
}

func TestOccursKeysAndIndexes(t *testing.T) {
	l := mustParse(t, "01 R.\n 05 T OCCURS 5 TIMES ASCENDING KEY IS K1 K2 DESCENDING K3 INDEXED BY I1 I2.\n  10 K1 PIC X.\n  10 K2 PIC X.\n  10 K3 PIC X.\n", Options{})
	o := find(t, l, "T").Occurs
	if len(o.Keys) != 3 || o.Keys[2].Name != "K3" || !o.Keys[2].Descending || o.Keys[0].Descending || len(o.Indexes) != 2 {
		t.Errorf("%+v", o)
	}
}

func TestJustifiedBlankSync(t *testing.T) {
	l := mustParse(t, "01 R.\n 05 A PIC X(4) JUST RIGHT.\n 05 B PIC ZZ9 BLANK WHEN ZERO.\n 05 C PIC 9(3) VALUE IS 12.\n", Options{})
	if !find(t, l, "A").JustifiedRight || !find(t, l, "B").BlankWhenZero || find(t, l, "C").Value.Num.Sign() != 1 {
		t.Error("clauses")
	}
}
