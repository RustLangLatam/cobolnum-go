package cobolnum

import (
	"fmt"
	"math/big"
)

// FloatFormat is the byte layout of a COMP-1 (4 bytes) or COMP-2 (8 bytes) item.
// The platform decides the format, so the caller states it:
//
//	HFPShort, HFPLong   IBM hexadecimal floating point (z/OS, IBM i with the
//	                    default FLOAT(HEX)): sign bit, 7-bit characteristic with
//	                    excess 64, 6 or 14 hexadecimal digits of fraction,
//	                    big-endian. Value: fraction * 16^(characteristic-64).
//	IEEE32xx, IEEE64xx  IEEE 754 binary32 and binary64, big-endian (xxBE) or
//	                    little-endian (xxLE, what x86 and GnuCOBOL write).
//
// Hexadecimal and binary floating-point values are dyadic fractions, so each one
// is exactly a finite decimal. Decoding returns that exact decimal in a Num; no
// float64 arithmetic is involved anywhere.
type FloatFormat int

const (
	// HFPShort is IBM hexadecimal floating point, 4 bytes (COMP-1 on z/OS).
	HFPShort FloatFormat = iota
	// HFPLong is IBM hexadecimal floating point, 8 bytes (COMP-2 on z/OS).
	HFPLong
	// IEEE32BE is IEEE 754 binary32, big-endian.
	IEEE32BE
	// IEEE32LE is IEEE 754 binary32, little-endian (COMP-1 under GnuCOBOL on x86).
	IEEE32LE
	// IEEE64BE is IEEE 754 binary64, big-endian.
	IEEE64BE
	// IEEE64LE is IEEE 754 binary64, little-endian (COMP-2 under GnuCOBOL on x86).
	IEEE64LE
)

// Size returns the width in bytes (0 for an unknown format).
func (f FloatFormat) Size() int {
	switch f {
	case HFPShort, IEEE32BE, IEEE32LE:
		return 4
	case HFPLong, IEEE64BE, IEEE64LE:
		return 8
	}
	return 0
}

func (f FloatFormat) hfp() bool    { return f == HFPShort || f == HFPLong }
func (f FloatFormat) little() bool { return f == IEEE32LE || f == IEEE64LE }

// dyadic returns m * 2^e2 as an exact decimal Num.
func dyadic(neg bool, m *big.Int, e2 int) Num {
	if m.Sign() == 0 {
		return Num{ip: 1, ipSet: true}
	}
	m = new(big.Int).Set(m)
	if tz := int(m.TrailingZeroBits()); tz > 0 {
		m.Rsh(m, uint(tz))
		e2 += tz
	}
	scale := 0
	if e2 >= 0 {
		m.Lsh(m, uint(e2))
	} else {
		scale = -e2
		m.Mul(m, new(big.Int).Exp(big.NewInt(5), big.NewInt(int64(scale)), nil))
	}
	if neg {
		m.Neg(m)
	}
	n := Num{u: m, scale: scale}
	n.ip, n.ipSet = intPlaces(n), true
	return n
}

func exceedsDigits(n Num) bool {
	i, total := positions(n)
	return i > MaxDigits || total > MaxDigits
}

// decodeExact reads the bytes into the exact value.
func decodeExact(b []byte, f FloatFormat) (Num, error) {
	if f.Size() == 0 {
		return Num{}, fmt.Errorf("%w: unknown float format %d", ErrFormat, int(f))
	}
	if len(b) != f.Size() {
		return Num{}, fmt.Errorf("%w: float length %d, want %d", ErrFormat, len(b), f.Size())
	}
	raw := make([]byte, len(b))
	copy(raw, b)
	if f.little() {
		reverse(raw)
	}
	bits := new(big.Int).SetBytes(raw)
	total := uint(len(b) * 8)
	neg := bits.Bit(int(total-1)) == 1
	switch f {
	case HFPShort, HFPLong:
		frac := new(big.Int).And(bits, new(big.Int).Sub(new(big.Int).Lsh(bigOne, total-8), bigOne))
		char := int(new(big.Int).Rsh(bits, total-8).Int64() & 0x7F)
		return dyadic(neg, frac, 4*(char-64)-int(total-8)), nil
	}
	fracBits, bias := uint(23), 127
	if total == 64 {
		fracBits, bias = 52, 1023
	}
	frac := new(big.Int).And(bits, new(big.Int).Sub(new(big.Int).Lsh(bigOne, fracBits), bigOne))
	exp := int(new(big.Int).Rsh(bits, fracBits).Int64() & int64(1<<(total-1-fracBits)-1))
	switch exp {
	case 1<<(total-1-fracBits) - 1:
		return Num{}, fmt.Errorf("%w: IEEE infinity or NaN has no decimal value", ErrFormat)
	case 0:
		return dyadic(neg, frac, 1-bias-int(fracBits)), nil
	}
	return dyadic(neg, frac.SetBit(frac, int(fracBits), 1), exp-bias-int(fracBits)), nil
}

// DecodeFloat reads a COMP-1 or COMP-2 value as the exact decimal it equals.
//
// A value that needs more than MaxDigits digit positions (0.00001 as binary32 is
// 0.00000999999974737875163555145263671875, 38 positions) cannot be a COBOL
// intermediate: the returned Num carries the exact value with the size-error flag
// set, and the error wraps ErrSizeError. Use DecodeFloatRounded to choose how the
// digits are cut. IEEE infinities and NaN have no decimal value and are an error
// wrapping ErrFormat; negative zero decodes as 0.
func DecodeFloat(b []byte, f FloatFormat) (Num, error) {
	n, err := decodeExact(b, f)
	if err != nil {
		return Num{}, err
	}
	if exceedsDigits(n) {
		n.sizeErr = true
		return n, fmt.Errorf("%w: value needs %d digit positions, limit %d", ErrSizeError, mustTotal(n), MaxDigits)
	}
	return n, nil
}

func mustTotal(n Num) int { _, t := positions(n); return t }

// DecodeFloatRounded decodes and rounds the exact value to scale decimals under
// mode. The result is flagged (and the error wraps ErrSizeError) only when the
// integer part is too large, or when mode is Prohibited and a digit would be
// dropped.
func DecodeFloatRounded(b []byte, f FloatFormat, scale int, mode Rounding) (Num, error) {
	n, err := decodeExact(b, f)
	if err != nil {
		return Num{}, err
	}
	if scale < -maxScaleAbs || scale > maxScaleAbs {
		return Num{}, fmt.Errorf("%w: scale %d out of range", ErrSizeError, scale)
	}
	u, dropped := roundScale(n.unscaled(), n.scale, scale, mode)
	r := Num{u: u, scale: scale}
	r.ip, r.ipSet = intPlaces(r), true
	if exceedsDigits(r) || (mode == Prohibited && dropped) {
		r.sizeErr = true
		return r, fmt.Errorf("%w: rounded value does not fit %d digits", ErrSizeError, MaxDigits)
	}
	return r, nil
}

// roundQuo returns num/den (both positive) rounded under mode for a value of the
// given sign, and whether the division was inexact.
func roundQuo(num, den *big.Int, neg bool, mode Rounding) (*big.Int, bool) {
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Sign() == 0 {
		return q, false
	}
	twice := r.Lsh(r, 1)
	sign := 1
	if neg {
		sign = -1
	}
	if roundUp(mode, sign, twice.Cmp(den), q.Bit(0) == 1) {
		q.Add(q, bigOne)
	}
	return q, true
}

// EncodeFloat writes n as a COMP-1 or COMP-2 value. Most decimals are not
// dyadic, so the caller chooses the rounding: NearestEven is the IEEE default,
// Truncation (toward zero) is what hexadecimal hardware does. Prohibited fails
// when the value is not exactly representable. A value outside the format's range
// is an error wrapping ErrSizeError (no infinity is written), and so is a Num
// carrying a size-error, zero-divisor or invalid flag. An IEEE value too small
// for a normal number becomes a subnormal, or zero with the sign kept.
func EncodeFloat(n Num, f FloatFormat, mode Rounding) ([]byte, error) {
	if f.Size() == 0 {
		return nil, fmt.Errorf("%w: unknown float format %d", ErrFormat, int(f))
	}
	if n.sizeErr || n.divZero || n.invalid {
		return nil, fmt.Errorf("%w: operand carries a failure flag", ErrSizeError)
	}
	neg := n.Sign() < 0
	num, den := new(big.Int).Abs(n.unscaled()), big.NewInt(1)
	if n.scale >= 0 {
		den = new(big.Int).Set(pow10(n.scale))
	} else {
		num.Mul(num, pow10(-n.scale))
	}
	var bits *big.Int
	var err error
	switch {
	case num.Sign() == 0:
		bits = new(big.Int)
	case f.hfp():
		bits, err = encodeHFP(num, den, neg, mode, f.Size())
	default:
		bits, err = encodeIEEE(num, den, neg, mode, f.Size())
	}
	if err != nil {
		return nil, err
	}
	out := make([]byte, f.Size())
	bits.FillBytes(out)
	if f.little() {
		reverse(out)
	}
	return out, nil
}

// log2Floor returns e with 2^e <= num/den < 2^(e+1).
func log2Floor(num, den *big.Int) int {
	e := num.BitLen() - den.BitLen()
	a, b := num, den
	if e >= 0 {
		b = new(big.Int).Lsh(den, uint(e))
	} else {
		a = new(big.Int).Lsh(num, uint(-e))
	}
	if a.Cmp(b) >= 0 {
		return e
	}
	return e - 1
}

// scaledQuo returns round(num / (den * 2^q)).
func scaledQuo(num, den *big.Int, q int, neg bool, mode Rounding) (*big.Int, bool) {
	if q >= 0 {
		return roundQuo(num, new(big.Int).Lsh(den, uint(q)), neg, mode)
	}
	return roundQuo(new(big.Int).Lsh(num, uint(-q)), den, neg, mode)
}

func encodeIEEE(num, den *big.Int, neg bool, mode Rounding, size int) (*big.Int, error) {
	p, bias, expBits := 24, 127, 8
	if size == 8 {
		p, bias, expBits = 53, 1023, 11
	}
	qmin := 1 - bias - (p - 1)
	q := log2Floor(num, den) - (p - 1)
	if q < qmin {
		q = qmin
	}
	m, inexact := scaledQuo(num, den, q, neg, mode)
	if mode == Prohibited && inexact {
		return nil, fmt.Errorf("%w: value is not exactly representable", ErrSizeError)
	}
	if m.BitLen() > p {
		m.Rsh(m, 1)
		q++
	}
	var exp int
	frac := m
	if m.BitLen() == p {
		exp = q + p - 1 + bias
		if exp >= 1<<uint(expBits)-1 {
			return nil, fmt.Errorf("%w: value exceeds the IEEE range", ErrSizeError)
		}
		frac = new(big.Int).SetBit(m, p-1, 0)
	}
	bits := new(big.Int).Lsh(big.NewInt(int64(exp)), uint(p-1))
	bits.Or(bits, frac)
	if neg {
		bits.SetBit(bits, size*8-1, 1)
	}
	return bits, nil
}

func encodeHFP(num, den *big.Int, neg bool, mode Rounding, size int) (*big.Int, error) {
	k := 6
	if size == 8 {
		k = 14
	}
	e2 := log2Floor(num, den)
	e16 := e2/4 + 1
	if e2 < 0 {
		e16 = -((-e2 + 3) / 4) + 1
	}
	m, inexact := scaledQuo(num, den, 4*(e16-k), neg, mode)
	if mode == Prohibited && inexact {
		return nil, fmt.Errorf("%w: value is not exactly representable", ErrSizeError)
	}
	if m.BitLen() > 4*k {
		m.Rsh(m, 4)
		e16++
	}
	char := e16 + 64
	if m.Sign() == 0 || char < 0 || char > 127 {
		return nil, fmt.Errorf("%w: value exceeds the hexadecimal float range", ErrSizeError)
	}
	bits := new(big.Int).Lsh(big.NewInt(int64(char)), uint(4*k))
	bits.Or(bits, m)
	if neg {
		bits.SetBit(bits, size*8-1, 1)
	}
	return bits, nil
}
