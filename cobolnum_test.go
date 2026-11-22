package cobolnum

import (
	"bytes"
	"math/rand"
	"strings"
	"testing"
)

func store(t *testing.T, p Pic, lit string, m Rounding) (Dec, bool) {
	t.Helper()
	return p.Store(MustNum(lit), m)
}

func TestStoreRoundingTable(t *testing.T) {
	p := Pic{Digits: 5, Scale: 1, Signed: true}
	cases := []struct {
		in   string
		mode Rounding
		want string
	}{
		{"1.25", Truncation, "1.2"},
		{"1.25", NearestAwayFromZero, "1.3"},
		{"-1.25", NearestAwayFromZero, "-1.3"},
		{"1.25", NearestEven, "1.2"},
		{"1.35", NearestEven, "1.4"},
		{"1.25", NearestTowardZero, "1.2"},
		{"-1.25", NearestTowardZero, "-1.2"},
		{"1.26", NearestTowardZero, "1.3"},
		{"1.21", AwayFromZero, "1.3"},
		{"-1.21", AwayFromZero, "-1.3"},
		{"1.29", TowardGreater, "1.3"},
		{"-1.29", TowardGreater, "-1.2"},
		{"1.21", TowardLesser, "1.2"},
		{"-1.21", TowardLesser, "-1.3"},
		{"-1.29", Truncation, "-1.2"},
		{"1.20", AwayFromZero, "1.2"}, // exact: no change
		{"7", Truncation, "7.0"},      // scale widened
	}
	for _, c := range cases {
		got, se := store(t, p, c.in, c.mode)
		if se || got.Plain() != c.want {
			t.Errorf("%s mode %d: got %s se=%v, want %s", c.in, c.mode, got.Plain(), se, c.want)
		}
	}
}

func TestStoreHighOrderTruncationAndSizeError(t *testing.T) {
	p := Pic{Digits: 3, Scale: 0, Signed: true}
	if d, se := store(t, p, "-12345", Truncation); !se || d.Plain() != "-345" {
		t.Fatalf("got %s %v", d.Plain(), se)
	}
	// ROUNDED can itself overflow: 999.5 -> 1000.
	if _, se := store(t, p, "999.5", Rounded); !se {
		t.Fatal("rounding overflow must be a size error")
	}
	// ON SIZE ERROR keeps the receiving value.
	old, _ := store(t, p, "7", Truncation)
	got, se := old.Set(MustNum("5000"), Truncation, true)
	if !se || got.Plain() != "7" {
		t.Fatalf("ON SIZE ERROR must keep old value, got %s", got.Plain())
	}
	got, _ = old.Set(MustNum("5000"), Truncation, false)
	if got.Plain() != "0" { // 5000 -> low-order 3 digits = 000
		t.Fatalf("no clause: truncated store, got %s", got.Plain())
	}
}

func TestUnsignedStoresAbsoluteValueAndNoNegativeZero(t *testing.T) {
	u := Pic{Digits: 3, Scale: 2}
	if d, _ := store(t, u, "-5.5", Truncation); d.Plain() != "5.50" {
		t.Fatal(d.Plain())
	}
	s := Pic{Digits: 3, Scale: 2, Signed: true}
	d, _ := store(t, s, "-0.001", Truncation)
	if d.Plain() != "0.00" || d.Cmp(s.Zero()) != 0 {
		t.Fatalf("negative zero must normalise: %s", d.Plain())
	}
}

func TestPrescaledPictures(t *testing.T) {
	// PIC 9(3)PP: value 12300 stored as digits 123, scale -2.
	p := Pic{Digits: 3, Scale: -2}
	d, se := store(t, p, "12345", Truncation)
	if se || d.Plain() != "12300" {
		t.Fatalf("got %s %v", d.Plain(), se)
	}
	// PIC VPP9: .0019 -> scale 4, 1 digit... digits=1.
	q := Pic{Digits: 1, Scale: 3}
	if d, se := store(t, q, "0.009", Truncation); se || d.Plain() != "0.009" {
		t.Fatalf("got %s %v", d.Plain(), se)
	}
}

func TestIntermediatePrecision(t *testing.T) {
	// 1/3*3: the quotient is truncated, never rounded, so the result is 0.99...9.
	q := GnuExtend.Div(MustNum("1"), MustNum("3"))
	if numDigits(q.unscaled()) != 31 {
		t.Fatalf("quotient keeps 31 digits, got %d", numDigits(q.unscaled()))
	}
	r := GnuExtend.Mul(q, MustNum("3"))
	pic22 := Pic{Digits: 2, Scale: 2}
	if d, _ := pic22.Store(r, Truncation); d.Plain() != "0.99" {
		t.Fatalf("1/3*3 = %s", d.Plain())
	}
	// COMPAT keeps 30 digits.
	if c := GnuCompat.Div(MustNum("1"), MustNum("3")); numDigits(c.unscaled()) != 30 {
		t.Fatalf("compat digits %d", numDigits(c.unscaled()))
	}
	// Low-order digits of an over-long product are dropped (truncated, not rounded).
	a := MustNum("1.99999999999999999999999999999") // 29 fraction digits
	if p := GnuExtend.Mul(a, MustNum("9")); p.SizeError() || numDigits(p.unscaled()) > 31 {
		t.Fatalf("limit not applied: %v", p)
	}
	// Integer part beyond 31 digits is a size error.
	big31 := MustNum(strings.Repeat("9", 31))
	if !GnuExtend.Add(big31, MustNum("1")).SizeError() {
		t.Fatal("32-digit integer result must flag size error")
	}
	// The flag is sticky through the whole expression.
	if !GnuExtend.Add(GnuExtend.Div(MustNum("1"), MustNum("0")), MustNum("1")).SizeError() {
		t.Fatal("size error must propagate")
	}
}

func TestDivideByZeroIsSizeError(t *testing.T) {
	p := Pic{Digits: 5, Scale: 2, Signed: true}
	if _, se := p.Store(GnuExtend.Div(MustNum("5"), MustNum("0")), Truncation); !se {
		t.Fatal("zero divisor must be a size error")
	}
	if _, _, se := Divide(MustNum("5"), MustNum("0"), p); !se {
		t.Fatal("DIVIDE REMAINDER by zero must be a size error")
	}
}

func TestDivideRemainder(t *testing.T) {
	q := Pic{Digits: 3, Signed: true}
	got, rem, se := Divide(MustNum("100"), MustNum("7"), q)
	if se || got.Plain() != "14" || rem.Cmp(MustNum("2")) != 0 {
		t.Fatalf("100/7 -> %s r %v", got.Plain(), rem)
	}
	got, rem, _ = Divide(MustNum("-100"), MustNum("7"), q)
	if got.Plain() != "-14" || rem.Cmp(MustNum("-2")) != 0 {
		t.Fatalf("-100/7 -> %s r %v", got.Plain(), rem)
	}
}

func TestComparisonIsNumeric(t *testing.T) {
	if MustNum("1.50").Cmp(MustNum("1.5")) != 0 || MustNum("-0.0").Cmp(MustNum("0")) != 0 {
		t.Fatal("comparison must ignore scale")
	}
	if MustNum("10").Cmp(MustNum("9.99")) <= 0 {
		t.Fatal("10 > 9.99 numerically, not as text")
	}
}

func TestPackedIBMImages(t *testing.T) {
	// IBM: PIC S9(5)V99 COMP-3 holding -12345.67 is X'1234567D' (IBM LRM, packed decimal).
	p := Pic{Digits: 7, Scale: 2, Signed: true}
	d, _ := store(t, p, "-12345.67", Truncation)
	if got := d.Packed(); !bytes.Equal(got, []byte{0x12, 0x34, 0x56, 0x7D}) {
		t.Fatalf("% X", got)
	}
	// Even digit count gets a leading zero nibble: PIC 9(4) COMP-3 123 -> 00 12 3F.
	u := Pic{Digits: 4}
	d, _ = store(t, u, "123", Truncation)
	if got := d.Packed(); !bytes.Equal(got, []byte{0x00, 0x12, 0x3F}) {
		t.Fatalf("% X", got)
	}
	// Alternate sign nibbles are accepted on decode.
	for _, sgn := range []byte{0xA, 0xC, 0xE, 0xF} {
		if v, err := p.UnpackPacked([]byte{0x12, 0x34, 0x56, 0x70 | sgn}); err != nil || v.Plain() != "12345.67" {
			t.Fatalf("sign %X: %v %v", sgn, v.Plain(), err)
		}
	}
	for _, bad := range [][]byte{{0x12, 0x34, 0x56}, {0x1A, 0x34, 0x56, 0x7C}, {0x12, 0x34, 0x56, 0x70}, {0x12, 0x34, 0x56, 0x7D, 0}} {
		if _, err := p.UnpackPacked(bad); err == nil {
			t.Fatalf("% X must be rejected", bad)
		}
	}
	if _, err := (Pic{Digits: 4}).UnpackPacked([]byte{0x00, 0x12, 0x3D}); err == nil {
		t.Fatal("negative sign on unsigned item must be rejected")
	}
}

func TestZonedImages(t *testing.T) {
	p := Pic{Digits: 3, Signed: true}
	neg, _ := store(t, p, "-123", Truncation)
	pos, _ := store(t, p, "123", Truncation)
	if got := neg.Zoned(EBCDIC); !bytes.Equal(got, []byte{0xF1, 0xF2, 0xD3}) {
		t.Fatalf("% X", got)
	}
	if got := pos.Zoned(EBCDIC); !bytes.Equal(got, []byte{0xF1, 0xF2, 0xC3}) {
		t.Fatalf("% X", got)
	}
	if got := neg.Zoned(ASCII); string(got) != "12s" { // GnuCOBOL-verified overpunch
		t.Fatalf("%q", got)
	}
	if got := pos.Zoned(ASCII); string(got) != "123" {
		t.Fatalf("%q", got)
	}
	if _, err := p.UnpackZoned([]byte{0xF1, 0xC2, 0xD3}, EBCDIC); err == nil {
		t.Fatal("sign in a non-last zone must be rejected")
	}
	if _, err := p.UnpackZoned([]byte("1a3"), ASCII); err == nil {
		t.Fatal("garbage must be rejected")
	}
}

func TestCodecRoundTripProperty(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		p := Pic{Digits: 1 + r.Intn(MaxDigits), Signed: r.Intn(2) == 0}
		p.Scale = r.Intn(p.Digits + 1)
		var b strings.Builder
		if r.Intn(2) == 0 {
			b.WriteByte('-')
		}
		for j := 0; j < p.Digits; j++ {
			b.WriteByte(byte('0' + r.Intn(10)))
		}
		d, _ := p.Store(Num{u: MustNum(b.String()).u, scale: p.Scale}, Truncation)
		pk, err := p.UnpackPacked(d.Packed())
		if err != nil || pk.Cmp(d) != 0 {
			t.Fatalf("packed %v: %v", p, err)
		}
		for _, cs := range []Charset{EBCDIC, ASCII} {
			z, err := p.UnpackZoned(d.Zoned(cs), cs)
			if err != nil || z.Cmp(d) != 0 {
				t.Fatalf("zoned %v cs=%d: %v", p, cs, err)
			}
		}
		pt, _, err := p.ParseDec(d.Plain(), Truncation)
		if err != nil || pt.Cmp(d) != 0 {
			t.Fatalf("plain %q: %v", d.Plain(), err)
		}
	}
}

func TestParseNumRejectsNonDecimalText(t *testing.T) {
	for _, s := range []string{"", "+", ".", "1e5", "1.2.3", "0x10", "1,5", " 1", "NaN", "Inf", "--1", "1_0", strings.Repeat("9", 81)} {
		if _, err := ParseNum(s); err == nil {
			t.Errorf("%q must be rejected", s)
		}
	}
	for _, s := range []string{"0", "-0", "+7", "007", ".5", "5.", "-12.345"} {
		if _, err := ParseNum(s); err != nil {
			t.Errorf("%q must parse: %v", s, err)
		}
	}
}

func TestStoreBinaryAs(t *testing.T) {
	p := Pic{Digits: 4}
	// TRUNC(STD): PIC 9(4) COMP 12345 -> 2345 (GnuCOBOL-verified).
	if d, se := p.StoreBinaryAs(MustNum("12345"), Truncation, BinaryFormat{Size: 2, Trunc: TruncSTD}); d.Plain() != "2345" || !se {
		t.Fatalf("STD %s %v", d.Plain(), se)
	}
	// TRUNC(BIN): the halfword holds up to 65535.
	if d, se := p.StoreBinaryAs(MustNum("12345"), Truncation, BinaryFormat{Size: 2, Trunc: TruncBIN}); d.Plain() != "12345" || se {
		t.Fatalf("BIN %s %v", d.Plain(), se)
	}
	if _, se := p.StoreBinaryAs(MustNum("65536"), Truncation, BinaryFormat{Size: 2, Trunc: TruncBIN}); !se {
		t.Fatal("beyond the halfword must be a size error")
	}
	s := Pic{Digits: 4, Signed: true}
	if _, se := s.StoreBinaryAs(MustNum("-32768"), Truncation, BinaryFormat{Size: 2, Trunc: TruncBIN}); se {
		t.Fatal("-32768 fits a signed halfword")
	}
	if _, se := s.StoreBinaryAs(MustNum("32768"), Truncation, BinaryFormat{Size: 2, Trunc: TruncBIN}); !se {
		t.Fatal("32768 does not fit a signed halfword")
	}
}

func TestProhibitedRaisesOnLostDigits(t *testing.T) {
	p := Pic{Digits: 3, Scale: 1}
	if _, se := store(t, p, "1.25", Prohibited); !se {
		t.Fatal("PROHIBITED must flag dropped digits")
	}
	if _, se := store(t, p, "1.20", Prohibited); se {
		t.Fatal("exact value must not flag")
	}
}
