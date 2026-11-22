package ebcdic

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// DefaultSub is the EBCDIC SUB control byte, the default substitute for a
// character a page cannot encode.
const DefaultSub = 0x3F

// PassThroughCCSID is the IBM i job CCSID that means "no conversion".
const PassThroughCCSID = 65535

// ErrInvalidCodePage is returned by the methods of a zero CodePage.
var ErrInvalidCodePage = errors.New("ebcdic: zero CodePage; get one from Lookup")

// UnmappableError reports a character that Encode could not map under a
// strict policy.
type UnmappableError struct {
	CCSID   int
	Offset  int  // byte offset of the character in the input
	Rune    rune // the character; utf8.RuneError when Invalid
	Invalid bool // the input byte was not valid UTF-8
}

// Error describes the character, its byte offset and the CCSID.
func (e *UnmappableError) Error() string {
	if e.Invalid {
		return fmt.Sprintf("ebcdic: invalid UTF-8 at byte %d (CCSID %d)", e.Offset, e.CCSID)
	}
	return fmt.Sprintf("ebcdic: U+%04X at byte %d has no mapping in CCSID %d", e.Rune, e.Offset, e.CCSID)
}

type page struct {
	ccsid  int
	name   string
	region string
	euro   bool
	raw    bool // pass-through
	source string
	dec    [256]uint16 // byte to code point
	enc    [256]uint32 // code point<<8 | byte, sorted by code point
}

var passThrough = page{ccsid: PassThroughCCSID, name: "IBM65535", region: "No conversion (IBM i)", raw: true}

// CodePage is an EBCDIC code page plus the policy for unmappable characters.
// Get one with Lookup; the zero value is not usable.
type CodePage struct {
	p      *page
	strict bool
	sub    byte
}

// Lookup returns the page for a CCSID. The default policy substitutes
// DefaultSub.
func Lookup(ccsid int) (CodePage, bool) {
	if ccsid == PassThroughCCSID {
		return CodePage{p: &passThrough, sub: DefaultSub}, true
	}
	for i := range pages {
		if pages[i].ccsid == ccsid {
			return CodePage{p: &pages[i], sub: DefaultSub}, true
		}
	}
	return CodePage{}, false
}

// All returns every supported page in CCSID order, pass-through last.
func All() []CodePage {
	out := make([]CodePage, 0, len(pages)+1)
	for i := range pages {
		out = append(out, CodePage{p: &pages[i], sub: DefaultSub})
	}
	return append(out, CodePage{p: &passThrough, sub: DefaultSub})
}

// CCSID returns the page's coded character set ID, or 0 for a zero CodePage.
func (c CodePage) CCSID() int {
	if c.p == nil {
		return 0
	}
	return c.p.ccsid
}

// Name returns the IBM name, for example "IBM037".
func (c CodePage) Name() string {
	if c.p == nil {
		return ""
	}
	return c.p.name
}

// Region returns the countries or use the page serves.
func (c CodePage) Region() string {
	if c.p == nil {
		return ""
	}
	return c.p.region
}

// Euro reports whether the page carries the euro sign (CCSIDs 1140 to 1149).
func (c CodePage) Euro() bool { return c.p != nil && c.p.euro }

// PassThrough reports whether the page is CCSID 65535, which does no
// conversion.
func (c CodePage) PassThrough() bool { return c.p != nil && c.p.raw }

// Source names the upstream file and git blob the table came from, relative
// to SourceRevision. It is empty for the pass-through page.
func (c CodePage) Source() string {
	if c.p == nil {
		return ""
	}
	return c.p.source
}

// Strict returns the page with a policy that makes Encode fail on an
// unmappable character.
func (c CodePage) Strict() CodePage {
	c.strict = true
	return c
}

// Substitute returns the page with a policy that writes b for each
// unmappable character (any byte, including 0x00).
func (c CodePage) Substitute(b byte) CodePage {
	c.strict, c.sub = false, b
	return c
}

// Decode converts EBCDIC bytes to a UTF-8 string. Every byte maps to a
// character, so the error is only ErrInvalidCodePage. On the pass-through
// page the result is a byte-for-byte copy and may not be valid UTF-8.
func (c CodePage) Decode(b []byte) (string, error) {
	p := c.p
	if p == nil {
		return "", ErrInvalidCodePage
	}
	if p.raw {
		return string(b), nil
	}
	var sb strings.Builder
	sb.Grow(len(b))
	for _, x := range b {
		sb.WriteRune(rune(p.dec[x]))
	}
	return sb.String(), nil
}

// AppendDecode appends the UTF-8 form of b to dst. It does not allocate when
// dst has room (the output is at most 3 bytes per input byte).
func (c CodePage) AppendDecode(dst, b []byte) ([]byte, error) {
	p := c.p
	if p == nil {
		return dst, ErrInvalidCodePage
	}
	if p.raw {
		return append(dst, b...), nil
	}
	for _, x := range b {
		r := rune(p.dec[x])
		if r < utf8.RuneSelf {
			dst = append(dst, byte(r))
			continue
		}
		var tmp [utf8.UTFMax]byte
		n := utf8.EncodeRune(tmp[:], r)
		dst = append(dst, tmp[:n]...)
	}
	return dst, nil
}

// Encode converts a UTF-8 string to EBCDIC bytes under the page's policy.
func (c CodePage) Encode(s string) ([]byte, error) {
	return c.AppendEncode(make([]byte, 0, len(s)), s)
}

// AppendEncode appends the EBCDIC form of s to dst. It does not allocate when
// dst has room (one byte per character). Under a strict policy an unmappable
// character returns *UnmappableError and dst unchanged.
func (c CodePage) AppendEncode(dst []byte, s string) ([]byte, error) {
	p := c.p
	if p == nil {
		return dst, ErrInvalidCodePage
	}
	if p.raw {
		return append(dst, s...), nil
	}
	out := dst
	for i := 0; i < len(s); {
		r, size := rune(s[i]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(s[i:])
		}
		var err error
		if out, err = c.put(out, r, size == 1 && r == utf8.RuneError, i); err != nil {
			return dst, err
		}
		i += size
	}
	return out, nil
}

// appendEncodeBytes is AppendEncode for a byte slice, so the streaming writer
// does not copy its input into a string. off is added to error offsets.
func (c CodePage) appendEncodeBytes(dst, s []byte, off int) ([]byte, error) {
	if c.p.raw {
		return append(dst, s...), nil
	}
	out := dst
	for i := 0; i < len(s); {
		r, size := rune(s[i]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRune(s[i:])
		}
		var err error
		if out, err = c.put(out, r, size == 1 && r == utf8.RuneError, off+i); err != nil {
			return dst, err
		}
		i += size
	}
	return out, nil
}

// put appends the byte for r, or applies the policy when r has no mapping.
func (c CodePage) put(dst []byte, r rune, invalid bool, offset int) ([]byte, error) {
	if !invalid {
		if b, ok := c.p.lookup(r); ok {
			return append(dst, b), nil
		}
	}
	if c.strict {
		return dst, &UnmappableError{CCSID: c.p.ccsid, Offset: offset, Rune: r, Invalid: invalid}
	}
	return append(dst, c.sub), nil
}

// lookup binary-searches the sorted encode table.
func (p *page) lookup(r rune) (byte, bool) {
	lo, hi := 0, len(p.enc)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if rune(p.enc[mid]>>8) < r {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(p.enc) && rune(p.enc[lo]>>8) == r {
		return byte(p.enc[lo]), true
	}
	return 0, false
}
