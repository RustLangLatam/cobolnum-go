package cobolnum

import (
	"errors"
	"fmt"
	"math/big"
)

// MaxDigits is the largest PIC digit count (IBM ARITH(EXTEND)).
const MaxDigits = 31

// maxPicScale bounds a PIC scale (implied decimals V, or P positions): a resource
// guard far above any real picture.
const maxPicScale = 62

// Pic is the numeric picture of a COBOL item: PIC [S]9(Digits) with Scale implied
// decimal digits (V). Scale may be negative (trailing P) or exceed Digits
// (leading P).
type Pic struct {
	Digits int
	Scale  int
	Signed bool
}

// Validate reports a picture the runtime cannot honour. Zero, Store, StoreBinary
// and ParseDec never panic on an invalid picture: they return the invalid Dec{}
// (and a size error / error), so a bad constant cannot crash a program.
func (p Pic) Validate() error {
	if p.Digits < 1 || p.Digits > MaxDigits {
		return fmt.Errorf("cobolnum: PIC digits %d outside 1..%d", p.Digits, MaxDigits)
	}
	if p.Scale < -maxPicScale || p.Scale > maxPicScale {
		return fmt.Errorf("cobolnum: PIC scale %d outside %d..%d", p.Scale, -maxPicScale, maxPicScale)
	}
	return nil
}

// Dec is a value of a Pic. Invariant: |unscaled| < 10^Digits, and it is
// non-negative when the Pic is unsigned. The zero Dec is invalid (Valid reports
// false); use Pic.Zero. A COMP item stored under TRUNC(BIN) carries the widened
// picture of its binary capacity (see StoreBinary), so the invariant holds too.
type Dec struct {
	pic Pic
	u   *big.Int
	// bin is the byte width of the binary item that produced the Dec (set by
	// StoreBinaryAs); zero for every other Dec. It lets Binary encode a widened
	// TRUNC(BIN) value at the width it was stored with.
	bin int
}

// Valid reports whether d was produced for a valid picture.
func (d Dec) Valid() bool { return d.u != nil }

// Zero returns the zero value of p (COBOL INITIALIZE of a numeric item); the
// invalid Dec{} when p is invalid.
func (p Pic) Zero() Dec {
	if p.Validate() != nil {
		return Dec{}
	}
	return Dec{pic: p, u: new(big.Int)}
}

// Pic returns the picture.
func (d Dec) Pic() Pic { return d.pic }

// Num returns the value as an exact intermediate.
func (d Dec) Num() Num {
	ip := d.pic.Digits - d.pic.Scale
	if ip < 0 {
		ip = 0
	}
	if d.u == nil {
		return Num{scale: d.pic.Scale, ip: ip, ipSet: true}
	}
	return Num{u: d.u, scale: d.pic.Scale, ip: ip, ipSet: true}
}

// Cmp compares by numeric value.
func (d Dec) Cmp(o Dec) int { return d.Num().Cmp(o.Num()) }

// Store is the COBOL store rule: round (default: truncate) to the picture's
// scale, then drop high-order digits that do not fit. sizeErr is true when a
// high-order digit was lost, when the operand carried a size error, or when
// Prohibited would have dropped digits. The returned Dec is what COBOL stores
// when ON SIZE ERROR is NOT specified (the truncated value); with ON SIZE ERROR
// the caller must keep the old value, which is what Set does.
// An unsigned picture stores the absolute value.
//
// A Num that is the result of a division by zero has no value: Store returns the
// invalid Dec{} with sizeErr=true. Use Set, which leaves the receiver unchanged.
func (p Pic) Store(n Num, mode Rounding) (v Dec, sizeErr bool) {
	if p.Validate() != nil || n.divZero {
		return Dec{}, true
	}
	scaled, dropped := roundScale(n.unscaled(), n.scale, p.Scale, mode)
	sizeErr = n.sizeErr || (mode == Prohibited && dropped)
	limit := pow10(p.Digits)
	if scaled.CmpAbs(limit) >= 0 {
		sizeErr = true
		scaled = new(big.Int).Rem(scaled, limit) // Rem keeps the dividend's sign
	}
	if !p.Signed && scaled.Sign() < 0 {
		scaled = new(big.Int).Neg(scaled)
	}
	return Dec{pic: p, u: scaled}, sizeErr
}

// Set assigns n to d's picture. A zero-divisor result never stores: d is returned
// unchanged and the size-error condition is reported, with or without ON SIZE
// ERROR (COBOL leaves the receiver undefined; this runtime keeps it). Other size
// errors follow COBOL: with onSizeError (the phrase is present) d is unchanged;
// without it the truncated value is stored. The bool is the size-error condition
// either way.
func (d Dec) Set(n Num, mode Rounding, onSizeError bool) (Dec, bool) {
	if n.divZero {
		return d, true
	}
	v, se := d.pic.Store(n, mode)
	if se && onSizeError {
		return d, true
	}
	return v, se
}

// Divide implements DIVIDE ... GIVING quotient REMAINDER r: the quotient is
// truncated to q's scale (never rounded, as GnuCOBOL does) and
// remainder = dividend - quotient*divisor, computed exactly with unbounded
// integers (no 31-digit limit). A size error (zero divisor or quotient overflow)
// is reported and the remainder is zero.
func Divide(dividend, divisor Num, q Pic) (quot Dec, rem Num, sizeErr bool) {
	if q.Validate() != nil || divisor.Sign() == 0 || dividend.sizeErr || divisor.sizeErr {
		return Dec{}, Num{}, true
	}
	e := q.Scale - dividend.scale + divisor.scale
	if abs(e) > 2*maxScaleAbs {
		return Dec{}, Num{}, true
	}
	num, den := dividend.unscaled(), divisor.unscaled()
	if e >= 0 {
		num = new(big.Int).Mul(num, pow10(e))
	} else {
		den = new(big.Int).Mul(den, pow10(-e))
	}
	qu := new(big.Int).Quo(num, den)
	quot, sizeErr = q.Store(Num{u: qu, scale: q.Scale}, Truncation)
	if sizeErr {
		return quot, Num{}, true
	}
	// The remainder uses the signed quotient, before an unsigned receiving field
	// drops the sign (GnuCOBOL-verified), and plain big.Int arithmetic.
	prod := Num{u: new(big.Int).Mul(qu, divisor.unscaled()), scale: q.Scale + divisor.scale}
	x, y := align(dividend, prod)
	rem = Num{u: new(big.Int).Sub(x, y), scale: maxScale(dividend, prod)}
	return quot, rem, false
}

// TruncMode is the compiler option TRUNC for COMP/BINARY items.
type TruncMode int

const (
	// TruncSTD truncates to the PIC digit count like a DISPLAY item (IBM TRUNC(STD)).
	TruncSTD TruncMode = iota
	// TruncBIN lets the value use the full binary capacity of the storage size
	// (IBM TRUNC(BIN)). TRUNC(OPT) is undefined above the PIC, so it is modelled
	// the same as BIN: the compiler may skip the truncation.
	TruncBIN
)

// StoreBinary stores into a COMP/BINARY item of size bytes (1, 2, 4 or 8). Under
// TruncBIN the returned Dec carries the widened picture of the storage capacity
// (a halfword unsigned item is 5 digits wide), so the Dec invariant holds;
// out-of-capacity values and invalid arguments return the invalid Dec{} and a
// size error.
func (p Pic) StoreBinary(n Num, mode Rounding, size int, t TruncMode) (Dec, bool) {
	if t == TruncSTD {
		return p.Store(n, mode)
	}
	if p.Validate() != nil || n.divZero || (size != 1 && size != 2 && size != 4 && size != 8) {
		return Dec{}, true
	}
	scaled, dropped := roundScale(n.unscaled(), n.scale, p.Scale, mode)
	bits := uint(size*8 - 1)
	if !p.Signed {
		bits++
	}
	hi := new(big.Int).Lsh(bigOne, bits) // exclusive upper bound
	lo := new(big.Int)
	if p.Signed {
		lo.Neg(hi)
	}
	if scaled.Cmp(lo) < 0 || scaled.Cmp(hi) >= 0 {
		return Dec{}, true
	}
	wide := p
	if d := numDigits(new(big.Int).Sub(hi, bigOne)); d > wide.Digits {
		wide.Digits = d
	}
	if wide.Digits > MaxDigits { // an 8-byte item is 20 digits: always within range
		return Dec{}, true
	}
	return Dec{pic: wide, u: scaled, bin: size}, n.sizeErr || (mode == Prohibited && dropped)
}

// ErrFormat is returned for malformed decimal text or bytes.
var ErrFormat = errors.New("cobolnum: malformed numeric")

// ErrSizeError is returned (wrapped) when a value does not fit the target of an
// encoder or a decoder: a binary item too narrow, a float outside its range, a
// decoded value with more than MaxDigits digit positions.
var ErrSizeError = errors.New("cobolnum: size error")
