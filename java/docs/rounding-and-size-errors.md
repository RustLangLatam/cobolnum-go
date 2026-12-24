# Rounding and size errors

## ROUNDED modes

| COBOL phrase | `Rounding` | 2.5 | -2.5 |
|---|---|---|---|
| (no ROUNDED) | `TRUNCATION` | 2 | -2 |
| `ROUNDED` | `ROUNDED`, an alias of `NEAREST_AWAY_FROM_ZERO` | 3 | -3 |
| `ROUNDED MODE NEAREST-AWAY-FROM-ZERO` | `NEAREST_AWAY_FROM_ZERO` | 3 | -3 |
| `ROUNDED MODE NEAREST-EVEN` | `NEAREST_EVEN` | 2 | -2 |
| `ROUNDED MODE NEAREST-TOWARD-ZERO` | `NEAREST_TOWARD_ZERO` | 2 | -2 |
| `ROUNDED MODE AWAY-FROM-ZERO` | `AWAY_FROM_ZERO` | 3 | -3 |
| `ROUNDED MODE TOWARD-GREATER` | `TOWARD_GREATER` | 3 | -2 |
| `ROUNDED MODE TOWARD-LESSER` | `TOWARD_LESSER` | 2 | -3 |
| `ROUNDED MODE TRUNCATION` | `TRUNCATION` | 2 | -2 |
| `ROUNDED MODE PROHIBITED` | `PROHIBITED` | size error | size error |

The values are stores into `PIC S9`. The `roundedModes` test in
`NumericExamplesTest` asserts the table. Every mode except `PROHIBITED` appears
in the GnuCOBOL golden cases. `PROHIBITED` raises a size error when a non-zero
digit would be dropped.

Rounding happens only at the store. Intermediates are truncated in every
dialect.

## ON SIZE ERROR

```java
Dec receiver = new Pic(3, 0, false).store(Num.of(7), Rounding.TRUNCATION).value();
Num sum = Ctx.GNU_EXTEND.add(Num.of(995), Num.of(10));

StoreResult without = receiver.set(sum, Rounding.TRUNCATION, false);
StoreResult with = receiver.set(sum, Rounding.TRUNCATION, true);
// without: value 5, sizeError true
// with: value 7 (receiver unchanged), sizeError true
```

## Zero divisors never store

A division by zero returns a `Num` with `isDivideByZero()` and `isSizeError()`
true and no value. `Dec.set` returns the receiver unchanged and reports a size
error, with or without ON SIZE ERROR. COBOL leaves the receiver undefined in
this case; this module keeps it. The GnuCOBOL golden file has 40 such cases,
and GnuCOBOL left the receiver unchanged in all of them.

## Invalid results

An invalid result is a programming error, not a data error. It propagates
through every operation and never stores. The sources are:

- an IBM-family `Ctx` used without `stmt`;
- a context with fewer than 1 digit;
- `Ctx.pow` with an irrational result;
- `Ctx.sum`, `mean`, `range` or `median` without arguments;
- `Dec.INVALID`, the `Dec` of a failed store.

`Dec.compareTo` orders an invalid `Dec` before every valid one, and two
invalid values compare equal.

The selection functions in `Intrinsics` (`max`, `min`, `ordMax`, `ordMin`) and
`Ctx.median`, `range` and `sum` combine the failure flags of every argument,
not only the one they pick.
