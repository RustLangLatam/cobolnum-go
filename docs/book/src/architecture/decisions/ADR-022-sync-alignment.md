---
id: ADR-022
title: SYNCHRONIZED alignment follows the dialect
date: 2026-11-22
status: accepted
relates-to:
  - copybook/layout.go
---

# ADR-022: SYNCHRONIZED alignment follows the dialect

## Context

SYNCHRONIZED inserts slack bytes so that binary items sit on natural
boundaries. The record layout, and therefore every offset after the first
synchronized item, depends on the rule. IBM and GnuCOBOL do not agree.

## Decision

`Options.Dialect` selects the rule.

**IBM (Documented).** Enterprise COBOL for z/OS 6.4 Language Reference,
SC27-8713-03, "SYNCHRONIZED clause", pages 231 to 235. The record starts on a
doubleword boundary. The number of bytes before a synchronized item is added
up, and slack is added to reach a multiple of m, where m is 2 for a binary item
of 1 to 4 digits, 4 for 5 or more digits, COMP-1, INDEX and POINTER under LP(32),
and 8 for COMP-2 and POINTER under LP(64). SYNC on DISPLAY, COMP-3 and national
items has no effect. A group with OCCURS that holds a synchronized item is padded
at the end to a multiple of the largest m inside it, so that every occurrence
has the same alignment. SYNC on a level-01 group applies to every elementary item
below it. A REDEFINES item that would need slack bytes is an error, as the manual
requires for the first item of a redefining group.

**GnuCOBOL (Verified).** Measured with `cobc` 3.1.2: each item sits on a boundary
equal to its size (2, 4, 8; COMP-1 4; COMP-2 8; POINTER 8; INDEX 4), a group with
OCCURS is padded in the same way, and SYNC on a group is not inherited. The
`sync` golden case checks 30 records written with these offsets.

The two differ for a binary item of 10 to 18 digits (4 under IBM, 8 under
GnuCOBOL) and for POINTER and COMP-2 inside groups.

## Chosen

- Slack bytes belong to the item that follows them. A group that starts with a
  synchronized item starts at the aligned boundary, and the slack is counted in
  the enclosing group.
- The 8-byte binary item under IBM uses m = 4, as the manual states, although
  hardware alignment would be 8.

## Not verified

No IBM compiler was run. The IBM column rests on the manual text and on unit
tests that reproduce the manual's example (`TestSyncIBM`: the table with
`COMP-PAY` and `COMP-HOURS` gets 2 slack bytes and a 16-byte group).
