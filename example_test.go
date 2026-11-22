package cobolnum_test

import (
	"errors"
	"fmt"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

// COMPUTE TOTAL ROUNDED = PRICE * QTY, with TOTAL PIC S9(7)V99.
func Example() {
	price := cobolnum.Pic{Digits: 7, Scale: 3, Signed: true}
	qty := cobolnum.Pic{Digits: 5, Scale: 0}
	total := cobolnum.Pic{Digits: 9, Scale: 2, Signed: true}.Zero()

	p, _, _ := price.ParseDec("19.995", cobolnum.Truncation)
	q, _, _ := qty.ParseDec("3", cobolnum.Truncation)

	total, sizeErr := total.Set(cobolnum.GnuExtend.Mul(p.Num(), q.Num()), cobolnum.Rounded, false)
	fmt.Println(total.Plain(), sizeErr)
	// Output: 59.99 false
}

// The ROUNDED MODE phrase applied to the same value, stored in PIC S9.
func ExampleRounding() {
	pic := cobolnum.Pic{Digits: 1, Signed: true}
	modes := []struct {
		name string
		mode cobolnum.Rounding
	}{
		{"TRUNCATION", cobolnum.Truncation},
		{"NEAREST-AWAY-FROM-ZERO", cobolnum.NearestAwayFromZero},
		{"NEAREST-EVEN", cobolnum.NearestEven},
		{"NEAREST-TOWARD-ZERO", cobolnum.NearestTowardZero},
		{"AWAY-FROM-ZERO", cobolnum.AwayFromZero},
		{"TOWARD-GREATER", cobolnum.TowardGreater},
		{"TOWARD-LESSER", cobolnum.TowardLesser},
	}
	for _, m := range modes {
		pos, _ := pic.Store(cobolnum.MustNum("2.5"), m.mode)
		neg, _ := pic.Store(cobolnum.MustNum("-2.5"), m.mode)
		fmt.Printf("%-22s %2s %2s\n", m.name, pos.Plain(), neg.Plain())
	}
	_, sizeErr := pic.Store(cobolnum.MustNum("2.5"), cobolnum.Prohibited)
	fmt.Println("PROHIBITED size error:", sizeErr)
	// Output:
	// TRUNCATION              2 -2
	// NEAREST-AWAY-FROM-ZERO  3 -3
	// NEAREST-EVEN            2 -2
	// NEAREST-TOWARD-ZERO     2 -2
	// AWAY-FROM-ZERO          3 -3
	// TOWARD-GREATER          3 -2
	// TOWARD-LESSER           2 -3
	// PROHIBITED size error: true
}

// A store that loses high-order digits, with and without ON SIZE ERROR.
func ExampleDec_Set() {
	recv, _ := cobolnum.Pic{Digits: 3}.Store(cobolnum.FromInt64(7), cobolnum.Truncation)
	sum := cobolnum.GnuExtend.Add(cobolnum.FromInt64(995), cobolnum.FromInt64(10))

	without, se := recv.Set(sum, cobolnum.Truncation, false)
	fmt.Println("without ON SIZE ERROR:", without.Plain(), se)

	with, se := recv.Set(sum, cobolnum.Truncation, true)
	fmt.Println("with ON SIZE ERROR:", with.Plain(), se)
	// Output:
	// without ON SIZE ERROR: 5 true
	// with ON SIZE ERROR: 7 true
}

// A zero divisor never stores, with or without ON SIZE ERROR, and the flag
// survives every later operation of the expression.
func ExampleCtx_Div_zeroDivisor() {
	recv, _ := cobolnum.Pic{Digits: 5, Scale: 2}.Store(cobolnum.MustNum("12.50"), cobolnum.Truncation)
	q := cobolnum.GnuExtend.Div(cobolnum.FromInt64(1), cobolnum.FromInt64(0))
	expr := cobolnum.GnuExtend.Add(q, cobolnum.FromInt64(1))

	got, se := recv.Set(expr, cobolnum.Truncation, false)
	fmt.Println(got.Plain(), se, expr.DivideByZero())
	// Output: 12.50 true true
}

// COMPUTE X ROUNDED = A / B * C under GnuCOBOL and under IBM Enterprise COBOL.
// IBM truncates the inner quotient to dmax decimal places before the
// multiplication; GnuCOBOL keeps far more digits.
func ExampleDmax() {
	a, _, _ := cobolnum.Pic{Digits: 4, Scale: 3}.ParseDec("0.040", cobolnum.Truncation)
	b, _, _ := cobolnum.Pic{Digits: 4, Scale: 1, Signed: true}.ParseDec("-27.6", cobolnum.Truncation)
	c, _, _ := cobolnum.Pic{Digits: 8, Scale: 4, Signed: true}.ParseDec("-918.2705", cobolnum.Truncation)
	x := cobolnum.Pic{Digits: 9, Scale: 2, Signed: true}

	// dmax: receivers and every operand except the divisor b.
	dmax := cobolnum.Dmax([]cobolnum.Pic{x}, true, a.Num(), c.Num())
	ibm := cobolnum.IBMExtend.Stmt(dmax)
	gnu := cobolnum.GnuExtend

	ibmX, _ := x.Store(ibm.Mul(ibm.Div(a.Num(), b.Num()), c.Num()), cobolnum.Rounded)
	gnuX, _ := x.Store(gnu.Mul(gnu.Div(a.Num(), b.Num()), c.Num()), cobolnum.Rounded)
	fmt.Println("dmax:", dmax)
	fmt.Println("IBM:", ibmX.Plain())
	fmt.Println("GnuCOBOL:", gnuX.Plain())
	// Output:
	// dmax: 4
	// IBM: 1.29
	// GnuCOBOL: 1.33
}

// An IBM-family context must go through Stmt. Without it every result is
// Invalid and never stores.
func ExampleCtx_Stmt() {
	recv := cobolnum.Pic{Digits: 5, Scale: 2}.Zero()
	bad := cobolnum.ILE.Add(cobolnum.FromInt64(1), cobolnum.FromInt64(2))
	_, se := recv.Set(bad, cobolnum.Truncation, false)
	fmt.Println("without Stmt:", bad.Invalid(), se)

	good := cobolnum.ILE.Stmt(2).Add(cobolnum.FromInt64(1), cobolnum.FromInt64(2))
	v, se := recv.Set(good, cobolnum.Truncation, false)
	fmt.Println("with Stmt:", v.Plain(), se)
	// Output:
	// without Stmt: true true
	// with Stmt: 3.00 false
}

// DIVIDE 7 INTO -100 GIVING Q REMAINDER R, with Q PIC S99.
func ExampleDivide() {
	q, rem, sizeErr := cobolnum.Divide(cobolnum.FromInt64(-100), cobolnum.FromInt64(7), cobolnum.Pic{Digits: 2, Signed: true})
	r, _ := cobolnum.Pic{Digits: 2, Signed: true}.Store(rem, cobolnum.Truncation)
	fmt.Println(q.Plain(), r.Plain(), sizeErr)
	// Output: -14 -2 false
}

// PIC S9(5)V99 COMP-3 holding -12345.67.
func ExampleDec_Packed() {
	pic := cobolnum.Pic{Digits: 7, Scale: 2, Signed: true}
	d, _, _ := pic.ParseDec("-12345.67", cobolnum.Truncation)
	fmt.Printf("% X\n", d.Packed())

	back, err := pic.UnpackPacked([]byte{0x12, 0x34, 0x56, 0x7D})
	fmt.Println(back.Plain(), err)
	// Output:
	// 12 34 56 7D
	// -12345.67 <nil>
}

// PIC S9(3) DISPLAY holding -123 in the supported zoned formats.
func ExampleDec_ZonedAs() {
	d, _, _ := cobolnum.Pic{Digits: 3, Signed: true}.ParseDec("-123", cobolnum.Truncation)
	fmt.Printf("EBCDIC:             % X\n", d.Zoned(cobolnum.EBCDIC))
	fmt.Printf("ASCII:              %s\n", d.Zoned(cobolnum.ASCII))
	fmt.Printf("ASCII translated:   %s\n", d.Zoned(cobolnum.ASCIITranslated))
	fmt.Printf("ASCII sep. leading: %s\n", d.ZonedAs(cobolnum.ZonedFormat{Charset: cobolnum.ASCII, Sign: cobolnum.SignLeading, Separate: true}))
	// Output:
	// EBCDIC:             F1 F2 D3
	// ASCII:              12s
	// ASCII translated:   12L
	// ASCII sep. leading: -123
}

// Leading blanks in a fixed-width numeric field decode as zeros only when
// Lenient is set.
func ExamplePic_UnpackZonedAs() {
	pic := cobolnum.Pic{Digits: 4}
	_, err := pic.UnpackZoned([]byte("  12"), cobolnum.ASCII)
	fmt.Println("strict:", err)

	d, err := pic.UnpackZonedAs([]byte("  12"), cobolnum.ZonedFormat{Charset: cobolnum.ASCII, Lenient: true})
	fmt.Println("lenient:", d.Plain(), err)
	// Output:
	// strict: cobolnum: malformed numeric: zoned byte 20
	// lenient: 12 <nil>
}

// PIC 9(4) COMP (a halfword) under TRUNC(STD) and TRUNC(BIN).
func ExamplePic_StoreBinaryAs_trunc() {
	pic := cobolnum.Pic{Digits: 4}
	v := cobolnum.MustNum("12345")

	std, se := pic.StoreBinaryAs(v, cobolnum.Truncation, cobolnum.BinaryFormat{})
	fmt.Println("TRUNC(STD):", std.Plain(), se)

	bin, se := pic.StoreBinaryAs(v, cobolnum.Truncation, cobolnum.BinaryFormat{Trunc: cobolnum.TruncBIN})
	fmt.Println("TRUNC(BIN):", bin.Plain(), se, bin.Pic().Digits)
	// Output:
	// TRUNC(STD): 2345 true
	// TRUNC(BIN): 12345 false 5
}

// ParseNum accepts plain decimal text only.
func ExampleParseNum() {
	for _, s := range []string{"-12.340", "1e5", "1,5"} {
		_, err := cobolnum.ParseNum(s)
		fmt.Println(s, err == nil)
	}
	// Output:
	// -12.340 true
	// 1e5 false
	// 1,5 false
}

// PIC 9(3)PP stores three digits and means the stored value times 100.
func ExampleParsePic() {
	pic, _ := cobolnum.ParsePic("9(3)PP")
	v, sizeErr := pic.Store(cobolnum.MustNum("4567"), cobolnum.Truncation)
	fmt.Println(pic.Digits, pic.Scale, v.Plain(), sizeErr, string(v.Zoned(cobolnum.ASCII)))
	// Output: 3 -2 4500 false 045
}

// MOVE 70000 TO a PIC 9(4) COMP-5 item: no ON SIZE ERROR phrase, so the value
// wraps at two bytes and the size-error condition is raised.
func ExamplePic_StoreBinaryAs() {
	pic := cobolnum.Pic{Digits: 4}
	comp5 := cobolnum.BinaryFormat{Trunc: cobolnum.TruncBIN, Little: true}
	v, sizeErr := pic.StoreBinaryAs(cobolnum.MustNum("70000"), cobolnum.Truncation, comp5)
	raw, _ := v.BinaryAs(comp5)
	fmt.Printf("%s %v % X\n", v.Plain(), sizeErr, raw)
	// Output: 4464 true 70 11
}

func ExampleDec_BinaryAs() {
	pic := cobolnum.Pic{Digits: 9, Scale: 2, Signed: true}
	v, _, _ := pic.ParseDec("-1234.56", cobolnum.Truncation)
	be, _ := v.BinaryAs(cobolnum.BinaryFormat{})
	fmt.Printf("% X\n", be)
	back, _ := pic.UnpackBinaryAs(be, cobolnum.BinaryFormat{})
	fmt.Println(back.Plain())
	// Output:
	// FF FE 1D C0
	// -1234.56
}

// COMPUTE X = 100 ** 1.5 has an exact result; 2 ** 0.5 does not and is Invalid.
func ExampleCtx_Pow() {
	ctx := cobolnum.GnuExtend
	fmt.Println(ctx.Pow(cobolnum.MustNum("2"), cobolnum.MustNum("-2")).Cmp(cobolnum.MustNum("0.25")) == 0)
	fmt.Println(ctx.Pow(cobolnum.MustNum("100"), cobolnum.MustNum("1.5")).Cmp(cobolnum.MustNum("1000")) == 0)
	fmt.Println(ctx.Pow(cobolnum.MustNum("2"), cobolnum.MustNum("0.5")).Invalid())
	// Output:
	// true
	// true
	// true
}

// FUNCTION MOD takes the sign of the divisor, FUNCTION REM the sign of the dividend.
func ExampleMod() {
	a, b := cobolnum.MustNum("-11"), cobolnum.MustNum("5")
	pic := cobolnum.Pic{Digits: 3, Signed: true}
	m, _ := pic.Store(cobolnum.Mod(a, b), cobolnum.Truncation)
	r, _ := pic.Store(cobolnum.Rem(a, b), cobolnum.Truncation)
	fmt.Println(m.Plain(), r.Plain())
	// Output: 4 -1
}

func ExampleCtx_Median() {
	ctx := cobolnum.GnuExtend
	m := ctx.Median(cobolnum.MustNum("1"), cobolnum.MustNum("2"), cobolnum.MustNum("3"), cobolnum.MustNum("10"))
	v, _ := cobolnum.Pic{Digits: 3, Scale: 1}.Store(m, cobolnum.Truncation)
	fmt.Println(v.Plain())
	// Output: 2.5
}

func ExampleNumval() {
	for _, s := range []string{" -12.50 ", "7 CR", "1 2"} {
		n, err := cobolnum.Numval(s)
		fmt.Println(n.Sign(), err != nil, cobolnum.TestNumval(s))
	}
	// Output:
	// -1 false 0
	// -1 false 0
	// 0 true 3
}

// Hexadecimal floating point 41 10 00 00 is 1.0; C2 76 A0 00 is -118.625.
func ExampleDecodeFloat() {
	n, _ := cobolnum.DecodeFloat([]byte{0xC2, 0x76, 0xA0, 0x00}, cobolnum.HFPShort)
	pic := cobolnum.Pic{Digits: 6, Scale: 3, Signed: true}
	v, _ := pic.Store(n, cobolnum.Truncation)
	fmt.Println(v.Plain())
	// Output: -118.625
}

// 0.00001 as binary32 has 38 digit positions: the exact value is kept and the
// size error is reported. Choose the rounding to store it.
func ExampleDecodeFloatRounded() {
	raw := []byte{0x37, 0x27, 0xC5, 0xAC}
	_, err := cobolnum.DecodeFloat(raw, cobolnum.IEEE32BE)
	fmt.Println(errors.Is(err, cobolnum.ErrSizeError))
	n, err := cobolnum.DecodeFloatRounded(raw, cobolnum.IEEE32BE, 10, cobolnum.Rounded)
	fmt.Println(err, n.Cmp(cobolnum.MustNum("0.00001")) == 0)
	// Output:
	// true
	// <nil> true
}

func ExampleEncodeFloat() {
	tenth := cobolnum.MustNum("0.1")
	nearest, _ := cobolnum.EncodeFloat(tenth, cobolnum.IEEE32BE, cobolnum.NearestEven)
	towardZero, _ := cobolnum.EncodeFloat(tenth, cobolnum.IEEE32BE, cobolnum.Truncation)
	_, err := cobolnum.EncodeFloat(tenth, cobolnum.IEEE32BE, cobolnum.Prohibited)
	fmt.Printf("% X | % X | %v\n", nearest, towardZero, errors.Is(err, cobolnum.ErrSizeError))
	// Output: 3D CC CC CD | 3D CC CC CC | true
}

// IS NUMERIC on a signed COMP-3 item: only the sign nibbles C and D pass under
// SignStrict; F is the unsigned sign.
func ExamplePic_ClassifyPackedAs() {
	pic := cobolnum.Pic{Digits: 3, Signed: true}
	for _, raw := range [][]byte{{0x12, 0x3C}, {0x12, 0x3D}, {0x12, 0x3F}, {0x00, 0x0D}} {
		c := pic.ClassifyPackedAs(raw, cobolnum.SignStrict)
		fmt.Println(c.Numeric(), c.Positive(), c.Negative(), c.Zero())
	}
	// Output:
	// true true false false
	// true false true false
	// false false false false
	// true false false true
}

// MAX, MIN and the other selection functions keep the failure of every argument,
// not only of the one they pick.
func ExampleMax_failureFlags() {
	overflow := cobolnum.GnuExtend.Pow(cobolnum.FromInt64(10), cobolnum.FromInt64(40))
	m := cobolnum.Max(cobolnum.FromInt64(5), overflow, cobolnum.FromInt64(9))
	fmt.Println(m.SizeError(), cobolnum.OrdMax(cobolnum.FromInt64(5), overflow).SizeError())
	// Output: true true
}

// A Ctx must carry digits: the zero Ctx is a programming error and every result
// under it is Invalid, never a silent size error.
func ExampleCtx_zero() {
	r := cobolnum.Ctx{}.Add(cobolnum.FromInt64(1), cobolnum.FromInt64(2))
	fmt.Println(r.Invalid(), r.SizeError(), r.DivideByZero())
	// Output: true true false
}

// An invalid Dec has no value: its Num is Invalid and Cmp orders it before every
// valid Dec instead of treating it as zero.
func ExampleDec_Cmp_invalid() {
	var none cobolnum.Dec
	zero := cobolnum.Pic{Digits: 3}.Zero()
	fmt.Println(none.Num().Invalid(), none.Cmp(zero), zero.Cmp(none), none.Cmp(none))
	// Output: true -1 1 0
}

// A base that equals 1 or -1 by value takes the shortcut however it is written.
func ExampleCtx_Pow_unitBase() {
	r := cobolnum.GnuExtend.Pow(cobolnum.MustNum("-1.00"), cobolnum.MustNum("100001"))
	fmt.Println(r.SizeError(), r.Cmp(cobolnum.FromInt64(-1)))
	// Output: false 0
}
