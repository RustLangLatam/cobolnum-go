package record

import (
	"bytes"
	"fmt"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
)

// Cond evaluates a level 88 condition name, given as a reference
// ("ACTIVE", "ACTIVE OF STATUS (2)"). It is true when the value of the item
// that owns the condition equals one of its values or lies in one of its THRU
// ranges.
//
// A numeric item is compared by value with numeric literals and ZERO; an item
// of another kind is compared as bytes, in the collating sequence of the
// platform (ASCII or the EBCDIC byte order), the shorter operand being
// padded with spaces. ALL and figurative constants fill the whole item.
// Invalid data in a numeric item returns an error wrapping ErrInvalidData.
func (r *Record) Cond(ref string) (bool, error) {
	names, subs, err := splitRef(ref)
	if err != nil {
		return false, err
	}
	c, err := r.s.root.LookupCondition(names...)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrReference, err)
	}
	f, err := r.Get(Ref{c.Parent, subs})
	if err != nil {
		return false, err
	}
	return f.Matches(c)
}

// Matches evaluates a condition against the field that owns it.
func (f Field) Matches(c *copybook.Condition) (bool, error) {
	if numericKind(f.item.Kind) {
		n, err := f.Num()
		if err != nil {
			return false, err
		}
		for _, v := range c.Values {
			lo, err := literalNum(v.From)
			if err != nil {
				return false, err
			}
			if v.Thru == nil {
				if n.Cmp(lo) == 0 {
					return true, nil
				}
				continue
			}
			hi, err := literalNum(*v.Thru)
			if err != nil {
				return false, err
			}
			if n.Cmp(lo) >= 0 && n.Cmp(hi) <= 0 {
				return true, nil
			}
		}
		return false, nil
	}
	b := f.Bytes()
	for _, v := range c.Values {
		lo, err := f.operand(v.From)
		if err != nil {
			return false, err
		}
		if v.Thru == nil {
			if bytes.Equal(b, lo) {
				return true, nil
			}
			continue
		}
		hi, err := f.operand(*v.Thru)
		if err != nil {
			return false, err
		}
		if bytes.Compare(b, lo) >= 0 && bytes.Compare(b, hi) <= 0 {
			return true, nil
		}
	}
	return false, nil
}

func literalNum(l copybook.Literal) (cobolnum.Num, error) {
	switch {
	case l.Kind == copybook.LitNumber:
		return l.Num, nil
	case l.Kind == copybook.LitFigurative && l.Text == "ZERO":
		return cobolnum.FromInt64(0), nil
	}
	return cobolnum.Num{}, fmt.Errorf("%w: a numeric item is compared with a non-numeric literal", ErrCategory)
}

// operand is a literal as bytes of the field's length.
func (f Field) operand(l copybook.Literal) ([]byte, error) {
	if l.Kind == copybook.LitNumber {
		return nil, fmt.Errorf("%w: a numeric literal compared with %s", ErrCategory, f.item.Kind)
	}
	unit, err := f.literalBytes(l)
	if err != nil {
		return nil, err
	}
	out := make([]byte, f.size)
	if l.Kind == copybook.LitFigurative || l.All {
		fill(out, unit)
		return out, nil
	}
	copy(out, fit(unit, f.size, false, []byte{f.r.s.space}))
	return out, nil
}
