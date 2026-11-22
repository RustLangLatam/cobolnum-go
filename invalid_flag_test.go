package cobolnum

import "testing"

// Regression: an Invalid result stays Invalid through every operation of
// every dialect and is never reported as a zero divisor.
func TestInvalidPropagatesThroughEveryOperation(t *testing.T) {
	a, b := MustNum("1.50"), MustNum("2.25")
	bad := IBMCompat.Add(a, b) // no Stmt
	if !bad.Invalid() {
		t.Fatal("setup: a Ctx without Stmt must be Invalid")
	}
	for name, ctx := range map[string]Ctx{
		"IBM": IBMCompat.Stmt(2), "ILE": ILE.Stmt(2), "Gnu": GnuExtend, "GnuCompat": GnuCompat,
	} {
		for op, got := range map[string]Num{
			"add":     ctx.Add(bad, a),
			"add-rhs": ctx.Add(a, bad),
			"sub":     ctx.Sub(bad, a),
			"mul":     ctx.Mul(bad, a),
			"div":     ctx.Div(bad, a),
			"div-rhs": ctx.Div(a, bad),
			"neg":     bad.Neg(),
		} {
			if !got.Invalid() || got.DivideByZero() || !got.SizeError() {
				t.Errorf("%s %s: Invalid=%v DivideByZero=%v SizeError=%v", name, op, got.Invalid(), got.DivideByZero(), got.SizeError())
			}
		}
	}
	// A real zero divisor stays a zero divisor, not Invalid.
	z := IBMCompat.Stmt(2).Div(a, MustNum("0"))
	if z.Invalid() || !z.DivideByZero() {
		t.Fatal("zero divisor is not Invalid")
	}
	// A literal Ctx with dmax set but no Stmt is still a misuse.
	lit := Ctx{Digits: 31, Dialect: IBM, dmax: 2}
	if !lit.Add(a, b).Invalid() {
		t.Fatal("dmax in a literal does not replace Stmt")
	}
}
