package record_test

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/ebcdic"
	"github.com/RustLangLatam/cobolnum-go/record"
)

// goldField is one value moved into the record; goldRecord is one line of
// testdata/golden_record.jsonl. The generator is in golden_gen_test.go (build
// tag cobc); the replay needs no COBOL compiler.
type goldField struct {
	Ref  string `json:"ref"`
	V    string `json:"v"`
	Want string `json:"want,omitempty"`
}

type goldRecord struct {
	Case    string            `json:"case"`
	View    string            `json:"view,omitempty"`
	Counts  map[string]int    `json:"counts,omitempty"`
	Fields  []goldField       `json:"fields"`
	Hex     string            `json:"hex"`
	Conds   map[string]bool   `json:"conds,omitempty"`
	Renames map[string]string `json:"renames,omitempty"`
	EBCDIC  string            `json:"ebcdic,omitempty"`
}

func loadGolden(t testing.TB) []goldRecord {
	t.Helper()
	f, err := os.Open("testdata/golden_record.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []goldRecord
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var r goldRecord
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

type goldSchemas struct {
	root    *copybook.Item
	ascii   *record.Schema
	ebcdic  *record.Schema
	records int
}

func schemasFor(t testing.TB, cache map[string]*goldSchemas, name string) *goldSchemas {
	if g, ok := cache[name]; ok {
		return g
	}
	src, err := os.ReadFile(filepath.Join("testdata", name+".cpy"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := copybook.Parse(src, copybook.Options{Dialect: copybook.GnuCOBOL})
	if err != nil {
		t.Fatal(err)
	}
	a, err := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	if err != nil {
		t.Fatal(err)
	}
	ec, _ := record.IBM(37)
	ec.Float = record.FloatIEEEBig
	e, _ := record.NewSchema(l.Roots[0], ec)
	g := &goldSchemas{l.Roots[0], a, e, 0}
	cache[name] = g
	return g
}

func mustHex(t testing.TB, s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// covered marks the bytes of the fields a golden record filled.
func covered(t testing.TB, rec *record.Record, fields []goldField) []bool {
	m := make([]bool, rec.Len())
	for _, gf := range fields {
		f, err := rec.Field(gf.Ref)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < f.Len(); i++ {
			m[f.Offset()+i] = true
		}
	}
	return m
}

func maskedEqual(a, b []byte, m []bool) int {
	for i := range m {
		if m[i] && a[i] != b[i] {
			return i
		}
	}
	return -1
}

func isTextKind(k copybook.Kind) bool {
	return k == copybook.Alphanumeric || k == copybook.Alphabetic
}

func TestGoldenRecords(t *testing.T) {
	cache := map[string]*goldSchemas{}
	recs := loadGolden(t)
	if len(recs) < 400 {
		t.Fatalf("golden file has %d records", len(recs))
	}
	for n, gr := range recs {
		g := schemasFor(t, cache, gr.Case)
		g.records++
		var views []string
		if gr.View != "" {
			views = []string{gr.View}
		}
		image := mustHex(t, gr.Hex)
		rec, err := g.ascii.Wrap(append([]byte(nil), image...))
		if err != nil {
			t.Fatalf("#%d %s: %v", n, gr.Case, err)
		}
		fail := func(format string, args ...interface{}) {
			t.Helper()
			t.Errorf("#%d %s view %q: "+format, append([]interface{}{n, gr.Case, gr.View}, args...)...)
		}
		// decode every field
		for _, gf := range gr.Fields {
			f, err := rec.Field(gf.Ref)
			if err != nil {
				t.Fatalf("#%d %s: %v", n, gr.Case, err)
			}
			it := f.Item()
			switch {
			case isTextKind(it.Kind):
				got, _ := f.Text()
				if got != gf.Want {
					fail("%s: text %q, want %q", gf.Ref, got, gf.Want)
				}
			case it.Kind == copybook.AlphanumericEdited:
			default:
				want := cobolnum.MustNum(gf.V)
				got, err := f.Num()
				if err != nil {
					fail("%s: %v (bytes % x)", gf.Ref, err, f.Bytes())
				} else if got.Cmp(want) != 0 {
					fail("%s: value %s, want %s", gf.Ref, numString(got), gf.V)
				}
			}
		}
		// validation reports nothing on a record GnuCOBOL wrote
		if bad, err := rec.Validate(views...); err != nil || len(bad) != 0 {
			fail("validate: %v %v", bad, err)
		}
		// tree: unchanged bytes come back identical; canonical form is what GnuCOBOL wrote
		tree, err := rec.Tree(views...)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(tree.Bytes(), image) {
			fail("tree bytes differ")
		}
		mask := covered(t, rec, gr.Fields)
		canon, err := tree.Canonical()
		if err != nil {
			fail("canonical: %v", err)
		} else if at := maskedEqual(canon, image, mask); at >= 0 {
			fail("canonical differs at byte %d", at)
		}
		// encode: the same values written into a new record give the same bytes
		nr, err := g.ascii.New(gr.Counts)
		if err != nil {
			t.Fatal(err)
		}
		for _, gf := range gr.Fields {
			f, _ := nr.Field(gf.Ref)
			if err := f.SetString(gf.V); err != nil {
				fail("set %s %q: %v", gf.Ref, gf.V, err)
			}
		}
		if len(nr.Bytes()) != len(image) {
			fail("new record is %d bytes, GnuCOBOL wrote %d", len(nr.Bytes()), len(image))
		} else if at := maskedEqual(nr.Bytes(), image, mask); at >= 0 {
			fail("encoded bytes differ at byte %d: % x vs % x", at, nr.Bytes(), image)
		}
		// conditions and renames
		for name, want := range gr.Conds {
			got, err := rec.Cond(name)
			if err != nil || got != want {
				fail("condition %s: %v %v, want %v", name, got, err, want)
			}
		}
		for name, h := range gr.Renames {
			f, err := rec.Field(name)
			if err != nil || hex.EncodeToString(f.Bytes()) != h {
				fail("renames %s: %v % x, want %s", name, err, f.Bytes(), h)
			}
		}
		// EBCDIC image: re-encoding is stable, and display text and unsigned digits are the
		// ASCII bytes transcoded.
		eimage := mustHex(t, gr.EBCDIC)
		erec, err := g.ebcdic.Wrap(eimage)
		if err != nil {
			t.Fatalf("#%d %s ebcdic: %v", n, gr.Case, err)
		}
		cp, _ := ebcdic.Lookup(37)
		for _, gf := range gr.Fields {
			af, _ := rec.Field(gf.Ref)
			ef, _ := erec.Field(gf.Ref)
			it := af.Item()
			display := it.Kind == copybook.Numeric && it.Usage == copybook.UsageDisplay && !it.Pic.Signed
			if isTextKind(it.Kind) || it.Kind == copybook.AlphanumericEdited || it.Kind == copybook.NumericEdited || display {
				want, err := cp.Encode(string(af.Bytes()))
				if err != nil || !bytes.Equal(want, ef.Bytes()) {
					fail("%s: EBCDIC % x is not the transcoding % x of the ASCII bytes", gf.Ref, ef.Bytes(), want)
				}
			}
			if it.Kind == copybook.Numeric || it.Kind == copybook.Float {
				a, _ := af.Num()
				e, err := ef.Num()
				if err != nil || a.Cmp(e) != 0 {
					fail("%s: EBCDIC value %s differs from ASCII value %s (%v)", gf.Ref, numString(e), numString(a), err)
				}
			}
		}
	}
	total := 0
	for name, g := range cache {
		if g.records == 0 {
			t.Errorf("case %s has no records", name)
		}
		total += g.records
	}
	t.Logf("%d golden records in %d cases", total, len(cache))
}

func numString(n cobolnum.Num) string {
	d, _ := cobolnum.Pic{Digits: 31, Scale: 0, Signed: true}.Store(n, cobolnum.Truncation)
	return strings.TrimSpace(d.Plain())
}
