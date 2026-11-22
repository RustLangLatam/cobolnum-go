# Proposal: pre-release review fixes

## Problem

A review before v0.1.0 found two HIGH defects (an exponent that never returns, a
base equal to 1 written with decimals that is wrongly a size error), several
places where a failure flag is lost or silent, and API names that the first tag
would freeze in an inconsistent form.

## Change

- `Ctx.Pow` bounds every size check by division and treats +-1 by value as +-1
  (golden cases 155 to 164 from GnuCOBOL 3.1.2).
- Selection functions keep the flags of all arguments; `OrdMax` and `OrdMin`
  return a `Num`.
- `Dec.Num` of an invalid `Dec` is Invalid; `Dec.Cmp` has a defined order.
- `Ctx.Dmax` is unexported; a zero `Ctx` is Invalid.
- `Pic.StoreBinary` is removed; one naming rule with the `As` suffix.
- Low items: exported constants documented, a lenient blank zoned field is not
  numeric, the ebcdic reader keeps its buffer, README and book exact.

ADR-011 records the API decisions.

## Not in scope

- Any behaviour change of `ebcdic` or `edit` beyond the reader buffer and docs.
- New features.

## Risks

- The record and copybook packages being written elsewhere use the old names.
  The renames are listed in ADR-011.
