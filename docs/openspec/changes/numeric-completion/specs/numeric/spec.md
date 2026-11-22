# Numeric surface specification

Keywords MUST and SHOULD are used as in RFC 2119. Each requirement names its
evidence; "Verified" means a GnuCOBOL 3.1.2 golden case, "Chosen" means a unit
test only.

## P scaling

- `ParsePic` MUST accept an optional `S`, then `9`, `V` and `P` with optional
  `(n)` counts, and return `Digits` equal to the number of 9 positions.
- A P run MUST be all leading or all trailing. A trailing run MUST scale by
  `Scale = -count`; a leading run MUST scale by `Scale = count + digits`.
- A decimal point after a leading P or before a trailing P MUST be an error
  (Verified: GnuCOBOL refuses both).
- Packed, zoned and binary images MUST hold the non-P digits only (Verified for
  DISPLAY and trailing-P COMP; Chosen for COMP-3 and leading-P COMP).
- `Pic.Picture` MUST invert `ParsePic` for valid pictures.

## Binary items

- `Pic.BinaryBytes` MUST implement the widths 1-2-4-8, 2-4-8 and 1--8 for up to
  18 digits and return 0 above 18 (Verified).
- Under `TruncSTD`, `StoreBinaryAs` MUST truncate to the picture's digits and
  raise the size error (Verified).
- Under `TruncBIN`, it MUST limit by the width only; an out-of-range value MUST
  raise the size error and store the value wrapped in two's complement
  (Verified). An unsigned item MUST store the absolute value (Verified).
- `Dec.SetBinaryAs` with ON SIZE ERROR MUST keep the receiver on a size error.
- `Dec.BinaryAs` MUST produce two's complement, big-endian unless `Little`, of
  `Size` bytes, or the width the Dec was stored with, or the width the
  picture gives. A value that does not fit MUST return an error wrapping
  `ErrSizeError`.
- `Pic.UnpackBinaryAs` MUST require the exact length. Under `TruncSTD` a value
  beyond the picture's digits MUST be an error wrapping `ErrFormat` (Chosen).
- (Superseded by ADR-011) `StoreBinary` is removed; `StoreBinaryAs` is the only binary store.

## Exponentiation

- `Ctx.Pow` with an integer exponent MUST be exact; a negative exponent MUST be
  the quotient `1 / base^|n|` under the context (Verified).
- `0 ** 0` MUST be 1 with the size error; `0 ** x` MUST be 0 (Exact dialect;
  Verified).
- A negative base with a fractional exponent MUST be a size error (Verified).
- A fractional exponent MUST give the exact result when base and exponent have
  one, and `Num.Invalid` otherwise (Verified for the first, Chosen for the
  second).
- IBM and ILE contexts MUST use repeated multiplication under the statement's
  places, and `0 ** negative` MUST be a zero divisor (Chosen).
- A Num carrying a failure flag MUST pass it to the result.

## Intrinsic functions

- `Abs`, `Sign`, `Integer`, `IntegerPart`, `Mod`, `Rem`, `Max`, `Min`,
  `OrdMax`, `OrdMin`, `Ctx.Sum`, `Ctx.Range`, `Ctx.Mean`, `Ctx.Median` MUST
  match GnuCOBOL (Verified), including first-on-ties and `MOD` taking the sign
  of the divisor.
- `Mod` and `Rem` with a zero divisor MUST return a DivideByZero value (Chosen).
- `Numval`, `NumvalC`, `TestNumval`, `TestNumvalC` MUST accept the standard
  syntax, at most 38 digits, uppercase `CR` and `DB`, and report the first bad
  position or `len+1` (Verified). A sign between digits MUST be invalid
  (Chosen).
- The transcendental and date functions MUST NOT be provided.

## COMP-1 and COMP-2

- `DecodeFloat` MUST return the exact decimal of an HFP or IEEE value, using no
  float arithmetic (Verified for IEEE; Chosen for HFP).
- A value with more than `MaxDigits` digit positions MUST carry the size-error
  flag with its exact value and return an error wrapping `ErrSizeError`.
- IEEE infinity and NaN MUST be an error wrapping `ErrFormat`.
- `DecodeFloatRounded` MUST round under the given `Rounding`.
- `EncodeFloat` MUST round under the given `Rounding` (Verified for
  `Truncation` and `NearestEven` on IEEE), MUST fail with `ErrSizeError` on
  overflow and on `Prohibited` with an inexact value, and MUST NOT write an
  infinity.

## Class tests

- `ClassifyPackedAs` under `SignStrict` MUST accept only C and D on a signed
  item and F on an unsigned one (Verified).
- `ClassifyZonedAs` MUST accept digits, ASCII overpunch `p`-`y`, and the separate,
  leading and trailing sign forms (Verified).
- Under `SignLenient`, packed signs A, C, E, F and B, D MUST be accepted on a
  signed item (Chosen); this is the zero value and the behaviour of
  `UnpackPacked`.
- A negative zero MUST be `ClassZero`. Non-numeric bytes MUST be false for
  every test (Chosen).

## Compatibility

- The public API of the previous release MUST be unchanged.
- The module MUST build with Go 1.17 and depend on the standard library only.
