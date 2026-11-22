# Proposal: complete the numeric surface

## Why

The module covered fixed-point arithmetic, COMP-3, DISPLAY and the storage rule
of binary items. A program migrated from COBOL also uses P pictures, binary
items as bytes, `**`, the numeric intrinsic functions, COMP-1 and COMP-2 data,
and IS NUMERIC on stored bytes. Without them a caller falls back to
`float64` or to hand-written parsers, which is the failure the module exists
to prevent.

## What changes

1. P scaling: `ParsePic` and `Pic.Picture`.
2. Binary codecs: `BinaryFormat`, `Pic.StoreBinaryAs`, `Dec.SetBinaryAs`,
   `Dec.BinaryAs`, `Pic.UnpackBinaryAs`, `Pic.BinaryBytes`.
3. `Ctx.Pow`.
4. Intrinsic functions that are exact in fixed point.
5. `DecodeFloat`, `DecodeFloatRounded`, `EncodeFloat` for IBM hexadecimal and
   IEEE 754.
6. `Pic.ClassifyPackedAs`, `Pic.ClassifyZonedAs`, `SignPolicy`, `Pic.UnpackPackedAs`.

All additions are new identifiers or a new field with a zero value that keeps
the old behaviour. `UnpackPacked` and every existing result are unchanged (`StoreBinary` was
removed before v0.1.0, see ADR-011).

## Not changing

- No float arithmetic anywhere in the library.
- No third-party dependency; the Go 1.17 floor stays.
- No transcendental or date intrinsic functions, no numeric-edited pictures.

## Decisions

- ADR-005: float formats are explicit and decoded exactly.
- ADR-006: invalid sign nibbles follow an explicit policy.
- ADR-007: exponentiation is exact; an irrational power is Invalid.
- ADR-008: binary width is a rule, and TRUNC(BIN) overflow wraps.

## Evidence

Nine golden files produced by GnuCOBOL 3.1.2 (2,347 cases) replayed without a
compiler, plus unit tests, property tests and Example functions. Rules that no
compiler here could run are labelled Chosen in the Fidelity page.

## Risks

- GnuCOBOL 3.1.2 is wrong or lax in places (COMP-3 with P, leading-P COMP,
  NUMVAL with a sign between digits). Those are documented and not copied.
- IBM hexadecimal floating point, the IBM sign set and the IBM `**` rules rest
  on no compiler evidence.
