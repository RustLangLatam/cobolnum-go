package cobolnum

import (
	"fmt"
	"math/big"
	"strings"
)

// digitString returns |u| left-padded with zeros to exactly Digits digits ("" for
// an invalid Dec).
func (d Dec) digitString() string {
	if d.u == nil || d.pic.Digits < 1 {
		return ""
	}
	s := new(big.Int).Abs(d.u).String()
	if len(s) > d.pic.Digits {
		return s
	}
	return strings.Repeat("0", d.pic.Digits-len(s)) + s
}

// Nibble sign codes of packed items.
const (
	signPlus     = 0xC
	signMinus    = 0xD
	signUnsigned = 0xF
)

func (d Dec) negative() bool { return d.pic.Signed && d.unscaledOrZero().Sign() < 0 }

func (d Dec) signNibble() byte {
	switch {
	case !d.pic.Signed:
		return signUnsigned
	case d.negative():
		return signMinus
	}
	return signPlus
}

// Packed is the COMP-3 image: Digits/2+1 bytes, two digits per byte, the last
// nibble is the sign (C plus, D minus, F unsigned); an even digit count gets a
// leading zero nibble. Nil for an invalid Dec.
func (d Dec) Packed() []byte {
	ds := d.digitString()
	if ds == "" {
		return nil
	}
	if len(ds)%2 == 0 {
		ds = "0" + ds
	}
	nib := make([]byte, 0, len(ds)+1)
	for i := 0; i < len(ds); i++ {
		nib = append(nib, ds[i]-'0')
	}
	nib = append(nib, d.signNibble())
	out := make([]byte, 0, len(nib)/2)
	for i := 0; i < len(nib); i += 2 {
		out = append(out, nib[i]<<4|nib[i+1])
	}
	return out
}

// UnpackPacked decodes a COMP-3 image. Every digit nibble must be 0-9. A signed
// picture accepts the IBM sign nibbles A, C, E, F (plus) and B, D (minus); an
// unsigned picture accepts only F and C, so a corrupt or negative image is not
// silently read as an amount (A and E are alternate plus signs that IBM accepts on
// input of a signed item; there is no reason to take them for an unsigned one).
func (p Pic) UnpackPacked(b []byte) (Dec, error) { return p.UnpackPackedWith(b, SignLenient) }

// UnpackPackedWith is UnpackPacked under an explicit invalid-sign policy (see
// SignPolicy).
func (p Pic) UnpackPackedWith(b []byte, pol SignPolicy) (Dec, error) {
	if err := p.Validate(); err != nil {
		return Dec{}, err
	}
	if len(b) != p.Digits/2+1 {
		return Dec{}, fmt.Errorf("%w: packed length %d for %d digits", ErrFormat, len(b), p.Digits)
	}
	var sb strings.Builder
	for i, x := range b {
		hi, lo := x>>4, x&0xF
		if hi > 9 {
			return Dec{}, fmt.Errorf("%w: packed nibble %X", ErrFormat, hi)
		}
		sb.WriteByte('0' + hi)
		if i == len(b)-1 {
			if !p.Signed && lo != 0xF && (lo != 0xC || pol == SignStrict) {
				return Dec{}, fmt.Errorf("%w: sign nibble %X on an unsigned item", ErrFormat, lo)
			}
			if pol == SignStrict && p.Signed && lo != 0xC && lo != 0xD {
				return Dec{}, fmt.Errorf("%w: sign nibble %X is not C or D", ErrFormat, lo)
			}
			return p.finishSigned(sb.String(), lo)
		}
		if lo > 9 {
			return Dec{}, fmt.Errorf("%w: packed nibble %X", ErrFormat, lo)
		}
		sb.WriteByte('0' + lo)
	}
	return Dec{}, ErrFormat
}

func (p Pic) finishSigned(digits string, sign byte) (Dec, error) {
	if len(digits) > p.Digits {
		if strings.Trim(digits[:len(digits)-p.Digits], "0") != "" {
			return Dec{}, fmt.Errorf("%w: padding nibble not zero", ErrFormat)
		}
		digits = digits[len(digits)-p.Digits:]
	}
	u, _ := new(big.Int).SetString(digits, 10)
	switch sign {
	case 0xB, 0xD:
		if !p.Signed {
			return Dec{}, fmt.Errorf("%w: negative sign on unsigned item", ErrFormat)
		}
		u.Neg(u)
	case 0xA, 0xC, 0xE, 0xF:
	default:
		return Dec{}, fmt.Errorf("%w: sign nibble %X", ErrFormat, sign)
	}
	return Dec{pic: p, u: u}, nil
}
