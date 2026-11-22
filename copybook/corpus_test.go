package copybook

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// procedureCopybooks hold PROCEDURE DIVISION text, not data descriptions.
var procedureCopybooks = map[string]bool{"CSSETATY.cpy": true, "CSSTRPFY.cpy": true, "CSUTLDPY.cpy": true}

var reclen = regexp.MustCompile(`RECLN\s*[:=]?\s*(\d+)`)

// TestCardDemoCorpus parses the public copybooks of testdata/carddemo (see
// testdata/README.md for their source and licence). Where a file states its
// record length in a comment, the computed size must equal it.
func TestCardDemoCorpus(t *testing.T) {
	files, err := filepath.Glob("testdata/carddemo/*")
	if err != nil || len(files) < 25 {
		t.Fatalf("corpus has %d files (%v)", len(files), err)
	}
	checked := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(f)
		l, err := Parse(src, Options{})
		if procedureCopybooks[name] {
			e, ok := err.(*Error)
			if !ok || e.Line == 0 || e.Col == 0 {
				t.Errorf("%s: a procedure copybook must fail with a position, got %v", name, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, r := range l.Roots {
			r.Walk(func(it *Item) bool {
				if it.Size < 1 || it.Offset+it.Total > r.Size {
					t.Errorf("%s: %s offset %d total %d in a record of %d", name, it.Path(), it.Offset, it.Total, r.Size)
				}
				return true
			})
		}
		if m := reclen.FindSubmatch(src); m != nil && len(l.Roots) == 1 {
			want, _ := strconv.Atoi(string(m[1]))
			if l.Roots[0].Size != want {
				t.Errorf("%s: computed %d bytes, the file says RECLN %d", name, l.Roots[0].Size, want)
			}
			checked++
		}
	}
	if checked < 5 {
		t.Errorf("only %d record lengths were checked", checked)
	}
}

// TestCardDemoRedefines checks the REDEFINES overlay of CVEXPORT, which holds
// five record layouts over one data area.
func TestCardDemoRedefines(t *testing.T) {
	src, err := os.ReadFile("testdata/carddemo/CVEXPORT.cpy")
	if err != nil {
		t.Fatal(err)
	}
	l, err := Parse(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	data, err := l.Roots[0].Lookup("EXPORT-RECORD-DATA")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range data.Parent.Children {
		if c.Redefines == data {
			n++
			if c.Offset != data.Offset {
				t.Errorf("%s does not start at the redefined item", c.Name)
			}
		}
	}
	if n < 4 {
		t.Errorf("%d overlays", n)
	}
}
