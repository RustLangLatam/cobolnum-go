// Package record reads and writes COBOL records described by a copybook
// layout (package copybook): fixed-length and variable-length records,
// field by field and as a whole, and the files that hold them.
//
// A Schema binds one record of a layout to a Config, which says how the
// platform stores each USAGE (ASCII or EBCDIC, byte order, floating-point
// format, TRUNC option, sign policy). Schema.Wrap makes a Record over bytes
// without copying them. Fields are views: a field is found by a reference such
// as "AMOUNT OF LINE (3)" and decoded on request, so a bad field never stops
// the others from being read.
//
//	schema, _ := record.NewSchema(layout.Roots[0], record.GnuCOBOL())
//	rec, err := schema.Wrap(raw)
//	f, _ := rec.Field("AMOUNT OF LINE (3)")
//	dec, err := f.Dec() // a cobolnum.Dec, never a float
//
// The package covers the statements that act on a record: MOVE between
// fields and between groups (Field.Move), INITIALIZE (Record.Initialize),
// level 88 conditions (Record.Cond), the class tests (Field.Class) and
// validation of every field (Record.Validate). REDEFINES views are chosen
// explicitly, by name, when a Tree or a validation is asked for. Edited
// pictures and the category rules of MOVE are those of package edit.
//
// Streams: FixedReader and FixedWriter (RECFM F and FB, and IBM i flat
// files), VBReader and VBWriter (RECFM V and VB with RDW and BDW),
// LineReader and LineWriter (LINE SEQUENTIAL), and SchemaReader, which frames
// records that have no length field from the counts inside them.
//
// No value passes through float32 or float64. A Record is not safe for
// concurrent writes; a Schema is immutable and safe for concurrent use.
package record
