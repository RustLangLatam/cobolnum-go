package cobolnum

import (
	"fmt"
	"math/big"
)

// BinarySize is the rule that gives the byte width of a COMP, BINARY or COMP-5
// item from its digit count. Compilers differ; the three rules are GnuCOBOL's
// binary-size option values, and IBM Enterprise COBOL uses Size248.
type BinarySize int

const (
	// Size1248 is the GnuCOBOL default: 1-2 digits 1 byte, 3-4 digits 2, 5-9 digits
	// 4, 10-18 digits 8.
	Size1248 BinarySize = iota
	// Size248 starts at the halfword: 1-4 digits 2 bytes, 5-9 digits 4, 10-18 digits
	// 8. IBM Enterprise COBOL sizes binary items this way, and so does GnuCOBOL
	// with -std=ibm, -std=mvs or -std=rm.
	Size248
	// Size1to8 is GnuCOBOL's "1--8" (-std=mf): the smallest width from 1 to 8 bytes
	// whose range holds every PIC value, so 3, 5, 6 and 7 byte items exist.
	Size1to8
)

// maxBinaryDigits is the largest digit count of a binary item (GnuCOBOL refuses
// more, and 18 digits are the most an 8-byte item holds).
const maxBinaryDigits = 18

// BinaryFormat describes a COMP, COMP-4, BINARY or COMP-5 item.
//
//	COMP, COMP-4, BINARY, IBM TRUNC(STD):   BinaryFormat{}
//	COMP, IBM TRUNC(BIN) or TRUNC(OPT):     BinaryFormat{Trunc: TruncBIN}
//	COMP-5 (native binary, big-endian):     BinaryFormat{Trunc: TruncBIN}
//	COMP-5 on a little-endian machine:      BinaryFormat{Trunc: TruncBIN, Little: true}
//
// COMP-5 never truncates to the picture, so it is always TruncBIN. TRUNC(OPT) is
// modelled as TruncBIN (Chosen, see TruncMode).
type BinaryFormat struct {
	// Size is the byte width, 1 to 8. Zero derives it from the picture with Rule.
	Size int
	// Rule sizes the item from its digit count when Size is zero.
	Rule BinarySize
	// Trunc is the compiler's truncation of binary items (TRUNC, binary-truncate).
	Trunc TruncMode
	// Little selects little-endian byte order. The default is big-endian, which is
	// what COMP and BINARY use on IBM systems and under GnuCOBOL's default
	// binary-byteorder.
	Little bool
}

// BinaryBytes returns the byte width of a binary item of this picture under rule:
// 0 when the picture is invalid or has more than 18 digits.
func (p Pic) BinaryBytes(rule BinarySize) int {
	if p.Validate() != nil || p.Digits > maxBinaryDigits {
		return 0
	}
	switch rule {
	case Size248:
		switch {
		case p.Digits <= 4:
			return 2
		case p.Digits <= 9:
			return 4
		}
		return 8
	case Size1to8:
		max := new(big.Int).Sub(pow10(p.Digits), bigOne)
		for w := 1; w <= 8; w++ {
			if p.binaryRange(w).fits(max, p.Signed) {
				return w
			}
		}
		return 8
	}
	switch {
	case p.Digits <= 2:
		return 1
	case p.Digits <= 4:
		return 2
	case p.Digits <= 9:
		return 4
	}
	return 8
}

type binRange struct{ lo, hi *big.Int } // lo inclusive, hi exclusive

func (p Pic) binaryRange(w int) binRange {
	bits := uint(w * 8)
	if !p.Signed {
		return binRange{lo: new(big.Int), hi: new(big.Int).Lsh(bigOne, bits)}
	}
	hi := new(big.Int).Lsh(bigOne, bits-1)
	return binRange{lo: new(big.Int).Neg(hi), hi: hi}
}

// fits reports whether magnitude m (and -m when signed) is inside the range.
func (r binRange) fits(m *big.Int, signed bool) bool {
	if m.Cmp(r.hi) >= 0 {
		return false
	}
	return !signed || new(big.Int).Neg(m).Cmp(r.lo) >= 0
}

func (f BinaryFormat) width(p Pic) int {
	if f.Size != 0 {
		if f.Size < 1 || f.Size > 8 {
			return 0
		}
		return f.Size
	}
	return p.BinaryBytes(f.Rule)
}

// wideBinary returns the picture of a TRUNC(BIN) item: Digits widened to the
// capacity of w bytes, so the Dec invariant |value| < 10^Digits holds.
func (p Pic) wideBinary(w int) Pic {
	r := p.binaryRange(w)
	m := new(big.Int).Sub(r.hi, bigOne)
	if p.Signed {
		if a := new(big.Int).Neg(r.lo); a.Cmp(m) > 0 {
			m = a
		}
	}
	if d := numDigits(m); d > p.Digits {
		p.Digits = d
	}
	return p
}

// StoreBinaryAs stores n into a binary item described by f and returns the value
// and the size-error condition.
//
// Under TruncSTD the value is truncated to the picture's digits like a DISPLAY
// item: 12345 into PIC 9(4) COMP gives 2345 and a size error (GnuCOBOL with
// binary-truncate yes, IBM TRUNC(STD)). Under TruncBIN there is no truncation to
// the picture; the value is limited by the binary capacity only. An out-of-range
// value sets the size error and the returned Dec holds the value wrapped to the
// width in two's complement, which is what GnuCOBOL stores when the statement has
// no ON SIZE ERROR phrase (Verified). The Dec then carries a widened picture, as
// UnpackBinaryAs's does. An unsigned item stores the absolute value. Use SetBinaryAs
// for the ON SIZE ERROR behaviour. This is the module's only binary store.
//
// An invalid picture, a width outside 1..8, more than 18 digits, or a zero
// divisor result return the invalid Dec{} and a size error.
func (p Pic) StoreBinaryAs(n Num, mode Rounding, f BinaryFormat) (Dec, bool) {
	w := f.width(p)
	if p.Validate() != nil || w == 0 || n.divZero {
		return Dec{}, true
	}
	if f.Trunc == TruncSTD {
		d, se := p.Store(n, mode)
		d.bin = w
		return d, se
	}
	scaled, dropped := roundScale(n.unscaled(), n.scale, p.Scale, mode)
	se := n.sizeErr || (mode == Prohibited && dropped)
	if !p.Signed && scaled.Sign() < 0 {
		scaled = new(big.Int).Neg(scaled)
	}
	r := p.binaryRange(w)
	if scaled.Cmp(r.lo) < 0 || scaled.Cmp(r.hi) >= 0 {
		se = true
		span := new(big.Int).Lsh(bigOne, uint(w*8))
		scaled = new(big.Int).Mod(scaled, span) // Euclidean: 0 <= scaled < span
		if p.Signed && scaled.Cmp(r.hi) >= 0 {
			scaled.Sub(scaled, span)
		}
	}
	return Dec{pic: p.wideBinary(w), u: scaled, bin: w, declared: p.Digits}, se
}

// SetBinaryAs is StoreBinaryAs with ON SIZE ERROR handling, like Dec.Set: a zero
// divisor never stores, and with onSizeError a size error keeps d unchanged. It
// stores into the receiver's declared picture and keeps the width the receiver was
// stored with (unless f.Size says otherwise), so SetBinaryAs gives exactly what
// StoreBinaryAs gives for that picture and width; under TRUNC(STD) a receiver
// that TRUNC(BIN) widened is still truncated to its declared digits.
func (d Dec) SetBinaryAs(n Num, mode Rounding, f BinaryFormat, onSizeError bool) (Dec, bool) {
	if n.divZero {
		return d, true
	}
	if f.Size == 0 && d.bin != 0 {
		f.Size = d.bin // keep the width the receiver was stored with
	}
	p := d.pic
	if d.declared != 0 {
		p.Digits = d.declared
	}
	v, se := p.StoreBinaryAs(n, mode, f)
	if se && onSizeError {
		return d, true
	}
	return v, se
}

// BinaryAs encodes d as a binary item: two's complement for a signed picture,
// unsigned otherwise, f.Size bytes (or the width d was stored with, or the width
// the picture gives under f.Rule), big-endian unless f.Little. It returns an
// error wrapping ErrSizeError when the value does not fit the width, and an error
// for an invalid Dec.
func (d Dec) BinaryAs(f BinaryFormat) ([]byte, error) {
	if !d.Valid() {
		return nil, fmt.Errorf("%w: invalid Dec", ErrFormat)
	}
	w := f.Size
	if w == 0 {
		w = d.bin
	}
	if w == 0 {
		w = d.pic.BinaryBytes(f.Rule)
	}
	if w < 1 || w > 8 {
		return nil, fmt.Errorf("%w: no binary width for %s", ErrFormat, d.pic.Picture())
	}
	if r := d.pic.binaryRange(w); d.u.Cmp(r.lo) < 0 || d.u.Cmp(r.hi) >= 0 {
		return nil, fmt.Errorf("%w: %s does not fit %d bytes", ErrSizeError, d.Plain(), w)
	}
	v := d.u
	if v.Sign() < 0 {
		v = new(big.Int).Add(v, new(big.Int).Lsh(bigOne, uint(w*8)))
	}
	out := make([]byte, w)
	v.FillBytes(out)
	if f.Little {
		reverse(out)
	}
	return out, nil
}

func reverse(b []byte) {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
}

// UnpackBinaryAs decodes a binary item. The length of b must equal the width
// (f.Size, or the picture's width under f.Rule). Under TruncBIN the whole binary
// range is accepted and the Dec carries the widened picture of StoreBinaryAs.
// Under TruncSTD a value with more digits than the picture is an error wrapping
// ErrFormat (Chosen: GnuCOBOL reads such a field as the full binary value in a
// MOVE and as the truncated value in DISPLAY, so there is no single answer).
func (p Pic) UnpackBinaryAs(b []byte, f BinaryFormat) (Dec, error) {
	if err := p.Validate(); err != nil {
		return Dec{}, err
	}
	w := f.width(p)
	if w == 0 {
		return Dec{}, fmt.Errorf("%w: no binary width for %s", ErrFormat, p.Picture())
	}
	if len(b) != w {
		return Dec{}, fmt.Errorf("%w: binary length %d, want %d", ErrFormat, len(b), w)
	}
	raw := make([]byte, w)
	copy(raw, b)
	if f.Little {
		reverse(raw)
	}
	v := new(big.Int).SetBytes(raw)
	if p.Signed && v.Cmp(p.binaryRange(w).hi) >= 0 {
		v.Sub(v, new(big.Int).Lsh(bigOne, uint(w*8)))
	}
	if f.Trunc == TruncSTD {
		if v.CmpAbs(pow10(p.Digits)) >= 0 {
			return Dec{}, fmt.Errorf("%w: binary value %s exceeds %d digits under TRUNC(STD)", ErrFormat, v, p.Digits)
		}
		return Dec{pic: p, u: v, bin: w}, nil
	}
	return Dec{pic: p.wideBinary(w), u: v, bin: w, declared: p.Digits}, nil
}
