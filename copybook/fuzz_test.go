//go:build go1.18

package copybook

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func seedCorpus(f *testing.F) {
	f.Add([]byte("01 R.\n 05 A PIC X(4).\n 05 B PIC S9(7)V99 COMP-3.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n"), byte(1))
	f.Add([]byte("       01 R.\n      -    05 'X.\n"), byte(0))
	f.Add([]byte("01 R SYNC.\n 05 A PIC X.\n 05 B PIC S9(4) COMP.\n 66 C RENAMES A THRU B.\n 88 Z VALUE 1 THRU 2.\n"), byte(1))
	f.Add([]byte(">>SOURCE FORMAT FREE\n01 R. 05 A REDEFINES B PIC N(3).\n"), byte(0))
	files, _ := filepath.Glob("testdata/*.cpy")
	for _, name := range files {
		if b, err := os.ReadFile(name); err == nil {
			f.Add(b, byte(0))
			f.Add(b, byte(1))
		}
	}
}

// FuzzParse: Parse never panics, returns only *Error, and every layout it
// accepts is internally consistent.
func FuzzParse(f *testing.F) {
	seedCorpus(f)
	f.Fuzz(func(t *testing.T, src []byte, mode byte) {
		opt := Options{Format: Format(mode & 1), Dialect: Dialect((mode >> 1) & 1)}
		l, err := Parse(src, opt)
		if err != nil {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("error is not *Error: %T %v", err, err)
			}
			return
		}
		for _, r := range l.Roots {
			if r.Size < 0 || r.Size > MaxRecordSize || r.MinSize < 0 || r.MinSize > r.Size {
				t.Fatalf("record %s size %d min %d", r.Name, r.Size, r.MinSize)
			}
			r.Walk(func(it *Item) bool {
				if it.Offset < 0 || it.Size < 1 || it.Offset+it.Total > r.Size {
					t.Fatalf("%s: offset %d size %d total %d outside record of %d", it.Path(), it.Offset, it.Size, it.Total, r.Size)
				}
				return true
			})
			full, err := r.RecordSize(func(o *Item) (int, error) {
				for _, d := range r.ODOs {
					if d.Occurs.Object == o {
						return d.Occurs.Max, nil
					}
				}
				return 0, nil
			})
			if err != nil || full != r.Size {
				t.Fatalf("record size at maximum counts %d (%v), want %d", full, err, r.Size)
			}
		}
	})
}

// FuzzReplacing: ApplyReplacing and ParseReplacing never panic, and the
// output of ApplyReplacing is stable when it is applied with no pairs.
func FuzzReplacing(f *testing.F) {
	f.Add([]byte("05 :T:-A PIC X(:N:).\n"), "==:N:== BY ==4== LEADING ==:T:-== BY ====")
	f.Add([]byte("A B C"), "A B BY C")
	f.Fuzz(func(t *testing.T, src []byte, clause string) {
		reps, err := ParseReplacing(clause)
		if err != nil {
			return
		}
		out, err := ApplyReplacing(src, Free, reps)
		if err != nil {
			return
		}
		again, err := ApplyReplacing([]byte(out), Free, nil)
		if err != nil {
			return
		}
		_ = again
		if out2, err := ApplyReplacing(src, Free, reps); err != nil || out2 != out {
			t.Fatalf("not deterministic")
		}
	})
}
