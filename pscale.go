package cobolnum

import (
	"fmt"
	"strings"
)

// maxPicRepeat bounds a repeat count in a picture string: far above any real
// picture, so ParsePic never loops or allocates on hostile text.
const maxPicRepeat = 1000

// ParsePic reads a numeric picture string: an optional S, then 9, V and P
// characters, each with an optional repeat count in parentheses ("S9(5)V99",
// "9(3)PP", "PPP999", "SVPP9").
//
// P positions are scaling positions: they are not stored. The returned Pic holds
// only the stored digits in Digits, and carries the P positions in Scale:
//
//	9(3)PP   Digits 3, Scale -2   (the value is the stored digits times 100)
//	PPP999   Digits 3, Scale 6    (the value is 0.000ddd)
//	SVPP9    Digits 1, Scale 3
//
// Packed, zoned and binary images of the item therefore contain the non-P digits
// only, as COBOL requires. P must be a single run, either leading (before every
// 9) or trailing (after every 9), and V may appear once. Anything else, and
// pictures the runtime cannot honour (see Pic.Validate), is an error.
func ParsePic(s string) (Pic, error) {
	body := s
	signed := false
	if strings.HasPrefix(body, "S") {
		signed, body = true, body[1:]
	}
	chars, err := expandPic(body)
	if err != nil {
		return Pic{}, fmt.Errorf("cobolnum: picture %q: %w", s, err)
	}
	p, err := picFromChars(chars, signed)
	if err != nil {
		return Pic{}, fmt.Errorf("cobolnum: picture %q: %w", s, err)
	}
	return p, p.Validate()
}

// expandPic turns "9(3)V9" into "999V9".
func expandPic(body string) ([]byte, error) {
	var out []byte
	for i := 0; i < len(body); i++ {
		c := body[i]
		if c != '9' && c != 'P' && c != 'V' {
			return nil, fmt.Errorf("unsupported character %q", c)
		}
		n := 1
		if i+1 < len(body) && body[i+1] == '(' {
			end := strings.IndexByte(body[i:], ')')
			if end < 0 {
				return nil, fmt.Errorf("unclosed repeat count")
			}
			n = 0
			digits := body[i+2 : i+end]
			if digits == "" {
				return nil, fmt.Errorf("empty repeat count")
			}
			for _, d := range []byte(digits) {
				if d < '0' || d > '9' {
					return nil, fmt.Errorf("bad repeat count %q", digits)
				}
				n = n*10 + int(d-'0')
				if n > maxPicRepeat {
					return nil, fmt.Errorf("repeat count over %d", maxPicRepeat)
				}
			}
			i += end
		}
		if len(out)+n > 4*maxPicRepeat {
			return nil, fmt.Errorf("picture too long")
		}
		for ; n > 0; n-- {
			out = append(out, c)
		}
	}
	return out, nil
}

func picFromChars(chars []byte, signed bool) (Pic, error) {
	var nines, afterV, ps, vs int
	first9, last9, firstP := -1, -1, -1
	lastP, vIdx := -1, -1
	seenV := false
	for i, c := range chars {
		switch c {
		case '9':
			nines++
			if first9 < 0 {
				first9 = i
			}
			last9 = i
			if seenV {
				afterV++
			}
		case 'P':
			ps++
			if firstP < 0 {
				firstP = i
			}
			lastP = i
		case 'V':
			vs++
			vIdx = i
			seenV = true
		}
	}
	if nines == 0 {
		return Pic{}, fmt.Errorf("no 9 position")
	}
	if vs > 1 {
		return Pic{}, fmt.Errorf("more than one V")
	}
	if ps == 0 {
		return Pic{Digits: nines, Scale: afterV, Signed: signed}, nil
	}
	switch {
	case lastP < first9 && lastP-firstP+1 == ps: // leading run of P
		if vIdx > lastP {
			return Pic{}, fmt.Errorf("decimal point after a leading P")
		}
		return Pic{Digits: nines, Scale: ps + nines, Signed: signed}, nil
	case firstP > last9 && lastP-firstP+1 == ps: // trailing run of P
		if vIdx >= 0 {
			return Pic{}, fmt.Errorf("decimal point before a trailing P (GnuCOBOL rejects it)")
		}
		return Pic{Digits: nines, Scale: -ps, Signed: signed}, nil
	}
	return Pic{}, fmt.Errorf("the P positions must be one leading or one trailing run")
}

// Picture renders the picture in COBOL notation, with the P positions of a
// negative Scale (trailing) or of a Scale above Digits (leading): "S9(5)V9(2)",
// "9(3)P(2)", "VP(2)9(3)". It is the inverse of ParsePic for valid pictures and
// returns "" for an invalid one.
func (p Pic) Picture() string {
	if p.Validate() != nil {
		return ""
	}
	var b strings.Builder
	if p.Signed {
		b.WriteByte('S')
	}
	rep := func(c byte, n int) {
		if n == 1 {
			b.WriteByte(c)
		} else if n > 1 {
			fmt.Fprintf(&b, "%c(%d)", c, n)
		}
	}
	switch {
	case p.Scale < 0:
		rep('9', p.Digits)
		rep('P', -p.Scale)
	case p.Scale > p.Digits:
		b.WriteByte('V')
		rep('P', p.Scale-p.Digits)
		rep('9', p.Digits)
	default:
		rep('9', p.Digits-p.Scale)
		if p.Scale > 0 {
			b.WriteByte('V')
			rep('9', p.Scale)
		}
	}
	return b.String()
}
