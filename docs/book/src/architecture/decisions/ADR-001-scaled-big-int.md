---
id: ADR-001
title: A scaled big.Int, not a floating decimal
date: 2026-11-22
status: accepted
relates-to:
  - num.go
  - dec.go
---

# ADR-001: A Scaled big.Int, Not a Floating Decimal

## Context

A COBOL numeric item has a fixed picture: a digit count and a fixed number
of implied decimals. COBOL intermediates are bounded by a digit limit (30,
31 or 63), and the IBM rules give each intermediate a fixed count of integer
and decimal places. Binary floating point cannot represent most decimal
fractions, and a floating decimal type carries a precision, not a scale.

## Decision

A value is a `*big.Int` coefficient and an `int` scale: value =
coefficient × 10^-scale. `Num` is the intermediate; `Dec` binds a coefficient
to a `Pic`. Every operation computes the exact result with `math/big` and
then applies the dialect's limit by truncation; rounding happens only at the
store, in `roundScale`.

## Consequences

- Results are exact up to the dialect's limit, and the limit is applied
  where COBOL applies it.
- The scale is explicit, so the store rule (round to the picture's scale,
  drop high-order digits) is a direct operation.
- `big.Int` allocates. The benchmarks in `bench_test.go` measure the cost.
- There is no float constructor; values come from text, `int64` or decoded
  bytes.
