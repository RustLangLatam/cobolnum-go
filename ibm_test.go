package cobolnum

import "testing"

// Hand-derived IBM-mode table. Page numbers are IBM Enterprise COBOL for z/OS 6.4
// Programming Guide, SC27-8714-03 (Appendix A). Each case is labelled:
//   Documented: the expected value follows from the cited text alone.
//   Chosen: the text leaves a point open and the expected value depends on our choice.

func place(t *testing.T, n Num) (int, int) {
	t.Helper()
	i, d := n.places()
	return i, d
}

// Documented, p. 795 "Addition, subtraction, multiplication, and division".
func TestIBMPlacesPerOperation(t *testing.T) {
	ad, _, _ := Pic{Digits: 5, Scale: 2}.ParseDec("123.45", Truncation) // i=3 d=2
	bd, _, _ := Pic{Digits: 5, Scale: 1}.ParseDec("1234.5", Truncation) // i=4 d=1
	a, b := ad.Num(), bd.Num()
	c := IBMExtend.Stmt(0)
	for _, tc := range []struct {
		name string
		got  Num
		i, d int
	}{
		{"add: (i1 or i2)+1, d1 or d2", c.Add(a, b), 5, 2},
		{"sub: same as add", c.Sub(b, a), 5, 2},
		{"mul: i1+i2, d1+d2", c.Mul(a, b), 7, 3},
		// op1 is the divisor, op2 the dividend: i = i2+d1, d = max(d2-d1, dmax).
		{"div, dmax small: dividend b (4,1) divisor a (3,2): i=4+2, d=max(1-2,0)", c.Div(b, a), 6, 0},
		{"div, dmax large: d=max(-1,5)", IBMExtend.Stmt(5).Div(b, a), 6, 5},
	} {
		if i, d := place(t, tc.got); i != tc.i || d != tc.d {
			t.Errorf("%s: got (i=%d,d=%d), want (i=%d,d=%d)", tc.name, i, d, tc.i, tc.d)
		}
	}
}

// Documented, pp. 795-796: the three truncation rows, EXTEND (31) and COMPAT (30).
func TestIBMTruncationTable(t *testing.T) {
	for _, tc := range []struct {
		name         string
		c            Ctx
		i, d, dmax   int
		wantI, wantD int
	}{
		{"fits", IBMExtend, 20, 11, 0, 20, 11},
		{"fits exactly at 31", IBMExtend, 20, 11, 5, 20, 11},
		{"d <= dmax: limit-d integer, d decimal", IBMExtend, 25, 15, 15, 16, 15},
		{"d > dmax, i+dmax <= limit: i integer, limit-i decimal", IBMExtend, 25, 15, 5, 25, 6},
		{"d > dmax, i+dmax > limit: limit-dmax integer, dmax decimal", IBMExtend, 25, 15, 10, 21, 10},
		{"compat limit 30, d <= dmax", IBMCompat, 25, 15, 15, 15, 15},
		{"compat limit 30, d > dmax, i+dmax <= limit", IBMCompat, 25, 15, 5, 25, 5},
	} {
		ci, cd := tc.c.Stmt(tc.dmax).carry(tc.i, tc.d)
		if ci != tc.wantI || cd != tc.wantD {
			t.Errorf("%s: got (%d,%d), want (%d,%d)", tc.name, ci, cd, tc.wantI, tc.wantD)
		}
	}
}

// Documented, p. 797 "Truncated intermediate results": low-order digits are
// truncated (toward zero, never rounded) to the carried places.
func TestIBMInnerQuotientIsTruncatedTowardZero(t *testing.T) {
	// 1/3 with dmax 4: d = max(0-0, 4) = 4 -> 0.3333; -2/3 -> -0.6666 (not -0.6667).
	c := IBMExtend.Stmt(4)
	if got := c.Div(FromInt64(1), FromInt64(3)); got.Cmp(MustNum("0.3333")) != 0 {
		t.Fatalf("1/3 = %v", got)
	}
	if got := c.Div(FromInt64(-2), FromInt64(3)); got.Cmp(MustNum("-0.6666")) != 0 {
		t.Fatalf("-2/3 = %v", got)
	}
	// 1/3*3 = 0.9999 under IBM too (and 0.99..9 under GnuCOBOL).
	if got := c.Mul(c.Div(FromInt64(1), FromInt64(3)), FromInt64(3)); got.Cmp(MustNum("0.9999")) != 0 {
		t.Fatalf("1/3*3 = %v", got)
	}
}

// Documented (p. 794 dmax definition, p. 795 division row) + Chosen (ROUNDED guard).
// Golden case 596: COMPUTE X ROUNDED = A / B * C into S9(7)V99 with A=0.040 PIC 9V999,
// B=-27.6 PIC S99V9, C=-918.2705 PIC S9(4)V9(4).
//
//	dmax = max(receiver 2 (+1 guard = 3), A: 3, C: 4) = 4   (divisor B excluded)
//	A/B : i = i2+d1 = 1+1 = 2, d = max(d2-d1, dmax) = max(2, 4) = 4 -> 0.040/-27.6 = -0.00144927... -> -0.0014
//	*C  : i = 2+4, d = 4+4 -> -0.0014 * -918.2705 = 1.28557870 exactly
//	store ROUNDED to 2 places -> 1.29.   GnuCOBOL keeps the full quotient: 1.3309... -> 1.33.
func TestIBMCase596(t *testing.T) {
	a, _, _ := Pic{Digits: 4, Scale: 3}.ParseDec("0.040", Truncation)
	b, _, _ := Pic{Digits: 4, Scale: 1, Signed: true}.ParseDec("-27.6", Truncation)
	cc, _, _ := Pic{Digits: 8, Scale: 4, Signed: true}.ParseDec("-918.2705", Truncation)
	recv := Pic{Digits: 9, Scale: 2, Signed: true}
	dmax := Dmax([]Pic{recv}, true, a.Num(), cc.Num())
	if dmax != 4 {
		t.Fatalf("dmax = %d, want 4", dmax)
	}
	ibm := IBMExtend.Stmt(dmax)
	q := ibm.Div(a.Num(), b.Num())
	if q.Cmp(MustNum("-0.0014")) != 0 {
		t.Fatalf("inner quotient %v, want -0.0014", q)
	}
	res := ibm.Mul(q, cc.Num())
	if res.Cmp(MustNum("1.28557870")) != 0 {
		t.Fatalf("product %v", res)
	}
	got, se := recv.Store(res, Rounded)
	if se || got.Plain() != "1.29" {
		t.Fatalf("IBM: %s", got.Plain())
	}
	gnu := recv.Zero()
	gnu, _ = gnu.Set(GnuExtend.Mul(GnuExtend.Div(a.Num(), b.Num()), cc.Num()), Rounded, false)
	if gnu.Plain() != "1.33" {
		t.Fatalf("GnuCOBOL mode: %s", gnu.Plain())
	}
}

// Chosen: with ROUNDED the receiver counts one guard decimal in dmax. Without it a
// ROUNDED division could never round up: 2/3 into 9V99 would carry 2 places (0.66)
// and round to 0.66. Passing rounded=false to Dmax is the no-guard variant.
func TestIBMRoundedGuardDigit(t *testing.T) {
	recv := Pic{Digits: 3, Scale: 2}
	two, three := FromInt64(2), FromInt64(3)
	withGuard := IBMExtend.Stmt(Dmax([]Pic{recv}, true, two))
	if got, _ := recv.Store(withGuard.Div(two, three), Rounded); got.Plain() != "0.67" {
		t.Fatalf("guard: %s", got.Plain())
	}
	noGuard := IBMExtend.Stmt(Dmax([]Pic{recv}, false, two))
	if got, _ := recv.Store(noGuard.Div(two, three), Rounded); got.Plain() != "0.66" {
		t.Fatalf("no guard: %s", got.Plain())
	}
}

// Documented (p. 794): dmax excludes divisors and exponents.
func TestIBMDmaxExcludesDivisors(t *testing.T) {
	recv := Pic{Digits: 5, Scale: 1}
	wide := MustNum("1.123456")
	if got := Dmax([]Pic{recv}, false, wide); got != 6 {
		t.Fatalf("an operand's places count: %d", got)
	}
	if got := Dmax([]Pic{recv}, false); got != 1 { // the divisor was left out by the caller
		t.Fatalf("receiver only: %d", got)
	}
	if got := Dmax([]Pic{{Digits: 5, Scale: 1}, {Digits: 9, Scale: 4}}, true); got != 5 {
		t.Fatalf("several receivers, ROUNDED guard: %d", got)
	}
}

// Documented, p. 797: more than 31 digits is truncated at the low-order end.
func TestIBMLimitTruncatesLowOrder(t *testing.T) {
	xd, _, _ := Pic{Digits: 20, Scale: 10}.ParseDec("1234567890.1234567891", Truncation) // i=10 d=10
	x := xd.Num()
	ctx := IBMExtend.Stmt(10)
	p := ctx.Mul(x, x) // i=20, d=20 -> 40 > 31; d(20) > dmax(10), i+dmax=30 <= 31 -> (20, 11)
	if i, d := place(t, p); i != 20 || d != 11 {
		t.Fatalf("(%d,%d)", i, d)
	}
	if p.SizeError() {
		t.Fatal("the integer part fits: no size error")
	}
}

// Addition, subtraction and multiplication are exact in both dialects when the
// result fits the digit limit.
func TestIBMSingleOperationsEqualExact(t *testing.T) {
	a, b := MustNum("12.345"), MustNum("-6.7")
	ibm := IBMExtend.Stmt(3)
	if ibm.Add(a, b).Cmp(GnuExtend.Add(a, b)) != 0 || ibm.Sub(a, b).Cmp(GnuExtend.Sub(a, b)) != 0 || ibm.Mul(a, b).Cmp(GnuExtend.Mul(a, b)) != 0 {
		t.Fatal("+ - * are exact in both dialects")
	}
}

func TestIBMZeroDivisorAndFlagsPropagate(t *testing.T) {
	c := IBMExtend.Stmt(2)
	z := c.Div(FromInt64(5), FromInt64(0))
	if !z.DivideByZero() || !c.Add(z, FromInt64(1)).DivideByZero() || !c.Mul(FromInt64(2), z).DivideByZero() {
		t.Fatal("divZero must be sticky in IBM mode")
	}
}
