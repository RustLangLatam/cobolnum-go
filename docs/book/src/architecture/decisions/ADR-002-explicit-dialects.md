---
id: ADR-002
title: Dialects are explicit values
date: 2026-11-22
status: accepted
relates-to:
  - num.go
  - ibm.go
---

# ADR-002: Dialects Are Explicit Values

## Context

GnuCOBOL and the IBM compilers keep intermediates differently, and a
compiler option (ARITH, MAXLENGTH) changes the limit. One process may
evaluate code migrated from more than one compiler. The IBM rules also need
a per-statement value, dmax.

## Decision

The dialect and the limit are fields of `Ctx`, a value type passed to every
operation (`ctx.Add(a, b)`). The predefined contexts (`GnuExtend`,
`GnuCompat`, `IBMExtend`, `IBMCompat`, `ILE`) are package variables that
the package never writes. `Stmt(dmax)` returns a copy of the context with
the statement's dmax, and an IBM-family context that skipped `Stmt` yields
`Invalid` results instead of computing with a dmax of 0.

## Consequences

- No process-global precision or rounding setting. Two dialects can be used
  side by side.
- A statement's context is built once and used for all its operations.
- Forgetting `Stmt` is caught at the store: the result never stores and is
  reported as a size error.
- The predefined contexts are exported variables, so a caller could
  reassign one. Callers must treat them as constants.
