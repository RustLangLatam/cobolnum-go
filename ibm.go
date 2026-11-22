package cobolnum

import "math/big"

// IBM intermediate results.
//
// Sources: Enterprise COBOL for z/OS 6.4 Programming Guide, SC27-8714-03, Appendix A
// "Intermediate results and arithmetic precision", pp. 793-797 (dialect IBM), and
// ILE COBOL Language Reference V5, SC09-2539-05, Appendix B, Tables 42-43,
// pp. 637-640 (dialect IBMILE, IBM i / AS400).
//
// Evidence labels used in comments and tests:
//
//	Documented: stated by the IBM text cited above.
//	Chosen: the IBM text leaves it open; the choice is ours and is listed in the
//	Fidelity table of the book (docs/book/src/fidelity.md).
//
// Every operation of a COMPUTE produces an intermediate result ir carrying i integer
// and d decimal places (Documented, p. 795 of SC27-8714-03; Table 42 of SC09-2539-05):
//
//	+ or -   i = max(i1, i2) + 1      d = max(d1, d2)
//	*        i = i1 + i2              d = d1 + d2
//	/        d = max(d2 - d1, dmax)   (op1 = divisor, op2 = dividend, both books)
//	/        i = i2 + d1              Enterprise COBOL, p. 795 (dividend integers + divisor decimals)
//	/        i = i1 + d2              ILE COBOL Table 42, p. 639 (divisor integers + dividend decimals)
//
// DISCREPANCY: the two books print different integer places for a division, with the
// same operand naming. Enterprise COBOL's is the mathematically natural one (the
// quotient's integers grow by the divisor's decimals). ILE's table is also
// inconsistent with its own text on p. 638, which sizes a division by the MINIMUM
// non-zero value of the divisor, which gives i2+d1 again. Dialect IBM uses i2+d1.
// Dialect IBMILE implements the ILE table as printed (i1+d2): it is the only
// reading that is Documented for IBM i, and the result differs only when the
// divisor and dividend have unequal integer/decimal shapes AND the integer places
// reach the digit limit. Treat IBMILE division results near the limit as unverified.
//
// When i + d exceeds the digit limit (31 EXTEND / 30 COMPAT for Enterprise; MAXLENGTH
// 18, 30, 31 or 63 for ILE) the places actually carried are reduced by the table on
// pp. 795-796 (Enterprise) / Table 43 (ILE):
//
//	d <= dmax                  limit-d integer, d decimal
//	d  > dmax, i+dmax <= limit i integer, limit-i decimal
//	d  > dmax, i+dmax  > limit limit-dmax integer, dmax decimal
//
// ILE only (Documented, Table 43 note 2, p. 640): an even i+d below MAXLENGTH is made
// odd by adding 1. The text does not say to which part; Chosen: one extra decimal.
//
// The value is truncated (never rounded) to the carried decimals (Documented,
// SC27-8714-03 p. 797 "Truncated intermediate results"). Rounding happens only at the
// store. This is why an inner quotient has only max(d2-d1, dmax) decimals before the
// next operation uses it, where GnuCOBOL keeps far more digits.

// Stmt returns c with the statement's dmax. Build it with Dmax. IBM-family contexts
// must go through Stmt: using one without it yields Invalid results. Stmt is the
// only way to set the statement's dmax. A Ctx with Digits below 1 stays unusable.
func (c Ctx) Stmt(dmax int) Ctx {
	c.dmax = dmax
	c.stmt = true
	return c
}

// Dmax is the statement's dmax (Documented, p. 794): the largest of the decimal
// places of the receiving fields, and of every operand except divisors and
// exponents. Pass only the non-divisor, non-exponent operands. With ROUNDED, each
// receiver counts one extra decimal place (Chosen: p. 794 says one more place
// "might be carried for accuracy"; the guard digit is what makes the rounding
// correct, and it only matters when no operand already has more places).
func Dmax(receivers []Pic, rounded bool, operands ...Num) int {
	m := 0
	for _, r := range receivers {
		d := r.Scale
		if rounded {
			d++
		}
		if d > m {
			m = d
		}
	}
	for _, o := range operands {
		if _, d := o.places(); d > m {
			m = d
		}
	}
	return m
}

// places returns the declared integer and decimal places of n. A Num built by
// this package carries them; a bare Num derives them from its value.
func (n Num) places() (i, d int) {
	d = n.scale
	if d < 0 {
		d = 0
	}
	if n.ipSet {
		return n.ip, d
	}
	i = numDigits(n.unscaled()) - n.scale
	if i < 0 {
		i = 0
	}
	return i, d
}

// carry applies the truncation table (Documented, pp. 795-796; ILE Table 43).
func (c Ctx) carry(i, d int) (int, int) {
	limit, dm := c.Digits, c.dmax
	if c.Dialect == IBMILE && (i+d)%2 == 0 && i+d < limit {
		d++ // Table 43 note 2 (Chosen: the extra place is a decimal)
	}
	var ci, cd int
	switch {
	case i+d <= limit:
		ci, cd = i, d
	case d <= dm:
		ci, cd = limit-d, d
	case i+dm <= limit:
		ci, cd = i, limit-i
	default:
		ci, cd = limit-dm, dm
	}
	if ci < 0 {
		ci = 0
	}
	if cd < 0 {
		cd = 0
	}
	return ci, cd
}

// misuse reports an unusable context: Digits below 1 (the zero Ctx), or an
// IBM-family context that never went through Stmt.
func (c Ctx) misuse() (Num, bool) {
	if c.Digits >= 1 && (c.Dialect == Exact || c.stmt) {
		return Num{}, false
	}
	return Num{sizeErr: true, divZero: true, invalid: true}, true
}

// ibmResult builds the carried intermediate from an exact value x: truncated to
// the carried decimals, flagged when its integer part no longer fits.
func (c Ctx) ibmResult(x *big.Int, scale, i, d int, se, dz bool) Num {
	ci, cd := c.carry(i, d)
	u, _ := roundScale(x, scale, cd, Truncation)
	n := Num{u: u, scale: cd, sizeErr: se, divZero: dz, ip: ci, ipSet: true}
	if u.Sign() != 0 && numDigits(u)-cd > ci {
		n.sizeErr = true
	}
	return n
}

func (c Ctx) ibmGuard(a, b Num) (Num, bool) {
	if abs(a.scale-b.scale) > maxScaleAbs || abs(a.scale) > maxScaleAbs || abs(b.scale) > maxScaleAbs {
		return Num{sizeErr: true}, true
	}
	return Num{}, false
}

func (c Ctx) ibmAddSub(a, b Num) Num {
	if bad, ok := c.misuse(); ok {
		return bad
	}
	se, dz := flags(a, b)
	if bad, ok := c.ibmGuard(a, b); ok {
		bad.divZero = dz
		return bad
	}
	i1, d1 := a.places()
	i2, d2 := b.places()
	i := i1
	if i2 > i {
		i = i2
	}
	d := d1
	if d2 > d {
		d = d2
	}
	x, y := align(a, b)
	return c.ibmResult(new(big.Int).Add(x, y), maxScale(a, b), i+1, d, se, dz)
}

func (c Ctx) ibmMul(a, b Num) Num {
	if bad, ok := c.misuse(); ok {
		return bad
	}
	se, dz := flags(a, b)
	if bad, ok := c.ibmGuard(a, b); ok {
		bad.divZero = dz
		return bad
	}
	i1, d1 := a.places()
	i2, d2 := b.places()
	return c.ibmResult(new(big.Int).Mul(a.unscaled(), b.unscaled()), a.scale+b.scale, i1+i2, d1+d2, se, dz)
}

// ibmDiv divides a (the dividend, op2) by b (the divisor, op1).
func (c Ctx) ibmDiv(a, b Num) Num {
	if bad, ok := c.misuse(); ok {
		return bad
	}
	se, dz := flags(a, b)
	if b.Sign() == 0 {
		return Num{sizeErr: true, divZero: true}
	}
	if se || dz {
		return Num{sizeErr: se, divZero: dz}
	}
	if bad, ok := c.ibmGuard(a, b); ok {
		return bad
	}
	i2, d2 := a.places() // dividend
	i1, d1 := b.places() // divisor
	i := i2 + d1         // Enterprise COBOL, p. 795
	if c.Dialect == IBMILE {
		i = i1 + d2 // ILE COBOL Table 42, p. 639, as printed
	}
	d := d2 - d1
	if c.dmax > d {
		d = c.dmax
	}
	_, cd := c.carry(i, d)
	// Quotient at cd decimals, truncated toward zero.
	e := cd - a.scale + b.scale
	num, den := a.unscaled(), b.unscaled()
	if e >= 0 {
		num = new(big.Int).Mul(num, pow10(e))
	} else {
		den = new(big.Int).Mul(den, pow10(-e))
	}
	return c.ibmResult(new(big.Int).Quo(num, den), cd, i, d, false, false)
}
