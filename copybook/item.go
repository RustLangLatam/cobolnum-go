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
	Kind LitKind
	// Text is the content of a string literal (delimiters removed, doubled
	// quotes folded), or the decoded bytes of a hex literal, or the
	// canonical figurative name (ZERO, SPACE, HIGH-VALUE, LOW-VALUE, QUOTE,
	// NULL). For a numeric literal it is the text as written.
	Text string
	// Num is the value of a numeric literal.
	Num cobolnum.Num
	// All is the ALL form: the literal repeated to fill the item.
	All       bool
	Line, Col int
}

// ValueRange is one value, or a THRU range, of a condition name.
type ValueRange struct {
	From Literal
	Thru *Literal
}

// Condition is a level 88 entry.
type Condition struct {
	Name      string
	Values    []ValueRange
	Parent    *Item
	Line, Col int
}

// Key is an ASCENDING or DESCENDING KEY name of an OCCURS clause.
type Key struct {
	Name       string
	Descending bool
}

// Occurs is an OCCURS clause. A fixed table has Min == Max and no DependingOn.
type Occurs struct {
	Min, Max int
	// DependingOn is the reference of the ODO object, innermost name first
	// ("COUNT", "OF", "REC" is stored as ["COUNT", "REC"]).
	DependingOn []string
	// Object is the resolved ODO object, nil for a fixed table.
	Object  *Item
	Keys    []Key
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
type Item struct {
	Level  int
	Name   string // upper case; empty for FILLER and unnamed items
	Filler bool
	// Implicit marks the synthetic root that holds items of a copybook that
	// has no level 01 entry.
	Implicit  bool
	Line, Col int

	Kind    Kind
	Usage   Usage
	Picture string
	// Edit is the parsed PICTURE of an elementary item (nil for groups,
	// COMP-1, COMP-2, pointers, indexes and national items).
	Edit *edit.Picture
	// Pic is the numeric picture of a Numeric item and the digit positions of a
	// NumericEdited item; HasPic says whether it is set.
	Pic    cobolnum.Pic
	HasPic bool

	SignLeading, SignSeparate bool
	Sync                      bool
	JustifiedRight            bool
	BlankWhenZero             bool
	Value                     *Literal

	Redefines *Item
	Occurs    *Occurs
	Renames   *Renamed

	Parent     *Item
	Children   []*Item
	Conditions []*Condition
	// Renamings are the level 66 entries of a root.
	Renamings []*Item
	// Root is the level 01 or 77 item that holds this item (the item itself
	// for a root).
	Root *Item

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

// Layout is a parsed copybook: its records in source order.
type Layout struct {
	Roots   []*Item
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
