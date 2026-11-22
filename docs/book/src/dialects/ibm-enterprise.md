# IBM Enterprise COBOL

`Dialect: IBM`, contexts `IBMExtend` (ARITH(EXTEND), 31 digits) and
`IBMCompat` (ARITH(COMPAT), 30 digits).

Source: *Enterprise COBOL for z/OS 6.4 Programming Guide*, SC27-8714-03,
Appendix A, "Intermediate results and arithmetic precision", pp. 793-797.
This module is not affiliated with IBM, and these rules have not been run
against an IBM compiler.

## Per statement: dmax and Stmt

Each statement has a dmax: the largest number of decimal places among the
receiving fields and every operand except divisors and exponents
(Documented, p. 794). `Dmax` computes it from the receivers and the
operands you pass, so pass only the operands that are not divisors.

```go
dmax := cobolnum.Dmax([]cobolnum.Pic{x}, rounded, a.Num(), c.Num()) // b is a divisor
ctx := cobolnum.IBMExtend.Stmt(dmax)
```

An IBM-family context that did not go through `Stmt` makes every result
`Invalid`. An invalid result is a size error and never stores. `Stmt` is the only way to set the
statement's dmax: the field is not exported, so a context literal cannot carry
one. This guards against a silent dmax of 0 (Chosen).

With ROUNDED, `Dmax` counts one extra decimal place per receiver (Chosen).
The manual says one more place "might be carried for accuracy". Without it a
ROUNDED division could never round up: 2/3 into `PIC 9V99` would carry 0.66
and store 0.66 (`TestIBMRoundedGuardDigit`). Pass `rounded=false` for the
variant without the guard digit.

## Per operation: integer and decimal places

Each operation produces a result with i integer and d decimal places
(Documented, p. 795). For division, op1 is the divisor and op2 the dividend.

| Operation | i | d |
|---|---|---|
| `+`, `-` | max(i1, i2) + 1 | max(d1, d2) |
| `*` | i1 + i2 | d1 + d2 |
| `/` | i2 + d1 | max(d2 - d1, dmax) |

When i + d exceeds the digit limit, the places actually carried are reduced
(Documented, pp. 795-796):

| Condition | Integer places | Decimal places |
|---|---|---|
| d <= dmax | limit - d | d |
| d > dmax and i + dmax <= limit | i | limit - i |
| d > dmax and i + dmax > limit | limit - dmax | dmax |

The value is truncated toward zero to the carried decimals, never rounded
(Documented, p. 797). An integer part that no longer fits the carried
integer places is a size error.

A literal counts as if it had a picture of its digits as written: `"0.040"`
has 1 integer and 3 decimal places (Chosen; the manual sets no other rule).

## What differs from GnuCOBOL

A quotient keeps only max(d2 - d1, dmax) decimals. When a later operation
uses it, or when a directed ROUNDED mode looks at the digits beyond the
receiver, the result can differ from GnuCOBOL. Over the 589 arithmetic cases
of the golden file, the IBM expectation differs from the GnuCOBOL output in
10: six COMPUTE statements of the form `A / B * C` or `A / B + C / D`, and
four DIVIDE statements with ROUNDED MODE TOWARD-GREATER, TOWARD-LESSER or
NEAREST-TOWARD-ZERO (cases 384, 410, 495, 621). The four DIVIDE cases depend
on the Chosen guard digit and are not verified against an IBM compiler.

## Evidence

- `TestIBMPlacesPerOperation`, `TestIBMTruncationTable`,
  `TestIBMInnerQuotientIsTruncatedTowardZero`, `TestIBMDmaxExcludesDivisors`,
  `TestIBMLimitTruncatesLowOrder`, `TestIBMCase596`: hand-derived cases, each
  citing its page.
- `TestGoldenIBMMode`: every arithmetic golden case under `IBMExtend` must
  equal `testdata/golden_ibm.jsonl`. That file comes from
  `testdata/gen_golden_ibm.py`, a separate implementation of the same rules.
  A coding error in either shows up as a mismatch. A misreading of the
  manual would be shared by both.
- `IBMCompat` (30 digits) is covered by unit tests only
  (`TestIBMTruncationTable`, `TestDivisionIntegerPlacesPerBook`). The IBM
  golden file uses ARITH(EXTEND).
