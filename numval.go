package cobolnum

import (
	"fmt"
	"math/big"
	"strings"
)

// maxNumvalDigits is the longest digit string NUMVAL accepts: GnuCOBOL's
// numeric literal length (Verified: the 39th digit is the reported position).
const maxNumvalDigits = 38

// Numval is FUNCTION NUMVAL: it reads a free-form numeric string,
//
//	spaces [sign spaces] digits [. digits] spaces
//	spaces digits [. digits] spaces [sign | CR | DB] spaces
//
// where sign is + or -, and CR or DB (uppercase only, Verified) mean negative. A
// digit string has at most 38 digits and at least one. The scale of the result is
// the number of fraction digits written. An invalid string returns a zero Num and
// an error wrapping ErrFormat that names the position TestNumval reports;
// GnuCOBOL returns 0 for it (Verified).
func Numval(s string) (Num, error) { return numval(s, "", false) }

// NumvalC is FUNCTION NUMVAL-C: Numval plus an optional currency string before
// or after the leading sign, and commas between integer digits, which are
// ignored ("$1,234.50" is 1234.50). An empty currency means "$". Several
// currency strings in one value are rejected (GnuCOBOL accepts them; Chosen).
func NumvalC(s, currency string) (Num, error) { return numval(s, currency, true) }

// TestNumval is FUNCTION TEST-NUMVAL: 0 when s is valid for Numval, else the
// 1-based position of the first character that makes it invalid, or len(s)+1
// when it ends too soon (Verified). An empty string counts as one space.
func TestNumval(s string) int { _, pos := parseNumval(s, "", false); return pos }

// TestNumvalC is FUNCTION TEST-NUMVAL-C for NumvalC.
func TestNumvalC(s, currency string) int { _, pos := parseNumval(s, currency, true); return pos }

func numval(s, currency string, c bool) (Num, error) {
	n, pos := parseNumval(s, currency, c)
	if pos != 0 {
		return Num{}, fmt.Errorf("%w: NUMVAL string invalid at position %d", ErrFormat, pos)
	}
	return n, nil
}

func parseNumval(s, currency string, c bool) (Num, int) {
	if s == "" {
		s = " "
	}
	if c && currency == "" {
		currency = "$"
	}
	i := 0
	spaces := func() {
		for i < len(s) && s[i] == ' ' {
			i++
		}
	}
	sign := func() int {
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			v := 1
			if s[i] == '-' {
				v = -1
			}
			i++
			return v
		}
		return 0
	}
	var digits strings.Builder
	scale, seenDot := 0, false
	spaces()
	lead := sign()
	spaces()
	cur := -1 // index of the currency string, when one was read
	if c && strings.HasPrefix(s[i:], currency) {
		cur = i
		i += len(currency)
		spaces()
		if lead == 0 {
			lead = sign()
			spaces()
		}
	}
	neg := lead < 0
	numChars := 0 // digits and the decimal point
	for ; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch >= '0' && ch <= '9':
			if digits.Len() == maxNumvalDigits {
				return Num{}, i + 1
			}
			digits.WriteByte(ch)
			numChars++
			if seenDot {
				scale++
			}
		case ch == '.' && !seenDot:
			seenDot = true
			numChars++
		case c && ch == ',' && !seenDot && digits.Len() > 0:
		default:
			goto number
		}
	}
number:
	if numChars == 0 {
		if cur >= 0 && i == len(s) {
			return Num{}, cur + 1 // currency and nothing else: GnuCOBOL points at the currency (Verified)
		}
		return Num{}, i + 1
	}
	spaces()
	if lead == 0 && i < len(s) {
		switch {
		case s[i] == '+':
			i++
		case s[i] == '-':
			neg = true
			i++
		case strings.HasPrefix(s[i:], "CR"), strings.HasPrefix(s[i:], "DB"):
			neg = true
			i += 2
		case s[i] == 'C' || s[i] == 'D': // half of CR or DB: the second letter is wrong or missing
			return Num{}, i + 2
		}
		spaces()
	}
	if i < len(s) {
		return Num{}, i + 1
	}
	if digits.Len() == 0 { // only a decimal point
		return Num{}, i + 1
	}
	u, _ := new(big.Int).SetString(digits.String(), 10)
	if neg {
		u.Neg(u)
	}
	return Num{u: u, scale: scale, ip: digits.Len() - scale, ipSet: true}, 0
}
