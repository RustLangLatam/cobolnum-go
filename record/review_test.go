package record_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/record"
)

// H1: a COMP-1 or COMP-2 value that needs more than 31 digits is a valid
// value. It is reported as a size-error condition with the exact number, not
// as invalid data.
func TestH1FloatBeyond31DigitsIsNotInvalidData(t *testing.T) {
	s := schemaOf(t, "01 R.\n 05 F COMP-2.\n 05 G COMP-1.\n", copybook.Options{}, record.GnuCOBOL())
	b := make([]byte, 12)
	binary.LittleEndian.PutUint64(b, math.Float64bits(1e-20))
	binary.LittleEndian.PutUint32(b[8:], math.Float32bits(1e-10))
	r, err := s.Wrap(b)
	if err != nil {
		t.Fatal(err)
	}
	bad, err := r.Validate()
	if err != nil || len(bad) != 0 {
		t.Errorf("Validate: %v %v", bad, err)
	}
	tr, _ := r.Tree()
	for _, n := range tr.Root.Children {
		if n.Err != nil || !n.SizeError {
			t.Errorf("%s: Err %v SizeError %v", n.Name(), n.Err, n.SizeError)
		}
		if n.Num.Sign() != 1 {
			t.Errorf("%s: the exact value is missing", n.Name())
		}
	}
	f, _ := r.Field("F")
	n, err := f.Num()
	if !errors.Is(err, cobolnum.ErrSizeError) || errors.Is(err, record.ErrInvalidData) || n.Sign() != 1 {
		t.Errorf("Num: %v (invalid data: %v)", err, errors.Is(err, record.ErrInvalidData))
	}
	// the value can be had rounded, and a real NaN is still invalid data
	if n, err := f.FloatRounded(21, cobolnum.Rounded); err != nil || n.Sign() != 1 {
		t.Errorf("FloatRounded: %v", err)
	}
	binary.LittleEndian.PutUint64(b, math.Float64bits(math.NaN()))
	r2, _ := s.Wrap(b)
	if bad, _ := r2.Validate(); len(bad) != 1 || !errors.Is(bad[0], record.ErrInvalidData) {
		t.Errorf("NaN: %v", bad)
	}
}

// H2: a subscript below 1 is refused wherever it enters.
func TestH2SubscriptBelowOne(t *testing.T) {
	s := schemaOf(t, "01 R.\n 05 P PIC X(2).\n 05 T OCCURS 3.\n  10 A PIC X(2).\n", copybook.Options{}, record.GnuCOBOL())
	r, _ := s.Wrap([]byte("ppaabbcc"))
	a, _ := s.Resolve("A (2)")
	for _, sub := range []int{0, -1, -5} {
		if _, err := r.Get(record.Ref{Item: a.Item, Subs: []int{sub}}); !errors.Is(err, record.ErrReference) {
			t.Errorf("Get sub %d: %v", sub, err)
		}
	}
	if string(r.Bytes()) != "ppaabbcc" {
		t.Error("bytes changed")
	}
	tr, _ := r.Tree()
	if tr.Root.Children[1].Subs[0] != 1 {
		t.Error("tree subscripts start at 1")
	}
	if err := r.Initialize("A (0)", record.InitOptions{}); err == nil {
		t.Error("Initialize with subscript 0")
	}
}

// H3: a new record applies every VALUE clause, FILLER included, and gives
// FILLER without VALUE its default. INITIALIZE still skips FILLER.
func TestH3NewAppliesFillerValues(t *testing.T) {
	s := schemaOf(t, `01 R.
 05 A PIC X(2).
 05 FILLER PIC X(3).
 05 FILLER PIC 9(2).
 05 FILLER PIC X(2) VALUE "ZZ".
 05 B PIC 9(2) COMP-3.
 05 G.
    10 FILLER PIC S9(3) COMP-3.
`, copybook.Options{}, record.GnuCOBOL())
	r, err := s.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(r.Bytes()); got != "     00ZZ\x00\x0f\x00\x0c" {
		t.Errorf("fresh record %q", r.Bytes())
	}
	if bad, err := r.Validate(); err != nil || len(bad) != 0 {
		t.Errorf("Validate: %v %v", bad, err)
	}
	for i := range r.Bytes() {
		r.Bytes()[i] = 'Q'
	}
	if err := r.Initialize("", record.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(r.Bytes()), "QQQ") {
		t.Errorf("INITIALIZE touched FILLER: %q", r.Bytes())
	}
}

// H3: New followed by Validate is clean for every golden copybook.
func TestH3NewThenValidateIsCleanForEveryCopybook(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.cpy")
	if len(files) < 11 {
		t.Fatalf("%d copybooks", len(files))
	}
	for _, name := range files {
		src, _ := os.ReadFile(name)
		l, err := copybook.Parse(src, copybook.Options{Dialect: copybook.GnuCOBOL})
		if err != nil {
			t.Fatal(err)
		}
		for _, cfg := range []record.Config{record.GnuCOBOL(), {EBCDIC: true, Float: record.FloatHFP}} {
			s, _ := record.NewSchema(l.Roots[0], cfg)
			r, err := s.New(nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if bad, err := r.Validate(); err != nil || len(bad) != 0 {
				t.Errorf("%s: %v %v", name, bad, err)
			}
			if _, err := s.Wrap(r.Bytes()); err != nil {
				t.Errorf("%s: a new record must wrap: %v", name, err)
			}
		}
	}
}

// M1: the BDW holds 15 bits of length, so a block size above 32767 is
// refused by the writer, and what the writer makes the reader reads.
func TestM1BlockSizeBounds(t *testing.T) {
	for _, bs := range []int{32768, 40000, 65535} {
		var buf bytes.Buffer
		w := record.NewVBWriter(&buf, record.VBOptions{Blocked: true, BlockSize: bs})
		if err := w.Write([]byte("ab")); !errors.Is(err, record.ErrLength) {
			t.Errorf("block size %d: %v", bs, err)
		}
	}
	for _, bs := range []int{record.DefaultBlockSize, 32767} {
		var buf bytes.Buffer
		w := record.NewVBWriter(&buf, record.VBOptions{Blocked: true, BlockSize: bs})
		for i := 0; i < 5; i++ {
			if err := w.Write(bytes.Repeat([]byte{'x'}, 10000)); err != nil {
				t.Fatalf("block size %d: %v", bs, err)
			}
		}
		w.Close()
		rd := record.NewVBReader(&buf, record.VBOptions{Blocked: true})
		for i := 0; i < 5; i++ {
			if b, err := rd.Next(); err != nil || len(b) != 10000 {
				t.Fatalf("block size %d record %d: %d %v", bs, i, len(b), err)
			}
		}
		if _, err := rd.Next(); err != io.EOF {
			t.Errorf("block size %d: %v", bs, err)
		}
	}
	// a block length with the top bit set is an extended or spanned block: refused
	rd := record.NewVBReader(bytes.NewReader([]byte{0x80, 0x10, 0, 0}), record.VBOptions{Blocked: true})
	if _, err := rd.Next(); !errors.Is(err, record.ErrFraming) {
		t.Errorf("extended BDW: %v", err)
	}
}

// M4: Validate does not build a tree: its memory does not grow with the number
// of occurrences.
func TestM4ValidateStreams(t *testing.T) {
	s := schemaOf(t, "01 R.\n 05 T OCCURS 500000 PIC 9.\n", copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	bad, err := r.Validate()
	runtime.ReadMemStats(&m1)
	if err != nil || len(bad) != 0 {
		t.Fatal(bad, err)
	}
	validate := m1.TotalAlloc - m0.TotalAlloc
	runtime.GC()
	runtime.ReadMemStats(&m0)
	tree, _ := r.Tree()
	runtime.ReadMemStats(&m1)
	built := m1.TotalAlloc - m0.TotalAlloc
	runtime.KeepAlive(tree)
	if validate*2 > built {
		t.Errorf("Validate allocated %d MB, a Tree %d MB", validate>>20, built>>20)
	}
	r.Bytes()[7] = 'x'
	bad, _ = r.Validate()
	if len(bad) != 1 || bad[0].Path != "R.T(8)" {
		t.Errorf("%v", bad)
	}
}

// M5: a record length beyond MaxRecordSize is an error from Next, not an
// allocation.
func TestM5HugeRecordLengths(t *testing.T) {
	rd := record.NewFixedReader(strings.NewReader("abc"), math.MaxInt32)
	if _, err := rd.Next(); !errors.Is(err, record.ErrLength) {
		t.Errorf("fixed: %v", err)
	}
	if _, err := record.NewFixedReader(strings.NewReader("abc"), 0).Next(); !errors.Is(err, record.ErrLength) {
		t.Errorf("fixed zero: %v", err)
	}
	lr := record.NewLineReader(strings.NewReader("abc\n"), record.LineOptions{Size: math.MaxInt32})
	if _, err := lr.Next(); !errors.Is(err, record.ErrLength) {
		t.Errorf("line: %v", err)
	}
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	record.NewFixedReader(strings.NewReader(""), math.MaxInt32)
	runtime.ReadMemStats(&m1)
	if m1.TotalAlloc-m0.TotalAlloc > 1<<20 {
		t.Error("construction allocated")
	}
}

// M6: errors keep their sentinels through every layer.
func TestM6SentinelsSurvive(t *testing.T) {
	s := schemaOf(t, `01 R.
 05 X PIC 9.
 05 A.
    10 X PIC 9.
    88 C1 VALUE 1.
 05 B.
    10 X PIC 9.
    88 C1 VALUE 2.
 05 P PIC 9(2) COMP-3.
`, copybook.Options{}, record.GnuCOBOL())
	r, _ := s.New(nil)
	_, err := r.Field("X")
	if !errors.Is(err, record.ErrReference) || !errors.Is(err, copybook.ErrAmbiguous) {
		t.Errorf("Field ambiguous: %v", err)
	}
	_, err = r.Field("NOPE")
	if !errors.Is(err, record.ErrReference) || !errors.Is(err, copybook.ErrNotFound) {
		t.Errorf("Field not found: %v", err)
	}
	_, err = s.Resolve("NOPE")
	if !errors.Is(err, copybook.ErrNotFound) {
		t.Errorf("Resolve: %v", err)
	}
	_, err = r.Cond("C1")
	if !errors.Is(err, record.ErrReference) || !errors.Is(err, copybook.ErrAmbiguous) {
		t.Errorf("Cond ambiguous: %v", err)
	}
	_, err = r.Cond("NOPE")
	if !errors.Is(err, copybook.ErrNotFound) {
		t.Errorf("Cond not found: %v", err)
	}
	p, _ := r.Field("P")
	p.SetBytes([]byte{0xAB, 0xCD})
	_, err = p.Dec()
	if !errors.Is(err, record.ErrInvalidData) || !errors.Is(err, cobolnum.ErrFormat) {
		t.Errorf("Dec: %v", err)
	}
	// ErrCount and ErrInvalidData through Wrap and SchemaReader
	o := schemaOf(t, "01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n", copybook.Options{}, record.GnuCOBOL())
	for _, raw := range []string{"9aaa", "Xaaa"} {
		_, err = o.Wrap([]byte(raw))
		if !errors.Is(err, copybook.ErrCount) {
			t.Errorf("Wrap %q: %v", raw, err)
		}
		_, err = record.NewSchemaReader(strings.NewReader(raw), o).Next()
		if !errors.Is(err, record.ErrFraming) || !errors.Is(err, copybook.ErrCount) {
			t.Errorf("SchemaReader %q: %v", raw, err)
		}
	}
	_, err = o.Wrap([]byte("Xaaa"))
	if !errors.Is(err, record.ErrInvalidData) {
		t.Errorf("Wrap with a count that is not a number: %v", err)
	}
}

func TestLowErrorShapes(t *testing.T) {
	// ErrCountChange is a sentinel
	s := schemaOf(t, "01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n", copybook.Options{}, record.GnuCOBOL())
	r, _ := s.Wrap([]byte("2ab"))
	n, _ := r.Field("N")
	if err := n.SetString("1"); !errors.Is(err, record.ErrCountChange) {
		t.Errorf("%v", err)
	}
	// a FieldError message has the path once
	s2 := schemaOf(t, "01 R.\n 05 QTY PIC S9(3) COMP-3.\n", copybook.Options{}, record.GnuCOBOL())
	r2, _ := s2.Wrap([]byte{0xAB, 0xCD})
	bad, _ := r2.Validate()
	if len(bad) != 1 || strings.Count(bad[0].Error(), "R.QTY") != 1 {
		t.Errorf("%v", bad)
	}
}

// LOW: reading many records does not allocate for each one.
func TestLowReadersDoNotAllocatePerRecord(t *testing.T) {
	var vb, vbb bytes.Buffer
	w := record.NewVBWriter(&vb, record.VBOptions{})
	wb := record.NewVBWriter(&vbb, record.VBOptions{Blocked: true, BlockSize: 64})
	for i := 0; i < 2000; i++ {
		w.Write([]byte("0123456789"))
		wb.Write([]byte("0123456789"))
	}
	wb.Close()
	for name, mk := range map[string]func() record.Reader{
		"V": func() record.Reader { return record.NewVBReader(bytes.NewReader(vb.Bytes()), record.VBOptions{}) },
		"VB": func() record.Reader {
			return record.NewVBReader(bytes.NewReader(vbb.Bytes()), record.VBOptions{Blocked: true})
		},
	} {
		allocs := testing.AllocsPerRun(5, func() {
			rd := mk()
			for {
				if _, err := rd.Next(); err != nil {
					break
				}
			}
		})
		if allocs > 40 {
			t.Errorf("%s: %.0f allocations for 2000 records", name, allocs)
		}
	}
}

// M8 at the record level: a count of 0 is accepted when the layout allows it.
func TestM8ZeroCountRecord(t *testing.T) {
	src := "01 R.\n 05 N PIC 9.\n 05 T OCCURS 3 DEPENDING ON N PIC X.\n"
	strict := schemaOf(t, src, copybook.Options{}, record.GnuCOBOL())
	if _, err := strict.Wrap([]byte("0")); !errors.Is(err, copybook.ErrCount) {
		t.Errorf("default: %v", err)
	}
	lenient := schemaOf(t, src, copybook.Options{OmittedMinZero: true}, record.GnuCOBOL())
	r, err := lenient.Wrap([]byte("0"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Field("T (1)"); !errors.Is(err, record.ErrReference) {
		t.Errorf("no occurrences: %v", err)
	}
	if lenient.MinSize() != 1 {
		t.Errorf("min size %d", lenient.MinSize())
	}
}

// H4: a record whose table has count 0 is as long as the counts say, in Wrap,
// New, MinSize, SchemaReader and the trees.
func TestH4ZeroCountRecords(t *testing.T) {
	for _, opt := range []copybook.Options{{}, {OmittedMinZero: true}} {
		for _, src := range []string{
			"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 A PIC X(4).\n 05 TAIL PIC X.\n",
			"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n   15 B PIC 99.\n 05 TAIL PIC X.\n",
		} {
			s := schemaOf(t, src, opt, record.GnuCOBOL())
			if s.MinSize() != 2 {
				t.Errorf("MinSize %d, want 2", s.MinSize())
			}
			r, err := s.Wrap([]byte("0Z"))
			if err != nil {
				t.Fatalf("Wrap: %v", err)
			}
			if f, err := r.Field("TAIL"); err != nil || f.Offset() != 1 {
				t.Errorf("TAIL: %v", err)
			}
			if tr, err := r.Tree(); err != nil || len(tr.Root.Children) != 2 || !bytes.Equal(tr.Bytes(), []byte("0Z")) {
				t.Errorf("Tree: %v", err)
			}
			if bad, err := r.Validate(); err != nil || len(bad) != 0 {
				t.Errorf("Validate: %v %v", bad, err)
			}
			nr, err := s.New(map[string]int{"N": 0})
			if err != nil || nr.Len() != 2 || string(nr.Bytes()[:1]) != "0" {
				t.Errorf("New: %v %d", err, nr.Len())
			}
			if _, err := s.Wrap([]byte("0Z0Z")); !errors.Is(err, record.ErrLength) {
				t.Errorf("a longer record: %v", err)
			}
			// SchemaReader: the second record is "1" + 4 or 6 bytes + TAIL
			sr := record.NewSchemaReader(strings.NewReader("0Z0Z"), s)
			a, err := sr.Next()
			if err != nil || string(a) != "0Z" {
				t.Errorf("SchemaReader first: %q %v", a, err)
			}
			b, err := sr.Next()
			if err != nil || string(b) != "0Z" {
				t.Errorf("SchemaReader second: %q %v", b, err)
			}
			if _, err := sr.Next(); err != io.EOF {
				t.Errorf("end: %v", err)
			}
		}
	}
}
