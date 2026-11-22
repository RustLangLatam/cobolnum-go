# Proposal: edited MOVE

## Problem

The root package stores numbers into numeric items. A COBOL program also
moves numbers into numeric-edited items (`PIC $$$,$$9.99CR`), reads them back,
and moves between alphanumeric, alphabetic and numeric items. Report lines,
statements and fixed-width files are built this way. Without the rules, a
migrated program prints different text from the original: a floating currency
symbol in the wrong column, a sign on a zero, a right-justified field that
should be left-justified.

## Change

Add the package `github.com/RustLangLatam/cobolnum-go/edit`:

- `Parse(pic, Options)` for numeric-edited, alphanumeric-edited, alphanumeric,
  alphabetic and numeric pictures, with `Options` for DECIMAL-POINT IS COMMA,
  CURRENCY SIGN (one or several characters), BLANK WHEN ZERO and JUSTIFIED
  RIGHT. Invalid pictures return `ErrPicture`; nothing panics.
- `Picture.MoveNum` and `MoveDec`: MOVE numeric TO edited (and `MoveDec` TO
  alphanumeric), with the MOVE truncation rule.
- `Picture.Deedit`: MOVE edited TO numeric.
- `Picture.MoveText` and `ToNumeric`: MOVE alphanumeric TO alphanumeric,
  alphabetic, alphanumeric-edited, numeric-edited or numeric.
- Golden files from GnuCOBOL 3.1.2 and a seeded generator behind the `cobc`
  build tag (ADR-010).

## Not in scope

- Group MOVE and MOVE CORRESPONDING. They belong to a later record package.
- National (`N`) and boolean (`1`) pictures, and `G`.
- NUMERIC-EDITED with a leading `P`.
- Any change to the root package. `Pic.Store`, `Dec.Plain` and `ParseNum` are
  enough; there is no gap to report.
- IBM behaviour. Nothing was run on an IBM compiler.

## Risks

- GnuCOBOL has defects in the editing code. Mitigation: every disagreement is
  recorded with a class, an unexplained one fails the generator, and a replay
  test fails if a recorded divergence stops differing.
- The multi-character currency model rests on the standard alone. It is marked
  Chosen and covered by unit tests.
- Pictures accepted here and refused by GnuCOBOL (23 in the corpus) could hide
  an invalid picture. They are one family, listed in the book.

## Verification

See `tasks.md` and the book page `editing.md`.
