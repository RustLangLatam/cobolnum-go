package cobolnum_test

import (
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
func ExamplePic_StoreBinary() {
	pic := cobolnum.Pic{Digits: 4}
	v := cobolnum.MustNum("12345")

	std, se := pic.StoreBinary(v, cobolnum.Truncation, 2, cobolnum.TruncSTD)
	fmt.Println("TRUNC(STD):", std.Plain(), se)

	bin, se := pic.StoreBinary(v, cobolnum.Truncation, 2, cobolnum.TruncBIN)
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
