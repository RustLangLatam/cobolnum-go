---
id: ADR-008
title: Binary width is a rule, and TRUNC(BIN) overflow wraps
date: 2026-11-22
status: accepted
relates-to:
  - binary.go
  - dec.go
---

# ADR-008: Binary Width Is A Rule, And TRUNC(BIN) Overflow Wraps

> `StoreBinary`, named below, was removed before v0.1.0; see
> [ADR-011](./ADR-011-pre-release-api-decisions.md). `StoreBinaryAs` is the only
> binary store.

## Context

`StoreBinary` stored a value in a binary item of a width the caller gave, and
returned the invalid `Dec{}` for an out-of-range value under TRUNC(BIN). There
was no encoder to bytes and no decoder. Writing and reading bytes needs the
width, the byte order and the behaviour on overflow, and compilers differ:
GnuCOBOL has three `binary-size` rules and a `binary-truncate` option, IBM
sizes items from the halfword, and COMP-5 is native binary.

## Options considered

**Fix the width in the Pic.** A `Pic` is a picture; the width is a compiler
option.

**Return the invalid `Dec{}` on overflow, as `StoreBinary` does.** GnuCOBOL
stores the wrapped value when the statement has no ON SIZE ERROR phrase; 350
golden cases run both ways.

**Change `StoreBinary`.** Breaks callers and the existing tests.

## Decision

- `BinaryFormat` carries `Size` (explicit) or `Rule` (`Size1248`, `Size248`,
  `Size1to8`), `Trunc` and `Little`.
- `StoreBinaryAs` and `SetBinaryAs` are new. Under `TruncBIN` an out-of-range
  value raises the size error and the returned `Dec` holds the value wrapped
  in two's complement; `SetBinaryAs` keeps the receiver when ON SIZE ERROR is
  present. `StoreBinary` is unchanged.
- A `Dec` remembers the width it was stored with, so a widened TRUNC(BIN)
  `Dec` encodes at its own width.
- `UnpackBinaryAs` under `TruncSTD` refuses a value with more digits than the
  picture (Chosen): GnuCOBOL shows the truncated value in DISPLAY and the full
  value in a MOVE.
- COMP-5 is `TruncBIN`, little-endian where the machine is. GnuCOBOL sizes
  COMP-5 as 1-2-4-8 whatever `binary-size` says, so the caller passes
  `Size1248` for it.

## Consequences

- IBM TRUNC(OPT) stays modelled as TRUNC(BIN).
- The IBM 2-4-8 sizing and TRUNC(BIN) are verified through GnuCOBOL's
  `-std=ibm`, not an IBM compiler.
- Existing behaviour of `StoreBinary` and `Dec` is unchanged.
