package record

import (
	"errors"
	"fmt"
	"strconv"
	"unicode/utf16"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/edit"
)

// Field is one occurrence of an item inside a Record. It is a small value
// that aliases the record bytes.
type Field struct {
	r    *Record
	item *copybook.Item
	off  int
	size int
	subs []int
}

// Field resolves a reference (see Schema.Resolve) and returns the field.
func (r *Record) Field(ref string) (Field, error) {
	rf, err := r.s.Resolve(ref)
	if err != nil {
		return Field{}, err
	}
	return r.Get(rf)
}

// Count returns the number of occurrences a table item currently has.
func (r *Record) Count(t *copybook.Item) (int, error) {
	if t.Occurs == nil {
		return 1, nil
	}
	if !t.Occurs.Variable() {
		return t.Occurs.Max, nil
	}
	return r.counts(t.Occurs.Object)
}

// Get returns the field of a resolved reference. It fails when a subscript is
// beyond the current count of its table.
func (r *Record) Get(ref Ref) (Field, error) {
	it := ref.Item
	if it == nil || it.Root != r.s.root {
		return Field{}, fmt.Errorf("%w: item is not in this record", ErrReference)
	}
	if err := checkSubs(it, ref.Subs); err != nil {
		return Field{}, err
	}
	off, err := it.ActualOffset(r.counts)
	if err != nil {
		return Field{}, err
	}
	size, err := it.ActualSize(r.counts)
	if err != nil {
		return Field{}, err
	}
	for k, t := range tables(it) {
		n, err := r.Count(t)
		if err != nil {
			return Field{}, err
		}
		sub := ref.Subs[k]
		if sub < 1 {
			return Field{}, fmt.Errorf("%w: subscript %d of %s is below 1", ErrReference, sub, t.Name)
		}
		if sub > n {
			return Field{}, fmt.Errorf("%w: subscript %d of %s is beyond its %d occurrences", ErrReference, sub, t.Name, n)
		}
		stride, err := t.ActualSize(r.counts)
		if err != nil {
			return Field{}, err
		}
		off += (sub - 1) * stride
	}
	if off < 0 || off+size > len(r.b) {
		return Field{}, fmt.Errorf("%w: %s lies beyond the record", ErrLength, it.Path())
	}
	return Field{r: r, item: it, off: off, size: size, subs: ref.Subs}, nil
}

// Item returns the layout item.
func (f Field) Item() *copybook.Item { return f.item }

// Offset is the byte offset of the field in the record.
func (f Field) Offset() int { return f.off }

// Len is the length of the field in bytes.
func (f Field) Len() int { return f.size }

// Bytes returns the bytes of the field. The slice aliases the record.
func (f Field) Bytes() []byte { return f.r.b[f.off : f.off+f.size : f.off+f.size] }

// Path is the dotted path of the field with its subscripts, for messages:
// "ORDER.LINE(3).AMOUNT".
func (f Field) Path() string {
	var parts []byte
	k := 0
	var names []*copybook.Item
	for a := f.item; a != nil; a = a.Parent {
		names = append(names, a)
	}
	for i := len(names) - 1; i >= 0; i-- {
		a := names[i]
		n := a.Name
		if n == "" {
			n = "FILLER"
		}
		if len(parts) > 0 {
			parts = append(parts, '.')
		}
		parts = append(parts, n...)
		if a.Occurs != nil && k < len(f.subs) {
			parts = append(parts, '(')
			parts = strconv.AppendInt(parts, int64(f.subs[k]), 10)
			parts = append(parts, ')')
			k++
		}
	}
	return string(parts)
}

func (f Field) fail(err error) error {
	return wrap(ErrInvalidData, err, "%s: %s: %v", ErrInvalidData.Error(), f.Path(), err)
}

// floatErr keeps a size error (a valid value that needs more than 31 digits)
// as a size error, and makes any other decode error invalid data.
func (f Field) floatErr(err error) error {
	if errors.Is(err, cobolnum.ErrSizeError) {
		return fmt.Errorf("%s: %w", f.Path(), err)
	}
	return f.fail(err)
}

func (f Field) zoned() cobolnum.ZonedFormat {
	return cobolnum.ZonedFormat{Charset: f.r.s.charset, Sign: signPlace(f.item), Separate: f.item.SignSeparate, Policy: f.r.s.cfg.Policy}
}

func signPlace(it *copybook.Item) cobolnum.SignPlace {
	if it.SignLeading {
		return cobolnum.SignLeading
	}
	return cobolnum.SignTrailing
}

func (f Field) binary() cobolnum.BinaryFormat {
	c := f.r.s.cfg
	if f.item.Usage == copybook.UsageComp5 {
		return cobolnum.BinaryFormat{Size: f.item.Size, Trunc: cobolnum.TruncBIN, Little: c.NativeLittle}
	}
	return cobolnum.BinaryFormat{Size: f.item.Size, Trunc: c.Trunc, Little: c.BinaryLittle}
}

func (f Field) float() cobolnum.FloatFormat {
	if f.item.Usage == copybook.UsageComp1 {
		return f.r.s.f1
	}
	return f.r.s.f2
}

// Dec decodes a numeric item (DISPLAY, COMP, COMP-5, COMP-3, or numeric
// edited, which is de-edited). Bytes that are not a valid number of the item
// return an error wrapping ErrInvalidData.
func (f Field) Dec() (cobolnum.Dec, error) {
	it := f.item
	switch it.Kind {
	case copybook.Numeric:
		var d cobolnum.Dec
		var err error
		switch it.Usage {
		case copybook.UsagePacked:
			d, err = unpackPacked(it.Pic, f.Bytes(), f.r.s.cfg.Policy)
		case copybook.UsageBinary, copybook.UsageComp5:
			d, err = it.Pic.UnpackBinaryAs(f.Bytes(), f.binary())
		default:
			d, err = it.Pic.UnpackZonedAs(f.Bytes(), f.zoned())
		}
		if err != nil {
			return cobolnum.Dec{}, f.fail(err)
		}
		return d, nil
	case copybook.NumericEdited:
		text, err := f.Text()
		if err != nil {
			return cobolnum.Dec{}, err
		}
		d, err := it.Edit.Deedit(text)
		if err != nil {
			return cobolnum.Dec{}, f.fail(err)
		}
		return d, nil
	}
	return cobolnum.Dec{}, fmt.Errorf("%w: %s is %s, not numeric", ErrCategory, f.Path(), it.Kind)
}

// Num decodes a numeric item, including COMP-1 and COMP-2, as an exact
// intermediate. A float that needs more than 31 digits is a valid value, not
// invalid data: Num returns its exact value and an error for which
// errors.Is(err, cobolnum.ErrSizeError) is true and errors.Is(err,
// ErrInvalidData) is false. Use FloatRounded to choose the digits.
func (f Field) Num() (cobolnum.Num, error) {
	if f.item.Kind == copybook.Float {
		n, err := cobolnum.DecodeFloat(f.Bytes(), f.float())
		if err != nil {
			return n, f.floatErr(err)
		}
		return n, nil
	}
	d, err := f.Dec()
	if err != nil {
		return cobolnum.Num{}, err
	}
	return d.Num(), nil
}

// FloatRounded decodes a COMP-1 or COMP-2 item rounded to scale decimals.
func (f Field) FloatRounded(scale int, mode cobolnum.Rounding) (cobolnum.Num, error) {
	if f.item.Kind != copybook.Float {
		return cobolnum.Num{}, fmt.Errorf("%w: %s is not COMP-1 or COMP-2", ErrCategory, f.Path())
	}
	n, err := cobolnum.DecodeFloatRounded(f.Bytes(), f.float(), scale, mode)
	if err != nil {
		return n, f.floatErr(err)
	}
	return n, nil
}

// intValue reads a non-negative integer item (an ODO object).
func (f Field) intValue() (int, error) {
	d, err := f.Dec()
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(d.Plain())
	if err != nil || n < 0 {
		return 0, fmt.Errorf("value %s is not a count", d.Plain())
	}
	return n, nil
}

// Text decodes the field as characters: through the EBCDIC code page of the
// Config, or as is for ASCII. National items decode as UTF-16 big-endian. It
// applies to groups and to items with USAGE DISPLAY or NATIONAL.
func (f Field) Text() (string, error) {
	it := f.item
	switch it.Kind {
	case copybook.National:
		return decodeUTF16(f.Bytes()), nil
	case copybook.Float, copybook.Pointer, copybook.Index:
		return "", fmt.Errorf("%w: %s has no text", ErrCategory, f.Path())
	case copybook.Numeric:
		if it.Usage != copybook.UsageDisplay {
			return "", fmt.Errorf("%w: %s has no text", ErrCategory, f.Path())
		}
	}
	return f.r.s.decodeText(f.Bytes())
}

func (s *Schema) decodeText(b []byte) (string, error) {
	if s.cfg.EBCDIC {
		return s.cp.Decode(b)
	}
	return string(b), nil
}

func (s *Schema) encodeText(t string) ([]byte, error) {
	if s.cfg.EBCDIC {
		return s.cp.Encode(t)
	}
	return []byte(t), nil
}

func decodeUTF16(b []byte) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
	}
	return string(utf16.Decode(u))
}

func encodeUTF16(t string) []byte {
	var out []byte
	for _, u := range utf16.Encode([]rune(t)) {
		out = append(out, byte(u>>8), byte(u))
	}
	return out
}

// Class runs the class tests (IS NUMERIC, POSITIVE, NEGATIVE, ZERO) on a
// numeric item under the Config's sign policy. Other items are
// ClassNotNumeric.
func (f Field) Class() cobolnum.Class {
	it := f.item
	if it.Kind != copybook.Numeric {
		if it.Kind == copybook.Float || it.Kind == copybook.NumericEdited {
			if _, err := f.Num(); err == nil {
				n, _ := f.Num()
				return classOfNum(n)
			}
		}
		return cobolnum.ClassNotNumeric
	}
	switch it.Usage {
	case copybook.UsagePacked:
		return classifyPacked(it.Pic, f.Bytes(), f.r.s.cfg.Policy)
	case copybook.UsageDisplay:
		return it.Pic.ClassifyZonedAs(f.Bytes(), f.zoned())
	}
	d, err := f.Dec()
	if err != nil {
		return cobolnum.ClassNotNumeric
	}
	return classOfNum(d.Num())
}

func classOfNum(n cobolnum.Num) cobolnum.Class {
	switch n.Sign() {
	case 1:
		return cobolnum.ClassPositive
	case -1:
		return cobolnum.ClassNegative
	}
	return cobolnum.ClassZero
}

// write stores b in the field. A record with OCCURS DEPENDING ON refuses a
// write that changes a count, because the length of the record depends on it.
func (f Field) write(b []byte) error {
	if len(b) != f.size {
		return fmt.Errorf("%w: %s is %d bytes, got %d", ErrLength, f.Path(), f.size, len(b))
	}
	if len(f.r.odo) == 0 || !f.r.verify {
		copy(f.r.b[f.off:], b)
		return nil
	}
	old := append([]byte(nil), f.Bytes()...)
	copy(f.r.b[f.off:], b)
	if err := f.r.verifyCounts(); err != nil {
		copy(f.r.b[f.off:], old)
		return err
	}
	return nil
}

func (r *Record) verifyCounts() error {
	for obj, want := range r.odo {
		off, err := obj.ActualOffset(r.counts)
		if err != nil {
			return err
		}
		v, err := (Field{r: r, item: obj, off: off, size: obj.Size}).intValue()
		if err != nil || v != want {
			return fmt.Errorf("%w: %s must stay %d", ErrCountChange, obj.Name, want)
		}
	}
	return nil
}

func (f Field) writeCount(v int) error {
	_, err := f.SetNum(cobolnum.FromInt64(int64(v)), cobolnum.Truncation)
	return err
}

// SetNum stores a number into a numeric item with the COBOL store rule
// (ROUNDED mode as given): decimals are rounded or truncated to the picture
// and high-order digits that do not fit are dropped, which sizeErr reports.
// The value is stored either way, as a statement without ON SIZE ERROR does.
// Numeric-edited items get the edited text.
func (f Field) SetNum(n cobolnum.Num, mode cobolnum.Rounding) (sizeErr bool, err error) {
	it := f.item
	var b []byte
	switch it.Kind {
	case copybook.Numeric:
		var d cobolnum.Dec
		switch it.Usage {
		case copybook.UsageBinary, copybook.UsageComp5:
			d, sizeErr = it.Pic.StoreBinaryAs(n, mode, f.binary())
			if !d.Valid() {
				return true, fmt.Errorf("%w: %s: the value has no binary form", cobolnum.ErrSizeError, f.Path())
			}
			if b, err = d.BinaryAs(f.binary()); err != nil {
				return true, err
			}
		default:
			d, sizeErr = it.Pic.Store(n, mode)
			if !d.Valid() {
				return true, fmt.Errorf("%w: %s: the value has no result", cobolnum.ErrSizeError, f.Path())
			}
			if it.Usage == copybook.UsagePacked {
				b = d.Packed()
			} else {
				b = d.ZonedAs(f.zoned())
			}
		}
	case copybook.Float:
		if b, err = cobolnum.EncodeFloat(n, f.float(), mode); err != nil {
			return true, err
		}
	case copybook.NumericEdited:
		var s string
		if s, err = it.Edit.MoveNum(n); err != nil {
			return false, err
		}
		if b, err = f.r.s.encodeText(s); err != nil {
			return false, err
		}
	default:
		return false, fmt.Errorf("%w: %s is %s, not numeric", ErrCategory, f.Path(), it.Kind)
	}
	return sizeErr, f.write(b)
}

// moveMode is the rounding of a MOVE or a text store into the item: truncation
// for decimal items, and round-to-nearest-even for COMP-1 and COMP-2, where a
// decimal value has no exact form (Chosen, ADR-024).
func (f Field) moveMode() cobolnum.Rounding {
	if f.item.Kind == copybook.Float {
		return cobolnum.NearestEven
	}
	return cobolnum.Truncation
}

// SetString stores plain decimal text ("-12.5") into a numeric item with
// truncation, or text into any other item like SetText.
func (f Field) SetString(s string) error {
	switch f.item.Kind {
	case copybook.Numeric, copybook.NumericEdited, copybook.Float:
		n, err := cobolnum.ParseNum(s)
		if err != nil {
			return err
		}
		_, err = f.SetNum(n, f.moveMode())
		return err
	}
	return f.SetText(s)
}

// SetBytes stores raw bytes; the length must equal the field.
func (f Field) SetBytes(b []byte) error { return f.write(b) }

// SetText is MOVE of an alphanumeric value to the item (ADR-024):
//
//   - alphanumeric, alphabetic, group: encoded, left-justified and padded with
//     spaces or truncated on the right (JUSTIFIED RIGHT: right-justified);
//   - alphanumeric-edited and numeric-edited: edit.Picture.MoveText;
//   - numeric: edit.ToNumeric (the text is an unsigned integer);
//   - national: UTF-16 big-endian, padded with spaces.
func (f Field) SetText(s string) error {
	it := f.item
	switch it.Kind {
	case copybook.AlphanumericEdited, copybook.NumericEdited:
		out, err := it.Edit.MoveText(s)
		if err != nil {
			return err
		}
		b, err := f.r.s.encodeText(out)
		if err != nil {
			return err
		}
		return f.write(b)
	case copybook.Numeric:
		d, err := edit.ToNumeric(s, it.Pic)
		if err != nil {
			return err
		}
		_, err = f.SetNum(d.Num(), cobolnum.Truncation)
		return err
	case copybook.Float, copybook.Pointer, copybook.Index:
		return fmt.Errorf("%w: %s cannot take text", ErrCategory, f.Path())
	case copybook.National:
		b := encodeUTF16(s)
		pad := []byte{0, ' '}
		return f.write(fit(b, f.size, false, pad))
	}
	b, err := f.r.s.encodeText(s)
	if err != nil {
		return err
	}
	return f.write(fit(b, f.size, it.JustifiedRight, []byte{f.r.s.space}))
}

// fit pads b with pad (a repeating unit) or truncates it to size. Left
// justified keeps the leading bytes; right justified keeps the trailing ones.
func fit(b []byte, size int, right bool, pad []byte) []byte {
	if len(b) == size {
		return b
	}
	out := make([]byte, size)
	if len(b) > size {
		if right {
			copy(out, b[len(b)-size:])
		} else {
			copy(out, b[:size])
		}
		return out
	}
	gap := size - len(b)
	if right {
		fill(out[:gap], pad)
		copy(out[gap:], b)
	} else {
		copy(out, b)
		fill(out[len(b):], pad)
	}
	return out
}

func fill(dst, unit []byte) {
	for i := range dst {
		dst[i] = unit[i%len(unit)]
	}
}
