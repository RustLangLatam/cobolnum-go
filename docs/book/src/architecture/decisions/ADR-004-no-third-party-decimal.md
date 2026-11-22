---
id: ADR-004
title: No third-party decimal package
date: 2026-11-22
status: accepted
relates-to:
  - go.mod
  - num.go
---

# ADR-004: No Third-Party Decimal Package

## Context

Several Go decimal packages exist. COBOL needs: a fixed scale per item, an
intermediate limit of 30, 31 or 63 digits, the IBM per-operation places,
every ROUNDED MODE, no float input, and no hidden global state.

## Options considered

**shopspring/decimal.** The precision of a division is the process-global
variable `DivisionPrecision` (16 by default in v1.4.0), so two dialects
cannot run side by side and any import can change it. There is no context
value. Measured with v1.4.0: `Round(0)` on 2.5 gives 3 and `RoundBank(0)`
gives 2, so the mode a caller gets depends on picking the right method.

**cockroachdb/apd.** A floating decimal: a coefficient and an exponent under
a `Context` precision. A COBOL item has a fixed scale, so every result would
need a `Quantize` to the picture, and the IBM per-operation places would
need a new context per operation.

**govalues/decimal.** Its precision is 19 digits (its README). COBOL
intermediates need up to 31 digits under ARITH(EXTEND), and 63 under ILE
EXTEND63.

**CoreBankLang/CobGo_community.** Its `pkg/decimal` wraps shopspring. In
`pkg/decimal/rounding.go` (commit `5a57247`), NEAREST-EVEN calls
shopspring's `Round` with the comment that it uses banker's rounding; per
the measurement above, `Round` rounds 2.5 to 3, so NEAREST-EVEN rounds a tie
away from zero. It also offers `NewFromFloat64`.

## Decision

Implement the arithmetic on `math/big` with no third-party module
([ADR-001](./ADR-001-scaled-big-int.md)).

## Consequences

- The module has no dependencies to audit or update.
- Rounding, limits and flags are written and tested here, against GnuCOBOL
  output.
- Performance work is ours to do; `bench_test.go` is the baseline.
