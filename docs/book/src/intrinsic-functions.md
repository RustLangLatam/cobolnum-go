# Intrinsic functions

The intrinsic functions that are exact in fixed point are provided. Those
that only select or rearrange values are plain functions; those that do
arithmetic are methods of `Ctx`, so they follow its dialect and digit limit.

| COBOL | Go | Notes |
|---|---|---|
| `ABS` | `Abs` | |
| `SIGN` | `Sign` | -1, 0 or 1 as a `Num` |
| `INTEGER` | `Integer` | greatest integer not above the value: `INTEGER(-0.5)` is -1 |
| `INTEGER-PART` | `IntegerPart` | toward zero |
| `MOD` | `Mod` | `a - b * INTEGER(a / b)`, the sign of `b` |
| `REM` | `Rem` | `a - b * INTEGER-PART(a / b)`, the sign of `a` |
| `MAX`, `MIN` | `Max`, `Min` | the first of equal values |
| `ORD-MAX`, `ORD-MIN` | `OrdMax`, `OrdMin` | 1-based position as a `Num`, the first on ties |
| `SUM` | `Ctx.Sum` | |
| `RANGE` | `Ctx.Range` | `MAX - MIN` |
| `MEAN` | `Ctx.Mean` | `SUM / count`, a division under the context |
| `MEDIAN` | `Ctx.Median` | middle value; even count: mean of the two middle ones |
| `NUMVAL` | `Numval` | |
| `NUMVAL-C` | `NumvalC` | |
| `TEST-NUMVAL` | `TestNumval` | 0 or the position of the first bad character |
| `TEST-NUMVAL-C` | `TestNumvalC` | |

`MOD` and `REM` accept operands with decimals (`MOD(7.5, 2)` is 1.5). A zero
divisor returns a value flagged `DivideByZero`; GnuCOBOL 3.1.2 returns 0.
That difference is **Chosen**, and no golden case has a zero divisor. A
function called without arguments returns an Invalid `Num` (or 0 for the
ordinal functions). The failure flags (size error, zero divisor, invalid) of
every argument travel to the result of `Max`, `Min`, `OrdMax`, `OrdMin`,
`Median`, `Range`, `Sum` and `Mean`, including the arguments that were not
selected. That is why `OrdMax` and `OrdMin` return a `Num` and not an `int`.
Under a zero `Ctx` they are Invalid, like every other operation.

`MEAN(1, 1, 2)` under `Ctx{Digits: 38}` is `1.3333...` with 38 digits, as in
GnuCOBOL; under `GnuExtend` it has 31.

## NUMVAL

`Numval` reads

```
spaces [sign spaces] digits [. digits] spaces
spaces digits [. digits] spaces [sign | CR | DB] spaces
```

with `+` or `-` as the sign. `CR` and `DB` mean negative and are uppercase
only (GnuCOBOL rejects lowercase; Verified). At most 38 digits. The scale of
the result is the number of fraction digits written. An invalid string
returns a zero `Num` and an error wrapping `ErrFormat` that names the same
position `TestNumval` returns: the first character that cannot continue a
valid string, or `len(s)+1` when it ends too soon. An empty string counts as
one space.

`NumvalC(s, currency)` adds one currency string (empty means `$`) before or
after the leading sign, and commas after an integer digit, which are ignored.

Differences from GnuCOBOL 3.1.2, all **Chosen**:

- It accepts a sign between digits: `NUMVAL(" 5.-1")` is -5.1. The standard
  syntax does not allow it, and this module rejects it. The test keeps those
  cases out of the comparison and counts them (15 of the 434).
- `NUMVAL("12CR")` and `NUMVAL("12 DB")`, with no space after, return +12 although
  `TEST-NUMVAL` says they are valid. Here they are -12. The fixture has no such
  string.
- It accepts several currency strings (`$$5`), and its explicit currency
  argument gave results that could not be reproduced, so `NumvalC` with an
  explicit currency is not covered by the oracle.

## Out of scope

These functions are not provided, on purpose.

**Transcendental or irrational results** (they need approximation, not exact
fixed point): `SQRT`, `EXP`, `EXP10`, `LOG`, `LOG10`, `SIN`, `COS`, `TAN`,
`ASIN`, `ACOS`, `ATAN`, `PI`, `E`, `ANNUITY`, `PRESENT-VALUE`,
`STANDARD-DEVIATION`, `VARIANCE`, `RANDOM`.

**Date and time**: `CURRENT-DATE`, `DATE-OF-INTEGER`, `INTEGER-OF-DATE`,
`DAY-OF-INTEGER`, `INTEGER-OF-DAY`, `DATE-TO-YYYYMMDD`, `YEAR-TO-YYYY`,
`WHEN-COMPILED` and the rest. They are calendar logic, not numeric.

**Not numeric**: the character and string functions (`LENGTH`, `UPPER-CASE`,
`TRIM`, `ORD`, `CHAR` and the others).

**Exact but outside this change**: `FACTORIAL`.

## Evidence

`testdata/golden_intrinsic.jsonl`: 392 GnuCOBOL cases over the 14 functions,
28 each, with random arguments, decimals, negatives and ties.
`testdata/golden_numval.jsonl`: 434 strings, run through `NUMVAL`,
`TEST-NUMVAL`, `NUMVAL-C` and `TEST-NUMVAL-C` (155 valid, 264 invalid,
15 with a sign inside the number). 419 match; the 15 are the laxness above.
