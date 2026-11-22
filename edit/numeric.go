package edit

import (
	"fmt"
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

// MoveNum is MOVE of a numeric value to a numeric-edited receiver. The value
// is first stored into the receiver's digit positions with the MOVE rule: the
// decimals that do not fit are truncated, never rounded, and high-order digits
// that do not fit are dropped, without a size error. A negative value whose
// stored digits are all zero is edited as zero.
//
// MoveNum accepts a NumericEdited receiver only; use MoveDec for an
// alphanumeric one. A Num that carries a division by zero or an invalid
// context has no value and returns ErrSource.
func (p Picture) MoveNum(n cobolnum.Num) (string, error) {
	if p.cat != NumericEdited {
		return "", fmt.Errorf("%w: %s receiver, use MoveDec or MoveText", ErrCategory, p.cat)
	}
	if n.DivideByZero() || n.Invalid() {
		return "", fmt.Errorf("%w: the number carries no value", ErrSource)
	}
	d, _ := p.pic.Store(n, cobolnum.Truncation)
	if !d.Valid() {
		return "", fmt.Errorf("%w: the number carries no value", ErrSource)
	}
	digits, neg := digitsOf(d)
	return p.render(digits, neg), nil
}

// digitsOf returns the stored digits of d (zero-padded to its picture) and
// whether it is negative.
func digitsOf(d cobolnum.Dec) (string, bool) {
	s := d.Plain()
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	pic := d.Pic()
	s = strings.Replace(s, ".", "", 1)
	if pic.Scale < 0 && s != "0" {
		s = s[:len(s)+pic.Scale]
	}
	if len(s) > pic.Digits {
		s = s[len(s)-pic.Digits:]
	}
	if len(s) < pic.Digits {
		s = strings.Repeat("0", pic.Digits-len(s)) + s
	}
	return s, neg
}

// render edits digits (exactly ip+dp of them) into the receiver.
func (p Picture) render(digits string, neg bool) string {
	zero := strings.Trim(digits, "0") == ""
	neg = neg && !zero
	n := len(p.pos)
	out := make([]byte, n)
	if zero && p.opt.BlankWhenZero {
		return strings.Repeat(" ", n)
	}
	pad := byte(' ')
	if p.star {
		pad = '*'
	}
	suppress, first, j := true, -1, 0
	shown := func(i int) {
		suppress = false
		if first < 0 {
			first = i
		}
	}
	for i, ps := range p.pos {
		afterPoint := j >= p.ip
		switch ps.k {
		case kNine:
			out[i] = digits[j]
			j++
			shown(i)
		case kZ, kStar, kFloat:
			d := digits[j]
			j++
			if suppress && d == '0' && !(afterPoint && !zero) {
				out[i] = pad
			} else {
				out[i] = d
				shown(i)
			}
		case kFloatLead:
			out[i] = pad
		case kIns:
			out[i] = ps.ch
			if (ps.ch == ',' || ps.ch == '.' || ps.ch == ' ') && suppress {
				out[i] = pad
			}
		case kPoint:
			out[i] = ps.ch
			if !zero && first < 0 {
				shown(i)
			}
		case kCur:
			out[i] = ps.ch
		case kSignLead, kSignTrail:
			out[i] = signChar(ps.ch, neg)
		case kCR, kDB:
			out[i] = ' '
			if neg {
				out[i] = ps.ch
			}
		}
	}
	if suppress && zero {
		return p.allSuppressed(out, pad)
	}
	if p.fsym != "" && first >= 0 {
		sym := p.fsym
		if p.fsign {
			sym = string(signChar(p.fsym[0], neg))
		}
		// The symbol stands immediately left of the first position that shows
		// something, but never to the right of the floating string itself.
		end := first
		if end > p.fend+1 {
			end = p.fend + 1
		}
		// 0 and / insertion characters are never replaced (GnuCOBOL): the
		// symbol stands to their left.
		for end > 0 && p.pos[end-1].k == kIns && (p.pos[end-1].ch == '0' || p.pos[end-1].ch == '/') {
			end--
		}
		if end < p.fstart+len(sym) { // a floating string that starts after the point
			end = p.fstart + len(sym)
		}
		copy(out[end-len(sym):end], sym)
	}
	return string(out)
}

// allSuppressed is the result when no digit position showed a digit: Z gives
// spaces, * gives asterisks except at the decimal point.
func (p Picture) allSuppressed(out []byte, pad byte) string {
	for i, ps := range p.pos {
		if ps.k == kPoint && pad == '*' {
			continue
		}
		out[i] = pad
	}
	return string(out)
}

func signChar(sym byte, neg bool) byte {
	switch {
	case neg:
		return '-'
	case sym == '+':
		return '+'
	}
	return ' '
}

// Deedit is MOVE of a numeric-edited value to a numeric item: it reads the
// text laid out by the receiver's picture and returns the value it holds. The
// result's picture has the edited picture's digit positions and scale, and is
// signed when the picture has a sign symbol; store it into the real receiver
// with Pic.Store (a MOVE truncates, it does not round).
//
// Insertion characters, currency and the decimal point are not inspected. A
// digit position must hold a digit, a space, an asterisk or the floating
// symbol; a sign position must hold what the picture can produce. Any other
// text returns ErrSource.
func (p Picture) Deedit(s string) (cobolnum.Dec, error) {
	if p.cat != NumericEdited {
		return cobolnum.Dec{}, fmt.Errorf("%w: %s receiver", ErrCategory, p.cat)
	}
	if len(s) != len(p.pos) {
		return cobolnum.Dec{}, fmt.Errorf("%w: %d characters for a picture of %d", ErrSource, len(s), len(p.pos))
	}
	if strings.Trim(s, " ") == "" { // an all-space result is a zero that was suppressed
		return p.pic.Zero(), nil
	}
	digits := make([]byte, 0, p.ip+p.dp)
	neg := false
	for i, ps := range p.pos {
		c := s[i]
		switch ps.k {
		case kNine:
			if c < '0' || c > '9' {
				return cobolnum.Dec{}, bad(s, i)
			}
			digits = append(digits, c)
		case kZ, kStar, kFloat:
			switch {
			case c >= '0' && c <= '9':
				digits = append(digits, c)
			case c == ' ' || c == '*' || (ps.k == kFloat && p.floatChar(c)):
				digits = append(digits, '0')
				neg = neg || (ps.k == kFloat && c == '-')
			default:
				return cobolnum.Dec{}, bad(s, i)
			}
		case kIns:
			// a floating sign may stand where an insertion character would be
			neg = neg || (p.fsign && i <= p.fend && c == '-')
		case kFloatLead:
			if c != ' ' && c != '*' && !p.floatChar(c) {
				return cobolnum.Dec{}, bad(s, i)
			}
			neg = neg || c == '-'
		case kSignLead, kSignTrail:
			switch {
			case c == '-':
				neg = true
			case c == '*', c == ' ' && ps.ch == '-', c == '+' && ps.ch == '+':
			default:
				return cobolnum.Dec{}, bad(s, i)
			}
		case kCR, kDB:
			if ps.ch != 'C' && ps.ch != 'D' {
				continue // the second character is read with the first
			}
			switch pair := strings.ToUpper(s[i : i+2]); {
			case pair == "  " || pair == "**":
			case pair == string([]byte{ps.ch, p.pos[i+1].ch}):
				neg = true
			default:
				return cobolnum.Dec{}, bad(s, i)
			}
		}
	}
	if len(digits) == 0 {
		return cobolnum.Dec{}, bad(s, 0)
	}
	// A trailing P stands for integer zeros that are never stored.
	text := string(digits[:p.ip]) + strings.Repeat("0", p.pscl)
	if p.dp > 0 {
		text += "." + string(digits[p.ip:])
	}
	if p.ip == 0 {
		text = "0" + text
	}
	num, err := cobolnum.ParseNum(sign(neg) + text)
	if err != nil {
		return cobolnum.Dec{}, err
	}
	d, _ := p.pic.Store(num, cobolnum.Truncation)
	return d, nil
}

func sign(neg bool) string {
	if neg {
		return "-"
	}
	return ""
}

func bad(s string, i int) error {
	return fmt.Errorf("%w: %q at position %d", ErrSource, s, i)
}

// floatChar reports whether c can appear inside the floating string.
func (p Picture) floatChar(c byte) bool {
	if p.fsign {
		return c == '+' || c == '-' || c == ' '
	}
	return strings.IndexByte(p.fsym, c) >= 0
}
