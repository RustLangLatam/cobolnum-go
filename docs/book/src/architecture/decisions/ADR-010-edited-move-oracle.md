---
id: ADR-010
title: Edited MOVE follows GnuCOBOL where it is coherent, and says where it does not
date: 2026-11-22
status: accepted
relates-to:
  - edit/numeric.go
  - edit/text.go
  - edit/parse_edited.go
  - edit/golden_gen_test.go
---

# ADR-010: Edited MOVE Follows GnuCOBOL Where It Is Coherent

## Context

The `edit` package turns a numeric value into the text of a numeric-edited
item, reads it back, and moves between the alphanumeric and numeric
categories. The rules are long (suppression, floating insertion, sign
placement) and no IBM manual covering them is among the sources this
repository cites. GnuCOBOL 3.1.2 is available as an oracle, but its output is
not always right: a fixed `-` before a currency symbol prints `-` for a
positive value and sometimes a NUL byte. GnuCOBOL also reads an alphanumeric
source as a number, where the standard calls it an unsigned integer.

## Options considered

**Copy GnuCOBOL exactly.** Every golden case would pass, and so would its NUL
bytes and wrong signs. A migrated program would inherit a defect nobody
intended.

**Implement the standard from memory and ignore the oracle.** The details that
decide real output (where the sign goes next to a comma, what happens to `0`
and `/` inside a floating string) are exactly the ones memory gets wrong.

**Follow GnuCOBOL where its output is coherent, record every disagreement,
and refuse to write a disagreement that has no explanation.**

## Decision

1. The generator (`golden_gen_test.go`, build tag `cobc`) runs every case through
   GnuCOBOL 3.1.2 and this package. Agreement goes to `golden_edit.jsonl`.
   A disagreement goes to `divergence.jsonl` only if a named predicate
   (`divergenceClass`) explains it, otherwise the run fails. The replay test
   checks that each recorded divergence still differs and still has its class,
   so a class cannot go stale silently.
2. A class is a documented GnuCOBOL behaviour. This package follows GnuCOBOL
   where the output is coherent (fill of every position when nothing shows,
   `0` and `/` never replaced, a comma before the first `*` replaced) and
   follows the standard's reading where it is plainly damaged (sign, NUL byte,
   lost currency symbol, `DB` read as positive).
3. An alphanumeric source moved to a numeric item must be digits only. Other
   text returns `ErrSource`. GnuCOBOL's reading of signs, points and spaces is
   measured and tabulated in the book, not copied.
4. A numeric source moved to an alphanumeric receiver must have scale 0, and
   is never moved to an alphabetic one. GnuCOBOL refuses both at compile time
   (38 cases in `rejected.jsonl`), and so do we.
5. `MoveNum` stores the value with `Pic.Store` and `Truncation`. The package
   has no truncation code of its own, so it cannot drift from the root rule.
   A numeric receiver is filled with `Pic.Store` by the caller; `edit` adds no
   second path.
6. A multi-character currency string is implemented as the standard describes
   it, although GnuCOBOL 3.1.2 prints the picture symbol instead. The model
   (the string takes its length in a fixed position, the first symbol of a
   floating string takes it all) is **Chosen** and checked by unit tests only.
7. Limits: 31 digit positions (the root `MaxDigits`) and 65536 characters per
   picture. GnuCOBOL accepts more digit positions. The limits keep a hostile
   picture from allocating without bound.
8. A picture GnuCOBOL rejects but nothing proves invalid is accepted: a
   floating string that reaches past the decimal point followed by a trailing
   sign. A trailing `.` or `,` is accepted, since an API call has no sentence
   period to confuse it with.

## Consequences

- The Verified claim in the book is exact: 4668 cases agree, and the 309
  that do not are listed by class.
- Some classes mean a program that depended on a GnuCOBOL defect gets
  different text here. The book names each one.
- No IBM row is Documented. The same cases can be replayed against an
  Enterprise COBOL run, and rows move to Verified or are split.
- The generator takes about three seconds and one `cobc` compile per
  environment, so it can run on every change to the editing rules.
