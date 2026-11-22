package record

import (
	"errors"
	"fmt"
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/ebcdic"
)

var (
	// ErrLength is returned when a byte slice does not have the length the
	// layout needs.
	ErrLength = errors.New("record: wrong record length")
	// ErrReference is returned for a reference that cannot be parsed, names
	// no item, or has the wrong subscripts.
	ErrReference = errors.New("record: bad reference")
	// ErrCategory is returned when an operation does not apply to the kind of
	// the item.
	ErrCategory = errors.New("record: operation does not apply to this item")
	// ErrInvalidData is returned when the bytes of a field are not a valid
	// value of its picture and usage. The error also wraps the cause, so
	// errors.Is finds cobolnum.ErrFormat and the like.
	ErrInvalidData = errors.New("record: invalid data in field")
	// ErrCountChange is returned by a write that would change the value of an
	// OCCURS DEPENDING ON object: the length of the record depends on it.
	ErrCountChange = errors.New("record: the write would change an OCCURS DEPENDING ON count")
)

// wrapErr is an error that is a sentinel and also keeps its cause: errors.Is
// is true for the sentinel and for everything the cause wraps. A single %w
// cannot do both on Go 1.17.
type wrapErr struct {
	msg      string
	sentinel error
	cause    error
}

func (e *wrapErr) Error() string        { return e.msg }
func (e *wrapErr) Unwrap() error        { return e.cause }
func (e *wrapErr) Is(target error) bool { return target == e.sentinel }

func wrap(sentinel, cause error, format string, args ...interface{}) error {
	return &wrapErr{msg: fmt.Sprintf(format, args...), sentinel: sentinel, cause: cause}
}

// refErr makes a lookup error an ErrReference that still wraps the lookup
// sentinels (copybook.ErrNotFound, copybook.ErrAmbiguous).
func refErr(cause error) error {
	return wrap(ErrReference, cause, "%s: %v", ErrReference.Error(), cause)
}

// FloatKind selects the COMP-1 and COMP-2 byte format.
type FloatKind int

const (
	// FloatIEEE is little-endian IEEE 754, what GnuCOBOL writes on x86.
	FloatIEEE FloatKind = iota
	// FloatIEEEBig is big-endian IEEE 754.
	FloatIEEEBig
	// FloatHFP is IBM hexadecimal floating point (z/OS, IBM i).
	FloatHFP
)

// Config states how the platform stores each USAGE. The zero value is the
// GnuCOBOL default on x86-64 minus its little-endian COMP-5: ASCII text,
// big-endian COMP, TRUNC(STD), little-endian IEEE floats. Use GnuCOBOL or IBM
// for the usual platforms.
type Config struct {
	// EBCDIC selects EBCDIC for USAGE DISPLAY digits and PIC X text. CodePage
	// is the page for text; the zero CodePage means CCSID 37.
	EBCDIC   bool
	CodePage ebcdic.CodePage
	// Trunc is the compiler's TRUNC option for COMP and BINARY items.
	Trunc cobolnum.TruncMode
	// BinaryLittle makes COMP, COMP-4 and BINARY little-endian. NativeLittle
	// does the same for COMP-5.
	BinaryLittle bool
	NativeLittle bool
	Float        FloatKind
	// Policy is the invalid-sign policy of decoding, validation and class
	// tests.
	Policy cobolnum.SignPolicy
}

// GnuCOBOL is the configuration of GnuCOBOL 3.1.2 on x86-64 with default
// options: ASCII, big-endian COMP, little-endian COMP-5 and IEEE floats.
func GnuCOBOL() Config { return Config{NativeLittle: true} }

// IBM is the configuration of Enterprise COBOL on z/OS with the given EBCDIC
// CCSID. It returns an error, unlike GnuCOBOL, because the CCSID can be one that
// package ebcdic has no page for; GnuCOBOL has no parameter that can be wrong.
// To use a page you already hold, set Config.EBCDIC and Config.CodePage.
// The configuration is: EBCDIC, big-endian binary items, hexadecimal floating point and
// TRUNC(STD).
func IBM(ccsid int) (Config, error) {
	cp, ok := ebcdic.Lookup(ccsid)
	if !ok {
		return Config{}, fmt.Errorf("record: unknown EBCDIC CCSID %d", ccsid)
	}
	return Config{EBCDIC: true, CodePage: cp, Float: FloatHFP}, nil
}

// Schema binds one record of a layout to a Config. It is immutable and safe
// for concurrent use.
type Schema struct {
	cfg      Config
	root     *copybook.Item
	cp       ebcdic.CodePage
	space    byte
	charset  cobolnum.Charset
	f1, f2   cobolnum.FloatFormat
	odoIndex map[*copybook.Item]bool
	// redefine sets: the original item of every member, and the members of each original
	origOf  map[*copybook.Item]*copybook.Item
	members map[*copybook.Item][]*copybook.Item
}

// NewSchema makes a Schema for a record of a layout.
func NewSchema(root *copybook.Item, cfg Config) (*Schema, error) {
	if root == nil || root.Root != root {
		return nil, errors.New("record: NewSchema needs a level 01 or 77 item")
	}
	s := &Schema{cfg: cfg, root: root, space: ' ', charset: cobolnum.ASCII, odoIndex: map[*copybook.Item]bool{},
		origOf: map[*copybook.Item]*copybook.Item{}, members: map[*copybook.Item][]*copybook.Item{}}
	if cfg.EBCDIC {
		s.space, s.charset = 0x40, cobolnum.EBCDIC
		s.cp = cfg.CodePage
		if s.cp.CCSID() == 0 {
			s.cp, _ = ebcdic.Lookup(37)
		}
	}
	switch cfg.Float {
	case FloatIEEE:
		s.f1, s.f2 = cobolnum.IEEE32LE, cobolnum.IEEE64LE
	case FloatIEEEBig:
		s.f1, s.f2 = cobolnum.IEEE32BE, cobolnum.IEEE64BE
	case FloatHFP:
		s.f1, s.f2 = cobolnum.HFPShort, cobolnum.HFPLong
	default:
		return nil, fmt.Errorf("record: unknown FloatKind %d", cfg.Float)
	}
	for _, t := range root.ODOs {
		s.odoIndex[t.Occurs.Object] = true
	}
	root.Walk(func(it *copybook.Item) bool {
		if it.Redefines == nil || it.Parent == nil {
			return true
		}
		o := it
		for o.Redefines != nil {
			o = o.Redefines
		}
		if len(s.members[o]) == 0 {
			s.members[o] = []*copybook.Item{o}
			s.origOf[o] = o
		}
		s.members[o] = append(s.members[o], it)
		s.origOf[it] = o
		return true
	})
	return s, nil
}

// SchemaFor is NewSchema for the record with the given name in a layout; an
// empty name takes the first record.
func SchemaFor(l *copybook.Layout, name string, cfg Config) (*Schema, error) {
	r, ok := l.Root(name)
	if !ok {
		return nil, fmt.Errorf("record: no record named %q", name)
	}
	return NewSchema(r, cfg)
}

// Root returns the record item.
func (s *Schema) Root() *copybook.Item { return s.root }

// Size is the record length at the maximum count of every variable table.
func (s *Schema) Size() int { return s.root.Size }

// MinSize is the record length with every variable table at its minimum.
func (s *Schema) MinSize() int { return s.root.MinSize }

// Variable reports whether the record has OCCURS DEPENDING ON.
func (s *Schema) Variable() bool { return len(s.root.ODOs) > 0 }

// Config returns the configuration.
func (s *Schema) Config() Config { return s.cfg }

// Ref is a resolved reference: an item and one subscript for each table that
// holds it, outermost first.
type Ref struct {
	Item *copybook.Item
	Subs []int
}

// Resolve parses a reference such as "AMOUNT OF LINE (3)" or
// "LINE (2, 1) IN ORDER". Names are case-insensitive. Qualifiers run from the
// innermost to the outermost group and need not be adjacent. Subscripts are
// positive integers; they may stand anywhere after a name, and are matched to
// the tables that hold the item from the outermost inward. An item that is not
// in a table takes none.
func (s *Schema) Resolve(ref string) (Ref, error) {
	names, subs, err := splitRef(ref)
	if err != nil {
		return Ref{}, err
	}
	it, err := s.root.Lookup(names...)
	if err != nil {
		return Ref{}, refErr(err)
	}
	return Ref{it, subs}, checkSubs(it, subs)
}

func tables(it *copybook.Item) []*copybook.Item {
	var out []*copybook.Item
	for a := it; a != nil; a = a.Parent {
		if a.Occurs != nil {
			out = append(out, a)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func checkSubs(it *copybook.Item, subs []int) error {
	if n := len(tables(it)); n != len(subs) {
		return fmt.Errorf("%w: %s needs %d subscripts, got %d", ErrReference, it.Path(), n, len(subs))
	}
	return nil
}

// splitRef separates the names (innermost first) and the subscripts of a
// reference.
func splitRef(ref string) (names []string, subs []int, err error) {
	var toks []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			toks = append(toks, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(ref); i++ {
		switch c := ref[i]; c {
		case ' ', '\t', '\n', ',':
			flush()
		case '(', ')':
			flush()
			toks = append(toks, string(c))
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	if len(toks) > 4096 {
		return nil, nil, fmt.Errorf("%w: too long", ErrReference)
	}
	inParen, wantName := false, true
	for _, t := range toks {
		switch {
		case t == "(":
			if inParen || len(names) == 0 {
				return nil, nil, fmt.Errorf("%w: unexpected ( in %q", ErrReference, ref)
			}
			inParen = true
		case t == ")":
			if !inParen {
				return nil, nil, fmt.Errorf("%w: unexpected ) in %q", ErrReference, ref)
			}
			inParen = false
		case inParen:
			n := 0
			for i := 0; i < len(t); i++ {
				if t[i] < '0' || t[i] > '9' || n > 1<<24 {
					return nil, nil, fmt.Errorf("%w: subscript %q is not a positive integer", ErrReference, t)
				}
				n = n*10 + int(t[i]-'0')
			}
			if n < 1 {
				return nil, nil, fmt.Errorf("%w: subscript %q is not a positive integer", ErrReference, t)
			}
			subs = append(subs, n)
		case strings.EqualFold(t, "OF") || strings.EqualFold(t, "IN"):
			if wantName || len(names) == 0 {
				return nil, nil, fmt.Errorf("%w: unexpected %s in %q", ErrReference, t, ref)
			}
			wantName = true
		default:
			if !wantName && len(names) > 0 {
				return nil, nil, fmt.Errorf("%w: %q needs OF or IN before %q", ErrReference, ref, t)
			}
			names = append(names, t)
			wantName = false
		}
	}
	if inParen || wantName {
		return nil, nil, fmt.Errorf("%w: %q is incomplete", ErrReference, ref)
	}
	return names, subs, nil
}
