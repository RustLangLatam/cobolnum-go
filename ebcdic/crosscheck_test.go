package ebcdic_test

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

// TestAgainstPythonCodecs compares the decode table of CCSIDs 37, 273, 500
// and 1140 with the CPython codecs cp037, cp273, cp500 and cp1140, recorded
// in testdata/python_codecs.json by internal/gen/pycheck.py. A second
// independent oracle next to the x/text test in internal/gen.
func TestAgainstPythonCodecs(t *testing.T) {
	raw, err := os.ReadFile("testdata/python_codecs.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Pages map[string][]rune `json:"pages"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Pages) != 4 {
		t.Fatalf("%d pages in the oracle file", len(doc.Pages))
	}
	for key, want := range doc.Pages {
		id, _ := strconv.Atoi(key)
		got, _ := page(t, id).Decode(all256())
		if g := []rune(got); len(g) != 256 || len(want) != 256 {
			t.Fatalf("%d: lengths %d %d", id, len(g), len(want))
		}
		for b, r := range []rune(got) {
			// The one known disagreement: at the macron position of CCSID 273
			// ICU round-trips U+00AF (and keeps U+203E one-way) while CPython
			// decodes U+203E. Every other byte of every page agrees.
			if id == 273 && b == 0xBC && r == 0xAF && want[b] == 0x203E {
				continue
			}
			if r != want[b] {
				t.Errorf("%d: byte %#02x = %U, python %U", id, b, r, want[b])
			}
		}
	}
}
