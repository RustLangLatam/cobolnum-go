package copybook

import (
	"errors"
	"fmt"
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/edit"
)

var (
	// ErrNotFound is returned by Lookup when no item has the name.
	ErrNotFound = errors.New("copybook: name not found")
	// ErrAmbiguous is returned by Lookup when several items match.
	ErrAmbiguous = errors.New("copybook: name is ambiguous")
	// ErrCount is returned when an OCCURS DEPENDING ON object holds a value
	// outside the bounds of its table.
	ErrCount = errors.New("copybook: OCCURS DEPENDING ON count out of range")
)

type pendingRename struct {
	it         *Item
	from, thru []string
}

// inherit is what a group passes down to its subordinate items.
type inherit struct {
	usage        Usage
	usageSet     bool
	signSet      bool
	signLeading  bool
	signSeparate bool
	sync         bool
	group        string // name of the group that set the usage, for messages
}

func (p *parser) finishRoot(r *Item) error {
	var pend []pendingRename
	for _, q := range p.pending {
		if q.it.Root == r {
			pend = append(pend, q)
		}
	}
	if err := p.finalize(r, inherit{}); err != nil {
		return err
	}
	lay := &layouter{opt: p.opt, root: r}
	end, err := lay.place(r, 0, 1)
	if err != nil {
		return err
	}
	_ = end
	r.Offset = 0
	r.index()
	if r.Redefines == nil && r.redefName != "" {
		for _, o := range p.roots {
			if o == r {
				break
			}
			if o.Name == r.redefName {
				r.Redefines = o
			}
		}
		if r.Redefines == nil {
			return errAt(r.Line, r.Col, "REDEFINES target %s not found", r.redefName)
		}
	}
	if err := lay.resolveODO(); err != nil {
		return err
	}
	for _, q := range pend {
		if err := lay.resolveRename(q); err != nil {
			return err
		}
	}
	r.MinSize = lay.minSize()
	return nil
}

// finalize classifies the item and its subordinates, applying the USAGE, SIGN
// and SYNC inherited from groups.
func (p *parser) finalize(it *Item, inh inherit) error {
	if len(it.Children) > 0 {
		it.Kind = Group
		if it.Picture != "" {
			return errAt(it.picTok.line, it.picTok.col, "a group item cannot have a PICTURE")
		}
		if it.JustifiedRight || it.BlankWhenZero {
			return errAt(it.Line, it.Col, "JUSTIFIED and BLANK WHEN ZERO cannot be given to a group item")
		}
		if it.usageSet {
			if inh.usageSet && inh.usage != it.Usage {
				return errAt(it.Line, it.Col, "USAGE %s conflicts with USAGE %s of group %s", it.Usage, inh.usage, inh.group)
			}
			inh.usage, inh.usageSet, inh.group = it.Usage, true, it.Name
		}
		if it.signSet {
			inh.signSet, inh.signLeading, inh.signSeparate = true, it.SignLeading, it.SignSeparate
		}
		if it.Sync && p.opt.Dialect == IBM {
			inh.sync = true
		}
		for _, c := range it.Children {
			if err := p.finalize(c, inh); err != nil {
				return err
			}
		}
		return nil
	}
	explicitSign := it.signSet
	if !it.usageSet && inh.usageSet {
		it.Usage = inh.usage
	} else if it.usageSet && inh.usageSet && inh.usage != it.Usage {
		return errAt(it.Line, it.Col, "USAGE %s conflicts with USAGE %s of group %s", it.Usage, inh.usage, inh.group)
	}
	if !it.signSet && inh.signSet {
		it.SignLeading, it.SignSeparate = inh.signLeading, inh.signSeparate
	}
	it.Sync = it.Sync || inh.sync
	return p.elementary(it, explicitSign)
}

func (p *parser) elementary(it *Item, explicitSign bool) error {
	bad := func(format string, args ...interface{}) error {
		return errAt(it.Line, it.Col, format, args...)
	}
	switch it.Usage {
	case UsageComp1, UsageComp2, UsagePointer, UsageIndex:
		if it.Picture != "" {
			return bad("%s items take no PICTURE", it.Usage)
		}
		it.Kind = map[Usage]Kind{UsageComp1: Float, UsageComp2: Float, UsagePointer: Pointer, UsageIndex: Index}[it.Usage]
		return nil
	}
	if it.Picture == "" {
		return bad("item %s has no PICTURE and no subordinate items", it.Name)
	}
	if n, ok := nationalLen(it.Picture); ok {
		if it.Usage != UsageDisplay && it.Usage != UsageNational {
			return bad("PICTURE N cannot have USAGE %s", it.Usage)
		}
		it.Kind, it.Usage = National, UsageNational
		it.natLen = n
		return nil
	}
	pic, err := edit.Parse(it.Picture, edit.Options{
		DecimalPointIsComma: p.opt.DecimalPointIsComma, Currency: p.opt.Currency, CurrencySymbol: p.opt.CurrencySymbol,
		BlankWhenZero: it.BlankWhenZero, JustifiedRight: it.JustifiedRight,
	})
	if err != nil {
		return errAt(it.picTok.line, it.picTok.col, "%v", err)
	}
	it.Edit = &pic
	if np, ok := pic.NumericPic(); ok {
		it.Pic, it.HasPic = np, true
	}
	switch pic.Category() {
	case edit.Numeric:
		it.Kind = Numeric
		switch it.Usage {
		case UsageNational:
			return bad("numeric PICTURE cannot have USAGE NATIONAL")
		case UsageBinary, UsageComp5:
			if it.Pic.Digits > 18 {
				return bad("a binary item has at most 18 digits")
			}
		}
	case edit.NumericEdited:
		it.Kind = NumericEdited
	case edit.Alphabetic:
		it.Kind = Alphabetic
	case edit.Alphanumeric:
		it.Kind = Alphanumeric
	case edit.AlphanumericEdited:
		it.Kind = AlphanumericEdited
	}
	if it.Kind != Numeric && it.Usage != UsageDisplay {
		return bad("USAGE %s needs a numeric PICTURE", it.Usage)
	}
	if it.signSet {
		if !(it.Kind == Numeric && it.Usage == UsageDisplay && it.Pic.Signed) {
			if explicitSign {
				return bad("SIGN needs a signed numeric item with USAGE DISPLAY")
			}
			it.SignLeading, it.SignSeparate = false, false
		}
	}
	return nil
}

// nationalLen reports the character count of a PICTURE made only of N.
func nationalLen(pic string) (int, bool) {
	s := strings.ToUpper(pic)
	n, i := 0, 0
	for i < len(s) {
		if s[i] != 'N' {
			return 0, false
		}
		rep := 1
		i++
		if i < len(s) && s[i] == '(' {
			j := strings.IndexByte(s[i:], ')')
			if j < 0 {
				return 0, false
			}
			rep = 0
			for _, c := range []byte(s[i+1 : i+j]) {
				if c < '0' || c > '9' || rep > MaxRecordSize {
					return 0, false
				}
				rep = rep*10 + int(c-'0')
			}
			i += j + 1
		}
		if n += rep; n > MaxRecordSize {
			return 0, false
		}
	}
	return n, n > 0
}

type layouter struct {
	opt  Options
	root *Item
}

func (l *layouter) pointerSize() int {
	switch {
	case l.opt.PointerSize > 0:
		return l.opt.PointerSize
	case l.opt.Dialect == GnuCOBOL:
		return 8
	}
	return 4
}

func (l *layouter) size(it *Item) int {
	switch it.Kind {
	case Numeric:
		switch it.Usage {
		case UsageBinary, UsageComp5:
			rule := cobolnum.Size248
			if l.opt.Dialect == GnuCOBOL {
				rule = cobolnum.Size1248
			}
			return it.Pic.BinaryBytes(rule)
		case UsagePacked:
			return it.Pic.Digits/2 + 1
		}
		if it.Pic.Signed && it.SignSeparate {
			return it.Pic.Digits + 1
		}
		return it.Pic.Digits
	case NumericEdited, Alphanumeric, Alphabetic, AlphanumericEdited:
		return it.Edit.Size()
	case National:
		return 2 * it.natLen
	case Float:
		if it.Usage == UsageComp1 {
			return 4
		}
		return 8
	case Pointer:
		return l.pointerSize()
	case Index:
		return 4
	}
	return 0
}

// alignment is the boundary a SYNCHRONIZED item needs (ADR-022).
func (l *layouter) alignment(it *Item, size int) int {
	if !it.Sync {
		return 1
	}
	switch it.Usage {
	case UsageBinary, UsageComp5, UsageComp1, UsageComp2, UsagePointer, UsageIndex:
	default:
		return 1
	}
	if l.opt.Dialect == GnuCOBOL {
		return size
	}
	switch it.Usage {
	case UsageBinary, UsageComp5:
		if it.Pic.Digits <= 4 {
			return 2
		}
		return 4
	case UsageComp2:
		return 8
	case UsagePointer:
		return size
	}
	return 4
}

func (l *layouter) fits(it *Item, size, count int) error {
	if size < 1 || size > MaxRecordSize || int64(size)*int64(count) > MaxRecordSize {
		return errAt(it.Line, it.Col, "item %s is larger than MaxRecordSize", it.Name)
	}
	return nil
}

// place lays out it at offset off and returns the offset after it at maximum
// length. prod is the product of the OCCURS maxima of the enclosing tables.
func (l *layouter) place(it *Item, off, prod int) (int, error) {
	count := 1
	if it.Occurs != nil {
		count = it.Occurs.Max
		if int64(prod)*int64(count) > MaxOccursProduct {
			return 0, errAt(it.Line, it.Col, "OCCURS product over MaxOccursProduct")
		}
	}
	if it.Kind != Group {
		size := l.size(it)
		if size == 0 {
			return 0, errAt(it.Line, it.Col, "item %s has no size", it.Name)
		}
		if m := l.alignment(it, size); m > 1 {
			it.Slack = (m - off%m) % m
			off += it.Slack
		}
		it.Offset, it.Size = off, size
		if err := l.fits(it, size, count); err != nil {
			return 0, err
		}
		it.Total = size * count
		return off + it.Total, nil
	}
	pos, maxEnd := off, off
	first := true
	for i, c := range it.Children {
		var end int
		var err error
		if c.redefName != "" {
			if end, err = l.placeRedefines(it, i, c, prod*count); err != nil {
				return 0, err
			}
		} else {
			if end, err = l.place(c, pos, prod*count); err != nil {
				return 0, err
			}
			pos = end
		}
		if end > MaxRecordSize {
			return 0, errAt(c.Line, c.Col, "record larger than MaxRecordSize")
		}
		if end > maxEnd {
			maxEnd = end
		}
		if first {
			it.Offset, first = c.Offset, false
		}
	}
	it.Size = maxEnd - it.Offset
	if it.Occurs != nil {
		if m := l.maxAlign(it); m > 1 {
			it.Size += (m - it.Size%m) % m
		}
	}
	if err := l.fits(it, it.Size, count); err != nil {
		return 0, err
	}
	it.Total = it.Size * count
	return it.Offset + it.Total, nil
}

func (l *layouter) maxAlign(it *Item) int {
	m := 1
	it.Walk(func(x *Item) bool {
		if x.Kind != Group {
			if a := l.alignment(x, x.Size); a > m {
				m = a
			}
		}
		return true
	})
	return m
}

func (l *layouter) placeRedefines(parent *Item, i int, c *Item, prod int) (int, error) {
	j := -1
	for k := i - 1; k >= 0; k-- {
		if parent.Children[k].Name == c.redefName {
			j = k
			break
		}
	}
	if j < 0 {
		return 0, errAt(c.Line, c.Col, "REDEFINES target %s not found", c.redefName)
	}
	for k := j + 1; k < i; k++ {
		if parent.Children[k].redefName == "" {
			return 0, errAt(c.Line, c.Col, "REDEFINES target %s is not the entry before it", c.redefName)
		}
	}
	t := parent.Children[j]
	if err := l.checkRedefinesOperands(c, t); err != nil {
		return 0, err
	}
	c.Redefines = t
	end, err := l.place(c, t.Offset, prod)
	if err != nil {
		return 0, err
	}
	if c.Slack != 0 || c.Offset != t.Offset {
		return 0, errAt(c.Line, c.Col, "a SYNCHRONIZED REDEFINES entry would need slack bytes")
	}
	orig := t
	for orig.Redefines != nil {
		orig = orig.Redefines
	}
	if l.opt.Dialect == GnuCOBOL && c.Total > orig.Total {
		return 0, errAt(c.Line, c.Col, "REDEFINES entry (%d bytes) is larger than %s (%d bytes)", c.Total, orig.Name, orig.Total)
	}
	return end, nil
}

// checkRedefinesOperands applies the rules on the operands of REDEFINES
// (ADR-025). Documented (IBM): neither item can contain OCCURS DEPENDING ON,
// and the object cannot have OCCURS. GnuCOBOL accepts an object with OCCURS
// with a warning, which is taken here too under that dialect.
func (l *layouter) checkRedefinesOperands(c, t *Item) error {
	for _, x := range []*Item{c, t} {
		bad := false
		x.Walk(func(d *Item) bool {
			if d.Occurs.Variable() {
				bad = true
			}
			return !bad
		})
		if bad {
			return errAt(c.Line, c.Col, "REDEFINES cannot involve OCCURS DEPENDING ON (%s)", x.Name)
		}
	}
	if l.opt.Dialect == IBM && t.Occurs != nil {
		return errAt(c.Line, c.Col, "the REDEFINES object %s cannot have OCCURS", t.Name)
	}
	return nil
}

// index builds the name tables of a root.
func (r *Item) index() {
	r.names = map[string][]*Item{}
	r.condNames = map[string][]*Condition{}
	add := func(x *Item) {
		if x.Name != "" {
			r.names[x.Name] = append(r.names[x.Name], x)
		}
		for _, c := range x.Conditions {
			r.condNames[c.Name] = append(r.condNames[c.Name], c)
		}
	}
	r.Walk(func(x *Item) bool { add(x); return true })
	for _, x := range r.Renamings {
		add(x)
	}
}

// Lookup finds the item that a reference names inside a record. names is the
// reference with the innermost name first: "AMOUNT OF LINE OF ORDER" is
// Lookup(root, "AMOUNT", "LINE", "ORDER"). Qualifiers need not be adjacent.
// Names are case-insensitive. It returns ErrNotFound or ErrAmbiguous.
func (r *Item) Lookup(names ...string) (*Item, error) {
	if len(names) == 0 {
		return nil, ErrNotFound
	}
	var found []*Item
	for _, c := range r.Root.names[strings.ToUpper(names[0])] {
		if qualified(c.Parent, names[1:]) {
			found = append(found, c)
		}
	}
	return pick(found, names)
}

// LookupCondition finds a level 88 condition name, qualified like Lookup (the
// item that owns the condition counts as the first qualifier).
func (r *Item) LookupCondition(names ...string) (*Condition, error) {
	if len(names) == 0 {
		return nil, ErrNotFound
	}
	var found []*Condition
	for _, c := range r.Root.condNames[strings.ToUpper(names[0])] {
		if qualified(c.Parent, names[1:]) {
			found = append(found, c)
		}
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("%w: %s", ErrNotFound, strings.Join(names, " OF "))
	case 1:
		return found[0], nil
	}
	return nil, fmt.Errorf("%w: %s", ErrAmbiguous, strings.Join(names, " OF "))
}

func qualified(a *Item, quals []string) bool {
	for _, q := range quals {
		q = strings.ToUpper(q)
		for a != nil && a.Name != q {
			a = a.Parent
		}
		if a == nil {
			return false
		}
		a = a.Parent
	}
	return true
}

func pick(found []*Item, names []string) (*Item, error) {
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("%w: %s", ErrNotFound, strings.Join(names, " OF "))
	case 1:
		return found[0], nil
	}
	return nil, fmt.Errorf("%w: %s", ErrAmbiguous, strings.Join(names, " OF "))
}

func (l *layouter) resolveODO() error {
	var err error
	l.root.Walk(func(t *Item) bool {
		if !t.Occurs.Variable() {
			return true
		}
		for a := t.Parent; a != nil; a = a.Parent {
			if a.Occurs != nil {
				err = errAt(t.Line, t.Col, "OCCURS DEPENDING ON inside another OCCURS is not supported")
				return false
			}
		}
		for _, c := range t.Children {
			c.Walk(func(d *Item) bool {
				if d.Occurs.Variable() {
					err = errAt(d.Line, d.Col, "OCCURS DEPENDING ON inside a variable table is not supported")
				}
				return err == nil
			})
		}
		if err != nil {
			return false
		}
		obj, lerr := l.root.Lookup(t.Occurs.DependingOn...)
		if lerr != nil {
			err = errAt(t.Line, t.Col, "DEPENDING ON object: %v", lerr)
			return false
		}
		switch {
		case obj.Kind != Numeric || obj.Pic.Scale != 0:
			err = errAt(t.Line, t.Col, "DEPENDING ON object %s must be an integer item", obj.Name)
		case hasOccurs(obj):
			err = errAt(t.Line, t.Col, "DEPENDING ON object %s is inside a table", obj.Name)
		case obj.Offset+obj.Size > t.Offset:
			err = errAt(t.Line, t.Col, "DEPENDING ON object %s must come before the table", obj.Name)
		}
		if err != nil {
			return false
		}
		t.Occurs.Object = obj
		l.root.ODOs = append(l.root.ODOs, t)
		return true
	})
	return err
}

func hasOccurs(it *Item) bool {
	for a := it; a != nil; a = a.Parent {
		if a.Occurs != nil {
			return true
		}
	}
	return false
}

func (l *layouter) resolveRename(q pendingRename) error {
	it := q.it
	bad := func(format string, args ...interface{}) error { return errAt(it.Line, it.Col, format, args...) }
	from, err := l.root.Lookup(q.from...)
	if err != nil {
		return bad("RENAMES: %v", err)
	}
	thru := from
	if q.thru != nil {
		if thru, err = l.root.Lookup(q.thru...); err != nil {
			return bad("RENAMES: %v", err)
		}
	}
	for _, x := range []*Item{from, thru} {
		if x.Level == 1 || x.Level == 77 || x.Level == 66 || hasOccurs(x) {
			return bad("RENAMES cannot name %s: a record, a 66 entry or a table item", x.Name)
		}
	}
	if thru.Offset+thru.Total < from.Offset+from.Total || thru.Offset < from.Offset {
		return bad("RENAMES: %s must come after %s", thru.Name, from.Name)
	}
	it.Renames.From = from
	if q.thru != nil {
		it.Renames.Thru = thru
	}
	it.Offset, it.Size = from.Offset, thru.Offset+thru.Size-from.Offset
	it.Total = it.Size
	if q.thru == nil && from.Kind != Group {
		it.Kind, it.Usage, it.Edit, it.Pic, it.HasPic = from.Kind, from.Usage, from.Edit, from.Pic, from.HasPic
		it.SignLeading, it.SignSeparate, it.natLen = from.SignLeading, from.SignSeparate, from.natLen
	}
	return nil
}

// Counts returns the current value of an OCCURS DEPENDING ON object.
type Counts func(object *Item) (int, error)

func (it *Item) count(c Counts) (int, error) {
	if it.Occurs == nil {
		return 1, nil
	}
	if !it.Occurs.Variable() {
		return it.Occurs.Max, nil
	}
	n, err := c(it.Occurs.Object)
	if err != nil {
		return 0, err
	}
	if n < it.Occurs.Min || n > it.Occurs.Max {
		return 0, fmt.Errorf("%w: %s is %d, table %s takes %d to %d", ErrCount, it.Occurs.Object.Name, n, it.Name, it.Occurs.Min, it.Occurs.Max)
	}
	return n, nil
}

func isAncestor(a, x *Item) bool {
	for p := x.Parent; p != nil; p = p.Parent {
		if p == a {
			return true
		}
	}
	return false
}

// ActualOffset returns the offset of the first occurrence of the item when the
// variable tables hold the counts c gives. An item that follows a variable
// table slides back by the unused occurrences; an item inside a table does not
// move with its own table.
func (it *Item) ActualOffset(c Counts) (int, error) {
	off := it.Offset
	for _, t := range it.Root.ODOs {
		if t == it || isAncestor(t, it) || t.Offset+t.Total > it.Offset {
			continue
		}
		n, err := t.count(c)
		if err != nil {
			return 0, err
		}
		off -= (t.Occurs.Max - n) * t.Size
	}
	return off, nil
}

// ActualSize returns the size of one occurrence of the item when the variable
// tables hold the counts c gives.
func (it *Item) ActualSize(c Counts) (int, error) {
	sz := it.Size
	for _, d := range it.Root.ODOs {
		if d == it || !isAncestor(it, d) {
			continue
		}
		n, err := d.count(c)
		if err != nil {
			return 0, err
		}
		sz -= (d.Occurs.Max - n) * d.Size
	}
	return sz, nil
}

// absent reports whether a table that holds the item has a count of 0, so the
// item has no occurrence at all.
func (it *Item) absent(c Counts) (bool, error) {
	for p := it.Parent; p != nil; p = p.Parent {
		if p.Occurs == nil {
			continue
		}
		n, err := p.count(c)
		if err != nil {
			return false, err
		}
		if n == 0 {
			return true, nil
		}
	}
	return false, nil
}

// ActualTotal returns the bytes the item takes: ActualSize times its own count.
// An item inside a table that has a count of 0 takes none, because none of its
// occurrences exist.
func (it *Item) ActualTotal(c Counts) (int, error) {
	if gone, err := it.absent(c); gone || err != nil {
		return 0, err
	}
	sz, err := it.ActualSize(c)
	if err != nil {
		return 0, err
	}
	n, err := it.count(c)
	if err != nil {
		return 0, err
	}
	return sz * n, nil
}

// RecordSize returns the length of a record whose variable tables hold the
// counts c gives: the end of the last byte any item uses. Items inside a table
// with a count of 0 do not exist and use no bytes.
func (r *Item) RecordSize(c Counts) (int, error) {
	end := 0
	var err error
	r.Root.Walk(func(x *Item) bool {
		var off, tot int
		var gone bool
		if gone, err = x.absent(c); err != nil {
			return false
		}
		if gone {
			return true
		}
		if off, err = x.ActualOffset(c); err != nil {
			return false
		}
		if tot, err = x.ActualTotal(c); err != nil {
			return false
		}
		if off+tot > end {
			end = off + tot
		}
		return true
	})
	return end, err
}

func (l *layouter) minSize() int {
	n, err := l.root.RecordSize(func(o *Item) (int, error) {
		for _, t := range l.root.ODOs {
			if t.Occurs.Object == o {
				return t.Occurs.Min, nil
			}
		}
		return 0, nil
	})
	if err != nil {
		return l.root.Size
	}
	return n
}
