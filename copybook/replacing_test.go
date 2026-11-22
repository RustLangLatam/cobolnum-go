package copybook

import (
	"strings"
	"testing"
)

func apply(t *testing.T, src string, reps ...Replacement) string {
	t.Helper()
	out, err := ApplyReplacing([]byte(src), Free, reps)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestReplacingTokensNotSubstrings(t *testing.T) {
	got := apply(t, "05 A PIC X.\n05 AB PIC X.\n05 BA PIC X.\n", Replacement{From: "A", To: "Z"})
	if got != "05 Z PIC X.\n05 AB PIC X.\n05 BA PIC X.\n" {
		t.Errorf("%q", got)
	}
}

func TestReplacingCaseInsensitiveWordsExactLiterals(t *testing.T) {
	got := apply(t, "05 a PIC X VALUE 'x'.\n05 B VALUE \"x\".\n05 C VALUE 'X'.\n",
		Replacement{From: "A", To: "Q"}, Replacement{From: "'x'", To: "'y'"})
	if got != "05 Q PIC X VALUE 'y'.\n05 B VALUE 'y'.\n05 C VALUE 'X'.\n" {
		t.Errorf("%q", got)
	}
}

func TestReplacingPseudoTextSpansLines(t *testing.T) {
	got := apply(t, "05 A PIC\n   X(4).\n", Replacement{From: "PIC X(4)", To: "PIC 9(2) COMP"})
	if got != "05 A PIC 9(2) COMP\n.\n" {
		t.Errorf("%q", got)
	}
}

func TestReplacingDeclaredOrderFirstWins(t *testing.T) {
	// Both pairs match at A; the first declared wins.
	got := apply(t, "A B\n", Replacement{From: "A", To: "1"}, Replacement{From: "A B", To: "2"})
	if got != "1 B\n" {
		t.Errorf("%q", got)
	}
	got = apply(t, "A B\n", Replacement{From: "A B", To: "2"}, Replacement{From: "A", To: "1"})
	if got != "2\n" {
		t.Errorf("%q", got)
	}
}

func TestReplacingSinglePass(t *testing.T) {
	got := apply(t, "A B\n", Replacement{From: "A", To: "B"}, Replacement{From: "B", To: "C"})
	if got != "B C\n" {
		t.Errorf("replacement text was rescanned: %q", got)
	}
}

func TestReplacingDeleteAndLeadingTrailing(t *testing.T) {
	got := apply(t, "05 :T:-ID PIC X.\n05 NAME-:T: PIC X.\n05 :T: PIC X.\n",
		Replacement{From: ":T:-", To: "WS-", Match: Leading},
		Replacement{From: "-:T:", To: "-OUT", Match: Trailing})
	if got != "05 WS-ID PIC X.\n05 NAME-OUT PIC X.\n05 :T: PIC X.\n" {
		t.Errorf("%q", got)
	}
	got = apply(t, "05 :T:-ID PIC X.\n", Replacement{From: ":T:-", To: "", Match: Leading})
	if got != "05 ID PIC X.\n" {
		t.Errorf("%q", got)
	}
	got = apply(t, "05 A PIC X.\n", Replacement{From: "PIC X", To: ""})
	if got != "05 A .\n" && got != "05 A.\n" {
		t.Errorf("%q", got)
	}
}

func TestReplacingFixedFormatInputAndLines(t *testing.T) {
	src := "000100 01 REC.\n000200* comment\n000300     05 :P:-A PIC X.\n"
	out, err := ApplyReplacing([]byte(src), Fixed, []Replacement{{From: ":P:-", To: "WS-", Match: Leading}})
	if err != nil {
		t.Fatal(err)
	}
	if out != "01 REC.\n\n05 WS-A PIC X.\n" {
		t.Errorf("%q", out)
	}
	// An error found in the output has the line of the source.
	_, perr := ParseString(out, Options{Format: Free})
	if perr != nil {
		t.Fatal(perr)
	}
	bad := "01 REC.\n* c\n 05 A PIC Q.\n"
	out, _ = ApplyReplacing([]byte(bad), Free, nil)
	_, perr = ParseString(out, Options{Format: Free})
	if e, ok := perr.(*Error); !ok || e.Line != 3 {
		t.Errorf("line of error: %v", perr)
	}
}

func TestReplacingDeterministicAndBounded(t *testing.T) {
	reps := []Replacement{{From: "A", To: "B"}, {From: "B", To: "A"}, {From: "C", To: "A B"}}
	first := apply(t, "A B C A\n", reps...)
	for i := 0; i < 20; i++ {
		if apply(t, "A B C A\n", reps...) != first {
			t.Fatal("not deterministic")
		}
	}
	if first != "B A A B B\n" {
		t.Errorf("%q", first)
	}
	if _, err := ApplyReplacing([]byte("A"), Free, make([]Replacement, MaxReplacements+1)); err == nil {
		t.Error("too many pairs accepted")
	}
	if _, err := ApplyReplacing([]byte("A"), Free, []Replacement{{From: "", To: "B"}}); err == nil {
		t.Error("empty From accepted")
	}
	if _, err := ApplyReplacing([]byte("A"), Free, []Replacement{{From: "A B", To: "C", Match: Leading}}); err == nil {
		t.Error("multi-word LEADING accepted")
	}
}

func TestParseReplacing(t *testing.T) {
	if _, err := ParseReplacing("==== BY ==X=="); err == nil {
		t.Error("empty From accepted")
	}
	reps, err := ParseReplacing("==:TAG:== BY ==WS== LEADING ==X-== BY ==Y-== TRAILING ==-A== BY ==-B== OLD BY 'new' P BY ====")
	if err != nil {
		t.Fatal(err)
	}
	if len(reps) != 5 || reps[0].From != ":TAG:" || reps[0].To != "WS" || reps[1].Match != Leading || reps[2].Match != Trailing ||
		reps[3].From != "OLD" || reps[3].To != "'new'" || reps[4].To != "" {
		t.Errorf("%+v", reps)
	}
	for _, bad := range []string{"", "==A BY ==B==", "A", "A BY", "A BY 'x", "LEADING"} {
		if _, err := ParseReplacing(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	_, err = ParseReplacing("A BY ==B==\n  C BY\n ")
	if e, ok := err.(*Error); !ok || e.Line != 3 {
		t.Errorf("position of error: %v", err)
	}
}

func TestReplacingThenParse(t *testing.T) {
	lib := "       01 :P:-REC.\n          05 :P:-ID PIC 9(:N:).\n"
	reps, err := ParseReplacing("==:P:== BY ==ORD== ==:N:== BY ==6==")
	if err != nil {
		t.Fatal(err)
	}
	out, err := ApplyReplacing([]byte(lib), Free, reps)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "PIC 9(6)") || !strings.Contains(out, "ORD-REC") {
		t.Fatalf("parentheses and colons separate words, and the pieces are written back glued: %q", out)
	}
	l := mustParse(t, out, Options{})
	if l.Roots[0].Name != "ORD-REC" || find(t, l, "ORD-ID").Size != 6 {
		t.Errorf("%q", out)
	}
}

func TestReplacingAgreesWithGnuCOBOLOnWordBoundaries(t *testing.T) {
	// Measured with cobc 3.1.2: ==ID== BY ==QQ== changes the word ID only, not ID-X or MYID;
	// parentheses and colons separate words, so X(:N:) and REC-:T: are changed.
	got := apply(t, "01 REC-:T:.\n 05 ID-X PIC 9(3).\n 05 MYID PIC X.\n 05 ID PIC 9.\n 05 X1 PIC X(:N:).\n",
		Replacement{From: "ID", To: "QQ"}, Replacement{From: ":N:", To: "5"}, Replacement{From: ":T:", To: "ORD"})
	want := "01 REC-ORD.\n05 ID-X PIC 9(3).\n05 MYID PIC X.\n05 QQ PIC 9.\n05 X1 PIC X(5).\n"
	if got != want {
		t.Errorf("%q", got)
	}
}
