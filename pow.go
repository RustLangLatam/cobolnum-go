package cobolnum

import "math/big"

// Exponentiation (COMPUTE ... = base ** exponent).
//
// Exact dialect, GnuCOBOL 3.1.2 (Verified by the golden cases in
// testdata/golden_pow.jsonl):
//
//	integer exponent        exact: base^n, a negative n is 1 / base^|n|
//	0 ** 0                  1, with the size-error condition raised
//	0 ** x, x non-zero      0, with no error (even for a negative x)
//	negative ** fraction    size error, nothing stored
//	positive ** fraction    GnuCOBOL computes an approximation with floating
//	                        multiple precision. This module never approximates:
//	                        the result is exact when one exists (4 ** 0.5 = 2,
//	                        100 ** 1.5 = 1000) and Invalid otherwise.
//
// IBM and ILE (Chosen: the manuals cited in this repository state the places of
// + - * / only, not of **): a positive integer exponent n is n-1 multiplications
// under the statement's context, so each step follows the places and truncation
// table of ibm.go; a negative one is 1 divided by that power, and 0 ** negative
// is a zero divisor (Documented as undefined arithmetic, here a size error that
// never stores). Exponents are excluded from dmax (Documented, p. 794), which is
// why Dmax takes them out.

const (
	// maxPowBits bounds the size of an exact power before it is computed: a result
	// this large is a size error under every context (MaxDigits is 31).
	maxPowBits = 16384
	// maxPowIter bounds the repeated multiplications of the IBM path.
	maxPowIter = 4096
)

// Pow returns base raised to exp under the context.
func (c Ctx) Pow(base, exp Num) Num {
	if bad, ok := c.powMisuse(); ok {
		return bad
	}
	r := c.pow(base, exp)
	return inherit(r, base, exp)
}

func (c Ctx) powMisuse() (Num, bool) {
	if c.Dialect != Exact {
		return c.misuse()
	}
	return Num{}, false
}

func (c Ctx) pow(base, exp Num) Num {
	if base.sizeErr || exp.sizeErr || base.divZero || exp.divZero {
		return Num{sizeErr: true, divZero: base.divZero || exp.divZero}
	}
	en, ed := trimNum(exp)
	switch {
	case en.Sign() == 0:
		one := FromInt64(1)
		if base.Sign() == 0 {
			one.sizeErr = true // 0 ** 0
		}
		return one
	case base.Sign() == 0:
		if en.Sign() < 0 && c.Dialect != Exact {
			return Num{sizeErr: true, divZero: true}
		}
		return Num{ip: 1, ipSet: true}
	}
	if ed == 0 { // integer exponent: en is the exponent
		return c.powInt(base, en)
	}
	if base.Sign() < 0 {
		return Num{sizeErr: true}
	}
	if unitSign(base) == 1 { // 1 ** x is 1 for any x, however 1 is written
		return FromInt64(1)
	}
	return c.powFrac(base, en, ed)
}

// trimNum returns the exponent as p / 10^s with trailing zeros removed (s >= 0);
// s == 0 means an integer and p is its value.
func trimNum(e Num) (p *big.Int, s int) {
	p, s = new(big.Int).Set(e.unscaled()), e.scale
	ten := big.NewInt(10)
	r := new(big.Int)
	for s > 0 {
		q, m := new(big.Int).QuoRem(p, ten, r)
		if m.Sign() != 0 {
			break
		}
		p, s = q, s-1
	}
	if s < 0 {
		p, s = new(big.Int).Mul(p, pow10(-s)), 0
	}
	return p, s
}

// unitSign is 1 or -1 when n equals +1 or -1 by value, however many decimals it
// is written with (1.00 is 1), and 0 otherwise.
func unitSign(n Num) int {
	if n.scale < 0 || n.scale > maxScaleAbs || n.unscaled().CmpAbs(pow10(n.scale)) != 0 {
		return 0
	}
	return n.Sign()
}

func (c Ctx) powInt(base Num, n *big.Int) Num {
	if s := unitSign(base); s != 0 { // +-1 ** n, any n
		if s < 0 && n.Bit(0) == 1 {
			return FromInt64(-1)
		}
		return FromInt64(1)
	}
	if !n.IsInt64() || n.Int64() > 1<<40 || n.Int64() < -(1<<40) {
		return Num{sizeErr: true} // far beyond any representable result
	}
	k := n.Int64()
	neg := k < 0
	if neg {
		k = -k
	}
	var pw Num
	if c.Dialect == Exact {
		pw = exactPow(base, k)
		if !neg {
			return c.limit(pw)
		}
	} else {
		pw = c.ibmPow(base, k)
	}
	if !neg || pw.sizeErr {
		return pw
	}
	return c.div(FromInt64(1), pw)
}

// exactPow is base^k computed exactly, or a size error when the result would
// exceed maxPowBits or maxScaleAbs.
func exactPow(base Num, k int64) Num {
	u := base.unscaled()
	if s := unitSign(base); s != 0 {
		if s < 0 && k%2 == 1 {
			return FromInt64(-1)
		}
		return FromInt64(1)
	}
	// Every bound divides instead of multiplying, so no product can overflow, and
	// |scale|*k <= maxScaleAbs keeps int(k) exact on 32-bit platforms.
	if sc := int64(abs(base.scale)); sc > 0 && k > maxScaleAbs/sc {
		return Num{sizeErr: true}
	}
	if bl := int64(u.BitLen() - 1); bl > 0 && k > maxPowBits/bl {
		return Num{sizeErr: true}
	}
	r := new(big.Int).Exp(u, big.NewInt(k), nil)
	n := Num{u: r, scale: base.scale * int(k)}
	n.ip, n.ipSet = intPlaces(n), true
	return n
}

func intPlaces(n Num) int {
	i, _ := positions(n)
	return i
}

// ibmPow is the repeated multiplication of the IBM contexts (Chosen).
func (c Ctx) ibmPow(base Num, k int64) Num {
	if k > maxPowIter {
		return Num{sizeErr: true}
	}
	acc := base
	for i := int64(1); i < k; i++ {
		acc = c.mul(acc, base)
		if acc.sizeErr {
			return acc
		}
	}
	return acc
}

// powFrac computes base ** (p / 10^s) for base > 0 and a fractional exponent: the
// exact result when base^(p/q) is a rational number (q the reduced denominator),
// Invalid when it is irrational. The test is exact integer arithmetic: base =
// n/d in lowest terms has a rational q-th root iff n and d are perfect q-th
// powers.
func (c Ctx) powFrac(base Num, p *big.Int, s int) Num {
	den := pow10(s)
	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(p), den)
	pp := new(big.Int).Quo(p, g)
	q := new(big.Int).Quo(den, g)
	if !q.IsInt64() || !pp.IsInt64() {
		return Num{sizeErr: true, invalid: true}
	}
	n, d := ratio(base)
	qi := q.Int64()
	rn, ok1 := exactRoot(n, qi)
	rd, ok2 := exactRoot(d, qi)
	if !ok1 || !ok2 {
		return Num{sizeErr: true, invalid: true}
	}
	e := pp.Int64()
	neg := e < 0
	if neg {
		e = -e
	}
	// rn and rd are at least 1, so bl >= 2; the division cannot overflow.
	if bl := int64(rn.BitLen() + rd.BitLen()); e > maxPowBits*2/bl {
		return Num{sizeErr: true}
	}
	a := new(big.Int).Exp(rn, big.NewInt(e), nil)
	b := new(big.Int).Exp(rd, big.NewInt(e), nil)
	if neg {
		a, b = b, a
	}
	na := Num{u: a, ip: numDigits(a), ipSet: true}
	nb := Num{u: b, ip: numDigits(b), ipSet: true}
	return c.div(na, nb)
}

// ratio returns the positive value of n as numerator and denominator in lowest
// terms.
func ratio(n Num) (num, den *big.Int) {
	num = new(big.Int).Abs(n.unscaled())
	den = big.NewInt(1)
	if n.scale >= 0 {
		den = new(big.Int).Set(pow10(n.scale))
	} else {
		num.Mul(num, pow10(-n.scale))
	}
	g := new(big.Int).GCD(nil, nil, num, den)
	return num.Quo(num, g), den.Quo(den, g)
}

// exactRoot returns the integer q-th root of v when v is a perfect q-th power.
func exactRoot(v *big.Int, q int64) (*big.Int, bool) {
	if q == 1 || v.Cmp(bigOne) == 0 {
		return new(big.Int).Set(v), true
	}
	if q >= int64(v.BitLen()) { // v >= 2 needs more than q bits to be a q-th power
		return nil, false
	}
	lo := new(big.Int)
	hi := new(big.Int).Lsh(bigOne, uint(int64(v.BitLen())/q+1))
	qb := big.NewInt(q)
	for lo.Cmp(hi) < 0 { // smallest x with x^q >= v
		mid := new(big.Int).Add(lo, hi)
		mid.Rsh(mid, 1)
		if new(big.Int).Exp(mid, qb, nil).Cmp(v) >= 0 {
			hi = mid
		} else {
			lo = mid.Add(mid, bigOne)
		}
	}
	if new(big.Int).Exp(lo, qb, nil).Cmp(v) != 0 {
		return nil, false
	}
	return lo, true
}
