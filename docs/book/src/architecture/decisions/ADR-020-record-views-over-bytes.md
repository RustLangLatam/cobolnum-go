---
id: ADR-020
title: Records are views over the bytes
date: 2026-11-22
status: accepted
relates-to:
  - record/record.go
  - record/field.go
  - record/tree.go
---

# ADR-020: Records are views over the bytes

## Context

A caller decodes a record from a file, may change a few fields, and writes it
back. Two things must hold: a record that is decoded and written unchanged
gives the same bytes, and a bad field must not stop the others from being read.
Real files have packed items with sign nibbles this module would not write
(`A`, `E`, `F` on a signed item), zoned items with overpunch variants, and
fields that are simply corrupt.

## Options considered

**Decode into a struct, encode from it.** Rejected. A decoded value does not
remember its original bytes, so a non-canonical sign nibble or a corrupt field
changes on the way back. Making the round trip exact would need every field
to carry its raw bytes next to its value, which is a second copy of the record.

**Fail the record on the first bad field.** Rejected. A record with one bad
amount still has a good key and a good name, and the caller wants to report the
amount and carry on.

**Keep the bytes and decode on request.** Chosen.

## Decision

1. A `Record` is a slice of bytes and a `Schema`. `Schema.Wrap` does not copy.
   A `Field` is an offset and a length. `Field.Dec`, `Num` and `Text` decode
   when asked; `SetNum`, `SetText` and `Move` encode into the bytes.
2. A decode error belongs to one field. It wraps `ErrInvalidData` and names
   the field path. `Record.Validate` collects the errors of every field in a
   view.
3. `Record.Tree` makes a typed tree over a copy of the bytes. `Tree.Bytes`
   returns those bytes, so a record decoded and not changed returns identical
   bytes. `Tree.Canonical` writes every valid numeric field again in the form
   this module encodes, and is what the golden tests compare with the output
   of GnuCOBOL.
4. Floating-point values never pass through `float64`: COMP-1 and COMP-2
   decode to exact `Num` values (ADR-005). A value that needs more than 31 digits
   is valid: it has a size-error condition (`Node.SizeError`, an error for which
   `errors.Is(err, cobolnum.ErrSizeError)`), never `ErrInvalidData`.
5. Errors keep their sentinels and their causes through a small wrapper type
   (`Unwrap` and `Is`), because Go 1.17 has no multiple `%w`.
6. **Memory.** `Tree` is proportional to the number of occurrences (about 375
   bytes each). `Validate` does not build a tree and streams. Callers with large
   tables read fields by reference. A streaming `Walk` was considered and left
   out: `Validate` is the only walk that large tables need.

## Consequences

- Reading a million fixed records costs a few allocations per record, and
  `Schema.Resolve` plus `Record.Get` keep reference parsing out of the loop.
- A Record aliases its input. A caller that keeps a record while reading a
  stream must copy the bytes, because readers reuse their buffer.
- An invalid field in a tree has `Err` set and keeps its `Raw` bytes.
