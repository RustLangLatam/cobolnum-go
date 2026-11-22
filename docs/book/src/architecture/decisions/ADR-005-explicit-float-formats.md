---
id: ADR-005
title: COMP-1 and COMP-2 formats are explicit and decoded exactly
date: 2026-11-22
status: accepted
relates-to:
  - float.go
---

# ADR-005: COMP-1 and COMP-2 Formats Are Explicit And Decoded Exactly

## Context

COMP-1 and COMP-2 hold a floating-point number, and the bytes depend on the
platform: IBM hexadecimal floating point (HFP) on z/OS and IBM i, IEEE 754
binary32 and binary64 under GnuCOBOL and on most other systems, in either
byte order. The module is built so that no value passes through `float32` or
`float64` (AGENTS.md rule 2), and it must read mainframe data without float
arithmetic.

## Options considered

**Detect the format from the bytes.** Not possible: the same 4 bytes are a
valid HFP and a valid binary32 value, with different meanings.

**Choose one format and offer a converter.** Forces callers through the format
that is not theirs, or through float64.

**Decode to `float64` and format it.** Loses digits: a binary64 value can need
more than 700 decimal digits, and HFP long has a 56-bit fraction; any float64
round trip also hides the difference between truncation and rounding.

**An explicit `FloatFormat` argument and an exact decimal result.** Both
families are dyadic: HFP is `fraction * 16^k` and IEEE is `mantissa * 2^k`, so
the value is `m * 2^e`, and for `e < 0` it equals `m * 5^-e / 10^-e`, a finite
decimal. `math/big` builds it exactly.

## Decision

- `FloatFormat` names the layout: `HFPShort`, `HFPLong`, `IEEE32BE`,
  `IEEE32LE`, `IEEE64BE`, `IEEE64LE`. The caller always states it.
- `DecodeFloat` returns the exact decimal. If it has more than `MaxDigits`
  digit positions the `Num` carries the size-error flag and the error wraps
  `ErrSizeError`; the exact value is still returned. No digit is dropped
  silently.
- `DecodeFloatRounded` is the way to choose how digits are cut, with any
  `Rounding`.
- `EncodeFloat` takes an explicit `Rounding`, because a decimal is not
  dyadic in general. It never writes an infinity: overflow is `ErrSizeError`.
- IEEE infinity and NaN have no decimal value and are an error.

## Consequences

- Decoding is exact and checked against GnuCOBOL (200 cases) and against
  `math/big` (2000 cases).
- Encoding verifies `Truncation` and `NearestEven` against GnuCOBOL (208
  cases). Hexadecimal floating point is Chosen: no cited manual page and no
  compiler to run.
- The size limit means most binary fractions need `DecodeFloatRounded` to be
  stored in a picture. That is the honest cost of exactness.
- Tests use the standard library's float bit conversions as an independent
  oracle. Library code has no float path.
