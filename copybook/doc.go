// Package copybook parses a COBOL copybook or DATA DIVISION record
// description into a layout tree and computes the byte offset and size of
// every item.
//
// Parse reads fixed or free format source. It understands level numbers 01 to
// 49, 66 RENAMES, 77 and 88 (with VALUE lists and THRU ranges), FILLER and
// unnamed items, REDEFINES, OCCURS (fixed, and TO ... DEPENDING ON), INDEXED
// BY, ASCENDING and DESCENDING KEY, PICTURE with repetition, every USAGE
// the numeric codecs of package cobolnum implement (DISPLAY, COMP, COMP-4,
// BINARY, COMP-5, COMP-3, PACKED-DECIMAL, COMP-1, COMP-2), POINTER and INDEX
// (size only), NATIONAL, SIGN, SYNCHRONIZED, JUSTIFIED, BLANK WHEN ZERO and
// VALUE. A USAGE, SIGN or SYNC on a group is inherited by the items below it.
// PICTURE strings are parsed by package edit.
//
//	l, err := copybook.ParseString(src, copybook.Options{Format: copybook.Free})
//	rec, _ := l.Root("ORDER")
//	amount, _ := rec.Lookup("AMOUNT", "LINE")
//	fmt.Println(amount.Offset, amount.Size)
//
// COPY statements are not expanded. A caller that resolves COPY applies the
// REPLACING phrase with ApplyReplacing, which works on text-words.
//
// Offset, Size and Total describe a record at the maximum length of every
// OCCURS DEPENDING ON table. ActualOffset, ActualSize and RecordSize give the
// values for the counts a caller supplies.
//
// Errors are *Error values with a line and a column. Parse never panics on
// any input. The limits are the exported Max constants; each is a hard stop.
package copybook
