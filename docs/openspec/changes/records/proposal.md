# Proposal: copybooks and records

## Problem

The module encodes and decodes single numeric items. A COBOL file holds records:
groups of items with offsets that come from a copybook, tables with
OCCURS DEPENDING ON, overlays, and framing (fixed, variable with RDW and BDW,
line sequential, flat files). A caller still has to write the layout logic, and
a mistake in an offset or a sign nibble is silent.

## Change

Add two packages.

`copybook` parses a copybook or a DATA DIVISION record description, in fixed or
free format, into a layout tree with the offset, size and slack bytes of every
item, for IBM or GnuCOBOL storage rules. It provides `ApplyReplacing` for the
REPLACING phrase of COPY, name lookup with qualification, and the actual
position and length of a record for given OCCURS DEPENDING ON counts.

`record` decodes and encodes records with a layout: a typed value tree, fields
by qualified reference with subscripts, level 88 conditions, REDEFINES views
chosen by name, group and elementary MOVE, INITIALIZE with REPLACING, per-field
validation under the sign policy, and readers and writers for RECFM F, FB, V and
VB, line sequential and flat files, including framing by counts.

Edited items are stored as display bytes and use package `edit` for MOVE and
de-editing. Values never pass through floats.

## Evidence

405 records written by GnuCOBOL 3.1.2 from 11 copybooks, replayed without a
compiler (`record/testdata/golden_record.jsonl`), plus the fixed and line
sequential files GnuCOBOL wrote. A public corpus of 30 copybooks (AWS CardDemo,
Apache-2.0) as a parse-only test. Fuzz tests for the parser, the REPLACING
function, record decoding and the stream readers.

## Not in scope

- Spanned and undefined record formats, extended BDW.
- COMP-X, COMP-6, BINARY-CHAR and the other GnuCOBOL binary types, DBCS items.
- OCCURS DEPENDING ON inside another table.
- Expanding COPY: the caller finds the library member and calls `ApplyReplacing`.
- Any operating-system file access: the readers and writers take `io` values.
