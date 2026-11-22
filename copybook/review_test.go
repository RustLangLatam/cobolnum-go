package copybook

import (
	"errors"
	"runtime"
	"strings"
	"testing"
)

// M2: OCCURS is not allowed on level 01 and 77. The fuzz crasher
// testdata/fuzz/FuzzParse/occurs-on-level-01 is the regression for the
// layout that had an item outside its record.
func TestM2OccursOnRootLevelsIsRefused(t *testing.T) {
	for _, src := range []string{
		"01 R OCCURS 2 PIC 9.\n",
		"01 R OCCURS 2.\n 05 A PIC X.\n",
		"77 R PIC 9 OCCURS 3.\n",
		"1 0 OCCURS 2 PIC 9.",
	} {
		_, err := ParseString(src, Options{Format: Free})
		var e *Error
		if !errors.As(err, &e) || e.Line == 0 {
			t.Errorf("%q: %v", src, err)
		}
	}
}

// M3: a source of one million-and-more tokens is refused before it can use
// about a gigabyte.
func TestM3TokenBudget(t *testing.T) {
	src := []byte(strings.Repeat("a ", 4<<20))
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	_, err := Parse(src, Options{Format: Free})
	_, err2 := ApplyReplacing(src, Free, []Replacement{{From: "a", To: "b"}})
	runtime.ReadMemStats(&after)
	var e *Error
	if !errors.As(err, &e) || !strings.Contains(e.Msg, "too many tokens") {
		t.Errorf("Parse: %v", err)
	}
	if !errors.As(err2, &e) || !strings.Contains(e.Msg, "too many tokens") {
		t.Errorf("ApplyReplacing: %v", err2)
	}
	if mb := (after.TotalAlloc - before.TotalAlloc) >> 20; mb > 400 {
		t.Errorf("an 8 MiB source allocated %d MB", mb)
	}
	// a copybook at the entry limit still fits the budget
	var b strings.Builder
	b.WriteString("01 R.\n")
	for i := 0; i < MaxItems-1; i++ {
		b.WriteString(" 05 A-NAME PIC X(10) VALUE \"abc\".\n")
	}
	if _, err := ParseString(b.String(), Options{Format: Free}); err != nil {
		t.Errorf("MaxItems entries of 7 tokens: %v", err)
	}
}

// M7: replacement text that would be read as a comment or a directive is an
// error, not a silent deletion.
func TestM7ReplacementTextThatLexesAsComment(t *testing.T) {
	for _, to := range []string{"*ABC", "*> note", "A *> note", ">>SOURCE FORMAT FIXED", "x\n*y", "  >>D"} {
		_, err := ApplyReplacing([]byte("05 ID PIC X.\n"), Free, []Replacement{{From: "ID", To: to}})
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("To %q: %v", to, err)
		}
	}
	for _, from := range []string{"*> x", ">>x"} {
		if _, err := ApplyReplacing([]byte("A\n"), Free, []Replacement{{From: from, To: "B"}}); err == nil {
			t.Errorf("From %q accepted", from)
		}
	}
	// a literal may hold the characters
	out, err := ApplyReplacing([]byte("05 ID VALUE 'x'.\n"), Free, []Replacement{{From: "'x'", To: "'*> not a comment'"}})
	if err != nil || !strings.Contains(out, "'*> not a comment'") {
		t.Errorf("%q %v", out, err)
	}
}

// M8: OCCURS n DEPENDING ON without TO has a minimum of 1 (Documented) unless
// Options.OmittedMinZero asks for 0.
func TestM8OmittedMinimumZero(t *testing.T) {
	src := "01 R.\n 05 N PIC 9.\n 05 T OCCURS 3 DEPENDING ON N PIC X.\n"
	l, err := ParseString(src, Options{Format: Free})
	if err != nil {
		t.Fatal(err)
	}
	r := l.Roots[0]
	zero := func(*Item) (int, error) { return 0, nil }
	if r.MinSize != 2 || r.Children[1].Occurs.Min != 1 {
		t.Errorf("default minimum %d, min size %d", r.Children[1].Occurs.Min, r.MinSize)
	}
	if _, err := r.RecordSize(zero); !errors.Is(err, ErrCount) {
		t.Errorf("count 0 by default: %v", err)
	}
	l, _ = ParseString(src, Options{Format: Free, OmittedMinZero: true})
	r = l.Roots[0]
	if n, err := r.RecordSize(zero); err != nil || n != 1 || r.MinSize != 1 || r.Children[1].Occurs.Min != 0 {
		t.Errorf("OmittedMinZero: size %d min %d err %v", n, r.MinSize, err)
	}
	// the TO form is not affected
	l, _ = ParseString("01 R.\n 05 N PIC 9.\n 05 T OCCURS 2 TO 3 DEPENDING ON N PIC X.\n", Options{Format: Free, OmittedMinZero: true})
	if l.Roots[0].Children[1].Occurs.Min != 2 {
		t.Error("TO form changed")
	}
}

// LOW: Layout and Item can be read from many goroutines.
func TestLayoutConcurrentReads(t *testing.T) {
	l, err := ParseString("01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N.\n  10 A PIC X(2).\n", Options{Format: Free})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan bool)
	for g := 0; g < 8; g++ {
		go func() {
			for i := 0; i < 200; i++ {
				a, _ := l.Roots[0].Lookup("A", "T")
				a.ActualOffset(func(*Item) (int, error) { return 2, nil })
				l.Roots[0].Walk(func(*Item) bool { return true })
			}
			done <- true
		}()
	}
	for g := 0; g < 8; g++ {
		<-done
	}
}

// H4: the children of a table whose count is 0 do not exist, so they add
// nothing to the length of the record or to the actual size of anything.
func TestH4ZeroCountTableChildren(t *testing.T) {
	for _, opt := range []Options{{Format: Free}, {Format: Free, OmittedMinZero: true}} {
		for _, c := range []struct {
			src            string
			min, max, zero int
		}{
			{"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 A PIC X(4).\n 05 TAIL PIC X.\n", 2, 14, 2},
			// the tail is longer than an element
			{"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N PIC XX.\n 05 TAIL PIC X(9).\n", 10, 16, 10},
			// the tail is shorter than a nested element
			{"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n   15 B PIC 99.\n 05 TAIL PIC X.\n", 2, 20, 2},
			// the table is the end of the record
			{"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n   15 B PIC S9(3) COMP-3.\n", 1, 19, 1},
		} {
			l, err := ParseString(c.src, opt)
			if err != nil {
				t.Fatal(err)
			}
			r := l.Roots[0]
			zero := func(*Item) (int, error) { return 0, nil }
			got, err := r.RecordSize(zero)
			if err != nil || got != c.zero || r.MinSize != c.min || r.Size != c.max {
				t.Errorf("%q: size at 0 = %d (%v), want %d; min %d, want %d; max %d, want %d", c.src, got, err, c.zero, r.MinSize, c.min, r.Size, c.max)
			}
			r.Walk(func(x *Item) bool {
				if tot, err := x.ActualTotal(zero); err != nil || (x.Parent != nil && x.Parent.Occurs != nil && tot != 0) {
					t.Errorf("%s: actual total at count 0 is %d (%v)", x.Path(), tot, err)
				}
				return true
			})
		}
	}
	// a nested element group does not keep its table's extent either
	l, _ := ParseString("01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n 05 TAIL PIC X.\n", Options{Format: Free})
	g, _ := l.Roots[0].Lookup("G")
	if tot, _ := g.ActualTotal(func(*Item) (int, error) { return 0, nil }); tot != 0 {
		t.Errorf("G actual total %d", tot)
	}
	if off, _ := g.Parent.ActualSize(func(*Item) (int, error) { return 0, nil }); off != 4 {
		t.Errorf("T actual size of one element %d", off)
	}
}
