package cobolnum

import (
	"bytes"
	"math/big"
	"strings"
	"testing"
)

func TestInvalidPicNeverPanics(t *testing.T) {
	for _, p := range []Pic{{}, {Digits: -1}, {Digits: 32}, {Digits: 5, Scale: 1000}, {Digits: 5, Scale: -1000}} {
		if p.Validate() == nil {
			t.Errorf("%+v must be invalid", p)
		}
		if z := p.Zero(); z.Valid() || z.Plain() != "0" || z.Packed() != nil || z.Zoned(ASCII) != nil {
			t.Errorf("%+v: invalid Dec must be inert", p)
		}
		if d, se := p.Store(MustNum("1"), Truncation); d.Valid() || !se {
			t.Errorf("%+v: Store must refuse", p)
		}
		if _, se := p.StoreBinaryAs(MustNum("1"), Truncation, BinaryFormat{Size: 2, Trunc: TruncBIN}); !se {
			t.Errorf("%+v: StoreBinaryAs must refuse", p)
		}
		if _, _, err := p.ParseDec("1", Truncation); err == nil {
			t.Errorf("%+v: ParseDec must refuse", p)
		}
		if _, err := p.UnpackPacked([]byte{0x1C}); err == nil {
			t.Errorf("%+v: UnpackPacked must refuse", p)
		}
		if _, _, se := Divide(MustNum("1"), MustNum("1"), p); !se {
			t.Errorf("%+v: Divide must refuse", p)
		}
	}
	if _, se := (Pic{Digits: 4}).StoreBinaryAs(MustNum("1"), Truncation, BinaryFormat{Size: 9, Trunc: TruncBIN}); !se {
		t.Error("a 9-byte binary item does not exist")
	}
}

func TestBinaryBINKeepsTheDecInvariant(t *testing.T) {
	p := Pic{Digits: 4}
	d, se := p.StoreBinaryAs(MustNum("65535"), Truncation, BinaryFormat{Size: 2, Trunc: TruncBIN})
	if se || d.Plain() != "65535" || d.Pic().Digits != 5 {
		t.Fatalf("got %s digits=%d se=%v", d.Plain(), d.Pic().Digits, se)
	}
	if got := d.Packed(); len(got) != 3 { // 5 digits + sign: 3 bytes, no panic
		t.Fatalf("% X", got)
	}
	if d, se := (Pic{Digits: 18}).StoreBinaryAs(MustNum("18446744073709551615"), Truncation, BinaryFormat{Size: 8, Trunc: TruncBIN}); se || d.Pic().Digits != 20 {
		t.Fatalf("doubleword: %s %v", d.Plain(), se)
	}
}

// A zero-divisor result has no value: it never stores, and it is distinct from an
// overflow (which COBOL stores truncated).
func TestZeroDivisorNeverStores(t *testing.T) {
	p := Pic{Digits: 5, Scale: 2, Signed: true}
	old, _ := p.Store(MustNum("7.5"), Truncation)
	z := GnuExtend.Div(MustNum("5"), MustNum("0"))
	if !z.DivideByZero() || !z.SizeError() {
		t.Fatal("flags")
	}
	for _, on := range []bool{false, true} {
		got, se := old.Set(z, Rounded, on)
		if !se || got.Plain() != "7.50" {
			t.Fatalf("onSizeError=%v: receiver must be unchanged, got %s %v", on, got.Plain(), se)
		}
	}
	// The flag is sticky through any later operation.
	later := GnuExtend.Add(GnuExtend.Mul(z, MustNum("3")), MustNum("1"))
	if !later.DivideByZero() {
		t.Fatal("divZero must propagate")
	}
	if got, _ := old.Set(later, Truncation, false); got.Plain() != "7.50" {
		t.Fatal("propagated zero divisor stored")
	}
	if d, se := p.Store(z, Truncation); d.Valid() || !se {
		t.Fatal("Store must not fabricate a zero")
	}
	// An overflow is not a zero divisor and still stores truncated without the clause.
	over := MustNum("123456")
	if over.DivideByZero() {
		t.Fatal("flag leaked")
	}
	if got, se := old.Set(over, Truncation, false); !se || got.Plain() != "456.00" {
		t.Fatalf("overflow must store truncated: %s", got.Plain())
	}
}

func TestNegativeScaleLimitCountsIntegerDigits(t *testing.T) {
	// 12 * 10^30 has 32 integer digits: a size error, not a 2-digit number.
	n := Num{u: FromInt64(12).u, scale: -30}
	if !GnuExtend.Add(n, FromInt64(0)).SizeError() {
		t.Fatal("32 integer digits must overflow the 31-digit intermediate")
	}
	ok := Num{u: FromInt64(12).u, scale: -29} // 31 integer digits
	if r := GnuExtend.Add(ok, FromInt64(0)); r.SizeError() {
		t.Fatal("31 integer digits fit")
	}
	// Leading fraction zeros occupy positions: 40 fraction digits are cut to 31.
	tiny := MustNum("0." + strings.Repeat("0", 39) + "7")
	r := GnuExtend.Add(tiny, FromInt64(0))
	if _, total := positions(r); total > 31 {
		t.Fatalf("positions %d", total)
	}
}

func TestScaleGrowthIsBounded(t *testing.T) {
	x := MustNum("0." + strings.Repeat("0", 70) + "1")
	for i := 0; i < 80; i++ {
		x = GnuExtend.Mul(x, x)
		if x.SizeError() {
			return // bounded: flagged instead of allocating 10^huge
		}
	}
	t.Fatal("scale growth must end in a size error")
}

func TestRemainderIsExactBeyondThirtyOneDigits(t *testing.T) {
	q := Pic{Digits: 20, Scale: 8}
	a := MustNum("12345678901234567.12345678901234")
	b := MustNum("1234567.1234567890123")
	quo, rem, se := Divide(a, b, q)
	if se || rem.SizeError() {
		t.Fatal("unexpected size error")
	}
	// a - quo*b with plain integers: remainder must be exactly that and < b.
	prod := Num{u: quo.u, scale: q.Scale}
	exact := Num{u: new(big.Int).Mul(prod.u, b.u), scale: prod.scale + b.scale}
	x, y := align(a, exact)
	want := Num{u: new(big.Int).Sub(x, y), scale: maxScale(a, exact)}
	if rem.Cmp(want) != 0 {
		t.Fatalf("remainder %v != exact %v", rem, want)
	}
	if rem.Cmp(b) >= 0 || rem.Sign() < 0 {
		t.Fatalf("remainder out of range: %v", rem)
	}
}

func TestUnsignedPackedAcceptsOnlyFAndC(t *testing.T) {
	p := Pic{Digits: 3}
	for _, s := range []byte{0xF, 0xC} {
		if d, err := p.UnpackPacked([]byte{0x12, 0x30 | s}); err != nil || d.Plain() != "123" {
			t.Fatalf("sign %X: %v", s, err)
		}
	}
	for _, s := range []byte{0xA, 0xE, 0xB, 0xD, 0x0, 0x5} {
		if _, err := p.UnpackPacked([]byte{0x12, 0x30 | s}); err == nil {
			t.Fatalf("sign %X must be rejected on an unsigned item", s)
		}
	}
}

func TestZonedFormats(t *testing.T) {
	p := Pic{Digits: 3, Signed: true}
	neg, _ := p.Store(MustNum("-120"), Truncation)
	pos, _ := p.Store(MustNum("105"), Truncation)
	cases := []struct {
		name string
		f    ZonedFormat
		d    Dec
		want []byte
	}{
		{"translated neg zero", ZonedFormat{Charset: ASCIITranslated}, neg, []byte("12}")},
		{"translated pos 5", ZonedFormat{Charset: ASCIITranslated}, pos, []byte("10E")},
		{"translated leading", ZonedFormat{Charset: ASCIITranslated, Sign: SignLeading}, neg, []byte("J20")},
		{"ascii separate trailing", ZonedFormat{Charset: ASCII, Separate: true}, neg, []byte("120-")},
		{"ascii separate leading", ZonedFormat{Charset: ASCII, Separate: true, Sign: SignLeading}, pos, []byte("+105")},
		{"ebcdic separate", ZonedFormat{Charset: EBCDIC, Separate: true}, neg, []byte{0xF1, 0xF2, 0xF0, 0x60}},
		{"ebcdic leading", ZonedFormat{Charset: EBCDIC, Sign: SignLeading}, neg, []byte{0xD1, 0xF2, 0xF0}},
	}
	for _, c := range cases {
		got := c.d.ZonedAs(c.f)
		if !bytes.Equal(got, c.want) {
			t.Errorf("%s: encode % X, want % X", c.name, got, c.want)
			continue
		}
		back, err := p.UnpackZonedAs(got, c.f)
		if err != nil || back.Cmp(c.d) != 0 {
			t.Errorf("%s: decode %v %v", c.name, back.Plain(), err)
		}
	}
}

func TestZonedStrictByDefaultLenientOnRequest(t *testing.T) {
	p := Pic{Digits: 4}
	if _, err := p.UnpackZoned([]byte("  12"), ASCII); err == nil {
		t.Fatal("leading spaces must be an error by default")
	}
	d, err := p.UnpackZonedAs([]byte("  12"), ZonedFormat{Charset: ASCII, Lenient: true})
	if err != nil || d.Plain() != "12" {
		t.Fatalf("lenient: %v %v", d.Plain(), err)
	}
	for _, bad := range []string{"1 2 ", "12  ", "1 23"} {
		if _, err := p.UnpackZonedAs([]byte(bad), ZonedFormat{Charset: ASCII, Lenient: true}); err == nil {
			t.Fatalf("%q: only LEADING blanks may be lenient", bad)
		}
	}
	if _, err := p.UnpackZonedAs([]byte{0x40, 0x40, 0xF1, 0xF2}, ZonedFormat{Charset: EBCDIC, Lenient: true}); err != nil {
		t.Fatalf("EBCDIC blanks: %v", err)
	}
	s := Pic{Digits: 3, Signed: true}
	if _, err := s.UnpackZonedAs([]byte("12 "), ZonedFormat{Charset: ASCII, Lenient: true}); err == nil {
		t.Fatal("a blank sign digit is never accepted")
	}
	if _, err := s.UnpackZonedAs([]byte("12z"), ZonedFormat{Charset: ASCII}); err == nil {
		t.Fatal("z is not an overpunch")
	}
	if _, err := s.UnpackZonedAs([]byte("123*"), ZonedFormat{Charset: ASCII, Separate: true}); err == nil {
		t.Fatal("bad separate sign byte")
	}
}

func BenchmarkExtendMulAdd(b *testing.B) {
	x, y, z := MustNum("12345.6789"), MustNum("-987.654321"), MustNum("0.5")
	for i := 0; i < b.N; i++ {
		_ = GnuExtend.Add(GnuExtend.Mul(x, y), z)
	}
}
