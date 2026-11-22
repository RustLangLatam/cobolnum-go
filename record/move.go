package record

import (
	"fmt"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/edit"
)

func groupLike(it *copybook.Item) bool {
	return it.Kind == copybook.Group || it.Kind == copybook.Renames
}

func numericKind(k copybook.Kind) bool {
	return k == copybook.Numeric || k == copybook.NumericEdited || k == copybook.Float
}

func textKind(k copybook.Kind) bool {
	return k == copybook.Alphanumeric || k == copybook.Alphabetic || k == copybook.AlphanumericEdited
}

// Move is the COBOL MOVE statement from src to f (ADR-024).
//
// If either item is a group, it is an alphanumeric move of the bytes: the
// source is copied left-justified, padded with spaces or truncated on the
// right, and nothing is converted. Otherwise the rules of the categories
// apply: numeric to numeric stores with truncation (no rounding, no size
// error), numeric to numeric-edited is edited by package edit, an integer to
// an alphanumeric item moves its digits, alphanumeric to numeric reads an
// unsigned integer, and alphanumeric to alphanumeric moves the bytes
// (JUSTIFIED RIGHT honoured). Edited receivers use edit.Picture.MoveText and
// MoveDec. A move the standard forbids returns an error wrapping
// ErrCategory and changes nothing.
func (f Field) Move(src Field) error {
	if groupLike(f.item) || groupLike(src.item) {
		b := append([]byte(nil), src.Bytes()...)
		return f.write(fit(b, f.size, false, []byte{f.r.s.space}))
	}
	sk, dk := src.item.Kind, f.item.Kind
	switch {
	case numericKind(sk):
		return f.moveFromNumeric(src)
	case textKind(sk):
		return f.moveFromText(src)
	case sk == dk || textKind(dk):
		b := append([]byte(nil), src.Bytes()...)
		if sk != dk && dk != copybook.Alphanumeric {
			return f.noMove(src)
		}
		return f.write(fit(b, f.size, f.item.JustifiedRight, []byte{f.r.s.space}))
	}
	return f.noMove(src)
}

func (f Field) noMove(src Field) error {
	return fmt.Errorf("%w: MOVE of %s %s to %s %s", ErrCategory, src.item.Kind, src.Path(), f.item.Kind, f.Path())
}

func (f Field) moveFromNumeric(src Field) error {
	switch f.item.Kind {
	case copybook.Numeric, copybook.NumericEdited, copybook.Float:
		n, err := src.Num()
		if err != nil {
			return err
		}
		_, err = f.SetNum(n, f.moveMode())
		return err
	case copybook.Alphanumeric, copybook.AlphanumericEdited:
		d, err := src.Dec()
		if err != nil {
			return err
		}
		s, err := f.item.Edit.MoveDec(d)
		if err != nil {
			return err
		}
		b, err := f.r.s.encodeText(s)
		if err != nil {
			return err
		}
		return f.write(b)
	}
	return f.noMove(src)
}

func (f Field) moveFromText(src Field) error {
	switch f.item.Kind {
	case copybook.Numeric:
		text, err := src.Text()
		if err != nil {
			return err
		}
		d, err := edit.ToNumeric(text, f.item.Pic)
		if err != nil {
			return err
		}
		_, err = f.SetNum(d.Num(), cobolnum.Truncation)
		return err
	case copybook.NumericEdited, copybook.AlphanumericEdited:
		text, err := src.Text()
		if err != nil {
			return err
		}
		return f.SetText(text)
	case copybook.Alphanumeric, copybook.Alphabetic, copybook.National:
		b := append([]byte(nil), src.Bytes()...)
		return f.write(fit(b, f.size, f.item.JustifiedRight, []byte{f.r.s.space}))
	}
	return f.noMove(src)
}

// Value is the source of an INITIALIZE ... REPLACING category: a number or
// text.
type Value struct {
	num   cobolnum.Num
	text  string
	isNum bool
}

// NumberValue is a numeric literal for InitOptions.Replacing.
func NumberValue(n cobolnum.Num) Value { return Value{num: n, isNum: true} }

// TextValue is a text literal for InitOptions.Replacing.
func TextValue(s string) Value { return Value{text: s} }

// InitOptions are the phrases of INITIALIZE.
type InitOptions struct {
	// Replacing gives, for a category of item (copybook.Alphabetic,
	// Alphanumeric, AlphanumericEdited, Numeric, NumericEdited, National),
	// the value that replaces the default. A number applies to numeric,
	// numeric-edited and floating items; text applies to the others and, as
	// a MOVE would, to numeric items as an unsigned integer.
	Replacing map[copybook.Kind]Value
	// ToValue gives every item that has a VALUE clause that value (INITIALIZE
	// ... TO VALUE).
	ToValue bool
	// fresh is set by Schema.New: FILLER items are initialised too.
	fresh bool
}

// Initialize is the INITIALIZE statement on a reference ("" is the whole
// record). Without phrases, numeric items (and COMP-1, COMP-2, pointers and
// indexes) become zero, numeric-edited items become edited zero, and
// alphanumeric, alphabetic, alphanumeric-edited and national items become
// spaces. FILLER items and items that redefine another are left alone, and so
// are the OCCURS DEPENDING ON objects of a variable-length record, since the
// length of the record depends on them. Every current occurrence of a table is
// initialised. A REPLACING value of the wrong kind returns an error before
// any byte changes.
func (r *Record) Initialize(ref string, o InitOptions) error {
	rf := Ref{Item: r.s.root}
	if ref != "" {
		var err error
		if rf, err = r.s.Resolve(ref); err != nil {
			return err
		}
	}
	return r.initRef(rf, o)
}

func (r *Record) initRef(rf Ref, o InitOptions) error {
	if len(o.Replacing) > 0 {
		for k, v := range o.Replacing {
			numTarget := numericKind(k)
			if v.isNum && !numTarget {
				return fmt.Errorf("%w: a number cannot replace %s items", ErrCategory, k)
			}
			switch k {
			case copybook.Alphabetic, copybook.Alphanumeric, copybook.AlphanumericEdited, copybook.National, copybook.Numeric, copybook.NumericEdited:
			default:
				return fmt.Errorf("%w: INITIALIZE REPLACING has no %s category", ErrCategory, k)
			}
		}
	}
	return r.initItem(rf.Item, rf.Subs, o, true)
}

func (r *Record) initItem(it *copybook.Item, subs []int, o InitOptions, top bool) error {
	if !top && (it.Redefines != nil || (it.Name == "" && !o.fresh)) {
		return nil
	}
	if it.Occurs != nil && (!top || len(subs) < len(tables(it))) {
		n, err := r.Count(it)
		if err != nil {
			return err
		}
		for k := 1; k <= n; k++ {
			if err := r.initBody(it, append(append([]int(nil), subs...), k), o); err != nil {
				return err
			}
		}
		return nil
	}
	return r.initBody(it, subs, o)
}

func (r *Record) initBody(it *copybook.Item, subs []int, o InitOptions) error {
	if it.Kind == copybook.Group {
		if o.ToValue && it.Value != nil {
			f, err := r.Get(Ref{it, subs})
			if err != nil {
				return err
			}
			// a group VALUE describes the whole area: the items below keep it
			return f.applyLiteral(*it.Value)
		}
		for _, c := range it.Children {
			if err := r.initItem(c, subs, o, false); err != nil {
				return err
			}
		}
		return nil
	}
	if r.s.odoIndex[it] {
		return nil
	}
	f, err := r.Get(Ref{it, subs})
	if err != nil {
		return err
	}
	switch {
	case o.ToValue && it.Value != nil:
		return f.applyLiteral(*it.Value)
	case len(o.Replacing) > 0:
		if v, ok := o.Replacing[it.Kind]; ok {
			return f.applyValue(v)
		}
	}
	return f.initDefault()
}

func (f Field) initDefault() error {
	switch f.item.Kind {
	case copybook.Numeric, copybook.Float, copybook.NumericEdited:
		_, err := f.SetNum(cobolnum.FromInt64(0), cobolnum.Truncation)
		return err
	case copybook.Pointer, copybook.Index:
		return f.write(make([]byte, f.size))
	case copybook.National:
		b := make([]byte, f.size)
		fill(b, []byte{0, ' '})
		return f.write(b)
	}
	b := make([]byte, f.size)
	fill(b, []byte{f.r.s.space})
	return f.write(b)
}

func (f Field) applyValue(v Value) error {
	if v.isNum {
		_, err := f.SetNum(v.num, cobolnum.Truncation)
		return err
	}
	return f.SetText(v.text)
}

// applyLiteral stores a VALUE clause literal.
func (f Field) applyLiteral(l copybook.Literal) error {
	numeric := numericKind(f.item.Kind)
	switch l.Kind {
	case copybook.LitNumber:
		if !numeric {
			return fmt.Errorf("%w: numeric VALUE on %s %s", ErrCategory, f.item.Kind, f.Path())
		}
		_, err := f.SetNum(l.Num, cobolnum.Truncation)
		return err
	case copybook.LitFigurative:
		if l.Text == "ZERO" && numeric {
			_, err := f.SetNum(cobolnum.FromInt64(0), cobolnum.Truncation)
			return err
		}
	}
	unit, err := f.literalBytes(l)
	if err != nil {
		return err
	}
	if l.Kind == copybook.LitString && !l.All && f.item.Kind != copybook.Group {
		return f.SetText(l.Text)
	}
	b := make([]byte, f.size)
	if l.Kind == copybook.LitFigurative || l.All {
		fill(b, unit)
	} else {
		copy(b, fit(unit, f.size, false, []byte{f.r.s.space}))
	}
	return f.write(b)
}

// literalBytes is the storage form of a literal: text encoded for the
// platform, hexadecimal bytes as written, figurative constants as one
// character.
func (f Field) literalBytes(l copybook.Literal) ([]byte, error) {
	s := f.r.s
	switch l.Kind {
	case copybook.LitHex:
		return []byte(l.Text), nil
	case copybook.LitString:
		if len(l.Text) == 0 {
			return []byte{s.space}, nil
		}
		return s.encodeText(l.Text)
	case copybook.LitFigurative:
		switch l.Text {
		case "SPACE":
			return []byte{s.space}, nil
		case "ZERO":
			return s.encodeText("0")
		case "QUOTE":
			return s.encodeText("\"")
		case "HIGH-VALUE":
			return []byte{0xFF}, nil
		}
		return []byte{0}, nil
	}
	return nil, fmt.Errorf("%w: literal has no bytes", ErrCategory)
}
