package cobolnum

import (
	"fmt"
	"math/big"
)

// Charset selects the zoned-decimal (USAGE DISPLAY) character set.
type Charset int

const (
	// EBCDIC: digit bytes F0-F9; an overpunched sign is the zone nibble C (plus) or
	// D (minus) of the sign digit.
	EBCDIC Charset = iota
	// ASCII: digit bytes 30-39; a negative sign overpunches the sign digit as
	// 'p'-'y' (0x70+digit), positive stays a plain digit (GnuCOBOL default, verified).
	ASCII
	// ASCIITranslated: the EBCDIC overpunch characters as ASCII text, as written by
	// mainframe-to-ASCII file transfers: positive '{' (0) 'A'-'I' (1-9), negative
	// '}' (0) 'J'-'R' (1-9). Plain digits decode as positive.
	ASCIITranslated
)

// SignPlace is where the sign of a zoned item lives.
type SignPlace int

const (
	// SignTrailing puts the sign on the last digit (or byte); the default.
	SignTrailing SignPlace = iota
	// SignLeading puts the sign on the first digit (or byte).
	SignLeading
)

// ZonedFormat describes a USAGE DISPLAY numeric item.
//
// Decoding is strict by default (digits and the one allowed
// sign form only). Leading spaces, which fixed-width files often carry in numeric
// fields, decode as zeros ONLY when Lenient is set and at least one digit follows
// them; a blank in any other position is always an error, and so is a field of
// nothing but blanks (spaces are not numeric, IS NUMERIC is false).
type ZonedFormat struct {
	Charset  Charset
	Sign     SignPlace // SIGN IS LEADING / TRAILING
	Separate bool      // SIGN IS SEPARATE CHARACTER: one extra '+'/'-' byte, digits plain
	Lenient  bool
	// Policy is the invalid-sign policy of decoding and of class tests. The zero
	// value SignLenient keeps the historical decoding.
	Policy SignPolicy
}

func (f ZonedFormat) blank() byte {
	if f.Charset == EBCDIC {
		return 0x40
	}
	return ' '
}

func (f ZonedFormat) digitByte(v byte) byte {
	if f.Charset == EBCDIC {
		return 0xF0 | v
	}
	return '0' + v
}

func (f ZonedFormat) signByte(neg bool) byte {
	switch {
	case f.Charset == EBCDIC && neg:
		return 0x60
	case f.Charset == EBCDIC:
		return 0x4E
	case neg:
		return '-'
	}
	return '+'
}

// overpunch returns the sign-digit byte of a signed, non-separate item.
func (f ZonedFormat) overpunch(v byte, neg bool) byte {
	switch f.Charset {
	case EBCDIC:
		if neg {
			return 0xD0 | v
		}
		return 0xC0 | v
	case ASCII:
		if neg {
			return 0x70 + v
		}
		return '0' + v
	}
	switch { // ASCIITranslated
	case !neg && v == 0:
		return '{'
	case !neg:
		return 'A' + v - 1
	case v == 0:
		return '}'
	}
	return 'J' + v - 1
}

// unpunch decodes a sign-digit byte into its digit and sign.
func (f ZonedFormat) unpunch(x byte) (v byte, neg, ok bool) {
	switch f.Charset {
	case EBCDIC:
		v = x & 0xF
		switch zone := x >> 4; {
		case zone == 0xC, zone == 0xF && f.Policy == SignLenient, zone == 0xA && f.Policy == SignLenient, zone == 0xE && f.Policy == SignLenient:
			return v, false, v <= 9
		case zone == 0xD, zone == 0xB && f.Policy == SignLenient:
			return v, true, v <= 9
		}
		return 0, false, false
	case ASCII:
		switch {
		case x >= '0' && x <= '9':
			return x - '0', false, true
		case x >= 'p' && x <= 'y':
			return x - 'p', true, true
		}
		return 0, false, false
	}
	switch { // ASCIITranslated
	case x >= '0' && x <= '9':
		return x - '0', false, true
	case x == '{':
		return 0, false, true
	case x >= 'A' && x <= 'I':
		return x - 'A' + 1, false, true
	case x == '}':
		return 0, true, true
	case x >= 'J' && x <= 'R':
		return x - 'J' + 1, true, true
	}
	return 0, false, false
}

// ZonedAs is the USAGE DISPLAY image of d under f: Digits bytes, plus one sign byte
// when f.Separate on a signed item. Nil for an invalid Dec.
func (d Dec) ZonedAs(f ZonedFormat) []byte {
	ds := d.digitString()
	if ds == "" {
		return nil
	}
	out := make([]byte, len(ds))
	for i := range ds {
		out[i] = f.digitByte(ds[i] - '0')
	}
	if !d.pic.Signed {
		return out
	}
	neg := d.negative()
	if f.Separate {
		if f.Sign == SignLeading {
			return append([]byte{f.signByte(neg)}, out...)
		}
		return append(out, f.signByte(neg))
	}
	at := len(out) - 1
	if f.Sign == SignLeading {
		at = 0
	}
	out[at] = f.overpunch(ds[at]-'0', neg)
	return out
}

// UnpackZonedAs decodes a USAGE DISPLAY image under f.
func (p Pic) UnpackZonedAs(b []byte, f ZonedFormat) (Dec, error) {
	if err := p.Validate(); err != nil {
		return Dec{}, err
	}
	sep := f.Separate && p.Signed
	want := p.Digits
	if sep {
		want++
	}
	if len(b) != want {
		return Dec{}, fmt.Errorf("%w: zoned length %d, want %d", ErrFormat, len(b), want)
	}
	neg := false
	if sep {
		var sb byte
		if f.Sign == SignLeading {
			sb, b = b[0], b[1:]
		} else {
			sb, b = b[len(b)-1], b[:len(b)-1]
		}
		switch sb {
		case f.signByte(false):
		case f.signByte(true):
			neg = true
		default:
			return Dec{}, fmt.Errorf("%w: separate sign byte %02X", ErrFormat, sb)
		}
	}
	signAt := -1
	if p.Signed && !sep {
		signAt = len(b) - 1
		if f.Sign == SignLeading {
			signAt = 0
		}
	}
	digits := make([]byte, len(b))
	leading, blanks := f.Lenient, 0
	for i, x := range b {
		if leading && x == f.blank() && i != signAt {
			digits[i] = '0'
			blanks++
			continue
		}
		leading = false
		var v byte
		if i == signAt {
			var ok bool
			if v, neg, ok = f.unpunch(x); !ok {
				return Dec{}, fmt.Errorf("%w: sign digit %02X", ErrFormat, x)
			}
		} else {
			switch {
			case f.Charset == EBCDIC && x>>4 == 0xF && x&0xF <= 9:
				v = x & 0xF
			case f.Charset != EBCDIC && x >= '0' && x <= '9':
				v = x - '0'
			default:
				return Dec{}, fmt.Errorf("%w: zoned byte %02X", ErrFormat, x)
			}
		}
		digits[i] = '0' + v
	}
	if blanks == len(b) { // spaces are not numeric: only leading blanks before a digit are
		return Dec{}, fmt.Errorf("%w: zoned field is all blanks", ErrFormat)
	}
	u, _ := new(big.Int).SetString(string(digits), 10)
	if neg {
		u.Neg(u)
	}
	return Dec{pic: p, u: u}, nil
}

// Zoned is ZonedAs with the default format: sign trailing, overpunched, strict.
func (d Dec) Zoned(cs Charset) []byte { return d.ZonedAs(ZonedFormat{Charset: cs}) }

// UnpackZoned is UnpackZonedAs with the default format.
func (p Pic) UnpackZoned(b []byte, cs Charset) (Dec, error) {
	return p.UnpackZonedAs(b, ZonedFormat{Charset: cs})
}
