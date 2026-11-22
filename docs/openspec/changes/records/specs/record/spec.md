# Spec: package record

The words MUST and SHOULD are used as in RFC 2119.

## Requirement: decoding

A Field MUST decode DISPLAY, COMP, COMP-5, COMP-3, COMP-1, COMP-2 and edited
items to the value they hold, text through the EBCDIC code page or as ASCII, and
MUST give the raw bytes. A bad field MUST return an error wrapping
`ErrInvalidData` that names the field, and MUST NOT stop other fields from being
read. No value MAY pass through float32 or float64.

#### Scenario: golden records

- For each of the 575 records written by GnuCOBOL 3.1.2, every field decodes to the
  value that was moved into it.

## Requirement: floating-point values

A COMP-1 or COMP-2 value that needs more than 31 digits MUST be reported as a
size-error condition with its exact value and MUST NOT be reported as invalid
data. `errors.Is(err, cobolnum.ErrSizeError)` MUST be true for it.

## Requirement: new records

`Schema.New` MUST apply every VALUE clause, FILLER included, give FILLER without
VALUE its default by category, and return a record for which `Validate` finds
nothing. `INITIALIZE` MUST keep skipping FILLER.

## Requirement: errors

Errors MUST keep their sentinels and causes: `ErrReference` with the lookup
sentinel, `ErrInvalidData` with the codec error, `ErrCount` through `Wrap` and
`SchemaReader`.

## Requirement: encoding and round trip

`Tree.Bytes` of a record decoded and not changed MUST equal the input,
including invalid fields and non-canonical sign nibbles. A new record filled with
the golden values MUST have the same bytes as the record GnuCOBOL wrote at every
field. `Tree.Canonical` MUST equal what GnuCOBOL wrote.

## Requirement: references

A reference MUST accept qualification with OF and IN and subscripts anywhere
after a name, matched to the enclosing tables from the outermost inward. A
subscript below 1 or beyond the current count, or a wrong number of subscripts,
MUST return an error wrapping `ErrReference`.

#### Scenario: nested table

- `CELL OF LN (2, 1)` and `CELL (2 1) OF LN` are the same field.

## Requirement: variable length

`Schema.Wrap` MUST read the counts and require the exact length they give. A
write that changes a count MUST return `ErrCountChange` and leave the bytes
unchanged. `INITIALIZE` MUST keep the counts.

## Requirement: conditions

`Cond` MUST be true when the item equals a value or lies in a THRU range, comparing
numeric items by value and other items by bytes with space padding, and MUST
return an error for invalid numeric data.

#### Scenario: golden conditions

- The result of every condition name of the 60 `cond88` records equals the
  result printed by GnuCOBOL.

## Requirement: REDEFINES views

A Tree and a Validate MUST use the original item of each REDEFINES set unless a
member is named, and MUST NOT report errors found only in an unchosen member.
Every member MUST be readable by name.

## Requirement: MOVE and INITIALIZE

A group MOVE MUST be an alphanumeric move of the bytes. An elementary MOVE MUST
follow package `edit`. A refused MOVE MUST return an error wrapping
`ErrCategory` and change no byte. `INITIALIZE` MUST set numeric items to zero and
alphanumeric items to spaces, skip FILLER and redefining items, apply REPLACING by
category, and refuse a value of the wrong kind before changing any byte.

## Requirement: validation

`Validate` MUST return one error per invalid field, with the path and subscripts,
under the sign policy of the Config.

#### Scenario: policy

- A signed packed field with sign nibble E is valid under `SignLenient` and
  invalid under `SignStrict`.

## Requirement: streams

`FixedReader` and `FixedWriter` MUST read and write RECFM F and FB. `VBReader` and
`VBWriter` MUST read and write RDW records, with BDW when blocked, and MUST refuse
spanned records and lengths that do not add up. `LineReader` and `LineWriter` MUST
pad and trim as GnuCOBOL does. `SchemaReader` MUST frame records from their counts.
A reader MUST NOT read more bytes than the input holds, and a hostile stream MUST
NOT make it panic.

#### Scenario: GnuCOBOL files

- Reading the fixed file and the line sequential file GnuCOBOL wrote gives the
  bytes of the golden records, and the writers reproduce the files.

## Requirement: benchmark

A benchmark MUST decode one million fixed records.
