---
id: ADR-006
title: Invalid sign nibbles follow an explicit policy
date: 2026-11-22
status: accepted
relates-to:
  - class.go
  - packed.go
  - zoned.go
---

# ADR-006: Invalid Sign Nibbles Follow An Explicit Policy

## Context

Packed and zoned data from files and other systems contains sign nibbles that
a compiler would call invalid. `Pic.UnpackPacked` accepted the IBM set (`A`,
`C`, `E`, `F` plus, `B`, `D` minus) on a signed item and `F` or `C` on an
unsigned one. GnuCOBOL 3.1.2's `IS NUMERIC` accepts only `C` and `D` on a
signed packed item and only `F` on an unsigned one (152 golden cases). The
numeric class tests need a rule, and decoding untrusted data as an amount is
a data-quality risk.

## Options considered

**Keep the lenient set everywhere.** Matches the old behaviour, disagrees with
the one compiler that can be run.

**Switch to GnuCOBOL's set everywhere.** Breaks callers that read real IBM
data with `A`, `E` or `F` signs.

**Reject silently or accept silently, per function.** Hidden policy: the same
bytes are an amount in one call and an error in another.

## Decision

A `SignPolicy` argument, with two values:

- `SignLenient` (the zero value): the historical decoding. Chosen.
- `SignStrict`: exactly what the encoder writes and what GnuCOBOL accepts for
  packed items. Verified.

`Pic.UnpackPackedAs` and `ZonedFormat.Policy` carry the policy into
decoding. `Pic.UnpackPacked` stays lenient, so the public API is
backward compatible. `Pic.ClassifyPackedAs(b, policy)` and
`Pic.ClassifyZonedAs(b, f)` take it explicitly.

On bytes that are not a valid number, `IS POSITIVE`, `IS NEGATIVE` and `IS
ZERO` are all false: the content has no sign to test (Chosen). A negative
zero is `IS ZERO`.

## Consequences

- The zero value keeps every existing caller unchanged; strictness is a
  one-word opt-in.
- The EBCDIC overpunch policy (`SignStrict`: zones `C` and `D`) is Chosen and
  not run on a mainframe. ASCII overpunch has no ambiguous zones and both
  policies agree there.
- The IBM sign set is Chosen. Moving it to Documented needs the manual page
  that lists the valid nibbles, which is not in the cited text.
