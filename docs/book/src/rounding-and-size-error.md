# Rounding and size errors

## Storing a value

`Pic.Store(n, mode)` and `Dec.Set(n, mode, onSizeError)` apply the COBOL
store rule:

1. Re-express the value at the picture's scale, rounding with `mode`.
2. If the result has more digits than the picture, drop the high-order
   digits and raise a size error.
3. An unsigned picture stores the absolute value.

`Set` is the usual entry point. With `onSizeError` true (the statement has
ON SIZE ERROR), a size error returns the receiver unchanged. With it false,
the truncated value is stored. The returned bool is the size-error
condition either way.

```go
recv, _ := cobolnum.Pic{Digits: 3}.Store(cobolnum.FromInt64(7), cobolnum.Truncation)
sum := cobolnum.GnuExtend.Add(cobolnum.FromInt64(995), cobolnum.FromInt64(10)) // 1005
v, se := recv.Set(sum, cobolnum.Truncation, false) // 5, true
v, se = recv.Set(sum, cobolnum.Truncation, true)   // 7, true
```

## ROUNDED modes

| COBOL phrase | `Rounding` | 2.5 | -2.5 |
|---|---|---|---|
| (no ROUNDED) | `Truncation` (zero value) | 2 | -2 |
| `ROUNDED` | `Rounded` = `NearestAwayFromZero` | 3 | -3 |
| `ROUNDED MODE NEAREST-AWAY-FROM-ZERO` | `NearestAwayFromZero` | 3 | -3 |
| `ROUNDED MODE NEAREST-EVEN` | `NearestEven` | 2 | -2 |
| `ROUNDED MODE NEAREST-TOWARD-ZERO` | `NearestTowardZero` | 2 | -2 |
| `ROUNDED MODE AWAY-FROM-ZERO` | `AwayFromZero` | 3 | -3 |
| `ROUNDED MODE TOWARD-GREATER` | `TowardGreater` | 3 | -2 |
| `ROUNDED MODE TOWARD-LESSER` | `TowardLesser` | 2 | -3 |
| `ROUNDED MODE TRUNCATION` | `Truncation` | 2 | -2 |
| `ROUNDED MODE PROHIBITED` | `Prohibited` | size error | size error |

The table is `ExampleRounding`. Every mode except PROHIBITED appears in the
GnuCOBOL golden cases. PROHIBITED is covered by
`TestProhibitedRaisesOnLostDigits` only: it raises a size error when any
non-zero digit would be dropped.

Rounding happens only at the store. Intermediates are truncated in every
dialect.

## Size errors are sticky

An operation that overflows its intermediate limit returns a `Num` with
`SizeError()` true. Every later operation that uses it carries the flag, so
one check at the store covers the whole expression. `Store` and `Set` report
it.

## Zero divisors never store

A division by zero returns a `Num` with `DivideByZero()` and `SizeError()`
true. It has no value. `Set` returns the receiver unchanged and reports a
size error, with or without ON SIZE ERROR. `Store` returns the invalid
`Dec{}`. COBOL leaves the receiver undefined in this case; this module keeps
it. The GnuCOBOL golden file has 40 such cases, half of them without ON SIZE
ERROR, and GnuCOBOL left the receiver unchanged in all of them.

```go
q := cobolnum.GnuExtend.Div(cobolnum.FromInt64(1), cobolnum.FromInt64(0))
expr := cobolnum.GnuExtend.Add(q, cobolnum.FromInt64(1)) // still DivideByZero
got, se := recv.Set(expr, cobolnum.Truncation, false)    // recv unchanged, se true
```

## Invalid contexts

An IBM-family `Ctx` used without `Stmt` returns `Invalid()` results. They
are size errors, are not zero divisors, propagate through every operation of
every dialect, and never store (`TestInvalidPropagatesThroughEveryOperation`).

## DIVIDE ... REMAINDER

`Divide(dividend, divisor, q)` truncates the quotient to `q`'s scale, never
rounding, and computes `remainder = dividend - quotient * divisor` with
unbounded integers, using the signed quotient before an unsigned receiver
drops its sign. A zero divisor or a quotient that does not fit `q` returns a
size error and a zero remainder. Store the remainder with `Pic.Store` into
its own receiver.
