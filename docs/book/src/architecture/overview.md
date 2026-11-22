# Architecture

## Types

| Type | Role | Notes |
|---|---|---|
| `Pic` | a numeric picture: `Digits`, `Scale`, `Signed` | `Scale` may be negative (trailing `P`) or exceed `Digits` (leading `P`) |
| `Dec` | a value of a `Pic` | invariant: the coefficient has at most `Digits` digits and is non-negative for an unsigned picture; the zero `Dec{}` is invalid |
| `Num` | an intermediate result: a `big.Int` coefficient and a scale | immutable; carries the size-error, zero-divisor and invalid flags, and the declared places used by the IBM rules |
| `Ctx` | the evaluation context: `Digits`, `Dialect`, `Dmax` | a value; `Stmt` returns a copy |
| `Rounding` | the ROUNDED phrase | the zero value is `Truncation` |
| `ZonedFormat` | character set and sign placement of a DISPLAY item | the zero value is EBCDIC, trailing, strict |

## Flow of a statement

```text
decode / parse      Pic.UnpackPacked, Pic.UnpackZonedAs, Pic.ParseDec
        │
        ▼
      Dec ── Num() ──► Num
                        │
     Ctx (one per statement; IBM-family: Stmt(Dmax(...)))
                        │   Add / Sub / Mul / Div, flags propagate
                        ▼
                       Num
                        │
store               Dec.Set (ON SIZE ERROR) / Pic.Store / Pic.StoreBinaryAs
                        │
                        ▼
      Dec ── Packed / ZonedAs / Plain
```

## Files

| File | Holds |
|---|---|
| `doc.go` | the package documentation |
| `num.go` | `Num`, `Ctx`, `Dialect`, `Rounding`, rounding, the exact (GnuCOBOL) dialect |
| `ibm.go` | the IBM and ILE intermediate-results rules, `Dmax`, `Stmt` |
| `dec.go` | `Pic`, `Dec`, the store rule, `Set`, `Divide` |
| `codec.go` | `ParseNum`, `MustNum`, `Plain`, `ParseDec` |
| `packed.go` | COMP-3 |
| `zoned.go` | USAGE DISPLAY |
| `binary.go` | COMP, COMP-4, BINARY, COMP-5: `BinaryFormat`, `StoreBinaryAs`, `SetBinaryAs`, `BinaryAs`, `UnpackBinaryAs` |
| `pscale.go` | `ParsePic`, `Pic.Picture`, P scaling |
| `pow.go` | `Ctx.Pow` |
| `intrinsic.go` | `Abs`, `Mod`, `Max`, `OrdMax`, `Ctx.Sum`, `Ctx.Median` and the other fixed-point intrinsics |
| `numval.go` | `Numval`, `NumvalC`, `TestNumval`, `TestNumvalC` |
| `float.go` | COMP-1 and COMP-2: `FloatFormat`, `DecodeFloat`, `EncodeFloat` |
| `class.go` | `Class`, `SignPolicy`, `ClassifyPackedAs`, `ClassifyZonedAs` |
| `ebcdic/` | `codepage.go`, `stream.go`, `tables_gen.go`, `doc.go`; the generator is in `internal/gen` |
| `edit/` | `picture.go`, `parse_edited.go`, `numeric.go`, `text.go`, `doc.go` |

## Design rules

- **No floats.** Values are `big.Int` coefficients with a decimal scale
  ([ADR-001](./decisions/ADR-001-scaled-big-int.md)). There is no float
  constructor.
- **Explicit dialects.** The caller passes a `Ctx` to every operation
  ([ADR-002](./decisions/ADR-002-explicit-dialects.md)). The package never
  writes package-level state after initialisation; the only shared mutable
  data is a power-of-ten table filled once under `sync.Once`.
- **Flags, not errors, for arithmetic.** An operation never fails; it
  returns a `Num` whose flags say what went wrong, and the store reports
  them once. Codecs and parsing return errors wrapping `ErrFormat`.
- **Bounded work.** A scale beyond 4096 is a size error instead of an
  allocation of 10^huge. `ParseNum` is at most 80 characters; the other parsers are linear in their input with caps on digits, repeat counts and picture size. A picture
  has at most 31 digits and a scale within -62..62.
- **Standard library only** ([ADR-004](./decisions/ADR-004-no-third-party-decimal.md)).
