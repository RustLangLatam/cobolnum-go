package cobolnum

import "testing"

// A missing Stmt is a programming error, never a silent dmax of 0.
func TestIBMFamilyWithoutStmtIsInvalid(t *testing.T) {
	recv := Pic{Digits: 5, Scale: 2}
	old, _ := recv.Store(MustNum("7.5"), Truncation)
	for name, c := range map[string]Ctx{"IBMCompat": IBMCompat, "IBMExtend": IBMExtend, "ILE": ILE} {
		for opName, n := range map[string]Num{
			"add": c.Add(FromInt64(1), FromInt64(2)),
			"sub": c.Sub(FromInt64(1), FromInt64(2)),
			"mul": c.Mul(FromInt64(1), FromInt64(2)),
			"div": c.Div(FromInt64(1), FromInt64(2)),
		} {
			if !n.Invalid() || !n.SizeError() || n.DivideByZero() {
				t.Errorf("%s %s without Stmt must be Invalid (not a zero divisor)", name, opName)
			}
			if got, se := old.Set(n, Truncation, false); !se || got.Plain() != "7.50" {
				t.Errorf("%s %s: an invalid result must never store, got %s", name, opName, got.Plain())
			}
		}
		if n := c.Stmt(0).Add(FromInt64(1), FromInt64(2)); n.Invalid() {
			t.Errorf("%s with Stmt(0) is valid: dmax 0 is a real value", name)
		}
	}
	if GnuExtend.Add(FromInt64(1), FromInt64(2)).Invalid() {
		t.Error("the exact dialect needs no Stmt")
	}
	// The invalid flag is sticky into later operations.
	bad := IBMCompat.Add(FromInt64(1), FromInt64(2))
	if got := IBMCompat.Stmt(2).Add(bad, FromInt64(1)); !got.SizeError() {
		t.Error("an invalid operand must not become a good value")
	}
}

// Documented: Enterprise p. 795 prints i = i2+d1, ILE Table 42 (p. 639) prints
// i = i1+d2. dividend a: i2=2, d2=3; divisor b: i1=5, d1=1; dmax 0.
func TestDivisionIntegerPlacesPerBook(t *testing.T) {
	ad, _, _ := Pic{Digits: 5, Scale: 3}.ParseDec("12.345", Truncation) // i=2 d=3
	bd, _, _ := Pic{Digits: 6, Scale: 1}.ParseDec("2345.6", Truncation) // i=5 d=1
	a, b := ad.Num(), bd.Num()

	ibm := IBMCompat.Stmt(0).Div(a, b)
	if i, d := ibm.places(); i != 3 || d != 2 { // i = 2+1, d = max(3-1, 0)
		t.Fatalf("Enterprise: (%d,%d), want (3,2)", i, d)
	}
	ile := ILE.Stmt(0).Div(a, b)
	// i = 5+3 = 8, d = 2; i+d = 10 is even and < 30, so Table 43 note 2 adds one place.
	if i, d := ile.places(); i != 8 || d != 3 {
		t.Fatalf("ILE: (%d,%d), want (8,3)", i, d)
	}
}

// Documented (ILE Table 43 note 2, p. 640); Chosen: the extra place is a decimal.
func TestILEEvenSumIsMadeOdd(t *testing.T) {
	ad, _, _ := Pic{Digits: 5, Scale: 2}.ParseDec("123.45", Truncation) // i=3 d=2
	a := ad.Num()
	got := ILE.Stmt(0).Add(a, a) // i=4, d=2: 6 is even and < 30 -> d=3
	if i, d := got.places(); i != 4 || d != 3 {
		t.Fatalf("(%d,%d), want (4,3)", i, d)
	}
	odd := IBMCompat.Stmt(0).Add(a, a)
	if i, d := odd.places(); i != 4 || d != 2 {
		t.Fatalf("Enterprise has no such rule: (%d,%d)", i, d)
	}
	// At the limit the rule does not apply (i+d is not below MAXLENGTH).
	if _, d := (Ctx{Digits: 6, Dialect: IBMILE}).Stmt(0).carry(4, 2); d != 2 {
		t.Fatalf("d=%d", d)
	}
}
