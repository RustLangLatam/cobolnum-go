package cobolnum

import (
	"errors"
	"testing"
)

// ---- Review MEDIUM 3: selection functions keep the sticky flags ----

type flagCase struct {
	name string
	bad  Num
	// the flags the result must show
	size, zero, inv bool
}

func flagCases() []flagCase {
	div0 := GnuExtend.Div(FromInt64(1), FromInt64(0))
	over := GnuExtend.Pow(FromInt64(10), FromInt64(40))
	misuse := IBMExtend.Add(FromInt64(1), FromInt64(1)) // no Stmt
	return []flagCase{
		{"size error", over, true, false, false},
		{"divide by zero", div0, true, true, false},
		{"invalid", misuse, true, false, true},
	}
}

func checkFlags(t *testing.T, what string, r Num, c flagCase) {
	t.Helper()
	if r.SizeError() != c.size || r.DivideByZero() != c.zero || r.Invalid() != c.inv {
		t.Errorf("%s with a %s argument: SizeError=%v DivideByZero=%v Invalid=%v, want %v %v %v",
			what, c.name, r.SizeError(), r.DivideByZero(), r.Invalid(), c.size, c.zero, c.inv)
	}
}

func TestSelectionFunctionsKeepArgumentFlags(t *testing.T) {
	one, five, nine := FromInt64(1), FromInt64(5), FromInt64(9)
	for _, c := range flagCases() {
		// The bad argument is never the selected one in the second and third form:
		// the flag must still reach the result.
		for pos, args := range [][]Num{{c.bad, five, nine}, {one, c.bad, nine}, {one, five, c.bad}, {c.bad}} {
			checkFlags(t, "Max", Max(args[0], args[1:]...), c)
			checkFlags(t, "Min", Min(args[0], args[1:]...), c)
			checkFlags(t, "OrdMax", OrdMax(args...), c)
			checkFlags(t, "OrdMin", OrdMin(args...), c)
			checkFlags(t, "Median", GnuExtend.Median(args...), c)
			checkFlags(t, "Range", GnuExtend.Range(args...), c)
			checkFlags(t, "Sum", GnuExtend.Sum(args...), c)
			checkFlags(t, "Mean", GnuExtend.Mean(args...), c)
			_ = pos
		}
		// Even count: the bad argument is outside the two middle ones.
		checkFlags(t, "Median even", GnuExtend.Median(one, five, nine, FromInt64(20), c.bad), c)
		checkFlags(t, "Median even outer", GnuExtend.Median(c.bad, one, five, nine, FromInt64(20), FromInt64(30)), c)
	}
}

func TestOrdMaxMinReturnThePositionAsANum(t *testing.T) {
	a := []Num{MustNum("5"), MustNum("1.5"), MustNum("5"), MustNum("-2")}
	if r := OrdMax(a...); r.Cmp(FromInt64(1)) != 0 || r.SizeError() {
		t.Errorf("OrdMax = %+v, want 1", r)
	}
	if r := OrdMin(a...); r.Cmp(FromInt64(4)) != 0 || r.SizeError() {
		t.Errorf("OrdMin = %+v, want 4", r)
	}
	if OrdMax().Cmp(FromInt64(0)) != 0 || OrdMin().Cmp(FromInt64(0)) != 0 {
		t.Error("without arguments the position is 0")
	}
}

// ---- Review MEDIUM 4: an invalid Dec ----

func TestInvalidDecNumIsInvalid(t *testing.T) {
	n := Dec{}.Num()
	if !n.Invalid() || !n.SizeError() || n.DivideByZero() {
		t.Fatalf("Dec{}.Num(): Invalid=%v SizeError=%v DivideByZero=%v", n.Invalid(), n.SizeError(), n.DivideByZero())
	}
	if r := GnuExtend.Add(n, FromInt64(1)); !r.Invalid() {
		t.Error("an invalid Dec must stay Invalid through arithmetic")
	}
	if d, se := (Pic{Digits: 5}).Store(n, Truncation); d.Valid() || !se {
		t.Error("an invalid Num never stores")
	}
	good, _ := Pic{Digits: 3}.Zero().Set(FromInt64(7), Truncation, false)
	if good.Num().Invalid() {
		t.Error("a valid Dec is not Invalid")
	}
}

func TestInvalidDecCmpIsATotalOrder(t *testing.T) {
	bad := Dec{}
	zero := Pic{Digits: 3}.Zero()
	neg, _ := Pic{Digits: 3, Signed: true}.Zero().Set(FromInt64(-5), Truncation, false)
	if bad.Cmp(bad) != 0 {
		t.Error("two invalid Decs are equal")
	}
	for _, v := range []Dec{zero, neg} {
		if bad.Cmp(v) != -1 || v.Cmp(bad) != 1 {
			t.Errorf("an invalid Dec sorts before every valid one (%s)", v.Plain())
		}
	}
	if zero.Cmp(neg) != 1 || neg.Cmp(zero) != -1 || zero.Cmp(zero) != 0 {
		t.Error("valid Decs still compare by value")
	}
}

// ---- Review MEDIUM 5: a zero Ctx ----

func TestZeroCtxIsInvalid(t *testing.T) {
	one, two := FromInt64(1), FromInt64(2)
	for name, ctx := range map[string]Ctx{
		"zero": {}, "negative digits": {Digits: -1}, "zero IBM": {Dialect: IBM}, "zero stmt": (Ctx{}).Stmt(2),
	} {
		for op, r := range map[string]Num{
			"add": ctx.Add(one, two), "sub": ctx.Sub(one, two), "mul": ctx.Mul(one, two), "div": ctx.Div(one, two),
			"pow": ctx.Pow(two, two), "sum": ctx.Sum(one, two), "mean": ctx.Mean(one, two),
			"median": ctx.Median(one, two), "range": ctx.Range(one, two),
		} {
			if !r.Invalid() || !r.SizeError() || r.DivideByZero() {
				t.Errorf("%s %s: Invalid=%v SizeError=%v DivideByZero=%v", name, op, r.Invalid(), r.SizeError(), r.DivideByZero())
			}
		}
	}
	if r := GnuExtend.Add(one, two); r.Invalid() || r.Cmp(FromInt64(3)) != 0 {
		t.Error("a real context still works")
	}
	if r := (Ctx{Digits: 31}).Add(one, two); r.Invalid() {
		t.Error("an Exact literal with Digits is valid")
	}
}

// ---- Review MEDIUM 6: one binary store ----

func TestStoreBinaryAsRefusesAnInvalidPicture(t *testing.T) {
	for _, p := range []Pic{{}, {Digits: 32}, {Digits: 4, Scale: 99}} {
		d, se := p.StoreBinaryAs(MustNum("1"), Truncation, BinaryFormat{Size: 2, Trunc: TruncBIN})
		if d.Valid() || !se {
			t.Errorf("%+v: an invalid picture returns the invalid Dec and a size error, got %+v %v", p, d, se)
		}
	}
}

func TestSetBinaryMatchesStoreBinaryAs(t *testing.T) {
	p := Pic{Digits: 4}
	recv, _ := p.StoreBinaryAs(MustNum("1234"), Truncation, BinaryFormat{Trunc: TruncBIN}) // widened to 5 digits
	for _, f := range []BinaryFormat{{}, {Trunc: TruncBIN}, {Size: 4}, {Size: 4, Trunc: TruncBIN}, {Trunc: TruncBIN, Little: true}} {
		for _, v := range []string{"12345", "9999", "65535", "65536", "-1", "99999"} {
			want, wse := p.StoreBinaryAs(MustNum(v), Truncation, withWidth(f, recv.bin))
			got, gse := recv.SetBinaryAs(MustNum(v), Truncation, f, false)
			if gse != wse || got.Valid() != want.Valid() || got.Plain() != want.Plain() || got.Pic() != want.Pic() {
				t.Errorf("SetBinaryAs(%s, %+v) = %s se=%v pic=%+v; StoreBinaryAs gives %s se=%v pic=%+v",
					v, f, got.Plain(), gse, got.Pic(), want.Plain(), wse, want.Pic())
			}
		}
	}
	// ON SIZE ERROR keeps the receiver.
	if got, se := recv.SetBinaryAs(MustNum("12345"), Truncation, BinaryFormat{}, true); !se || got.Plain() != "1234" {
		t.Errorf("ON SIZE ERROR keeps the receiver, got %s %v", got.Plain(), se)
	}
	// A receiver that was never a binary item takes the picture's own width.
	plain, _ := p.Zero().Set(FromInt64(7), Truncation, false)
	want, _ := p.StoreBinaryAs(MustNum("42"), Truncation, BinaryFormat{})
	if got, _ := plain.SetBinaryAs(MustNum("42"), Truncation, BinaryFormat{}, false); got.Plain() != want.Plain() || got.Pic() != want.Pic() {
		t.Error("SetBinaryAs on a plain Dec follows the picture")
	}
}

func withWidth(f BinaryFormat, w int) BinaryFormat {
	if f.Size == 0 {
		f.Size = w
	}
	return f
}

// ---- Review LOW: IS NUMERIC on blanks ----

func TestLenientZonedBlankFieldIsNotNumeric(t *testing.T) {
	for _, c := range []struct {
		cs    Charset
		blank byte
	}{{ASCII, ' '}, {EBCDIC, 0x40}, {ASCIITranslated, ' '}} {
		for _, p := range []Pic{{Digits: 4}, {Digits: 4, Signed: true}} {
			for _, f := range []ZonedFormat{{Charset: c.cs, Lenient: true}, {Charset: c.cs, Lenient: true, Sign: SignLeading}} {
				b := []byte{c.blank, c.blank, c.blank, c.blank}
				if _, err := p.UnpackZonedAs(b, f); !errors.Is(err, ErrFormat) {
					t.Errorf("%+v %+v: an all-blank field must not decode, err=%v", p, f, err)
				}
				if cl := p.ClassifyZonedAs(b, f); cl.Numeric() {
					t.Errorf("%+v %+v: an all-blank field is not NUMERIC, got %v", p, f, cl)
				}
			}
		}
	}
	// Leading blanks before a digit stay accepted under Lenient.
	p := Pic{Digits: 4}
	d, err := p.UnpackZonedAs([]byte("  12"), ZonedFormat{Charset: ASCII, Lenient: true})
	if err != nil || d.Plain() != "12" && d.Plain() != "0012" {
		t.Errorf("leading blanks then digits: %v %v", d.Plain(), err)
	}
	// A separate-sign field with blank digits is not numeric either.
	ps := Pic{Digits: 3, Signed: true}
	if _, err := ps.UnpackZonedAs([]byte("   +"), ZonedFormat{Charset: ASCII, Lenient: true, Separate: true}); err == nil {
		t.Error("blank digits with a separate sign must not decode")
	}
}
