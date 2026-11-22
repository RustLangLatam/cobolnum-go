package cobolnum

import (
	"strings"
	"testing"
	"time"
)

// powWithin runs one Pow and fails the test when it does not return in time.
func powWithin(t *testing.T, limit time.Duration, ctx Ctx, base, exp string) Num {
	t.Helper()
	done := make(chan Num, 1)
	go func() { done <- ctx.Pow(MustNum(base), MustNum(exp)) }()
	select {
	case r := <-done:
		return r
	case <-time.After(limit):
		t.Fatalf("%s ** %s did not return within %v", base, exp, limit)
	}
	return Num{}
}

// Review HIGH 1: int64(bits)*e overflowed for an exponent near 2^62 and the
// exponentiation never returned.
func TestPowHugeFractionalExponentIsBounded(t *testing.T) {
	for _, c := range []struct{ base, exp string }{
		{"4", "3000000000000000000.5"},
		{"4", "-3000000000000000000.5"},
		{"0.25", "3000000000000000000.5"},
		{"9", "4611686018427387904.5"},
		{"4", "9223372036854775806.5"},
		{"2", "3000000000000000000.5"},
	} {
		r := powWithin(t, 5*time.Second, GnuExtend, c.base, c.exp)
		if !r.SizeError() {
			t.Errorf("%s ** %s: want a size error or Invalid, got %+v", c.base, c.exp, r)
		}
	}
}

// Review HIGH 2: a base equal to +-1 by value takes the shortcut whatever its
// written scale (GnuCOBOL golden cases 155-164 agree).
func TestPowUnitBaseWrittenWithDecimals(t *testing.T) {
	for _, c := range []struct{ base, exp, want string }{
		{"1.0", "100000", "1"}, {"1.00", "5000", "1"}, {"1.000", "-100000", "1"},
		{"1.0", "999999999", "1"}, {"1.0", "1099511627776", "1"}, {"1.0", "0.5", "1"},
		{"1.00", "3000000000000000000.5", "1"},
		{"-1.0", "7", "-1"}, {"-1.00", "100001", "-1"}, {"-1.00", "100000", "1"}, {"-1.0", "-3", "-1"},
		{"-1.00", "1099511627777", "-1"},
	} {
		for name, ctx := range map[string]Ctx{"gnu": GnuExtend, "ibm": IBMExtend.Stmt(2), "ile": ILE.Stmt(2)} {
			r := powWithin(t, 5*time.Second, ctx, c.base, c.exp)
			if r.SizeError() || r.Cmp(MustNum(c.want)) != 0 {
				t.Errorf("%s: %s ** %s = %+v, want %s", name, c.base, c.exp, r, c.want)
			}
		}
	}
	if r := GnuExtend.Pow(MustNum("-1.00"), MustNum("0.5")); !r.SizeError() {
		t.Errorf("negative ** fraction stays a size error, got %+v", r)
	}
}

// A scaled-P picture gives a Num with a negative scale; its power must be a size
// error on every word size (int(k) was truncated on 32-bit platforms).
func TestPowNegativeScaleBaseHugeExponent(t *testing.T) {
	d, _ := Pic{Digits: 1, Scale: -40}.Zero().Set(MustNum("1"+strings.Repeat("0", 40)), Truncation, false)
	if d.Num().scale >= 0 {
		t.Fatalf("setup: want a negative scale, got %d", d.Num().scale)
	}
	for _, e := range []string{"1099511627776", "1099511627777", "4294967297", "4097", "-4097"} {
		if r := GnuExtend.Pow(d.Num(), MustNum(e)); !r.SizeError() {
			t.Errorf("10^40 ** %s must be a size error, got %+v", e, r)
		}
	}
	if r := GnuExtend.Pow(d.Num(), MustNum("0")); r.SizeError() || r.Cmp(MustNum("1")) != 0 {
		t.Errorf("x ** 0 = 1, got %+v", r)
	}
}
