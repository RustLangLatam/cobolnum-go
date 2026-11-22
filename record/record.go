package record

import (
	"fmt"

	"github.com/RustLangLatam/cobolnum-go/copybook"
)

// Record is the bytes of one record seen through a Schema. It aliases the
// slice it was made from: a Set on a field writes into that slice. A Record
// is not safe for concurrent writes.
type Record struct {
	s   *Schema
	b   []byte
	odo map[*copybook.Item]int
	// verify turns on the check that a write keeps the ODO counts; New and
	// Wrap set it once the counts are in the bytes.
	verify bool
}

// Schema returns the schema of the record.
func (r *Record) Schema() *Schema { return r.s }

// Bytes returns the record bytes (the slice the Record aliases).
func (r *Record) Bytes() []byte { return r.b }

// Len is the length of the record.
func (r *Record) Len() int { return len(r.b) }

// Clone returns a Record over a copy of the bytes.
func (r *Record) Clone() *Record {
	c := &Record{s: r.s, b: append([]byte(nil), r.b...), odo: r.odo, verify: r.verify}
	return c
}

// counts is the copybook.Counts of the record.
func (r *Record) counts(obj *copybook.Item) (int, error) {
	if n, ok := r.odo[obj]; ok {
		return n, nil
	}
	return 0, fmt.Errorf("record: no count for %s", obj.Name)
}

// Wrap makes a Record over b without copying it. A fixed-length record needs
// exactly Size bytes. For a record with OCCURS DEPENDING ON the counts are
// read from the bytes and b must have exactly the length they give; a count
// that is not a number or is outside its table's bounds is an error.
func (s *Schema) Wrap(b []byte) (*Record, error) {
	r := &Record{s: s, b: b, verify: true}
	if !s.Variable() {
		if len(b) != s.root.Size {
			return nil, fmt.Errorf("%w: %d bytes, layout is %d", ErrLength, len(b), s.root.Size)
		}
		return r, nil
	}
	r.odo = map[*copybook.Item]int{}
	for _, t := range s.root.ODOs {
		obj := t.Occurs.Object
		if _, done := r.odo[obj]; done {
			continue
		}
		off, err := obj.ActualOffset(r.counts)
		if err != nil {
			return nil, err
		}
		if off+obj.Size > len(b) {
			return nil, fmt.Errorf("%w: %d bytes, the count %s ends at %d", ErrLength, len(b), obj.Name, off+obj.Size)
		}
		f := Field{r: r, item: obj, off: off, size: obj.Size}
		n, err := f.intValue()
		if err != nil {
			return nil, wrap(copybook.ErrCount, err, "%s: %s: %v", copybook.ErrCount.Error(), obj.Name, err)
		}
		r.odo[obj] = n
		if _, err := t.ActualTotal(r.counts); err != nil {
			return nil, err
		}
	}
	size, err := s.root.RecordSize(r.counts)
	if err != nil {
		return nil, err
	}
	if len(b) != size {
		return nil, fmt.Errorf("%w: %d bytes, the counts give %d", ErrLength, len(b), size)
	}
	return r, nil
}

// LengthFromPrefix tells how long a record is from its first bytes. It
// returns the total length when the bytes read so far hold every count, and
// otherwise the number of bytes needed to read the next count, with known
// false. It frames records in files that have no length field.
func (s *Schema) LengthFromPrefix(prefix []byte) (n int, known bool, err error) {
	if !s.Variable() {
		return s.root.Size, true, nil
	}
	r := &Record{s: s, b: prefix, odo: map[*copybook.Item]int{}}
	for _, t := range s.root.ODOs {
		obj := t.Occurs.Object
		if _, done := r.odo[obj]; done {
			continue
		}
		off, err := obj.ActualOffset(r.counts)
		if err != nil {
			return 0, false, err
		}
		if off+obj.Size > len(prefix) {
			return off + obj.Size, false, nil
		}
		v, err := (Field{r: r, item: obj, off: off, size: obj.Size}).intValue()
		if err != nil {
			return 0, false, wrap(copybook.ErrCount, err, "%s: %s: %v", copybook.ErrCount.Error(), obj.Name, err)
		}
		r.odo[obj] = v
	}
	size, err := s.root.RecordSize(r.counts)
	return size, true, err
}

// New returns a record initialised like INITIALIZE (numeric items zero, the
// rest spaces) with every VALUE clause applied, FILLER included, and FILLER
// without a VALUE given its default by category. INITIALIZE itself skips
// FILLER; a new record does not, so that it validates. counts gives the value of each
// OCCURS DEPENDING ON object by name; a missing one means the table minimum.
// The length of the record follows the counts, and the counts are fixed for the
// life of the record: a later write that changes one returns ErrCountChange
// (ADR-023).
func (s *Schema) New(counts map[string]int) (*Record, error) {
	r := &Record{s: s}
	if s.Variable() {
		r.odo = map[*copybook.Item]int{}
		for name, v := range counts {
			it, err := s.Resolve(name)
			if err != nil {
				return nil, err
			}
			r.odo[it.Item] = v
		}
		for _, t := range s.root.ODOs {
			if _, ok := r.odo[t.Occurs.Object]; !ok {
				r.odo[t.Occurs.Object] = t.Occurs.Min
			}
		}
	}
	size := s.root.Size
	if s.Variable() {
		var err error
		if size, err = s.root.RecordSize(r.counts); err != nil {
			return nil, err
		}
	}
	r.b = make([]byte, size)
	if err := r.initRef(Ref{Item: s.root}, InitOptions{ToValue: true, fresh: true}); err != nil {
		return nil, err
	}
	for obj, v := range r.odo {
		f, err := r.Get(Ref{Item: obj})
		if err != nil {
			return nil, err
		}
		if err := f.writeCount(v); err != nil {
			return nil, err
		}
	}
	r.verify = true
	return r, r.verifyCounts()
}
