---
id: ADR-023
title: OCCURS DEPENDING ON limits and sliding
date: 2026-11-22
status: accepted
relates-to:
  - copybook/layout.go
  - record/record.go
---

# ADR-023: OCCURS DEPENDING ON limits and sliding

## Context

A variable-length table makes the length of the record, and the position of every
item after the table, depend on a count in the data. The layout has to give the
maximum (to size buffers) and, for given counts, the actual positions.

## Decision

1. `Offset`, `Size` and `Total` are at the maximum count. `ActualOffset`,
   `ActualSize`, `ActualTotal` and `RecordSize` take the counts.
2. An item after a variable table **slides** back by the unused occurrences. An
   item inside a table, or the table itself, does not move with its own table.
   IBM calls these variable-location items and allows them; GnuCOBOL needs
   `-fodoslide`, and the `odo_slide` golden case is compiled with it.
3. **Minimum.** `OCCURS n TO m` keeps n, which may be 0. Without `TO`,
   `OCCURS m DEPENDING ON` has a minimum of 1 (Documented: Language Reference,
   SC27-8713-03, "OCCURS clause", page 204: "If integer-1 is omitted, a value of 1
   is assumed"). A minimum equal to the maximum in the `TO` form is accepted,
   although the manual says the maximum must be greater (Chosen).
   **`Options.OmittedMinZero` (Chosen, default off).** Real files often hold a
   count of 0 for a table written `OCCURS m DEPENDING ON`, which the default
   refuses (`copybook.ErrCount`). With the option, the form without `TO` has a
   minimum of 0, so `MinSize` and `Wrap` accept it. The `TO` form is never
   changed, because its minimum is written.
4. **Restrictions (Chosen).** OCCURS is refused on level 01 and 77 (a record is
   not a table; the first version let it through and the layout put items
   outside their record). An ODO table cannot be inside another OCCURS or
   inside another ODO table. The object must be an unsigned or signed integer
   item that is not in a table and that comes before the table. REDEFINES cannot
   involve an ODO table (Documented for IBM).
5. **Counts are fixed for the life of a record.** `Schema.Wrap` reads them and
   checks the length. A write that would change a count returns `ErrCountChange`
   and leaves the bytes alone, because the length of the record depends on it.
   `INITIALIZE` keeps the counts. `Schema.New` takes them as arguments.
6. A count outside the bounds of its table fails the record with an error that
   wraps `copybook.ErrCount`. This is the one error that is not per field,
   because without the count the length is unknown.

## Consequences

- Files with no length field can be framed (`SchemaReader`): the reader reads
  the first count, then the rest.
- A record that needs several variable tables works as long as each count comes
  before its table. The second count may itself be at a slid position.
- **A count of 0 removes the children.** The items inside a table whose count is
  0 have no occurrence, so they take no bytes: `ActualTotal` is 0 for them and
  `RecordSize` skips them. The first version applied the count to the table item
  only, so `OCCURS 0 TO 3 DEPENDING ON` with a child kept the child's size in the
  record length (5 bytes where GnuCOBOL writes 2). GnuCOBOL accepts `OCCURS 0 TO n`
  with and without `-fodoslide` (Verified, 60 golden records).
