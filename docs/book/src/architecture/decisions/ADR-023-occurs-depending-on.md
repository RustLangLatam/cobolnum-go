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
4. **Restrictions (Chosen).** An ODO table cannot be inside another OCCURS or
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
