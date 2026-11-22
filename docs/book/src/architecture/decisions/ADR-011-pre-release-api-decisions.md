---
id: ADR-011
title: API decisions frozen by v0.1.0
date: 2026-11-22
status: accepted
relates-to:
  - num.go
  - dec.go
  - binary.go
  - intrinsic.go
  - packed.go
  - class.go
---

# ADR-011: API Decisions Frozen By v0.1.0

## Context

A pre-release review found several places where the exported API of the first
tagged version would have been inconsistent or silent about a failure. v0.1.0
has no earlier API, so the cheapest moment to fix them is before the tag. Each
decision below is small; they share one record.

## Decisions

**1. Selection functions keep every argument's flags.** `Max`, `Min`, `Median`
and the other multi-argument functions OR the size-error, divide-by-zero and
invalid flags of all their arguments into the result, as the sticky-flag
contract of `Num` says. A flag on an argument that was not selected must not
vanish. `OrdMax` and `OrdMin` return a `Num` (the position) instead of an `int`
so they can carry the flags. Rejected: leaving them as `int` and documenting
the loss, which would make the one function family that cannot report failure.

**2. An invalid `Dec` is invalid as a `Num` and has a defined order.**
`Dec.Num()` on the zero `Dec{}` (or a refused store) returns an Invalid `Num`,
not a clean zero. `Dec.Cmp` orders an invalid `Dec` before every valid one and
treats two invalid ones as equal: a total order, so sorting is well defined, and
no invalid value compares equal to 0. Rejected: panicking (the module never
panics on bad input) and returning 0 (silent wrong answer).

**3. `Ctx.Dmax` is unexported; a zero `Ctx` is invalid.** `Ctx.Stmt` is the only
way to set the statement's dmax, so a literal cannot carry a dmax that was never
computed. A `Ctx` with `Digits` below 1, including `Ctx{}`, makes every result
Invalid (documented on `Ctx` and `Num.Invalid`), instead of turning every result
into a silent size error. Rejected: defaulting a zero `Digits` to 31, which
would choose a dialect for the caller.

**4. One binary store.** `Pic.StoreBinary` is removed; `Pic.StoreBinaryAs` is the
only store. The two disagreed on an out-of-capacity value (invalid `Dec{}`
against the wrapped value GnuCOBOL stores) and on a negative value into an
unsigned item. `Dec.SetBinaryAs` stores into the declared picture at the stored
width, so it gives what `StoreBinaryAs` gives, also after TRUNC(BIN) widened the
receiver. `StoreBinaryAs` now rejects an invalid picture.

**5. One suffix for an explicit format or policy.** A function that takes a
`BinaryFormat`, `ZonedFormat` or `SignPolicy` ends in `As`. The short form
exists only where the module's written form is the common default: `Zoned`,
`UnpackZoned`, `UnpackPacked`.

**6. Every `Num` that can hide a failure documents it.** `Num.Invalid` lists
all its sources (see the book, "Invalid contexts").

## Renames and removals

| Before | After |
|---|---|
| `Pic.StoreBinary` | removed; use `Pic.StoreBinaryAs` |
| `Pic.UnpackPackedWith` | `Pic.UnpackPackedAs` |
| `Dec.SetBinary` | `Dec.SetBinaryAs` |
| `Dec.Binary` | `Dec.BinaryAs` |
| `Pic.UnpackBinary` | `Pic.UnpackBinaryAs` |
| `Pic.ClassifyPacked` | `Pic.ClassifyPackedAs` |
| `Pic.ClassifyZoned` | `Pic.ClassifyZonedAs` |
| `Ctx.Dmax` field | unexported; use `Ctx.Stmt` |
| `OrdMax`, `OrdMin` return `int` | return `Num` |

## Consequences

- Callers of the removed or renamed names change once, before any tag.
- `Dec.Cmp` and `Dec.Num` are defined on an invalid `Dec`.
- The `ebcdic` and `edit` packages already followed these rules and have no
  renames; `edit.ToNumeric` and the methods of `Picture` take no format value.
