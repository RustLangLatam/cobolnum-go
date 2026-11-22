package cobolnum

import (
	"errors"
	"math"
	"math/big"
	"math/rand"
	"strings"
	"testing"
)

// ---- binary ----

func TestBinaryBytesRules(t *testing.T) {
	cases := []struct {
		digits int
		signed bool
		rule   BinarySize
		want   int
	}{
		{1, false, Size1248, 1}, {2, true, Size1248, 1}, {3, false, Size1248, 2}, {4, true, Size1248, 2},
		{5, false, Size1248, 4}, {9, true, Size1248, 4}, {10, false, Size1248, 8}, {18, true, Size1248, 8},
		{1, false, Size248, 2}, {4, true, Size248, 2}, {5, false, Size248, 4}, {9, false, Size248, 4}, {10, true, Size248, 8}, {18, false, Size248, 8},
		// GnuCOBOL's "1--8" table, signed and unsigned columns
		{1, true, Size1to8, 1}, {3, true, Size1to8, 2}, {5, true, Size1to8, 3}, {5, false, Size1to8, 3}, {6, true, Size1to8, 3},
		{7, true, Size1to8, 4}, {7, false, Size1to8, 3}, {8, false, Size1to8, 4}, {9, true, Size1to8, 4}, {10, true, Size1to8, 5},
		{12, true, Size1to8, 6}, {12, false, Size1to8, 5}, {13, false, Size1to8, 6}, {15, true, Size1to8, 7}, {17, false, Size1to8, 8}, {18, true, Size1to8, 8},
	}
	for _, c := range cases {
		if got := (Pic{Digits: c.digits, Signed: c.signed}).BinaryBytes(c.rule); got != c.want {
			t.Errorf("%d digits signed=%v rule=%d: %d bytes, want %d", c.digits, c.signed, c.rule, got, c.want)
		}
	}
	for _, p := range []Pic{{}, {Digits: 19}, {Digits: 3, Scale: 999}} {
		if p.BinaryBytes(Size1248) != 0 {
			t.Errorf("%+v has no binary width", p)
		}
	}
}

func TestBinaryImages(t *testing.T) {
	cases := []struct {
		pic, val string
		f        BinaryFormat
		want     string
	}{
		{"9(4)", "258", BinaryFormat{}, "01 02"},
		{"9(4)", "258", BinaryFormat{Little: true}, "02 01"},
		{"S9(4)", "-1", BinaryFormat{}, "FF FF"},
		{"S9(9)", "-123456789", BinaryFormat{}, "F8 A4 32 EB"},
		{"S9(2)", "-5", BinaryFormat{}, "FB"},
		{"S9(2)", "-5", BinaryFormat{Rule: Size248}, "FF FB"},
		{"9(18)", "123456789012345678", BinaryFormat{}, "01 B6 9B 4B A6 30 F3 4E"},
		{"9(5)", "70000", BinaryFormat{Trunc: TruncBIN, Rule: Size1to8}, "01 11 70"},
		{"S9(5)V99", "-123.45", BinaryFormat{}, "FF FF CF C7"},
		{"9(4)", "12345", BinaryFormat{Trunc: TruncBIN, Size: 2}, "30 39"},
	}
	for _, c := range cases {
		p, _ := ParsePic(c.pic)
		d, se := p.StoreBinaryAs(MustNum(c.val), Truncation, c.f)
		if se {
			t.Errorf("%s %s: size error", c.pic, c.val)
			continue
		}
		b, err := d.BinaryAs(c.f)
		if err != nil || hexSpaced(b) != c.want {
			t.Errorf("%s %s: %X %v, want %s", c.pic, c.val, b, err, c.want)
		}
		back, err := p.UnpackBinaryAs(b, c.f)
		if err != nil || back.Num().Cmp(d.Num()) != 0 {
			t.Errorf("%s %s: decode gave %v %v", c.pic, c.val, back.Plain(), err)
		}
	}
}

func TestBinaryErrors(t *testing.T) {
	p := Pic{Digits: 4}
	if _, err := (Dec{}).BinaryAs(BinaryFormat{}); err == nil {
		t.Error("invalid Dec must not encode")
	}
	d, _ := p.Store(MustNum("12"), Truncation)
	if _, err := d.BinaryAs(BinaryFormat{Size: 9}); err == nil {
		t.Error("width 9 does not exist")
	}
	big4 := Pic{Digits: 9}
	d, _ = big4.Store(MustNum("100000"), Truncation)
	if _, err := d.BinaryAs(BinaryFormat{Size: 2}); !errors.Is(err, ErrSizeError) {
		t.Errorf("100000 in 2 bytes: %v", err)
	}
	if _, err := p.UnpackBinaryAs([]byte{1}, BinaryFormat{}); !errors.Is(err, ErrFormat) {
		t.Errorf("wrong length: %v", err)
	}
	if _, err := (Pic{Digits: 19}).UnpackBinaryAs(make([]byte, 8), BinaryFormat{}); err == nil {
		t.Error("19 digits has no binary width")
	}
	// Chosen: under TRUNC(STD) a value beyond the picture is refused; under BIN it is read.
	if _, err := p.UnpackBinaryAs([]byte{0x30, 0x39}, BinaryFormat{}); !errors.Is(err, ErrFormat) {
		t.Errorf("12345 in PIC 9(4) under STD: %v", err)
	}
	if v, err := p.UnpackBinaryAs([]byte{0x30, 0x39}, BinaryFormat{Trunc: TruncBIN}); err != nil || v.Plain() != "12345" {
		t.Errorf("12345 under BIN: %v %v", v.Plain(), err)
	}
	if d, se := p.StoreBinaryAs(MustNum("1"), Truncation, BinaryFormat{Size: 3, Trunc: TruncBIN}); se || d.bin != 3 {
		t.Error("a 3-byte item exists under StoreBinaryAs")
	}
	if _, se := (Pic{Digits: 19}).StoreBinaryAs(MustNum("1"), Truncation, BinaryFormat{}); !se {
		t.Error("19 digits must be refused")
	}
	if _, se := p.StoreBinaryAs(GnuExtend.Div(MustNum("1"), MustNum("0")), Truncation, BinaryFormat{}); !se {
		t.Error("a zero divisor never stores")
	}
}

// SetBinaryAs: ON SIZE ERROR keeps the receiver; without it the wrapped value is
// stored (GnuCOBOL, Verified by the golden cases).
func TestSetBinary(t *testing.T) {
	f := BinaryFormat{Trunc: TruncBIN}
	p := Pic{Digits: 4}
	old, _ := p.StoreBinaryAs(MustNum("7"), Truncation, f)
	kept, se := old.SetBinaryAs(MustNum("70000"), Truncation, f, true)
	if !se || kept.Plain() != "7" {
		t.Errorf("ON SIZE ERROR: %s %v", kept.Plain(), se)
	}
	wrapped, se := old.SetBinaryAs(MustNum("70000"), Truncation, f, false)
	if !se || wrapped.Plain() != "4464" { // 70000 - 65536
		t.Errorf("no phrase: %s %v", wrapped.Plain(), se)
	}
	if b, err := wrapped.BinaryAs(f); err != nil || hexSpaced(b) != "11 70" {
		t.Errorf("wrapped image: %X %v", b, err)
	}
	s := Pic{Digits: 4, Signed: true}
	neg, se := s.StoreBinaryAs(MustNum("40000"), Truncation, f)
	if !se || neg.Plain() != "-25536" {
		t.Errorf("signed wrap: %s %v", neg.Plain(), se)
	}
	if v, se := old.SetBinaryAs(GnuExtend.Div(MustNum("1"), MustNum("0")), Truncation, f, false); !se || v.Plain() != "7" {
		t.Errorf("zero divisor: %s %v", v.Plain(), se)
	}
	if ab, _ := (Pic{Digits: 4}).StoreBinaryAs(MustNum("-5"), Truncation, f); ab.Plain() != "5" {
		t.Errorf("unsigned stores the absolute value, got %s", ab.Plain())
	}
	if _, se := p.StoreBinaryAs(MustNum("1.5"), Prohibited, f); !se {
		t.Error("Prohibited drops a digit")
	}
}

func TestBinaryRoundTripProperty(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 3000; i++ {
		p := Pic{Digits: 1 + r.Intn(18), Signed: r.Intn(2) == 0}
		p.Scale = r.Intn(p.Digits + 1)
		f := BinaryFormat{Rule: BinarySize(r.Intn(3)), Trunc: TruncMode(r.Intn(2)), Little: r.Intn(2) == 0}
		u := new(big.Int).Rand(r, pow10(p.Digits))
		if p.Signed && r.Intn(2) == 0 {
			u.Neg(u)
		}
		d, se := p.StoreBinaryAs(Num{u: u, scale: p.Scale}, Truncation, f)
		if se {
			t.Fatalf("%+v %v: unexpected size error", p, u)
		}
		b, err := d.BinaryAs(f)
		if err != nil {
			t.Fatal(err)
		}
		back, err := p.UnpackBinaryAs(b, f)
		if err != nil || back.Num().Cmp(d.Num()) != 0 {
			t.Fatalf("%+v %v f=%+v: %v %v", p, u, f, back.Plain(), err)
		}
	}
}

// ---- exponentiation ----

func TestPow(t *testing.T) {
	cases := []struct{ base, exp, want string }{
		{"2", "10", "1024"}, {"2", "-2", "0.25"}, {"-2", "3", "-8"}, {"-2", "2", "4"}, {"1.5", "2", "2.25"},
		{"2.5", "-1", "0.4"}, {"0.5", "3", "0.125"}, {"7", "0", "1"}, {"3", "40", "12157665459056928801"},
		{"4", "0.5", "2"}, {"9", "0.5", "3"}, {"0.25", "0.5", "0.5"}, {"100", "1.5", "1000"}, {"16", "0.25", "2"},
		{"16", "-0.25", "0.5"}, {"4", "-0.5", "0.5"}, {"16", "0.75", "8"}, {"0.04", "1.5", "0.008"}, {"8", "2.0", "64"},
		{"0", "2", "0"}, {"0", "0.5", "0"}, {"0", "-1", "0"}, {"-1", "1000001", "-1"}, {"1", "0.5", "1"},
		{"1.44", "0.5", "1.2"},
	}
	for _, c := range cases {
		got := GnuExtend.Pow(MustNum(c.base), MustNum(c.exp))
		if got.SizeError() || got.Cmp(MustNum(c.want)) != 0 {
			t.Errorf("%s ** %s = %+v, want %s", c.base, c.exp, got, c.want)
		}
	}
}

func TestPowFailures(t *testing.T) {
	ctx := GnuExtend
	if r := ctx.Pow(MustNum("0"), MustNum("0")); !r.SizeError() || r.Cmp(MustNum("1")) != 0 {
		t.Errorf("0 ** 0 is 1 with a size error, got %+v", r)
	}
	if r := ctx.Pow(MustNum("-8"), MustNum("0.5")); !r.SizeError() || r.Invalid() {
		t.Errorf("negative ** fraction is a size error, got %+v", r)
	}
	if r := ctx.Pow(MustNum("2"), MustNum("0.5")); !r.Invalid() || !r.SizeError() {
		t.Errorf("an irrational root is Invalid, got %+v", r)
	}
	if r := ctx.Pow(MustNum("2"), MustNum("0.3333")); !r.Invalid() {
		t.Errorf("2 ** 0.3333 is Invalid, got %+v", r)
	}
	for _, c := range []struct{ b, e string }{{"2", "110"}, {"10", "31"}, {"3", "70"}, {"2", "1000000000000"}, {"2", "-1000000000000"}, {"10", "40"}, {"7.5", "99999"}} {
		if r := ctx.Pow(MustNum(c.b), MustNum(c.e)); !r.SizeError() {
			t.Errorf("%s ** %s must be a size error, got %+v", c.b, c.e, r)
		}
	}
	if r := ctx.Pow(MustNum("-1"), MustNum("1000000000000001")); r.SizeError() || r.Cmp(MustNum("-1")) != 0 {
		t.Errorf("(-1) ** odd huge = -1, got %+v", r)
	}
	// 1/3 as an exact root of a rational: finite quotient truncated to the context.
	if r := ctx.Pow(MustNum("9"), MustNum("-0.5")); r.SizeError() || r.Cmp(MustNum("0.3333333333333333333333333333333")) != 0 {
		t.Errorf("9 ** -0.5 = %+v", r)
	}
	// the failure flags travel
	bad := GnuExtend.Div(MustNum("1"), MustNum("0"))
	if r := ctx.Pow(bad, MustNum("2")); !r.DivideByZero() {
		t.Error("a zero-divisor base must stay a zero divisor")
	}
	if r := ctx.Pow(MustNum("2"), bad); !r.DivideByZero() {
		t.Error("a zero-divisor exponent must stay a zero divisor")
	}
	if r := IBMExtend.Pow(MustNum("2"), MustNum("2")); !r.Invalid() {
		t.Error("an IBM context without Stmt is Invalid")
	}
}

// IBM family (Chosen): repeated multiplication under the statement's places, and
// 0 ** negative is a zero divisor.
func TestPowIBM(t *testing.T) {
	ctx := IBMExtend.Stmt(2)
	if r := ctx.Pow(MustNum("1.5"), MustNum("3")); r.SizeError() || r.Cmp(MustNum("3.375")) != 0 {
		t.Errorf("1.5 ** 3 = %+v", r)
	}
	if r := ctx.Pow(MustNum("2"), MustNum("-2")); r.SizeError() || r.Cmp(MustNum("0.25")) != 0 {
		t.Errorf("2 ** -2 = %+v", r)
	}
	if r := ctx.Pow(MustNum("0"), MustNum("-1")); !r.DivideByZero() {
		t.Errorf("0 ** -1 must be a zero divisor, got %+v", r)
	}
	if r := ctx.Pow(MustNum("0"), MustNum("0")); !r.SizeError() {
		t.Error("0 ** 0 raises the size error")
	}
	if r := ctx.Pow(MustNum("2"), MustNum("110")); !r.SizeError() {
		t.Errorf("2 ** 110 overflows 31 digits, got %+v", r)
	}
	if r := ctx.Pow(MustNum("2"), MustNum("5000")); !r.SizeError() {
		t.Error("more iterations than the guard allows is a size error")
	}
	if r := ctx.Pow(MustNum("4"), MustNum("0.5")); r.SizeError() || r.Cmp(MustNum("2")) != 0 {
		t.Errorf("4 ** 0.5 = %+v", r)
	}
	// every multiplication follows the truncation table: past 31 positions the
	// decimals are cut, so the IBM power falls below the exact one (Chosen)
	exact := GnuExtend.Pow(MustNum("1.1"), MustNum("30"))
	if r := IBMExtend.Stmt(1).Pow(MustNum("1.1"), MustNum("30")); r.SizeError() || r.Cmp(exact) >= 0 || r.Cmp(MustNum("17.4")) < 0 {
		t.Errorf("1.1 ** 30 under dmax 1 = %+v, exact %+v", r, exact)
	}
	if r := ILE.Stmt(2).Pow(MustNum("3"), MustNum("4")); r.SizeError() || r.Cmp(MustNum("81")) != 0 {
		t.Errorf("ILE 3 ** 4 = %+v", r)
	}
}

func TestExactRoot(t *testing.T) {
	for _, c := range []struct {
		v  int64
		q  int64
		ok bool
		r  int64
	}{{64, 3, true, 4}, {64, 2, true, 8}, {65, 2, false, 0}, {1, 1000, true, 1}, {2, 3, false, 0}, {1 << 40, 8, true, 32}, {10, 10, false, 0}, {5, 1, true, 5}} {
		r, ok := exactRoot(big.NewInt(c.v), c.q)
		if ok != c.ok || (ok && r.Int64() != c.r) {
			t.Errorf("root %d of %d: %v %v", c.q, c.v, r, ok)
		}
	}
}

// ---- intrinsic functions ----

func TestIntrinsicEdgeCases(t *testing.T) {
	if r := Integer(MustNum("-0.5")); r.Cmp(MustNum("-1")) != 0 {
		t.Errorf("INTEGER(-0.5) = %+v", r)
	}
	if r := IntegerPart(MustNum("-0.5")); r.Sign() != 0 {
		t.Errorf("INTEGER-PART(-0.5) = %+v", r)
	}
	if r := Sign(MustNum("-12.5")); r.Cmp(MustNum("-1")) != 0 {
		t.Errorf("SIGN = %+v", r)
	}
	if r := Abs(MustNum("-12.50")); r.Cmp(MustNum("12.5")) != 0 || r.scale != 2 {
		t.Errorf("ABS = %+v", r)
	}
	tbl := []struct{ a, b, mod, rem string }{
		{"-11", "5", "4", "-1"}, {"11", "-5", "-4", "1"}, {"11", "5", "1", "1"}, {"-11", "-5", "-1", "-1"},
		{"7.5", "2", "1.5", "1.5"}, {"-12.5", "3", "2.5", "-0.5"}, {"5", "5", "0", "0"}, {"0.3", "0.1", "0", "0"},
	}
	for _, c := range tbl {
		if m := Mod(MustNum(c.a), MustNum(c.b)); m.Cmp(MustNum(c.mod)) != 0 {
			t.Errorf("MOD(%s, %s) = %+v, want %s", c.a, c.b, m, c.mod)
		}
		if m := Rem(MustNum(c.a), MustNum(c.b)); m.Cmp(MustNum(c.rem)) != 0 {
			t.Errorf("REM(%s, %s) = %+v, want %s", c.a, c.b, m, c.rem)
		}
	}
	// Chosen: GnuCOBOL answers 0 for a zero divisor; here it is a flagged value.
	if m := Mod(MustNum("5"), MustNum("0")); !m.DivideByZero() {
		t.Error("MOD by zero must be a zero divisor")
	}
	if m := Rem(MustNum("5"), MustNum("0.00")); !m.DivideByZero() {
		t.Error("REM by zero must be a zero divisor")
	}
	if m := Mod(Num{scale: maxScaleAbs * 3}, MustNum("1")); m.Sign() != 0 && !m.DivideByZero() && !m.SizeError() {
		// absurd scales are refused rather than allocated
		t.Error("absurd scale accepted")
	}
	// ties pick the first; empty argument lists are Invalid or 0
	a := []Num{MustNum("3"), MustNum("3.0"), MustNum("1")}
	if OrdMax(a...).Cmp(FromInt64(1)) != 0 || OrdMin(a...).Cmp(FromInt64(3)) != 0 || OrdMax().Cmp(FromInt64(0)) != 0 || OrdMin().Cmp(FromInt64(0)) != 0 {
		t.Error("ORD-MAX / ORD-MIN")
	}
	if Max(a[0], a[1:]...).scale != 0 || Min(MustNum("1.0"), MustNum("1")).scale != 1 {
		t.Error("MAX and MIN must return the first of equal values")
	}
	for _, r := range []Num{GnuExtend.Sum(), GnuExtend.Range(), GnuExtend.Mean(), GnuExtend.Median()} {
		if !r.Invalid() {
			t.Error("no arguments must be Invalid")
		}
	}
	if r := GnuExtend.Median(MustNum("10"), MustNum("1"), MustNum("5"), MustNum("2")); r.Cmp(MustNum("3.5")) != 0 {
		t.Errorf("MEDIAN = %+v", r)
	}
	if r := GnuExtend.Median(MustNum("9"), MustNum("1"), MustNum("5")); r.Cmp(MustNum("5")) != 0 {
		t.Errorf("MEDIAN odd = %+v", r)
	}
	if r := GnuExtend.Mean(MustNum("1"), MustNum("1"), MustNum("2")); r.Cmp(MustNum("1.333333333333333333333333333333")) != 0 {
		t.Errorf("MEAN = %+v", r)
	}
	if r := (Ctx{Digits: 38}).Mean(MustNum("1"), MustNum("1"), MustNum("2")); numDigits(r.u) != 38 {
		t.Errorf("MEAN under 38 digits has %d digits", numDigits(r.u))
	}
	if r := IBMExtend.Stmt(2).Sum(MustNum("1.5"), MustNum("2.25")); r.Cmp(MustNum("3.75")) != 0 {
		t.Errorf("SUM under IBM = %+v", r)
	}
	if r := GnuExtend.Range(MustNum("5")); r.Sign() != 0 {
		t.Errorf("RANGE of one value = %+v", r)
	}
	// failures propagate
	bad := GnuExtend.Div(MustNum("1"), MustNum("0"))
	if !Integer(bad).DivideByZero() || !Sign(bad).SizeError() || !GnuExtend.Sum(MustNum("1"), bad).DivideByZero() {
		t.Error("flags must propagate through the functions")
	}
}

func TestNumvalDetails(t *testing.T) {
	good := []struct{ in, want string }{
		{" -12.50 ", "-12.50"}, {"12-", "-12"}, {"+ 12", "12"}, {".5", "0.5"}, {"5.", "5"}, {"5 CR ", "-5"}, {"7 DB", "-7"},
		{"12CR", "-12"}, {"12 DB", "-12"}, // GnuCOBOL 3.1.2 returns +12 here; the standard says negative
		{"0012", "12"}, {"- .5", "-0.5"}, {strings.Repeat("9", 38), strings.Repeat("9", 38)},
	}
	for _, c := range good {
		n, err := Numval(c.in)
		if err != nil || n.Cmp(MustNum(c.want)) != 0 {
			t.Errorf("Numval(%q) = %+v, %v; want %s", c.in, n, err, c.want)
		}
	}
	bad := map[string]int{"": 2, "  ": 3, "abc": 1, "1,000": 2, "1 2": 3, "--3": 2, "12.5.6": 5, "1e5": 2, "-": 2, "CR": 1, "12CRX": 5, "12 D B": 5, "12.5cr": 5, strings.Repeat("9", 39): 39, "5 5": 3}
	for in, pos := range bad {
		if got := TestNumval(in); got != pos {
			t.Errorf("TestNumval(%q) = %d, want %d", in, got, pos)
		}
		if n, err := Numval(in); err == nil || n.Sign() != 0 || !errors.Is(err, ErrFormat) {
			t.Errorf("Numval(%q) must fail with a zero value, got %+v %v", in, n, err)
		}
	}
	for _, c := range []struct{ in, cur, want string }{{"USD 1,234.50", "USD", "1234.50"}, {"-USD5", "USD", "-5"}, {"EUR5-", "EUR", "-5"}, {"$7", "", "7"}} {
		n, err := NumvalC(c.in, c.cur)
		if err != nil || n.Cmp(MustNum(c.want)) != 0 {
			t.Errorf("NumvalC(%q, %q) = %+v, %v", c.in, c.cur, n, err)
		}
	}
	if TestNumvalC("$$5", "") == 0 {
		t.Error("two currency strings are rejected here (Chosen)")
	}
	if TestNumvalC("1,2,3", "") != 0 || TestNumvalC(",5", "") != 1 {
		t.Error("commas follow a digit")
	}
	if n, _ := Numval("5."); n.scale != 0 {
		t.Errorf("scale of \"5.\" = %d", n.scale)
	}
	if n, _ := Numval("1.50"); n.scale != 2 {
		t.Errorf("scale of \"1.50\" = %d", n.scale)
	}
}

// ---- floating point ----

func TestHFPVectors(t *testing.T) {
	cases := []struct {
		f    FloatFormat
		hex  string
		want string
	}{
		{HFPShort, "41100000", "1"}, {HFPShort, "C276A000", "-118.625"}, {HFPShort, "42640000", "100"}, {HFPShort, "40800000", "0.5"},
		{HFPShort, "40100000", "0.0625"}, {HFPShort, "4019999A", "0.100000023841857910156250"}, {HFPShort, "00000000", "0"},
		{HFPShort, "80000000", "0"}, {HFPLong, "4110000000000000", "1"}, {HFPLong, "4019999999999999", "0.09999999999999999167332731531132594682276248931884765625"},
		{HFPShort, "4119999A", "1.6000003814697265625"}, {HFPShort, "41000001", "0.00000095367431640625"},
	}
	for _, c := range cases {
		n, err := DecodeFloat(hexToBytes(c.hex), c.f)
		want := MustNum(c.want)
		if (err != nil && !errors.Is(err, ErrSizeError)) || n.Cmp(want) != 0 {
			t.Errorf("%s: %+v %v, want %s", c.hex, n, err, c.want)
		}
	}
}

func TestIEEEDecodeMatchesBigFloat(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for i := 0; i < 2000; i++ {
		var raw []byte
		var f FloatFormat
		var want string
		if i%2 == 0 {
			bits := r.Uint64()
			if (bits>>52)&0x7FF == 0x7FF {
				bits &^= 1 << 52
			}
			raw = []byte{byte(bits >> 56), byte(bits >> 48), byte(bits >> 40), byte(bits >> 32), byte(bits >> 24), byte(bits >> 16), byte(bits >> 8), byte(bits)}
			f = IEEE64BE
			want = new(big.Float).SetFloat64(math.Float64frombits(bits)).Text('f', 1100)
		} else {
			bits := r.Uint32()
			if (bits>>23)&0xFF == 0xFF {
				bits &^= 1 << 23
			}
			raw = []byte{byte(bits >> 24), byte(bits >> 16), byte(bits >> 8), byte(bits)}
			f = IEEE32BE
			want = new(big.Float).SetFloat64(float64(math.Float32frombits(bits))).Text('f', 1100)
		}
		if strings.Contains(want, ".") {
			want = strings.TrimRight(strings.TrimRight(want, "0"), ".")
		}
		if want == "-0" {
			want = "0"
		}
		n, err := decodeExact(raw, f)
		if err != nil {
			t.Fatalf("%X: %v", raw, err)
		}
		if got := plain(n.unscaled(), n.scale); got != want {
			t.Fatalf("%X: got %s want %s", raw, got, want)
		}
		// round trip: the exact value encodes back to the same bytes
		back, err := EncodeFloat(n, f, Prohibited)
		if err != nil || hexSpaced(back) != hexSpaced(raw) && n.Sign() != 0 {
			t.Fatalf("%X: round trip %X %v", raw, back, err)
		}
	}
}

func TestHFPRoundTripProperty(t *testing.T) {
	r := rand.New(rand.NewSource(13))
	for i := 0; i < 2000; i++ {
		size := 4
		if i%2 == 1 {
			size = 8
		}
		raw := make([]byte, size)
		r.Read(raw)
		raw[1] |= 0x10 // normalized: the first fraction digit is not zero
		raw[1] &= 0xF0 | (raw[1] & 0x0F)
		if raw[1]>>4 == 0 {
			raw[1] = 0x10 | raw[1]&0x0F
		}
		f := HFPShort
		if size == 8 {
			f = HFPLong
		}
		n, err := decodeExact(raw, f)
		if err != nil {
			t.Fatal(err)
		}
		back, err := EncodeFloat(n, f, Prohibited)
		if err != nil || hexSpaced(back) != hexSpaced(raw) {
			t.Fatalf("%X: %X %v", raw, back, err)
		}
	}
}

func TestEncodeFloatModes(t *testing.T) {
	tenth := MustNum("0.1")
	for _, c := range []struct {
		mode Rounding
		want string
	}{{NearestEven, "3D CC CC CD"}, {Truncation, "3D CC CC CC"}, {AwayFromZero, "3D CC CC CD"}, {TowardLesser, "3D CC CC CC"}, {TowardGreater, "3D CC CC CD"}, {NearestAwayFromZero, "3D CC CC CD"}, {NearestTowardZero, "3D CC CC CD"}} {
		b, err := EncodeFloat(tenth, IEEE32BE, c.mode)
		if err != nil || hexSpaced(b) != c.want {
			t.Errorf("mode %d: %X %v, want %s", c.mode, b, err, c.want)
		}
	}
	b, _ := EncodeFloat(MustNum("-0.1"), IEEE32BE, TowardLesser)
	if hexSpaced(b) != "BD CC CC CD" {
		t.Errorf("-0.1 toward lesser: %X", b)
	}
	b, _ = EncodeFloat(MustNum("-0.1"), IEEE32BE, TowardGreater)
	if hexSpaced(b) != "BD CC CC CC" {
		t.Errorf("-0.1 toward greater: %X", b)
	}
	if _, err := EncodeFloat(tenth, IEEE32BE, Prohibited); !errors.Is(err, ErrSizeError) {
		t.Errorf("Prohibited on 0.1: %v", err)
	}
	if b, err := EncodeFloat(MustNum("0.5"), IEEE32BE, Prohibited); err != nil || hexSpaced(b) != "3F 00 00 00" {
		t.Errorf("0.5 is exact: %X %v", b, err)
	}
	// hexadecimal: 0.1 truncated is 40 19 99 99, rounded 40 19 99 9A
	if b, _ := EncodeFloat(tenth, HFPShort, Truncation); hexSpaced(b) != "40 19 99 99" {
		t.Errorf("HFP 0.1 truncated: %X", b)
	}
	if b, _ := EncodeFloat(tenth, HFPShort, NearestEven); hexSpaced(b) != "40 19 99 9A" {
		t.Errorf("HFP 0.1 nearest: %X", b)
	}
	if b, _ := EncodeFloat(MustNum("-118.625"), HFPShort, NearestEven); hexSpaced(b) != "C2 76 A0 00" {
		t.Errorf("HFP -118.625: %X", b)
	}
	if b, _ := EncodeFloat(MustNum("1"), IEEE64LE, NearestEven); hexSpaced(b) != "00 00 00 00 00 00 F0 3F" {
		t.Errorf("1.0 little-endian: %X", b)
	}
	if b, err := EncodeFloat(MustNum("0"), HFPLong, NearestEven); err != nil || hexSpaced(b) != "00 00 00 00 00 00 00 00" {
		t.Errorf("zero: %X %v", b, err)
	}
}

func TestEncodeFloatRanges(t *testing.T) {
	mk := func(digits string, scale int) Num {
		u, _ := new(big.Int).SetString(digits, 10)
		return Num{u: u, scale: scale}
	}
	big40 := mk("1", -40)
	for _, c := range []struct {
		n Num
		f FloatFormat
	}{{big40, IEEE32BE}, {mk("1", -77), HFPShort}, {mk("1", 81), HFPShort}} {
		if _, err := EncodeFloat(c.n, c.f, NearestEven); !errors.Is(err, ErrSizeError) {
			t.Errorf("format %d must reject the value: %v", c.f, err)
		}
	}
	if b, err := EncodeFloat(big40, IEEE64BE, NearestEven); err != nil || len(b) != 8 {
		t.Errorf("1e40 fits a double: %v", err)
	}
	// subnormals: 2^-149 is the least binary32; half of it is a tie
	least := mk("140129846432481707092372958328991613128026194187651577175706828388979108268586060148663818836212158203125", 149)
	if b, err := EncodeFloat(least, IEEE32BE, Prohibited); err != nil || hexSpaced(b) != "00 00 00 01" {
		t.Errorf("least subnormal: %X %v", b, err)
	}
	tiny := mk("7", 46)
	if b, _ := EncodeFloat(tiny, IEEE32BE, NearestEven); hexSpaced(b) != "00 00 00 00" {
		t.Errorf("below half the least subnormal rounds to zero: %X", b)
	}
	if b, _ := EncodeFloat(tiny, IEEE32BE, AwayFromZero); hexSpaced(b) != "00 00 00 01" {
		t.Errorf("away from zero keeps a subnormal: %X", b)
	}
	if b, _ := EncodeFloat(mk("-1", 46), IEEE32BE, Truncation); hexSpaced(b) != "80 00 00 00" {
		t.Errorf("negative underflow keeps the sign: %X", b)
	}
	// rounding up to the next binade
	if b, _ := EncodeFloat(MustNum("16777215.9"), IEEE32BE, NearestEven); hexSpaced(b) != "4B 80 00 00" {
		t.Errorf("rounding carries into the exponent: %X", b)
	}
	// flags and formats
	bad := GnuExtend.Div(MustNum("1"), MustNum("0"))
	if _, err := EncodeFloat(bad, IEEE32BE, NearestEven); err == nil {
		t.Error("a flagged Num must not encode")
	}
	if _, err := EncodeFloat(MustNum("1"), FloatFormat(99), NearestEven); err == nil {
		t.Error("unknown format")
	}
	if FloatFormat(99).Size() != 0 || HFPLong.Size() != 8 || IEEE32LE.Size() != 4 {
		t.Error("Size")
	}
}

func TestDecodeFloatLimits(t *testing.T) {
	// 0.00001 as binary32: 38 digit positions, over MaxDigits
	raw := hexToBytes("3727C5AC")
	n, err := DecodeFloat(raw, IEEE32BE)
	if !errors.Is(err, ErrSizeError) || !n.SizeError() {
		t.Fatalf("expected a size error, got %v", err)
	}
	if plain(n.unscaled(), n.scale) != "0.00000999999974737875163555145263671875" {
		t.Errorf("the exact value is kept: %s", plain(n.unscaled(), n.scale))
	}
	r, err := DecodeFloatRounded(raw, IEEE32BE, 10, NearestAwayFromZero)
	if err != nil || r.SizeError() || r.Cmp(MustNum("0.00001")) != 0 {
		t.Errorf("rounded: %+v %v", r, err)
	}
	if _, err := DecodeFloatRounded(raw, IEEE32BE, 10, Prohibited); !errors.Is(err, ErrSizeError) {
		t.Errorf("Prohibited drops digits: %v", err)
	}
	if _, err := DecodeFloatRounded(hexToBytes("7F7FFFFF"), IEEE32BE, 0, Truncation); !errors.Is(err, ErrSizeError) {
		t.Errorf("3.4e38 has 39 integer digits: %v", err)
	}
	if _, err := DecodeFloatRounded(raw, IEEE32BE, maxScaleAbs+1, Truncation); !errors.Is(err, ErrSizeError) {
		t.Errorf("absurd scale: %v", err)
	}
	for _, bad := range []string{"7F800000", "FF800000", "7FC00000"} {
		if _, err := DecodeFloat(hexToBytes(bad), IEEE32BE); !errors.Is(err, ErrFormat) {
			t.Errorf("%s has no decimal value: %v", bad, err)
		}
	}
	if _, err := DecodeFloat([]byte{1, 2, 3}, IEEE32BE); !errors.Is(err, ErrFormat) {
		t.Error("length")
	}
	if _, err := DecodeFloat(make([]byte, 4), FloatFormat(42)); !errors.Is(err, ErrFormat) {
		t.Error("format")
	}
	if n, err := DecodeFloat(hexToBytes("80000000"), IEEE32BE); err != nil || n.Sign() != 0 {
		t.Errorf("negative zero: %+v %v", n, err)
	}
	// little-endian is the same value, reversed
	a, _ := DecodeFloat(hexToBytes("3F000000"), IEEE32BE)
	b, _ := DecodeFloat(hexToBytes("0000003F"), IEEE32LE)
	if a.Cmp(b) != 0 || a.Cmp(MustNum("0.5")) != 0 {
		t.Error("endianness")
	}
	// the largest HFP long has 77 integer digits
	if _, err := DecodeFloat(hexToBytes("7FFFFFFFFFFFFFFF"), HFPLong); !errors.Is(err, ErrSizeError) {
		t.Error("HFP maximum is far over 31 digits")
	}
}

// ---- class tests and the invalid-nibble policy ----

func TestPackedPolicies(t *testing.T) {
	signed, unsigned := Pic{Digits: 3, Signed: true}, Pic{Digits: 3}
	// sign nibble: C D F A B E 0 5
	type row struct{ lenientS, strictS, lenientU, strictU Class }
	pos, neg, no := ClassPositive, ClassNegative, ClassNotNumeric
	want := map[byte]row{
		0xC: {pos, pos, pos, no},
		0xD: {neg, neg, no, no},
		0xF: {pos, no, pos, pos},
		0xA: {pos, no, no, no},
		0xB: {neg, no, no, no},
		0xE: {pos, no, no, no},
		0x0: {no, no, no, no},
		0x5: {no, no, no, no},
	}
	for nib, w := range want {
		img := []byte{0x01, 0x20 | nib}
		got := row{signed.ClassifyPackedAs(img, SignLenient), signed.ClassifyPackedAs(img, SignStrict), unsigned.ClassifyPackedAs(img, SignLenient), unsigned.ClassifyPackedAs(img, SignStrict)}
		if got != w {
			t.Errorf("sign nibble %X: got %v want %v", nib, got, w)
		}
	}
	if signed.ClassifyPackedAs([]byte{0x00, 0x0D}, SignStrict) != ClassZero {
		t.Error("negative zero is ZERO, not NEGATIVE")
	}
	if signed.ClassifyPackedAs([]byte{0xA1, 0x2C}, SignStrict) != ClassNotNumeric || signed.ClassifyPackedAs([]byte{0x01}, SignStrict) != ClassNotNumeric {
		t.Error("bad digit nibble or length")
	}
	if _, err := signed.UnpackPackedAs([]byte{0x12, 0x3A}, SignStrict); !errors.Is(err, ErrFormat) {
		t.Error("strict decode rejects A")
	}
	if d, err := signed.UnpackPacked([]byte{0x12, 0x3A}); err != nil || d.Plain() != "123" {
		t.Error("UnpackPacked keeps the lenient default")
	}
	c := ClassNegative
	if !c.Numeric() || !c.Negative() || c.Positive() || c.Zero() || ClassNotNumeric.Numeric() || ClassNotNumeric.Negative() || ClassNotNumeric.Zero() {
		t.Error("Class predicates")
	}
}

func TestZonedPolicies(t *testing.T) {
	signed := Pic{Digits: 3, Signed: true}
	e := ZonedFormat{Charset: EBCDIC}
	strict := ZonedFormat{Charset: EBCDIC, Policy: SignStrict}
	for _, c := range []struct {
		last         byte
		lenient, str Class
	}{{0xC3, ClassPositive, ClassPositive}, {0xD3, ClassNegative, ClassNegative}, {0xF3, ClassPositive, ClassNotNumeric}, {0xA3, ClassPositive, ClassNotNumeric}, {0xB3, ClassNegative, ClassNotNumeric}, {0xE3, ClassPositive, ClassNotNumeric}, {0x43, ClassNotNumeric, ClassNotNumeric}} {
		img := []byte{0xF1, 0xF2, c.last}
		if got := signed.ClassifyZonedAs(img, e); got != c.lenient {
			t.Errorf("EBCDIC lenient %02X: %v", c.last, got)
		}
		if got := signed.ClassifyZonedAs(img, strict); got != c.str {
			t.Errorf("EBCDIC strict %02X: %v", c.last, got)
		}
	}
	// ASCII has no ambiguous zones: both policies agree (Verified)
	a, as := ZonedFormat{Charset: ASCII}, ZonedFormat{Charset: ASCII, Policy: SignStrict}
	for _, last := range []byte{'3', 's', 'C', '{', 0x00} {
		img := []byte{'1', '2', last}
		if signed.ClassifyZonedAs(img, a) != signed.ClassifyZonedAs(img, as) {
			t.Errorf("ASCII policies disagree on %q", last)
		}
	}
	if (Pic{Digits: 3}).ClassifyZonedAs([]byte{'1', '2', 's'}, a) != ClassNotNumeric {
		t.Error("an unsigned item has no overpunch")
	}
}

// EncodeFloat against an independent oracle: math/big's decimal parser rounding
// to a 24 or 53 bit mantissa under the equivalent mode (test code only).
func TestEncodeFloatMatchesBigFloat(t *testing.T) {
	modes := []struct {
		m  Rounding
		bm big.RoundingMode
	}{
		{NearestEven, big.ToNearestEven}, {NearestAwayFromZero, big.ToNearestAway}, {Truncation, big.ToZero},
		{AwayFromZero, big.AwayFromZero}, {TowardLesser, big.ToNegativeInf}, {TowardGreater, big.ToPositiveInf},
	}
	r := rand.New(rand.NewSource(17))
	for i := 0; i < 3000; i++ {
		text := ""
		if r.Intn(2) == 0 {
			text = "-"
		}
		for j, n := 0, 1+r.Intn(12); j < n; j++ {
			text += string(rune('0' + r.Intn(10)))
		}
		if r.Intn(4) != 0 {
			text += "."
			for j, n := 0, 1+r.Intn(15); j < n; j++ {
				text += string(rune('0' + r.Intn(10)))
			}
		}
		for _, md := range modes {
			// binary32
			f32, _, err := big.ParseFloat(text, 10, 24, md.bm)
			if err != nil {
				t.Fatal(err)
			}
			v32, _ := f32.Float32()
			want32 := math.Float32bits(v32)
			got, err := EncodeFloat(MustNum(text), IEEE32BE, md.m)
			if err != nil {
				t.Fatalf("%s: %v", text, err)
			}
			if g := uint32(got[0])<<24 | uint32(got[1])<<16 | uint32(got[2])<<8 | uint32(got[3]); g != want32 && !(v32 == 0 && g&0x7FFFFFFF == 0) {
				t.Fatalf("binary32 %s mode %d: got %08X want %08X", text, md.m, g, want32)
			}
			// binary64
			f64, _, err := big.ParseFloat(text, 10, 53, md.bm)
			if err != nil {
				t.Fatal(err)
			}
			v64, _ := f64.Float64()
			got, err = EncodeFloat(MustNum(text), IEEE64LE, md.m)
			if err != nil {
				t.Fatalf("%s: %v", text, err)
			}
			if g := hexSpaced(got); g != hexSpaced(le64(math.Float64bits(v64))) && !(v64 == 0) {
				t.Fatalf("binary64 %s mode %d: got %s", text, md.m, g)
			}
		}
	}
}

func le64(v uint64) []byte {
	out := make([]byte, 8)
	for i := range out {
		out[i] = byte(v >> (8 * uint(i)))
	}
	return out
}
