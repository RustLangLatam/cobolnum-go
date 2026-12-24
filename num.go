package cobolnum

import (
	"math/big"
	"sync"
)

// Rounding is the ROUNDED phrase. The zero value is Truncation: a COBOL store
// without ROUNDED drops low-order digits.
type Rounding int

const (
	// Truncation drops the low-order digits (the default store).
	Truncation Rounding = iota
	// NearestAwayFromZero rounds to the nearest value; a tie goes away from zero
	// (plain ROUNDED, see Rounded).
	NearestAwayFromZero
	// AwayFromZero rounds any dropped non-zero digit up in magnitude.
	AwayFromZero
	// NearestEven rounds to the nearest value; a tie goes to the even neighbour.
	NearestEven
	// NearestTowardZero rounds to the nearest value; a tie goes toward zero.
	NearestTowardZero
	// TowardGreater rounds toward positive infinity (ROUNDED MODE TOWARD-GREATER).
	TowardGreater
	// TowardLesser rounds toward negative infinity (ROUNDED MODE TOWARD-LESSER).
	TowardLesser
	// Prohibited raises a size error when any non-zero digit would be dropped.
	Prohibited
)

// Rounded is plain `ROUNDED`: IBM and COBOL 2014 default to NEAREST-AWAY-FROM-ZERO.
const Rounded = NearestAwayFromZero

// maxScaleAbs bounds the scale of any Num: a value outside it is a size error
// (COBOL intermediates are at most 31 digits; this is only a resource guard).
const maxScaleAbs = 4096

// Num is an exact decimal intermediate: unscaled * 10^-scale. The zero value is 0.
// Num values are immutable. The size-error flag is sticky: once an operation
// overflows or divides by zero, every Num derived from it carries the flag and
// Store/Set report it, so a whole COMPUTE expression is checked once. A division
// by zero additionally sets divZero (also sticky): a zero-divisor result has no
// value and is never stored, unlike an overflow, which COBOL stores truncated.
type Num struct {
	u       *big.Int
	scale   int
	sizeErr bool
	divZero bool
	// invalid marks the result of a misused Ctx (an IBM-family Ctx without Stmt). It
	// never stores, like a zero divisor.
	invalid bool
	// ip is the declared integer-place count (IBM intermediate-results rules); it is
	// only meaningful when ipSet. The decimal places are scale. Exact-dialect
	// arithmetic ignores both.
	ip    int
	ipSet bool
}

var (
	bigZero = big.NewInt(0)
	bigOne  = big.NewInt(1)
	bigTen  = big.NewInt(10)
)

func (n Num) unscaled() *big.Int {
	if n.u == nil {
		return bigZero
	}
	return n.u
}

// FromInt64 returns v as a scale-0 Num.
func FromInt64(v int64) Num {
	u := big.NewInt(v)
	return Num{u: u, ip: numDigits(u), ipSet: true}
}

// SizeError reports whether the value is the result of a division by zero or of an
// intermediate overflow.
func (n Num) SizeError() bool { return n.sizeErr }

// DivideByZero reports whether a division by zero produced (or fed) the value.
// Such a value must not be stored: Dec.Set leaves the receiver unchanged.
func (n Num) DivideByZero() bool { return n.divZero && !n.invalid }

// Invalid reports whether the value is the result of a programming error rather
// than of the data. It is never stored and is reported as a size error, but it is
// not DivideByZero. The sources of an invalid value are:
//
//   - an IBM-family Ctx (IBMExtend, IBMCompat, ILE, or a literal with Dialect IBM
//     or IBMILE) used without Stmt, because the statement's dmax was never set;
//   - a zero or unusable Ctx (Digits below 1, including the zero Ctx{});
//   - Ctx.Pow with an irrational result (2 ** 0.5), which this module never
//     approximates, or an exponent too fine to test;
//   - Ctx.Sum, Ctx.Mean, Ctx.Range or Ctx.Median called without arguments;
//   - Dec.Num of an invalid Dec (the zero Dec{}, or a Dec from a refused store);
//   - any value derived from an invalid one: the flag is sticky, like SizeError.
func (n Num) Invalid() bool { return n.invalid }

// Sign returns -1, 0 or 1.
func (n Num) Sign() int { return n.unscaled().Sign() }

// Cmp compares two Nums by value (scale-insensitive). A COBOL relational
// condition is exactly this: numeric comparison, never string comparison.
func (n Num) Cmp(o Num) int {
	a, b := align(n, o)
	return a.Cmp(b)
}

// Neg returns -n.
func (n Num) Neg() Num {
	return Num{u: new(big.Int).Neg(n.unscaled()), scale: n.scale, sizeErr: n.sizeErr, divZero: n.divZero, invalid: n.invalid, ip: n.ip, ipSet: n.ipSet}
}

// pow10 values up to pow10Cached are computed once and shared: callers must treat
// the result as read-only.
const pow10Cached = 96

var (
	pow10Once  sync.Once
	pow10Table [pow10Cached + 1]*big.Int
)

func pow10(e int) *big.Int {
	if e < 0 {
		e = 0
	}
	if e <= pow10Cached {
		pow10Once.Do(func() {
			v := big.NewInt(1)
			for i := range pow10Table {
				pow10Table[i] = new(big.Int).Set(v)
				v.Mul(v, bigTen)
			}
		})
		return pow10Table[e]
	}
	return new(big.Int).Exp(bigTen, big.NewInt(int64(e)), nil)
}

// align returns both unscaled values at the larger scale (fresh values only when
// a multiplication was needed; never mutate the results).
func align(a, b Num) (*big.Int, *big.Int) {
	switch {
	case a.scale == b.scale:
		return a.unscaled(), b.unscaled()
	case a.scale < b.scale:
		return new(big.Int).Mul(a.unscaled(), pow10(b.scale-a.scale)), b.unscaled()
	}
	return a.unscaled(), new(big.Int).Mul(b.unscaled(), pow10(a.scale-b.scale))
}

func maxScale(a, b Num) int {
	if a.scale > b.scale {
		return a.scale
	}
	return b.scale
}

// Dialect selects how the intermediate results of a COMPUTE are evaluated.
type Dialect int

const (
	// Exact is GnuCOBOL's behaviour: + - * are exact, a quotient keeps every digit
	// the limit allows, and only the total is capped at Ctx.Digits.
	Exact Dialect = iota
	// IBM follows IBM Enterprise COBOL for z/OS (Programming Guide SC27-8714-03,
	// Appendix A, pp. 793-797): every operation carries i integer and d decimal
	// places computed from its operands and the statement's dmax, so an inner
	// quotient is truncated to d places before the next operation.
	IBM
	// IBMILE follows ILE COBOL for IBM i (Language Reference SC09-2539-05, Appendix B,
	// Tables 42-43): the same places as IBM except the integer places of a division
	// (see ibm.go) and the even-to-odd rule of Table 43 note 2.
	IBMILE
)

// Ctx bounds intermediate results. IBM Enterprise COBOL keeps 31 digits under
// ARITH(EXTEND) and 30 under ARITH(COMPAT) (SC27-8714-03 p. 793); digits beyond
// the limit are dropped from the low-order end (never rounded) and an overflow of
// the integer part is a size error. The statement's dmax (see Dmax and Stmt) is set
// only through Stmt; only the IBM dialect uses it.
//
// A Ctx is usable when Digits is at least 1 and, for the IBM family, Stmt has been
// called. Any other Ctx, including the zero Ctx{}, is a programming error: every
// operation under it returns an Invalid Num (never stored, never a silent size
// error or a silent zero). Use GnuExtend, GnuCompat, IBMExtend, IBMCompat and ILE,
// or set Digits and Dialect, and call Stmt for the IBM family.
type Ctx struct {
	Digits  int
	Dialect Dialect
	dmax    int  // the statement's dmax, set only by Stmt
	stmt    bool // Stmt was called: dmax is the statement's, not an unset zero
}

var (
	// GnuExtend is GnuCOBOL-style evaluation with a 31-digit cap.
	GnuExtend = Ctx{Digits: 31}
	// GnuCompat is GnuCOBOL-style evaluation with a 30-digit cap.
	GnuCompat = Ctx{Digits: 30}
	// IBMExtend is IBM ARITH(EXTEND) (31 digits). Call Stmt(dmax) per statement.
	IBMExtend = Ctx{Digits: 31, Dialect: IBM}
	// IBMCompat is IBM ARITH(COMPAT) (30 digits). Call Stmt(dmax) per statement.
	IBMCompat = Ctx{Digits: 30, Dialect: IBM}
	// ILE is ILE COBOL for IBM i with the default MAXLENGTH of 30 (*NOEXTEND). Use
	// Ctx{Digits: 31 or 63, Dialect: IBMILE} for EXTEND31 / EXTEND63. Call Stmt(dmax).
	ILE = Ctx{Digits: 30, Dialect: IBMILE}
)

// numDigits is the decimal digit count of |u| (1 for zero), without formatting
// the number: a bit-length estimate corrected by one comparison on each side.
// The constant 0.30103 is slightly above log10(2), so the estimate can be one
// too high for bit lengths past about 13300.
func numDigits(u *big.Int) int {
	if u.Sign() == 0 {
		return 1
	}
	est := (u.BitLen()-1)*30103/100000 + 1 // within one of the digit count
	if est > 1 && u.CmpAbs(pow10(est-1)) < 0 {
		return est - 1
	}
	if u.CmpAbs(pow10(est)) >= 0 {
		return est + 1
	}
	return est
}

// positions returns the integer-digit count and the total digit positions of n
// (leading fraction zeros occupy positions; a negative scale adds integer
// positions: 12 * 10^30 has 32 integer digits).
func positions(n Num) (intDigits, total int) {
	d := numDigits(n.unscaled())
	intDigits = d - n.scale
	if intDigits < 0 {
		intDigits = 0
	}
	total = intDigits
	if n.scale > 0 {
		total += n.scale
	}
	return intDigits, total
}

// limit applies the intermediate-precision rule to an exact result.
func (c Ctx) limit(n Num) Num {
	if n.scale > maxScaleAbs || n.scale < -maxScaleAbs {
		n.sizeErr = true
		return Num{sizeErr: true, divZero: n.divZero}
	}
	if n.unscaled().Sign() == 0 {
		return n
	}
	ip, total := positions(n)
	if ip > c.Digits {
		n.sizeErr = true
		return n
	}
	if drop := total - c.Digits; drop > 0 {
		q, _ := roundScale(n.unscaled(), n.scale, n.scale-drop, Truncation)
		n = Num{u: q, scale: n.scale - drop, sizeErr: n.sizeErr, divZero: n.divZero}
	}
	return n
}

func flags(a, b Num) (sizeErr, divZero bool) {
	return a.sizeErr || b.sizeErr, a.divZero || b.divZero
}

func (c Ctx) add(a, b Num) Num {
	if bad, ok := c.misuse(); ok {
		return bad
	}
	if c.Dialect != Exact {
		return c.ibmAddSub(a, b)
	}
	se, dz := flags(a, b)
	if abs(a.scale-b.scale) > maxScaleAbs {
		return Num{sizeErr: true, divZero: dz}
	}
	x, y := align(a, b)
	return c.limit(Num{u: new(big.Int).Add(x, y), scale: maxScale(a, b), sizeErr: se, divZero: dz})
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Sub returns a-b under the context.
func (c Ctx) Sub(a, b Num) Num { return c.Add(a, b.Neg()) }

func (c Ctx) mul(a, b Num) Num {
	if bad, ok := c.misuse(); ok {
		return bad
	}
	if c.Dialect != Exact {
		return c.ibmMul(a, b)
	}
	se, dz := flags(a, b)
	return c.limit(Num{u: new(big.Int).Mul(a.unscaled(), b.unscaled()), scale: a.scale + b.scale, sizeErr: se, divZero: dz})
}

// Div returns a/b truncated to the context's significant digits. A zero divisor
// yields a value flagged DivideByZero (and size error): it has no value and Set
// never stores it.
func (c Ctx) div(a, b Num) Num {
	if bad, ok := c.misuse(); ok {
		return bad
	}
	if c.Dialect != Exact {
		return c.ibmDiv(a, b)
	}
	se, dz := flags(a, b)
	if b.Sign() == 0 {
		return Num{sizeErr: true, divZero: true}
	}
	if se || dz {
		return Num{sizeErr: se, divZero: dz}
	}
	// Enough shift for >= Digits significant quotient digits.
	k := c.Digits + numDigits(b.unscaled()) - numDigits(a.unscaled()) + 1
	if k < 0 {
		k = 0
	}
	num := new(big.Int).Mul(a.unscaled(), pow10(k))
	q := new(big.Int).Quo(num, b.unscaled()) // Quo truncates toward zero
	return c.limit(Num{u: q, scale: a.scale - b.scale + k})
}

// roundScale re-expresses u (at scale from) at scale to under mode. The bool is
// true when non-zero digits were dropped (used by Prohibited). The inputs are
// never mutated and the result is always a fresh value.
func roundScale(u *big.Int, from, to int, mode Rounding) (*big.Int, bool) {
	if to >= from {
		return new(big.Int).Mul(u, pow10(to-from)), false
	}
	if u.Sign() == 0 {
		return new(big.Int), false
	}
	var q, r, div *big.Int
	if drop := from - to; drop > numDigits(u)+1 {
		// Everything is dropped and the remainder is far below one half.
		q, r, div = new(big.Int), new(big.Int).Set(u), nil
	} else {
		div = pow10(drop)
		q, r = new(big.Int).QuoRem(u, div, new(big.Int))
	}
	if r.Sign() == 0 {
		return q, false
	}
	sign := int64(u.Sign())
	half := -1 // below one half
	if div != nil {
		twice := new(big.Int).Abs(r)
		twice.Lsh(twice, 1)
		half = twice.Cmp(div) // <0 below half, 0 exactly half, >0 above
	}
	inc := roundUp(mode, int(sign), half, q.Bit(0) == 1)
	if inc {
		q.Add(q, big.NewInt(sign))
	}
	return q, true
}

// roundUp says whether a truncated quotient moves one unit away from zero. half
// is the comparison of the dropped part with one half (-1 below, 0 exactly half,
// 1 above), sign the sign of the value, odd whether the truncated quotient is odd.
func roundUp(mode Rounding, sign, half int, odd bool) bool {
	switch mode {
	case NearestAwayFromZero:
		return half >= 0
	case AwayFromZero:
		return true
	case NearestEven:
		return half > 0 || (half == 0 && odd)
	case NearestTowardZero:
		return half > 0
	case TowardGreater:
		return sign > 0
	case TowardLesser:
		return sign < 0
	}
	return false
}

// inherit ORs the failure flags of the operands into a result, so a size error, a
// zero divisor or an Invalid (misused Ctx) is never lost, and never turned into a
// different failure, by a later operation.
func inherit(r, a, b Num) Num {
	r.sizeErr = r.sizeErr || a.sizeErr || b.sizeErr
	r.divZero = r.divZero || a.divZero || b.divZero
	r.invalid = r.invalid || a.invalid || b.invalid
	return r
}

// Add returns a+b under the context.
func (c Ctx) Add(a, b Num) Num { return inherit(c.add(a, b), a, b) }

// Mul returns a*b under the context.
func (c Ctx) Mul(a, b Num) Num { return inherit(c.mul(a, b), a, b) }

// Div returns a/b under the context. A zero divisor yields a value flagged
// DivideByZero (and size error): it has no value and Set never stores it.
func (c Ctx) Div(a, b Num) Num { return inherit(c.div(a, b), a, b) }
