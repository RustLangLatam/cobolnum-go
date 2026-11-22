package cobolnum

import (
	"fmt"
	"math/big"
	"strings"
)

// maxParseLen bounds decimal text accepted from outside (input-validation
// boundary: ParseNum never allocates for an attacker-sized literal).
const maxParseLen = 80

// ParseNum reads plain decimal text: [+-]digits[.digits]. No exponent, no
// grouping, no float syntax. The scale of the result is the number of
// fraction digits written.
func ParseNum(s string) (Num, error) {
	if len(s) == 0 || len(s) > maxParseLen {
		return Num{}, fmt.Errorf("%w: length %d", ErrFormat, len(s))
	}
	i, neg := 0, false
	if s[0] == '+' || s[0] == '-' {
		neg, i = s[0] == '-', 1
	}
	var digits strings.Builder
	scale, seenDot := 0, false
	for ; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			digits.WriteByte(c)
			if seenDot {
				scale++
			}
		case c == '.' && !seenDot:
			seenDot = true
		default:
			return Num{}, fmt.Errorf("%w: %q", ErrFormat, s)
		}
	}
	if digits.Len() == 0 {
		return Num{}, fmt.Errorf("%w: %q", ErrFormat, s)
	}
	u, _ := new(big.Int).SetString(digits.String(), 10)
	if neg {
		u.Neg(u)
	}
	// A literal is treated as if it had a PICTURE of the digits as written
	// (SC27-8714-03 sets no other rule): "0.040" has 1 integer and 3 decimal places.
	return Num{u: u, scale: scale, ip: digits.Len() - scale, ipSet: true}, nil
}

// MustNum is ParseNum for literals written in source code; it panics on bad text.
func MustNum(s string) Num {
	n, err := ParseNum(s)
	if err != nil {
		panic(err)
	}
	return n
}

// Plain renders the value as plain decimal text with exactly Scale fraction
// digits ("-12.30"), the stable wire form of a Dec (proto string field).
func (d Dec) Plain() string { return plain(d.unscaledOrZero(), d.pic.Scale) }

func (d Dec) unscaledOrZero() *big.Int {
	if d.u == nil {
		return bigZero
	}
	return d.u
}

func plain(u *big.Int, scale int) string {
	s := new(big.Int).Abs(u).String()
	switch {
	case scale > 0:
		if len(s) <= scale {
			s = strings.Repeat("0", scale-len(s)+1) + s
		}
		s = s[:len(s)-scale] + "." + s[len(s)-scale:]
	case scale < 0 && u.Sign() != 0:
		s += strings.Repeat("0", -scale)
	}
	if u.Sign() < 0 {
		s = "-" + s
	}
	return s
}

// ParseDec parses plain text into the picture with the COBOL store rule
// (truncate, drop high-order digits); sizeErr tells whether digits were lost.
func (p Pic) ParseDec(s string, mode Rounding) (Dec, bool, error) {
	if err := p.Validate(); err != nil {
		return Dec{}, false, err
	}
	n, err := ParseNum(s)
	if err != nil {
		return Dec{}, false, err
	}
	d, se := p.Store(n, mode)
	return d, se, nil
}
