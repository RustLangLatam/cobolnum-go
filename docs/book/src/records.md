# Records

Package `github.com/RustLangLatam/cobolnum-go/record` reads and writes the
records that a [copybook](./copybook.md) describes. It decodes every usage with
the [codecs](./codecs.md) of the root package, text with an
[EBCDIC code page](./ebcdic.md) or as ASCII, and edited items with package
[edit](./editing.md). No value passes through a float.

```go
layout, _ := copybook.ParseString(src, copybook.Options{Format: copybook.Free})
cfg, _ := record.IBM(37) // EBCDIC CCSID 37, big-endian binary, hexadecimal floats
schema, _ := record.NewSchema(layout.Roots[0], cfg)

rec, err := schema.Wrap(raw)         // no copy
f, _ := rec.Field("AMOUNT OF LINE (3)")
d, err := f.Dec()                    // cobolnum.Dec
```

## Config

A `Config` says how the platform stores each usage. `record.GnuCOBOL()` is
GnuCOBOL 3.1.2 on x86-64: ASCII, big-endian COMP, little-endian COMP-5 and
IEEE floats. `record.IBM(ccsid)` is z/OS: EBCDIC with that code page,
big-endian binary, hexadecimal floating point. The fields can be changed:
`Trunc` (TRUNC(STD) or TRUNC(BIN)), `BinaryLittle`, `NativeLittle`, `Float`
and `Policy`, the [sign policy](./class-tests.md) for decoding, validation and
class tests.

## Fields

A `Record` aliases the bytes it was made from, and a `Field` is a view of one
occurrence of an item. Reading never fails the whole record.

| Method | Does |
|---|---|
| `Dec`, `Num` | numeric value, of DISPLAY, COMP, COMP-5, COMP-3, COMP-1, COMP-2 and, by de-editing, numeric-edited items |
| `Text` | decoded text of a group, an alphanumeric, edited or national item |
| `Bytes` | the raw bytes, aliased |
| `Class` | IS NUMERIC, POSITIVE, NEGATIVE, ZERO under the `Policy` |
| `SetNum`, `SetString`, `SetText`, `SetBytes` | store a value |
| `Move`, `Initialize` | the statements, below |

`SetNum` is the COBOL store rule: the value is rounded as asked, high-order
digits that do not fit are dropped, and `sizeErr` reports it. The value is stored
either way, like a statement without ON SIZE ERROR.

### References

`Record.Field` and `Schema.Resolve` take a COBOL reference: `AMOUNT OF LINE (3)`,
`CELL (2, 1) IN ORDER`, `ID`. Names are case-insensitive, qualifiers may skip
levels, and a name that matches several items is an error wrapping
`ErrReference`. Subscripts stand anywhere after a name and are matched to the
tables that hold the item from the outermost inward; an item in no table takes
none. A subscript beyond the current count is an error. `Schema.Resolve`
returns a `Ref` that `Record.Get` turns into a field without parsing text
again, which is what loops over millions of records use.

## Variable-length records

A record with OCCURS DEPENDING ON gets its length from the counts in its bytes.
`Schema.Wrap` reads them and checks that the length of the slice is exactly the
one they give. A count that is not a number, or is outside the bounds of its
table, is an error wrapping `copybook.ErrCount`. Items after a table are at
their slid positions, and a subscript beyond the actual count is refused.

A record cannot change its own length: a write that would change the value of a
count returns `ErrCountChange` and leaves the bytes alone, and `INITIALIZE`
keeps the counts. `Schema.New(counts)` makes a record of the length the counts
give. `Schema.LengthFromPrefix` frames records from the first bytes of a file.

## Conditions, MOVE and INITIALIZE

`Record.Cond("ACTIVE")` evaluates a level 88 name, with subscripts when the item
is in a table. A numeric item is compared by value; any other item by bytes in
the collating sequence of the platform, the shorter operand padded with spaces.

`Field.Move(src)` is MOVE. A group on either side is an alphanumeric move of the
bytes, padded with spaces or truncated on the right. Between elementary items
the category rules of package `edit` apply: numeric to numeric truncates and
never rounds, numeric to numeric-edited is edited, an integer to alphanumeric
moves its digits, alphanumeric to numeric reads an unsigned integer, and the
moves the standard forbids return an error wrapping `ErrCategory` and change
nothing. A decimal moved into COMP-1 or COMP-2 rounds to the nearest value
(ADR-024).

`Record.Initialize(ref, opts)` is INITIALIZE. Numeric items become zero,
numeric-edited items edited zero, alphanumeric, alphabetic and national items
spaces. FILLER items, items that redefine another and the counts of a
variable-length record are left alone. `InitOptions.Replacing` gives a value for
a category (`copybook.Numeric`, `copybook.Alphanumeric`, and so on), and
`ToValue` applies the VALUE clauses. A value of the wrong kind is refused before
any byte changes. `Schema.New` applies the VALUE clauses, so a new record
starts like WORKING-STORAGE.

## Trees, REDEFINES views and validation

`Record.Tree(views...)` decodes every item of the record into a tree of `Node`
values, each with its `Raw` bytes, its `Dec` or `Num` or `Text`, and its `Err`.
The tree works on a copy of the bytes. `Tree.Bytes` returns the bytes: a record
that was decoded and not changed comes back identical, including sign nibbles
this module would not write and fields that are invalid, because only a field
that was set is rewritten. `Tree.Canonical` writes every valid numeric field
again in the canonical form.

Where a group is redefined, the tree holds the original item. Pass the name of
another member as a view to choose it: `rec.Tree("AS-NUMBERS")`. The other
members are not in the tree, because their bytes belong to another layout; they
can still be read by name with `Record.Field`. See
[ADR-025](./architecture/decisions/ADR-025-redefines.md).

`Record.Validate(views...)` returns one `FieldError` per invalid field in the
chosen view, with the dotted path and subscripts, instead of failing the
record: bad packed or zoned digits, a sign nibble the `Policy` refuses, binary
data beyond the picture under TRUNC(STD), a malformed float, an edited field that
does not de-edit.

## Streams

All readers have `Next() ([]byte, error)`, return `io.EOF` at a clean end, and
reuse the slice they return.

| Format | Reader and writer | Notes |
|---|---|---|
| RECFM F, FB | `NewFixedReader`, `NewFixedWriter` | a run of records; a short last record is `io.ErrUnexpectedEOF`, or padded with `PadLast` |
| IBM i flat file | the same | the bytes of the file are the records, with no RDW |
| RECFM V, VB | `NewVBReader`, `NewVBWriter` | RDW and, with `Blocked`, BDW; `RecordsPerBlock: 1` writes V as stored |
| LINE SEQUENTIAL | `NewLineReader`, `NewLineWriter` | LF or CR LF; the reader pads or cuts to `Size`; the writer trims trailing spaces |
| no length field | `NewSchemaReader` | frames records from the counts inside them |

The RDW and the BDW are 4 bytes: a big-endian length that includes the 4 bytes
and two reserved bytes (Programming Guide SC27-8714-03, "Layout of format-V
records"). A spanned record, a reserved byte that is not zero, or a block that
does not add up is `ErrFraming`. Without `Blocked` the stream is RDW records
only, which is how files usually arrive after a transfer that keeps the RDW.

## Golden records

`record/testdata/golden_record.jsonl` has 405 records written by GnuCOBOL
3.1.2 from 11 copybooks (`record/testdata/*.cpy`). The copybook and a program
that fills seeded random values with MOVE are compiled with `cobc`; the
program prints the bytes of each record. A line holds the values moved, the
bytes, the result of every condition name and the bytes of every RENAMES item.
The replay in `golden_test.go` needs no compiler. For each record it checks:

- every field decodes to the value that was moved (text to the padded text);
- `Validate` finds nothing, `Tree.Bytes` is the input and `Tree.Canonical`
  equals what GnuCOBOL wrote;
- a new record filled with the same values has the same bytes at every field;
- the condition names and RENAMES items agree;
- the EBCDIC image of the same values, made by this module, decodes to the
  same values, and its text and unsigned display digits are the ASCII bytes
  transcoded with package `ebcdic`.

Bytes that no field covers (slack bytes, the part of an overlay that the view
does not use) are not compared. `golden_flat.dat` and `golden_lines.txt` are
the files GnuCOBOL wrote for the fixed and line sequential cases, and the
stream tests read and write them. GnuCOBOL has no RDW or BDW format, so those
are tested against the layout of the Programming Guide and not a compiler.

To regenerate:

```sh
COBC_BIN=/path/to/cobc go test -tags cobc -run TestGenerateRecordGolden ./record
```

`COBC_INCLUDE` and `COBC_LIB` add `-I` and `-L`. The generator is seeded, so a
rerun writes the same programs.

## Not covered

- Spanned records (RECFM VS and VBS), undefined format (U), and blocks larger
  than 65535 bytes.
- COMP-X, COMP-6, BINARY-CHAR and the other GnuCOBOL binary types.
- OCCURS DEPENDING ON inside another table.
- Moves of national items other than as bytes.
- EBCDIC images are produced by this module's encoders. No IBM compiler was
  run, so the EBCDIC golden data is a cross-check, not an oracle.
