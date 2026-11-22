package edit

import (
	"errors"
	"fmt"
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

// Category is the class of a PICTURE.
type Category int

const (
	// Alphabetic is PIC A(n).
	Alphabetic Category = iota + 1
	// Alphanumeric is a picture of X, A and 9 that is neither all A nor all 9.
	Alphanumeric
	// AlphanumericEdited is an alphanumeric picture with B, 0 or / insertion.
	AlphanumericEdited
	// Numeric is PIC [S]9(n)[V9(m)] with optional P scaling.
	Numeric
	// NumericEdited has at least one editing symbol (Z * + - CR DB, a currency
	// symbol, a point, B 0 / or a comma).
	NumericEdited
)

func (c Category) String() string {
	switch c {
	case Alphabetic:
		return "alphabetic"
	case Alphanumeric:
		return "alphanumeric"
	case AlphanumericEdited:
		return "alphanumeric-edited"
	case Numeric:
		return "numeric"
	case NumericEdited:
		return "numeric-edited"
	}
	return "invalid"
}

var (
	// ErrPicture is wrapped by every error that rejects a PICTURE or Options.
	ErrPicture = errors.New("edit: invalid picture")
	// ErrCategory is returned when the receiver's category does not take the
	// source the method was given.
	ErrCategory = errors.New("edit: receiver category does not accept this source")
	// ErrSource is returned for a source value that cannot be moved: a numeric
	// that carries no value, or text that is not what the receiver needs.
	ErrSource = errors.New("edit: invalid source value")
)

const (
	// maxSize bounds the expanded length of a picture (resource guard, Chosen).
	maxSize = 1 << 16
	// maxEditDigits is the digit-position limit of numeric and numeric-edited
	// pictures: the root package's MaxDigits.
	maxEditDigits = cobolnum.MaxDigits
)

// Options are the compile-time clauses that change how a picture reads and
// how a receiver behaves.
type Options struct {
	// DecimalPointIsComma is SPECIAL-NAMES DECIMAL-POINT IS COMMA: the comma is
	// the decimal point and the period the grouping insertion character.
	DecimalPointIsComma bool
	// Currency is the CURRENCY SIGN string. Empty means "$". It may be several
	// characters (CURRENCY SIGN IS "EUR" WITH PICTURE SYMBOL "U").
	Currency string
	// CurrencySymbol is the PICTURE SYMBOL character. It defaults to Currency
	// when that is a single character, and is required when it is longer.
	CurrencySymbol byte
	// BlankWhenZero is the BLANK WHEN ZERO clause (numeric-edited only).
	BlankWhenZero bool
	// JustifiedRight is JUSTIFIED RIGHT (alphabetic and alphanumeric only).
	JustifiedRight bool
}

type kind uint8

const (
	kNine kind = iota + 1
	kZ
	kStar
	kFloatLead // first symbol of a floating string: never holds a digit
	kFloat     // other symbols of a floating string: digit positions
	kIns       // simple insertion: B 0 / and the grouping separator
	kPoint     // decimal point character
	kCur       // fixed currency string
	kSignLead  // fixed leading + or -
	kSignTrail // fixed trailing + or -
	kCR        // CR (two positions)
	kDB        // DB (two positions)
	kText      // X, A or 9 of an alphanumeric picture
)

type position struct {
	k  kind
	ch byte // symbol character, or the character to print for fixed items
}

// Picture is a parsed PICTURE string with the clauses that affect it. The zero
// value is invalid; build one with Parse. A Picture is immutable and safe for
// concurrent use.
type Picture struct {
	cat       Category
	opt       Options
	pos       []position
	ip        int // digit positions left of the decimal point
	dp        int // digit positions right of the decimal point
	pscl      int // trailing P count (scale is -pscl)
	sign      bool
	star      bool   // zero suppression uses * (pad character '*')
	fsym      string // floating insertion string ("" when there is none)
	fsign     bool   // the floating string is a sign (+ or -)
	fplus     bool   // that sign is '+'
	fstart    int    // index of the first position of the floating string
	fend      int    // index of the last position of the floating string
	hasV      bool   // the picture uses V
	floatPast bool   // the floating string reaches past the decimal point
	trailSign bool   // a trailing + - CR or DB
	cur       string
	point     byte
	pic       cobolnum.Pic
}

// Category returns the picture's category.
func (p Picture) Category() Category { return p.cat }

// Size is the number of characters of the receiver as stored: V and P take no
// space, CR and DB take two, a currency string takes its length.
func (p Picture) Size() int {
	if p.cat == Numeric {
		return p.pic.Digits
	}
	return len(p.pos)
}

// NumericPic returns the numeric picture that holds the value of a Numeric or
// NumericEdited picture: its digit positions, scale and whether it carries a
// sign. It reports false for the other categories.
func (p Picture) NumericPic() (cobolnum.Pic, bool) {
	if p.cat != Numeric && p.cat != NumericEdited {
		return cobolnum.Pic{}, false
	}
	return p.pic, true
}

func perr(format string, a ...interface{}) error {
	return fmt.Errorf("%w: "+format, append([]interface{}{ErrPicture}, a...)...)
}

// printable reports a byte that may be a currency character.
func printable(c byte) bool { return c >= 0x21 && c <= 0x7e }

func (o Options) currency() (str string, sym byte, err error) {
	str = o.Currency
	if str == "" {
		str = "$"
	}
	for i := 0; i < len(str); i++ {
		if !printable(str[i]) {
			return "", 0, perr("currency string %q has a character outside printable ASCII", str)
		}
	}
	sym = o.CurrencySymbol
	if sym == 0 {
		if len(str) != 1 {
			return "", 0, perr("a currency string of %d characters needs a CurrencySymbol", len(str))
		}
		sym = str[0]
	}
	if sym >= 'a' && sym <= 'z' {
		sym -= 'a' - 'A'
	}
	switch c := sym; {
	case !printable(c), c >= '0' && c <= '9':
		return "", 0, perr("%q cannot be a currency picture symbol", c)
	case strings.IndexByte("ABCDENPRSVXZ+-,.*/;()\"'=", c) >= 0:
		return "", 0, perr("%q cannot be a currency picture symbol", c)
	}
	return str, sym, nil
}

// token codes after repetition expansion.
const (
	tCR    = 'c'
	tDB    = 'd'
	tCur   = '$'
	tPoint = 'p' // decimal point
	tGroup = 'g' // grouping insertion (the other of . and ,)
)

// tokenize expands repetition counts and folds case. It returns one byte per
// symbol and, for tPoint and tGroup, nothing else: the printed character is
// decided from Options when the positions are built.
func tokenize(s string, sym byte, dpc bool) ([]byte, error) {
	if s == "" {
		return nil, perr("empty picture")
	}
	var out []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		var tok byte
		switch {
		case c == sym:
			tok = tCur
		case c == 'C' || c == 'D':
			want := byte('R')
			if c == 'D' {
				want = 'B'
			}
			if i+1 >= len(s) || (s[i+1]&^0x20) != want {
				return nil, perr("%c must be followed by %c", c, want)
			}
			i++
			tok = tCR
			if c == 'D' {
				tok = tDB
			}
			if i+1 < len(s) && s[i+1] == '(' {
				return nil, perr("CR and DB cannot be repeated")
			}
		case c == '.' || c == ',':
			if (c == '.') != dpc {
				tok = tPoint
			} else {
				tok = tGroup
			}
		case c == '9' || c == 'Z' || c == '*' || c == '+' || c == '-' || c == 'B' ||
			c == '0' || c == '/' || c == 'V' || c == 'P' || c == 'S' || c == 'X' || c == 'A':
			tok = c
		default:
			return nil, perr("character %q is not a PICTURE symbol", s[i])
		}
		n := 1
		if i+1 < len(s) && s[i+1] == '(' {
			j, v := i+2, 0
			for ; j < len(s) && s[j] >= '0' && s[j] <= '9'; j++ {
				if v = v*10 + int(s[j]-'0'); v > maxSize {
					return nil, perr("repetition count exceeds %d", maxSize)
				}
			}
			if j >= len(s) || s[j] != ')' || j == i+2 {
				return nil, perr("malformed repetition count")
			}
			if v == 0 {
				return nil, perr("repetition count must be at least 1")
			}
			n, i = v, j
		}
		if len(out)+n > maxSize {
			return nil, perr("picture longer than %d characters", maxSize)
		}
		for ; n > 0; n-- {
			out = append(out, tok)
		}
	}
	return out, nil
}

// Parse reads a PICTURE string. Symbols are case-insensitive and may carry
// repetition counts (Z(5)). Every invalid picture or option set returns an
// error wrapping ErrPicture; Parse never panics.
func Parse(pic string, opt Options) (Picture, error) {
	cur, sym, err := opt.currency()
	if err != nil {
		return Picture{}, err
	}
	toks, err := tokenize(pic, sym, opt.DecimalPointIsComma)
	if err != nil {
		return Picture{}, err
	}
	p := Picture{opt: opt, cur: cur, point: '.'}
	if opt.DecimalPointIsComma {
		p.point = ','
	}
	hasText, hasEdit := false, false
	for _, t := range toks {
		switch t {
		case 'X', 'A':
			hasText = true
		case '9', 'S', 'V', 'P':
		default:
			hasEdit = true
		}
	}
	switch {
	case hasText:
		err = p.parseText(toks)
	case hasEdit:
		err = p.parseEdited(toks)
	default:
		err = p.parseNumeric(toks)
	}
	if err != nil {
		return Picture{}, err
	}
	if opt.JustifiedRight && p.cat != Alphabetic && p.cat != Alphanumeric {
		return Picture{}, perr("JUSTIFIED RIGHT applies to alphabetic and alphanumeric items only")
	}
	if opt.BlankWhenZero && p.cat != NumericEdited {
		return Picture{}, perr("BLANK WHEN ZERO applies to numeric-edited items only")
	}
	if opt.BlankWhenZero && p.star {
		return Picture{}, perr("BLANK WHEN ZERO cannot be used with the asterisk")
	}
	return p, nil
}

func (p *Picture) parseText(toks []byte) error {
	allA, ins := true, false
	for _, t := range toks {
		switch t {
		case 'X', '9':
			allA = false
			p.pos = append(p.pos, position{kText, t})
		case 'A':
			p.pos = append(p.pos, position{kText, t})
		case 'B':
			ins = true
			p.pos = append(p.pos, position{kIns, ' '})
		case '0', '/':
			ins = true
			p.pos = append(p.pos, position{kIns, t})
		default:
			return perr("symbol %q is not allowed in an alphabetic or alphanumeric picture", displayTok(t))
		}
	}
	switch {
	case ins:
		p.cat = AlphanumericEdited
	case allA:
		p.cat = Alphabetic
	default:
		p.cat = Alphanumeric
	}
	return nil
}

func displayTok(t byte) string {
	switch t {
	case tCR:
		return "CR"
	case tDB:
		return "DB"
	case tPoint, tGroup:
		return "." // either of . and ,
	}
	return string(rune(t))
}

func (p *Picture) parseNumeric(toks []byte) error {
	nines, after, lead, trail := 0, 0, 0, 0
	v, signed := false, false
	for i, t := range toks {
		switch t {
		case 'S':
			if i != 0 {
				return perr("S must be the first symbol")
			}
			signed = true
		case '9':
			if trail > 0 {
				return perr("9 cannot follow a trailing P")
			}
			nines++
			if v {
				after++
			}
		case 'V':
			if v {
				return perr("V may occur only once")
			}
			v = true
		case 'P':
			if nines == 0 {
				lead++
			} else {
				trail++
			}
			if lead > 0 && trail > 0 {
				return perr("P is leading or trailing, not both")
			}
		}
	}
	if nines == 0 {
		return perr("a numeric picture needs a digit position")
	}
	if nines > maxEditDigits {
		return perr("%d digit positions exceed %d", nines, maxEditDigits)
	}
	if lead > 0 && !v { // leading P: every digit is right of the implied point
		after = nines
	}
	p.cat = Numeric
	p.pic = cobolnum.Pic{Digits: nines, Scale: after + lead - trail, Signed: signed}
	if p.pic.Validate() != nil {
		return perr("scale %d out of range", p.pic.Scale)
	}
	return nil
}
