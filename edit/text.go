package edit

import (
	"fmt"
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

// maxDigitText bounds the digits read from an alphanumeric source: more than
// this many digits cannot change the low-order digits a numeric receiver keeps.
const maxDigitText = 80

// MoveDec is MOVE of a numeric item to the receiver.
//
//   - NumericEdited: as MoveNum.
//   - Alphanumeric and AlphanumericEdited: the source must be an integer item
//     (picture scale 0, else ErrSource). It is moved as its unsigned digit string,
//     one character per digit of its picture (PIC S9(5) holding -42 sends
//     "00042"), left-justified, padded with spaces or truncated on the right
//     (on the left with JUSTIFIED RIGHT).
//   - Alphabetic and Numeric: ErrCategory. A numeric item never moves into an
//     alphabetic one, and a numeric receiver is filled with Pic.Store.
func (p Picture) MoveDec(d cobolnum.Dec) (string, error) {
	if !d.Valid() {
		return "", fmt.Errorf("%w: the number carries no value", ErrSource)
	}
	switch p.cat {
	case NumericEdited:
		return p.MoveNum(d.Num())
	case Alphanumeric, AlphanumericEdited:
		if d.Pic().Scale != 0 {
			return "", fmt.Errorf("%w: a scaled numeric item cannot be moved to an alphanumeric one", ErrSource)
		}
		digits, _ := digitsOf(d)
		return p.moveChars(digits), nil
	}
	return "", fmt.Errorf("%w: %s receiver", ErrCategory, p.cat)
}

// MoveText is MOVE of an alphanumeric (or alphabetic) value to the receiver.
//
//   - Alphabetic and Alphanumeric: left-justified, padded with spaces on the
//     right or truncated on the right; with JUSTIFIED RIGHT, right-justified,
//     padded on the left or truncated on the left. Sizes are in bytes.
//   - AlphanumericEdited: the characters fill the X, A and 9 positions in
//     order; B inserts a space, 0 and / insert themselves.
//   - NumericEdited: the standard treats the source as an unsigned integer, so
//     src must be digits only (ErrSource otherwise); they are then edited as
//     MoveNum would. Implementations differ for other text, see the book.
//   - Numeric: ErrCategory; use ToNumeric.
func (p Picture) MoveText(src string) (string, error) {
	switch p.cat {
	case Alphabetic, Alphanumeric, AlphanumericEdited:
		return p.moveChars(src), nil
	case NumericEdited:
		n, err := integerText(src)
		if err != nil {
			return "", err
		}
		return p.MoveNum(n)
	}
	return "", fmt.Errorf("%w: %s receiver, use ToNumeric", ErrCategory, p.cat)
}

func (p Picture) moveChars(src string) string {
	if p.cat != AlphanumericEdited {
		return fit(src, len(p.pos), p.opt.JustifiedRight)
	}
	out := make([]byte, len(p.pos))
	j := 0
	for i, ps := range p.pos {
		switch {
		case ps.k == kIns:
			out[i] = ps.ch
		case j < len(src):
			out[i] = src[j]
			j++
		default:
			out[i] = ' '
		}
	}
	return string(out)
}

// fit is the MOVE of a character string into size characters.
func fit(src string, size int, right bool) string {
	switch {
	case len(src) >= size && right:
		return src[len(src)-size:]
	case len(src) >= size:
		return src[:size]
	case right:
		return strings.Repeat(" ", size-len(src)) + src
	}
	return src + strings.Repeat(" ", size-len(src))
}

// integerText reads digits as an unsigned integer Num.
func integerText(src string) (cobolnum.Num, error) {
	if src == "" {
		return cobolnum.Num{}, fmt.Errorf("%w: empty text", ErrSource)
	}
	for i := 0; i < len(src); i++ {
		if src[i] < '0' || src[i] > '9' {
			return cobolnum.Num{}, fmt.Errorf("%w: %q is not an unsigned integer", ErrSource, src)
		}
	}
	if len(src) > maxDigitText {
		src = src[len(src)-maxDigitText:]
	}
	return cobolnum.ParseNum(src)
}

// ToNumeric is MOVE of an alphanumeric value to a numeric item: the text is
// an unsigned integer whose last digit sits at the units position, so a
// receiver keeps the low-order digits and a scaled receiver gets the integer
// in its integer part ("12345" into PIC 9(3)V99 stores 345.00). The text must
// be digits only; anything else returns ErrSource. GnuCOBOL also accepts a
// sign, a decimal point, spaces and separators here; see the book.
func ToNumeric(src string, pic cobolnum.Pic) (cobolnum.Dec, error) {
	if err := pic.Validate(); err != nil {
		return cobolnum.Dec{}, err
	}
	n, err := integerText(src)
	if err != nil {
		return cobolnum.Dec{}, err
	}
	d, _ := pic.Store(n, cobolnum.Truncation)
	return d, nil
}
