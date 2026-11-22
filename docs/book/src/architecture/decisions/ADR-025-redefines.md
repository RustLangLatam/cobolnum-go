---
id: ADR-025
title: REDEFINES operands and explicit views
date: 2026-11-22
status: accepted
relates-to:
  - copybook/layout.go
  - record/tree.go
---

# ADR-025: REDEFINES operands and explicit views

## Context

REDEFINES overlays several descriptions on one area. The layout needs offsets for
all of them. A caller that decodes the record needs to say which description to
use, because the bytes do not say, and decoding an inactive overlay as if it were
live reports garbage and false errors.

## Decision

**Layout.**

1. The redefining item starts at the offset of the redefined item. The next item
   follows the redefined item, not the longer overlay. The group size is the end of
   the farthest item.
2. The redefined item must be the entry before the redefining one, or another
   redefinition of the same item (Chosen). Neither operand can contain OCCURS
   DEPENDING ON (Documented: Language Reference SC27-8713-03, "REDEFINES clause",
   page 226). The redefined item cannot have OCCURS under IBM (Documented, page
   225). GnuCOBOL accepts one with a warning (Verified), so it
   is accepted under that dialect.
3. A redefining item larger than the redefined one is accepted under IBM. The
   Language Reference states no size limit, and the CardDemo copybooks
   (`COADM02Y`, `COMEN02Y`) need it. GnuCOBOL 3.1.2 refuses it with "size of 'B'
   larger than size of 'A'" (Verified), so that dialect refuses it too.
4. A level-01 item that names another level-01 item in REDEFINES shares offset 0
   like all level-01 items of one file. No size rule applies.

**Views.**

5. Every member of a set stays reachable by name through `Record.Field`. Naming
   an item is the choice.
6. A `Tree`, a `Validate` and the golden tests need a whole-record decision. The
   default view of a set is its **original** (redefined) item. A caller chooses
   another member by passing its name: `rec.Tree("AS-NUMBERS")`. Naming an item
   that is in no set is an error. Naming two members of the same set takes the
   one that was named last.
7. The module does not guess from the data. A discriminator field is the
   caller's knowledge: the caller reads `KIND`, then asks for the view.

## Consequences

- Validation never reports an error in an overlay that the caller did not choose.
- A copybook with five record layouts over one area (CardDemo `CVEXPORT`) is
  handled by choosing the view after reading the record type.
