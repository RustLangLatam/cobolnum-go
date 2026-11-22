# Exponentiation

`Ctx.Pow(base, exp)` is COMPUTE `base ** exp`.

| Case | Result | Source |
|---|---|---|
| integer exponent | exact: `base^n`; a negative `n` is `1 / base^|n|` | GnuCOBOL, Verified |
| `0 ** 0` | 1 with the size-error condition raised | GnuCOBOL, Verified |
| `0 ** x`, x non-zero | 0, with no error, even for a negative x | GnuCOBOL, Verified |
| negative base, fractional exponent | size error | GnuCOBOL, Verified |
| positive base, fractional exponent with an exact result | the exact result (`4 ** 0.5` is 2, `100 ** 1.5` is 1000, `16 ** -0.25` is 0.5) | GnuCOBOL, Verified |
| positive base, fractional exponent without an exact result | `Num.Invalid` (size error, never stores) | Chosen |
| result over the context's digits | size error, or truncated low-order digits as for `*` | GnuCOBOL, Verified |

## Fractional exponents

The exponent is a fraction p/q in lowest terms. The base, as a fraction n/d in
lowest terms, has a rational q-th root exactly when n and d are perfect q-th
powers. The test is integer arithmetic. When it holds the result is
`(root(n)/root(d))^p`, divided under the context, so a result that is not a
finite decimal is truncated like any quotient (`9 ** -0.5` is 0.3333...).

When no exact result exists (`2 ** 0.5`), GnuCOBOL 3.1.2 computes an
approximation with multiple-precision floating point and truncates it into the
receiver. This module does not approximate, so it returns `Invalid`. That is a
deliberate difference, recorded in ADR-007. Of the 164 golden cases, 121 have
exact results and match; 42 are irrational or too large, and the test checks
that this module reports Invalid (a failure, never a wrong number) where
GnuCOBOL printed an approximation or a size error; one is `0 ** 0`.

`0 ** 0` raises the size error but GnuCOBOL still stores 1. `Dec.Set` with ON
SIZE ERROR keeps the receiver, so that one case differs in the stored value
and agrees in the condition.

## IBM and ILE contexts

The manuals cited in this repository state the places of `+`, `-`, `*` and `/`
only. For `**` these rules are **Chosen**:

- A positive integer exponent n is n-1 multiplications under the statement's
  context, so each step follows the carried places and the truncation table of
  [IBM Enterprise COBOL](./dialects/ibm-enterprise.md). More than 4096
  multiplications is a size error.
- A negative integer exponent is 1 divided by that power.
- `0 ** negative` is a zero divisor (flagged, never stores), unlike GnuCOBOL.
- A fractional exponent uses the exact path above, then the context.

Exponents are excluded from dmax (Documented, Enterprise p. 794); pass only
non-exponent operands to `Dmax`.

## Guards

An exact power with more than 16384 bits, a scale beyond 4096, or an exponent
beyond 2^40 is a size error without being computed. Every bound divides rather
than multiplies, so a huge exponent such as `4 ** 3000000000000000000.5` returns
a size error at once instead of overflowing the check.

A base equal to 1 or -1 **by value** (`1`, `1.0`, `1.00`, `-1.00`) is computed
from the parity of n for an integer exponent, and `1 ** x` is 1 for a fractional
one, whatever the written scale. GnuCOBOL agrees (golden cases 155 to 164).
