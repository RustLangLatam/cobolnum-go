# Copybooks

Package `github.com/RustLangLatam/cobolnum-go/copybook` reads a COBOL copybook
or a DATA DIVISION record description and returns a layout tree: every item
with its level, name, USAGE, PICTURE, byte offset and size. The
[record package](./records.md) uses the tree to read and write records.

```go
l, err := copybook.ParseString(src, copybook.Options{Format: copybook.Free})
order, _ := l.Root("ORDER")
qty, _ := order.Lookup("QTY", "LINE-ITEM") // QTY OF LINE-ITEM
fmt.Println(qty.Path(), qty.Offset, qty.Size)
```

## What is read

| Area | Accepted |
|---|---|
| Source format | Fixed (columns 7 and 8 to 72, `*`, `/` and `D` indicators, `-` continuation of words and literals) and free (`*>` comments, `*` in column 1). `>>SOURCE FORMAT IS FREE` and `FIXED` switch format. |
| Levels | 01 to 49, 66 RENAMES (with THRU), 77, 88 with VALUE lists and THRU ranges. A copybook that starts below level 01 gets an implicit root. |
| Names | FILLER, unnamed items, REDEFINES, qualification with OF and IN, case-insensitive. |
| Tables | `OCCURS n`, `OCCURS n TO m DEPENDING ON`, `INDEXED BY`, `ASCENDING` and `DESCENDING KEY`. |
| PICTURE | Parsed by package [edit](./editing.md): numeric with S, V and P, alphanumeric, alphabetic, edited, with repetition `X(10)`. `PIC N` is national, two bytes per character. |
| USAGE | DISPLAY, COMP, COMP-4, BINARY, COMP-5, COMP-3, PACKED-DECIMAL, COMP-1, COMP-2, NATIONAL, INDEX and POINTER (size only). `USAGE`, `SIGN` and `SYNC` on a group are inherited. |
| Other clauses | SIGN LEADING or TRAILING with SEPARATE, SYNCHRONIZED, JUSTIFIED, BLANK WHEN ZERO, VALUE, GLOBAL and EXTERNAL (read and ignored). |

`OCCURS` is refused on level 01 and 77. A `Layout` and its `Item` values are
immutable after `Parse` and safe for concurrent reads; do not change their fields.

Entries that are not data descriptions are skipped: DATA DIVISION and SECTION
headers, FD and SD entries, `EJECT` and `SKIP1` to `SKIP3`. Anything else, such
as a PROCEDURE DIVISION statement or `COPY`, is an error with a line and a
column.

## Offsets and sizes

`Offset`, `Size` and `Total` describe the record at the maximum length of every
`OCCURS ... DEPENDING ON` table. `Offset` is from the start of the record and
is that of the first occurrence. `Size` is one occurrence and `Total` is `Size`
times the maximum count. REDEFINES items start where the redefined item starts.

| USAGE | Size in bytes |
|---|---|
| DISPLAY | digit positions, plus one for SIGN SEPARATE; edited pictures count their characters |
| COMP, COMP-4, BINARY, COMP-5 | by digits: IBM 1 to 4 digits 2, 5 to 9 digits 4, 10 to 18 digits 8; GnuCOBOL 1 to 2 digits 1, 3 to 4 digits 2, then 4 and 8 |
| COMP-3, PACKED-DECIMAL | digits divided by 2, plus 1 |
| COMP-1, COMP-2 | 4, 8 |
| INDEX | 4 |
| POINTER | 4 under IBM, 8 under GnuCOBOL, or `Options.PointerSize` |
| NATIONAL | 2 per character |

`Options.Dialect` chooses between `IBM` (the zero value) and `GnuCOBOL`. The
golden records of the book page [Records](./records.md) were written by
GnuCOBOL 3.1.2, so they test the `GnuCOBOL` dialect.

### SYNCHRONIZED

A synchronized binary, COMP-1, COMP-2, INDEX or POINTER item sits on a natural
boundary counted from the start of the record. The unused bytes before it are
the item's `Slack`. Under IBM the boundary is 2 bytes for a binary item of
1 to 4 digits, 4 bytes for 5 to 18 digits, COMP-1, INDEX and a 4-byte POINTER,
and 8 bytes for COMP-2 and an 8-byte POINTER. A group with OCCURS that holds a
synchronized item is padded at the end to a multiple of the largest boundary
inside it. Under GnuCOBOL the boundary is the size of the item and SYNC on a
group is not inherited. See [ADR-022](./architecture/decisions/ADR-022-sync-alignment.md).

### OCCURS DEPENDING ON

The `Occurs` clause keeps the minimum and the maximum. `OCCURS n DEPENDING ON`
without `TO` has a minimum of 1, as the Language Reference says;
`Options.OmittedMinZero` makes it 0. `Item.ActualOffset`,
`Item.ActualSize` and `Item.RecordSize` take a `Counts` function that gives the
value of each DEPENDING ON object, and return the position and length for those
counts. An item that follows a variable table slides back by the unused
occurrences; an item inside a table does not move with its own table. The
restrictions are in [ADR-023](./architecture/decisions/ADR-023-occurs-depending-on.md).

## Names

`Item.Lookup("AMOUNT", "LINE", "ORDER")` finds `AMOUNT OF LINE OF ORDER`.
Qualifiers need not be adjacent, but they must be in order from the inside out.
The error wraps `ErrNotFound` or `ErrAmbiguous`. `Item.LookupCondition` does
the same for level 88 names, and the item that owns the condition counts as
its first qualifier.

## COPY ... REPLACING

`Parse` does not expand `COPY`. A caller that resolves a library member
applies the REPLACING phrase with `ApplyReplacing`, then parses the result.

```go
pairs, _ := copybook.ParseReplacing("==:TAG:== BY ==ORD== ==:N:== BY ==6==")
text, _ := copybook.ApplyReplacing(library, copybook.Fixed, pairs)
layout, _ := copybook.ParseString(text, copybook.Options{Format: copybook.Free})
```

The rules, which make the result depend only on the arguments:

1. It works on text-words, never on substrings. `A` does not match inside `AB`.
   Parentheses and colons are separators, so `==:N:==` matches inside `9(:N:)`
   and `==:TAG:==` matches inside `:TAG:-REC`, as in GnuCOBOL 3.1.2.
2. At each position the pairs are tried in the order they are declared, and the
   first that matches wins.
3. It is a single pass. Replacement text is not scanned again.
4. Words match without regard to case. Literals match by content and prefix, not
   by delimiter.
5. `LEADING` and `TRAILING` replace the start or the end of a word. They are an
   extension, which GnuCOBOL 3.1.2 refuses, and each side must be one word.
6. Replacement text that the lexer would take for a comment or a directive (a
   line that starts with `*` or `>>`, or `*>` outside a literal) is an error,
   not a silent deletion.
7. The output is free format. Comments, the sequence area and columns after 72
   are dropped and continuation lines are joined. Each token stays on its source
   line, so a parse error in the output has the line of the source.

Reasons and the points left open are in
[ADR-021](./architecture/decisions/ADR-021-copy-replacing.md).

## Errors and limits

Every error is an `*Error` with `Line` and `Col` (1-based, in bytes). No input
makes `Parse`, `ApplyReplacing` or `ParseReplacing` panic; the fuzz tests
`FuzzParse` and `FuzzReplacing` (Go 1.18 and later) check it.

| Limit | Value |
|---|---|
| `MaxSource` | 8 MiB |
| `MaxTokens` (one source, or one REPLACING operation) | 1048576 |
| `MaxTokenLen` | 4096 bytes |
| `MaxItems` (entries, including 66 and 88) | 50000 |
| `MaxDepth` | 49 |
| `MaxOccurs` (one clause) | 1048576 |
| `MaxOccursProduct` (a table and the tables around it) | 1048576 |
| `MaxRecordSize` | 16 MiB |
| `MaxValues` (one VALUE clause) | 4096 |
| `MaxReplacements` | 1024 |

`MaxTokens` bounds memory. A token costs about 50 bytes, and an 8 MiB source of
one-character words allocated 1.9 GB (1.1 GB resident) before the limit was
1048576 tokens and allocates 56 MB (about 85 MB resident) now. A copybook of
`MaxItems` entries with seven tokens each fits.

PICTURE limits are those of package `edit` (31 digits, 65536 characters).

## REDEFINES

The redefining item starts where the redefined item starts. Its operands
follow the IBM rules: neither can contain OCCURS DEPENDING ON, and under IBM
the redefined item cannot have OCCURS. A redefining item that is larger than
the redefined one is accepted under IBM, as the CardDemo copybooks need, and
refused under GnuCOBOL, as `cobc` does. The next item follows the
redefined item, not the longer overlay. See
[ADR-025](./architecture/decisions/ADR-025-redefines.md).

## Test data

`copybook/testdata/carddemo` holds the 30 files of `app/cpy` of AWS CardDemo
(Apache-2.0). Where a file states its record length, the computed size equals
it. The source, commit and licence are in `copybook/testdata/README.md`.
