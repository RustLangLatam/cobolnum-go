package copybook

import (
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/edit"
)

// Dialect selects the compiler whose storage rules the layout follows.
type Dialect int

const (
	// IBM is Enterprise COBOL for z/OS: binary items are sized from the
	// halfword (1 to 4 digits 2 bytes, 5 to 9 digits 4, 10 to 18 digits 8),
	// a POINTER is 4 bytes (LP(32)), and SYNCHRONIZED follows the slack-byte
	// algorithm of the Language Reference (ADR-022).
	IBM Dialect = iota
	// GnuCOBOL is GnuCOBOL 3.1.2 with its default options: binary items are
	// sized 1, 2, 4, 8, a POINTER is 8 bytes, each synchronized item sits on
	// a boundary equal to its size, and SYNC on a group is not inherited.
	GnuCOBOL
)

// Options control how a copybook is read and laid out. The zero value is
// fixed format, IBM storage rules and the default currency sign.
type Options struct {
	Format  Format
	Dialect Dialect
	// PointerSize overrides the size of POINTER items: 0 means 4 for IBM
	// and 8 for GnuCOBOL.
	PointerSize int
	// OmittedMinZero gives OCCURS n DEPENDING ON, written without TO, a
	// minimum of 0 instead of 1. The Language Reference assumes 1 (ADR-023);
	// real files often hold a count of 0. It is off by default, and does not
	// change the TO form.
	OmittedMinZero bool
	// DecimalPointIsComma, Currency and CurrencySymbol are passed to
	// edit.Parse for every PICTURE (SPECIAL-NAMES).
	DecimalPointIsComma bool
	Currency            string
	CurrencySymbol      byte
}

// Kind is the class of an item.
type Kind int

const (
	// Group has subordinate items. It is handled as alphanumeric.
	Group Kind = iota + 1
	Alphabetic
	Alphanumeric
	AlphanumericEdited
	// Numeric is PIC [S]9..V9 in any numeric usage.
	Numeric
	NumericEdited
	// National is PIC N, two bytes per character, UTF-16 big-endian.
	National
	// Float is COMP-1 or COMP-2.
	Float
	Pointer
	Index
	// Renames is a level 66 item that spans several items.
	Renames
)

var kindNames = [...]string{"", "group", "alphabetic", "alphanumeric", "alphanumeric-edited", "numeric", "numeric-edited", "national", "float", "pointer", "index", "renames"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return ""
	}
	return kindNames[k]
}

// Usage is the storage format of an elementary item.
type Usage int

const (
	UsageDisplay Usage = iota
	// UsageBinary is COMP, COMP-4 and BINARY.
	UsageBinary
	UsageComp5
	// UsagePacked is COMP-3 and PACKED-DECIMAL.
	UsagePacked
	UsageComp1
	UsageComp2
	UsagePointer
	UsageIndex
	UsageNational
)

var usageNames = [...]string{"DISPLAY", "COMP", "COMP-5", "COMP-3", "COMP-1", "COMP-2", "POINTER", "INDEX", "NATIONAL"}

func (u Usage) String() string {
	if u < 0 || int(u) >= len(usageNames) {
		return ""
	}
	return usageNames[u]
}

// LitKind is the kind of a Literal.
type LitKind int

const (
	LitNumber LitKind = iota + 1
	LitString
	// LitHex is X"..": Text holds the decoded bytes, which are not translated.
	LitHex
	// LitFigurative is ZERO, SPACE, HIGH-VALUE, LOW-VALUE, QUOTE or NULL.
	LitFigurative
)

// Literal is a value of a VALUE clause.
type Literal struct {
	// Kind says which of the fields below holds the value.
	Kind LitKind
	// Text is the content of a string literal (delimiters removed, doubled
	// quotes folded), or the decoded bytes of a hex literal, or the
	// canonical figurative name (ZERO, SPACE, HIGH-VALUE, LOW-VALUE, QUOTE,
	// NULL). For a numeric literal it is the text as written.
	Text string
	// Num is the value of a numeric literal.
	Num cobolnum.Num
	// All is the ALL form: the literal repeated to fill the item.
	All bool
	// Line and Col are the position of the literal.
	Line, Col int
}

// ValueRange is one value, or a THRU range, of a condition name.
type ValueRange struct {
	// From is the value, or the low end of a THRU range.
	From Literal
	// Thru is the high end of a THRU range, nil for a single value.
	Thru *Literal
}

// Condition is a level 88 entry.
type Condition struct {
	// Name is the condition name, in upper case.
	Name string
	// Values are the values and THRU ranges of the VALUE clause, in order.
	Values []ValueRange
	// Parent is the item the condition belongs to.
	Parent *Item
	// Line and Col are the position of the level number.
	Line, Col int
}

// Key is an ASCENDING or DESCENDING KEY name of an OCCURS clause.
type Key struct {
	// Name is the data name, in upper case.
	Name string
	// Descending is true for DESCENDING KEY.
	Descending bool
}

// Occurs is an OCCURS clause. A fixed table has Min == Max and no DependingOn.
type Occurs struct {
	// Min and Max are the smallest and largest number of occurrences.
	Min, Max int
	// DependingOn is the reference of the ODO object, innermost name first
	// ("COUNT", "OF", "REC" is stored as ["COUNT", "REC"]). It is nil for a
	// fixed table.
	DependingOn []string
	// Object is the resolved ODO object, nil for a fixed table.
	Object *Item
	// Keys are the ASCENDING and DESCENDING KEY names, in order.
	Keys []Key
	// Indexes are the INDEXED BY names, in order.
	Indexes []string
}

// Variable reports whether the table has OCCURS ... DEPENDING ON.
func (o *Occurs) Variable() bool { return o != nil && o.DependingOn != nil }

// Item is one entry of the layout tree: a level 01 to 49 or 77 data item, or
// a level 66 RENAMES entry. Level 88 entries are in Conditions.
//
// Offset, Size and Total are in bytes and describe the item at the maximum
// length of every OCCURS DEPENDING ON table. Offset is relative to the start
// of the record (its level 01 or 77 item) and is that of the first occurrence.
// Size is one occurrence; Total is Size times the maximum count.
//
// An Item, like the Layout that holds it, is immutable after Parse returns and
// safe for concurrent reads. Callers must not change its fields.
type Item struct {
	// Level is the level number: 1 to 49, 66 or 77.
	Level int
	// Name is the data name in upper case; empty for FILLER and unnamed items.
	Name string
	// Filler is true for an item written as FILLER or with no name.
	Filler bool
	// Implicit marks the synthetic root that holds items of a copybook that
	// has no level 01 entry.
	Implicit bool
	// Line and Col are the position of the level number in the source.
	Line, Col int

	// Kind is the class of the item and Usage its storage format. A group has
	// Kind Group and the Usage it inherits for its children, if any.
	Kind  Kind
	Usage Usage
	// Picture is the PICTURE string as written, without PIC or IS.
	Picture string
	// Edit is the parsed PICTURE of an elementary item (nil for groups,
	// COMP-1, COMP-2, pointers, indexes and national items).
	Edit *edit.Picture
	// Pic is the numeric picture of a Numeric item and the digit positions of a
	// NumericEdited item; HasPic says whether it is set.
	Pic    cobolnum.Pic
	HasPic bool

	// SignLeading and SignSeparate are the SIGN clause: LEADING instead of
	// TRAILING, and SEPARATE CHARACTER. Sync is SYNCHRONIZED, after
	// inheritance. JustifiedRight and BlankWhenZero are the clauses of those
	// names.
	SignLeading, SignSeparate bool
	Sync                      bool
	JustifiedRight            bool
	BlankWhenZero             bool
	// Value is the VALUE clause of a data item, nil if there is none.
	Value *Literal

	// Redefines is the item this one redefines, nil if none.
	Redefines *Item
	// Occurs is the OCCURS clause, nil if none.
	Occurs *Occurs
	// Renames is the target of a level 66 entry, nil for other levels.
	Renames *Renamed

	// Parent is the enclosing group, nil for a root. Children are the
	// subordinate items in source order. Conditions are the level 88 entries
	// of the item.
	Parent     *Item
	Children   []*Item
	Conditions []*Condition
	// Renamings are the level 66 entries of a root.
	Renamings []*Item
	// Root is the level 01 or 77 item that holds this item (the item itself
	// for a root).
	Root *Item

	// Offset, Size and Total are described above.
	Offset, Size, Total int
	// Slack is the number of slack bytes the SYNCHRONIZED rule put before
	// the item.
	Slack int

	// ODOs and MinSize are set on a root: its variable tables in order, and
	// the record size when every table is at its minimum.
	ODOs    []*Item
	MinSize int

	names     map[string][]*Item
	condNames map[string][]*Condition

	redefName string
	usageSet  bool
	signSet   bool
	picTok    token
	natLen    int
}

// Renamed is the target of a level 66 entry: From through Thru (Thru is nil
// for a single item).
type Renamed struct {
	// From is the first item renamed; Thru the last, nil for a single item.
	From, Thru *Item
}

// IsGroup reports whether the item has subordinate items.
func (it *Item) IsGroup() bool { return it.Kind == Group }

// Path returns the dotted names from the root to the item, with FILLER for an
// unnamed item.
func (it *Item) Path() string {
	var parts []string
	for x := it; x != nil; x = x.Parent {
		n := x.Name
		if n == "" {
			n = "FILLER"
		}
		parts = append(parts, n)
	}
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	return strings.Join(parts, ".")
}

// Walk calls fn for the item and every item below it, in storage order,
// stopping when fn returns false.
func (it *Item) Walk(fn func(*Item) bool) bool {
	if !fn(it) {
		return false
	}
	for _, c := range it.Children {
		if !c.Walk(fn) {
			return false
		}
	}
	return true
}

// Layout is a parsed copybook: its records in source order. A Layout and its
// items are immutable after Parse and safe for concurrent reads.
type Layout struct {
	// Roots are the level 01 and 77 items in source order.
	Roots []*Item
	// Options are the options Parse was called with.
	Options Options
}

// Root returns the record with the given name (case-insensitive). An empty
// name returns the first record.
func (l *Layout) Root(name string) (*Item, bool) {
	if name == "" && len(l.Roots) > 0 {
		return l.Roots[0], true
	}
	name = strings.ToUpper(name)
	for _, r := range l.Roots {
		if r.Name == name {
			return r, true
		}
	}
	return nil, false
}
