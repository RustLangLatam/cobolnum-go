---
id: ADR-007
title: Exponentiation is exact; an irrational power is Invalid
date: 2026-11-22
status: accepted
relates-to:
  - pow.go
---

# ADR-007: Exponentiation Is Exact; An Irrational Power Is Invalid

## Context

COMPUTE `a ** b` has an exact result when `b` is an integer, and sometimes
when it is a fraction (`4 ** 0.5`, `100 ** 1.5`). For other fractions the
result is irrational. GnuCOBOL 3.1.2 computes those with multiple-precision
floating point (a logarithm and an exponential) and truncates the result into
the receiver: `2 ** 0.5` stores 1.4142135623, and `8 ** 0.3333` stores
1.9998613753. The IBM manuals cited here do not state the places of `**`.

## Options considered

**Approximate like GnuCOBOL.** Needs log and exp in arbitrary precision, built
on `math/big`, and the last digit would depend on the working precision. The
module's rule is that a result is exact or flagged, never silently approximate.

**Approximate with an integer root for rational exponents.** Possible for small
denominators (`8 ** 0.3333` is the 10000th root of 8^3333) but the cost grows
with the denominator and the result is still an approximation that nothing
verifies.

**Exact result or a flagged failure.** The rational test is exact integer
arithmetic.

## Decision

- Integer exponents are exact, with GnuCOBOL's edge cases (`0 ** 0` is 1 with
  the size-error condition, `0 ** x` is 0, a negative base with a fractional
  exponent is a size error).
- A fractional exponent p/q gives a result only when the base, in lowest
  terms n/d, has n and d perfect q-th powers. Otherwise the result is
  `Num.Invalid`: a size error that never stores.
- IBM and ILE contexts use repeated multiplication under the statement's
  places and the truncation table (Chosen), with `0 ** negative` a zero
  divisor.
- Guards bound the work: an exact power over 16384 bits is a size error.

## Consequences

- Of 164 golden cases, 121 are exact and match GnuCOBOL; 42 are irrational or
  too large and are reported as failures here where GnuCOBOL printed an
  approximation; one is `0 ** 0`.
- Code migrated from COBOL that relied on `x ** 0.5` for a non-square gets
  `Invalid`, not a rounded root. A caller that accepts an approximation has to
  compute it on purpose.
- `SQRT` and the other transcendental functions stay out of scope for the
  same reason.
