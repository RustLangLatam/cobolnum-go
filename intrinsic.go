package cobolnum

import (
	"math/big"
	"sort"
)

// Numeric intrinsic functions that are exact in fixed point.
//
// In scope: ABS, SIGN, INTEGER, INTEGER-PART, MOD, REM, MAX, MIN, SUM, RANGE,
// MEDIAN, MEAN, ORD-MAX, ORD-MIN, NUMVAL, NUMVAL-C, TEST-NUMVAL and
// TEST-NUMVAL-C. Out of scope on purpose: the transcendental functions (SQRT,
// EXP, EXP10, LOG, LOG10, SIN, COS, TAN, ASIN, ACOS, ATAN, PI, E, ANNUITY,
// PRESENT-VALUE, STANDARD-DEVIATION, VARIANCE, RANDOM), which have irrational
// results and would need floating or arbitrary-precision approximation, and the
// date and time functions (CURRENT-DATE, DATE-OF-INTEGER, INTEGER-OF-DATE, ...),
// which are calendar logic and not numeric. The fixed-point functions below
// never lose a digit except where the context's digit limit says so.
//
// Functions that only select or rearrange values take no context. SUM, RANGE,
// MEAN and MEDIAN do arithmetic, so they are methods of Ctx and follow its
// dialect and digit limit.

// withFlags ORs the failure flags (size error, zero divisor, invalid) of every
// argument into r. A function that picks one of several Nums must still carry
// the flags of the ones it did not pick, as the sticky-flag contract of Num says.
func withFlags(r Num, args ...Num) Num {
	for _, a := range args {
		r.sizeErr = r.sizeErr || a.sizeErr
		r.divZero = r.divZero || a.divZero
		r.invalid = r.invalid || a.invalid
	}
	return r
}

// invalidArgs is the result of a function called without its required arguments.
func invalidArgs() Num { return Num{sizeErr: true, invalid: true} }

func intNum(u *big.Int) Num { return Num{u: u, ip: numDigits(u), ipSet: true} }

// Abs is FUNCTION ABS.
func Abs(n Num) Num {
	r := n
	r.u = new(big.Int).Abs(n.unscaled())
	return r
}

// Sign is FUNCTION SIGN: -1, 0 or 1.
func Sign(n Num) Num { return inherit(FromInt64(int64(n.Sign())), n, n) }

// Integer is FUNCTION INTEGER: the greatest integer not greater than n
// (INTEGER(-0.5) is -1).
func Integer(n Num) Num {
	u, _ := roundScale(n.unscaled(), n.scale, 0, TowardLesser)
	return inherit(intNum(u), n, n)
}

// IntegerPart is FUNCTION INTEGER-PART: n with the fraction dropped, toward zero.
func IntegerPart(n Num) Num {
	u, _ := roundScale(n.unscaled(), n.scale, 0, Truncation)
	return inherit(intNum(u), n, n)
}

// modRem returns the aligned operands and the truncated quotient and remainder of
// a / b at their common scale. ok is false for a zero divisor.
func modRem(a, b Num) (x, y, q, r *big.Int, ok bool) {
	if b.Sign() == 0 || abs(a.scale-b.scale) > maxScaleAbs {
		return nil, nil, nil, nil, false
	}
	x, y = align(a, b)
	q, r = new(big.Int).QuoRem(x, y, new(big.Int))
	return x, y, q, r, true
}

func modResult(r *big.Int, a, b Num) Num {
	n := Num{u: r, scale: maxScale(a, b)}
	n.ip, n.ipSet = intPlaces(n), true
	return inherit(n, a, b)
}

// Mod is FUNCTION MOD: a - b * INTEGER(a / b). The result has the sign of b, and
// operands may have decimals (MOD(7.5, 2) is 1.5). A zero divisor gives a value
// flagged DivideByZero.
func Mod(a, b Num) Num {
	_, y, _, r, ok := modRem(a, b)
	if !ok {
		return inherit(Num{sizeErr: true, divZero: true}, a, b)
	}
	if r.Sign() != 0 && r.Sign() != y.Sign() {
		r.Add(r, y)
	}
	return modResult(r, a, b)
}

// Rem is FUNCTION REM: a - b * INTEGER-PART(a / b). The result has the sign of a.
// A zero divisor gives a value flagged DivideByZero.
func Rem(a, b Num) Num {
	_, _, _, r, ok := modRem(a, b)
	if !ok {
		return inherit(Num{sizeErr: true, divZero: true}, a, b)
	}
	return modResult(r, a, b)
}

// Max is FUNCTION MAX: the greatest argument. With equal values the first wins.
// The result carries the failure flags of every argument, not only of the one
// selected.
func Max(first Num, rest ...Num) Num {
	m := first
	for _, n := range rest {
		if n.Cmp(m) > 0 {
			m = n
		}
	}
	return withFlags(withFlags(m, first), rest...)
}

// Min is FUNCTION MIN: the least argument. With equal values the first wins. Like
// Max, the result carries the failure flags of every argument.
func Min(first Num, rest ...Num) Num {
	m := first
	for _, n := range rest {
		if n.Cmp(m) < 0 {
			m = n
		}
	}
	return withFlags(withFlags(m, first), rest...)
}

// ordOf is the 1-based position of the argument that wins under better (0 without
// arguments), as a Num carrying the failure flags of every argument.
func ordOf(args []Num, better func(n, best Num) bool) Num {
	at := 0
	for i, n := range args {
		if i == 0 || better(n, args[at]) {
			at = i
		}
	}
	if len(args) == 0 {
		return FromInt64(0)
	}
	return withFlags(FromInt64(int64(at+1)), args...)
}

// OrdMax is FUNCTION ORD-MAX: the 1-based position of the greatest argument, the
// first one when values tie (Verified). It is 0 without arguments. It returns a
// Num so that the failure flags of the arguments reach the result.
func OrdMax(args ...Num) Num {
	return ordOf(args, func(n, best Num) bool { return n.Cmp(best) > 0 })
}

// OrdMin is FUNCTION ORD-MIN: the 1-based position of the least argument, the
// first one when values tie (Verified). It is 0 without arguments. It returns a
// Num like OrdMax.
func OrdMin(args ...Num) Num {
	return ordOf(args, func(n, best Num) bool { return n.Cmp(best) < 0 })
}

// Sum is FUNCTION SUM under the context. Without arguments the result is Invalid,
// and so it is under an unusable context (see Ctx).
func (c Ctx) Sum(args ...Num) Num {
	if bad, ok := c.misuse(); ok {
		return withFlags(bad, args...)
	}
	if len(args) == 0 {
		return invalidArgs()
	}
	acc := args[0]
	for _, n := range args[1:] {
		acc = c.Add(acc, n)
	}
	return acc
}

// Range is FUNCTION RANGE: MAX - MIN under the context.
func (c Ctx) Range(args ...Num) Num {
	if bad, ok := c.misuse(); ok {
		return withFlags(bad, args...)
	}
	if len(args) == 0 {
		return invalidArgs()
	}
	return c.Sub(Max(args[0], args[1:]...), Min(args[0], args[1:]...))
}

// Mean is FUNCTION MEAN: SUM / count, a division under the context, so it is
// exact when the quotient is finite and truncated to the context's digits when it
// is not (MEAN(1, 1, 2) with 38 digits is 1.333...3, Verified).
func (c Ctx) Mean(args ...Num) Num {
	if bad, ok := c.misuse(); ok {
		return withFlags(bad, args...)
	}
	if len(args) == 0 {
		return invalidArgs()
	}
	return c.Div(c.Sum(args...), FromInt64(int64(len(args))))
}

// Median is FUNCTION MEDIAN: the middle argument, or for an even count the mean
// of the two middle ones (MEDIAN(1, 2, 3, 10) is 2.5, Verified). The result
// carries the failure flags of every argument, not only of the middle ones.
func (c Ctx) Median(args ...Num) Num {
	if bad, ok := c.misuse(); ok {
		return withFlags(bad, args...)
	}
	if len(args) == 0 {
		return invalidArgs()
	}
	s := append([]Num(nil), args...)
	sort.SliceStable(s, func(i, j int) bool { return s[i].Cmp(s[j]) < 0 })
	mid := len(s) / 2
	if len(s)%2 == 1 {
		return withFlags(s[mid], args...)
	}
	return withFlags(c.Div(c.Add(s[mid-1], s[mid]), FromInt64(2)), args...)
}
