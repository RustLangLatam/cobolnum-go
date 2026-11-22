---
id: ADR-024
title: MOVE and INITIALIZE on records
date: 2026-11-22
status: accepted
relates-to:
  - record/move.go
  - record/field.go
---

# ADR-024: MOVE and INITIALIZE on records

## Context

Package `edit` (ADR-010) holds the MOVE rules between pictures as functions on
text and numbers. A record needs the statement: bytes in, bytes out, with the
platform's storage formats. Group MOVE, which `edit` leaves out on purpose,
belongs here.

## Decision

`Field.Move` calls into `edit` and does not reimplement it.

1. **Group MOVE** (either side a group, or a level 66 item that spans several):
   an alphanumeric move of the bytes. The source is left-justified, padded with
   spaces (0x20 or 0x40 by encoding) or truncated on the right. Nothing is
   converted. JUSTIFIED does not apply to a group.
2. **Numeric to numeric**: `Num` of the source stored with truncation, no
   rounding, no size error, which is the MOVE rule of `edit.MoveNum`.
3. **Numeric to numeric-edited**: `edit.Picture.MoveNum`. **Numeric-edited to
   numeric**: de-edit with `edit.Picture.Deedit`, then store.
4. **Integer to alphanumeric or alphanumeric-edited**: `edit.Picture.MoveDec`.
   A scaled source, or any numeric to alphabetic, is an error.
5. **Alphanumeric to numeric**: `edit.ToNumeric`. Alphanumeric to edited
   receivers: `edit.Picture.MoveText`. Alphanumeric to alphanumeric: the
   bytes, with JUSTIFIED RIGHT honoured.
6. **A decimal moved into COMP-1 or COMP-2 rounds to nearest-even** (Chosen).
   A decimal such as 0.1 has no exact binary form; truncating it would store
   the value below the nearest one, which is not what a COBOL MOVE does.
7. A move that is refused returns an error wrapping `ErrCategory` and changes no
   byte. Texts that `edit` handles character by character must be ASCII for
   edited receivers (Chosen: EBCDIC characters above U+007F would count two bytes
   in the UTF-8 form).
8. **INITIALIZE**: numeric, floating, pointer and index items are zero;
   numeric-edited items are edited zero; alphanumeric, alphabetic,
   alphanumeric-edited and national items are spaces. FILLER items and
   redefining items are skipped (Documented for the standard), and so are the
   ODO objects (ADR-023). Every current occurrence of a table is initialised.
   `Replacing` is by category and uses the MOVE rules; `ToValue` applies the VALUE
   clauses. The values are checked before any byte changes.
9. **`Schema.New` is not INITIALIZE.** A new record applies every VALUE clause,
   FILLER included, and gives FILLER without a VALUE its default by category
   (zero or spaces), so that `Validate` of a new record is clean. INITIALIZE
   keeps skipping FILLER. (The first version left FILLER as NUL bytes, which
   packed FILLER items reported as invalid.)
10. A VALUE clause on a group fills the whole group, and the items below it are
   not initialised again.

## Not verified

Pointers and indexes are set to zero bytes by INITIALIZE; the manuals do not give
a rule for them (Chosen). MOVE of national items is a byte move only.
