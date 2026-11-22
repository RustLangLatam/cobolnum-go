package record

import (
	"errors"
	"fmt"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
)

// Node is one item occurrence of a Tree.
type Node struct {
	Item *copybook.Item
	// Subs are the subscripts of the tables that hold the occurrence.
	Subs     []int
	Field    Field
	Children []*Node
	// Raw is the bytes of the node.
	Raw []byte
	// Dec is the value of a numeric item and Num the value of a numeric or
	// floating item, both valid when Err is nil.
	Dec cobolnum.Dec
	Num cobolnum.Num
	// SizeError is true for a COMP-1 or COMP-2 value that needs more than 31
	// digits. It is a valid value, so Err is nil, and Num holds it exactly.
	SizeError bool
	// Text is the decoded text of an alphanumeric, alphabetic, edited or
	// national item.
	Text string
	// Err is the reason the bytes are not a valid value, per field.
	Err error
}

// Name is the item name with its subscripts: "LINE(2)".
func (n *Node) Name() string {
	name := n.Item.Name
	if name == "" {
		name = "FILLER"
	}
	if n.Item.Occurs != nil && len(n.Subs) > 0 {
		name = fmt.Sprintf("%s(%d)", name, n.Subs[len(n.Subs)-1])
	}
	return name
}

// Tree is a typed value tree over a private copy of the record bytes.
type Tree struct {
	// Rec is the record the tree reads and writes. Changes made through Rec
	// show in the nodes after Refresh.
	Rec   *Record
	Root  *Node
	views []string
}

// FieldError is one invalid field found by Validate.
type FieldError struct {
	Path string
	Item *copybook.Item
	Subs []int
	Err  error
}

// Error is the message of the field error, which already names the field.
func (e FieldError) Error() string { return e.Err.Error() }

func (e FieldError) Unwrap() error { return e.Err }

// Tree decodes every item of the record into a Tree. It makes one Node, with
// its decoded values, for every occurrence of every item, so its memory is
// proportional to the number of occurrences: about 375 bytes each (measured: 187 MB
// allocated and 175 MB retained for a table of 500000 one-byte items), which for
// a layout at MaxOccursProduct (1048576) is hundreds of megabytes and more
// when the table holds groups. For large
// tables use Validate, which streams, or read fields by reference. Where a group is
// redefined, the tree holds the original item unless views names another
// member of the set (see Validate). A field whose bytes are invalid does not
// fail the tree: its node has Err set.
func (r *Record) Tree(views ...string) (*Tree, error) {
	t := &Tree{Rec: r.Clone(), views: views}
	return t, t.Refresh()
}

// Refresh decodes the nodes again from the bytes of the record.
func (t *Tree) Refresh() error {
	act, err := t.Rec.s.activeSet(t.views)
	if err != nil {
		return err
	}
	root, err := t.Rec.build(t.Rec.s.root, nil, act)
	t.Root = root
	return err
}

// Bytes returns the bytes of the tree. A record that was decoded and not
// changed returns identical bytes, including any non-canonical sign nibbles
// and invalid fields, because only a field that was set is rewritten.
func (t *Tree) Bytes() []byte { return append([]byte(nil), t.Rec.b...) }

// Canonical returns the bytes with every valid numeric field (DISPLAY, COMP,
// COMP-5, COMP-3) written again in the canonical form this module encodes:
// preferred sign nibbles, zero padding. Invalid fields and all other items
// keep their bytes.
func (t *Tree) Canonical() ([]byte, error) {
	out := t.Rec.Clone()
	var err error
	t.Walk(func(n *Node) bool {
		if n.Err != nil || n.Item.Kind != copybook.Numeric || len(n.Children) > 0 {
			return true
		}
		f, gerr := out.Get(Ref{n.Item, n.Subs})
		if gerr == nil {
			_, gerr = f.SetNum(n.Dec.Num(), cobolnum.Truncation)
		}
		if gerr != nil {
			err = gerr
		}
		return gerr == nil
	})
	return out.b, err
}

// Walk visits every node in storage order until fn returns false.
func (t *Tree) Walk(fn func(*Node) bool) { walkNodes(t.Root, fn) }

func walkNodes(n *Node, fn func(*Node) bool) bool {
	if n == nil || !fn(n) {
		return n == nil
	}
	for _, c := range n.Children {
		if !walkNodes(c, fn) {
			return false
		}
	}
	return true
}

// Validate decodes every field and returns one FieldError for each invalid
// one, instead of failing the record: an invalid packed or zoned sign or
// digit, binary data outside the picture under TRUNC(STD), a malformed
// floating value, an edited field that does not de-edit. The class-test
// SignPolicy of the Config decides which signs are valid. views chooses the
// REDEFINES members to check, as in Tree; items of the other members are not
// checked because their bytes belong to another layout.
func (r *Record) Validate(views ...string) ([]FieldError, error) {
	act, err := r.s.activeSet(views)
	if err != nil {
		return nil, err
	}
	var out []FieldError
	err = r.validate(r.s.root, nil, act, &out)
	return out, err
}

// occurrences calls fn for each current occurrence of a table item, or once
// for an item that is not a table.
func (r *Record) occurrences(it *copybook.Item, subs []int, fn func(subs []int) error) error {
	if it.Occurs == nil {
		return fn(subs)
	}
	count, err := r.Count(it)
	if err != nil {
		return err
	}
	for k := 1; k <= count; k++ {
		if err := fn(append(append([]int(nil), subs...), k)); err != nil {
			return err
		}
	}
	return nil
}

// validate walks the items of a view without building nodes, so its memory
// does not grow with the number of occurrences.
func (r *Record) validate(it *copybook.Item, subs []int, sel map[*copybook.Item]bool, out *[]FieldError) error {
	if it.Kind == copybook.Group {
		for _, c := range it.Children {
			if !r.s.active(c, sel) {
				continue
			}
			err := r.occurrences(c, subs, func(cs []int) error { return r.validate(c, cs, sel, out) })
			if err != nil {
				return err
			}
		}
		return nil
	}
	f, err := r.Get(Ref{it, subs})
	if err != nil {
		return err
	}
	if err := f.check(); err != nil {
		*out = append(*out, FieldError{Path: f.Path(), Item: it, Subs: subs, Err: err})
	}
	return nil
}

// check decodes a numeric, edited or floating field and returns its invalid
// data error. A float that only needs more than 31 digits is valid.
func (f Field) check() error {
	switch f.item.Kind {
	case copybook.Numeric, copybook.NumericEdited:
		_, err := f.Dec()
		return err
	case copybook.Float:
		if _, err := f.Num(); err != nil && !errors.Is(err, cobolnum.ErrSizeError) {
			return err
		}
	}
	return nil
}

// activeSet turns member names into the set of selected items.
func (s *Schema) activeSet(views []string) (map[*copybook.Item]bool, error) {
	sel := map[*copybook.Item]bool{}
	for _, v := range views {
		names, _, err := splitRef(v)
		if err != nil {
			return nil, err
		}
		it, err := s.root.Lookup(names...)
		if err != nil {
			return nil, wrap(ErrReference, err, "%s: view %q: %v", ErrReference.Error(), v, err)
		}
		if s.origOf[it] == nil {
			return nil, fmt.Errorf("%w: view %q is not part of a REDEFINES set", ErrReference, v)
		}
		sel[it] = true
	}
	return sel, nil
}

// active reports whether the item belongs to the chosen view of its REDEFINES
// set.
func (s *Schema) active(it *copybook.Item, sel map[*copybook.Item]bool) bool {
	o := s.origOf[it]
	if o == nil {
		return true
	}
	for _, m := range s.members[o] {
		if sel[m] {
			return sel[it]
		}
	}
	return it == o
}

// build makes the node of the root of the walk, which has all its subscripts.
func (r *Record) build(it *copybook.Item, subs []int, sel map[*copybook.Item]bool) (*Node, error) {
	f, err := r.Get(Ref{it, subs})
	if err != nil {
		return nil, err
	}
	n := &Node{Item: it, Subs: subs, Field: f, Raw: f.Bytes()}
	if it.Kind == copybook.Group {
		for _, c := range it.Children {
			if !r.s.active(c, sel) {
				continue
			}
			cn, err := r.buildOccurrences(c, subs, sel)
			if err != nil {
				return nil, err
			}
			n.Children = append(n.Children, cn...)
		}
		return n, nil
	}
	switch it.Kind {
	case copybook.Numeric, copybook.NumericEdited:
		n.Dec, n.Err = f.Dec()
		if n.Err == nil {
			n.Num = n.Dec.Num()
		}
	case copybook.Float:
		n.Num, n.Err = f.Num()
		if errors.Is(n.Err, cobolnum.ErrSizeError) {
			n.SizeError, n.Err = true, nil
		}
	}
	if it.Kind != copybook.Float && it.Kind != copybook.Pointer && it.Kind != copybook.Index &&
		(it.Kind != copybook.Numeric || it.Usage == copybook.UsageDisplay) {
		n.Text, _ = f.Text()
	}
	return n, nil
}

// buildOccurrences makes the nodes of an item: one for each current
// occurrence when it is a table.
func (r *Record) buildOccurrences(it *copybook.Item, subs []int, sel map[*copybook.Item]bool) ([]*Node, error) {
	if it.Occurs == nil {
		n, err := r.build(it, subs, sel)
		return []*Node{n}, err
	}
	count, err := r.Count(it)
	if err != nil {
		return nil, err
	}
	out := make([]*Node, 0, count)
	for k := 1; k <= count; k++ {
		n, err := r.build(it, append(append([]int(nil), subs...), k), sel)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
