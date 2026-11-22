# GnuCOBOL

`Dialect: Exact`, contexts `GnuExtend` (31 digits) and `GnuCompat` (30).

## Rules

- Addition, subtraction and multiplication are exact.
- A quotient is computed to at least `Digits` significant digits and
  truncated toward zero, never rounded.
- After each operation the result is limited to `Digits` digit positions.
  Low-order digits beyond the limit are truncated. An integer part longer
  than `Digits` is a size error. Leading zeros after the decimal point count
  as positions.
- Rounding happens only when the result is stored.

## Evidence

All of the above is checked by replaying `testdata/golden.jsonl`: 740
statements compiled and run with GnuCOBOL 3.1.2, whose DISPLAY output the Go
code must reproduce byte for byte (`TestGoldenAgainstGnuCOBOL`). The cases
use `GnuExtend`. The 30-digit limit of `GnuCompat` is covered by
`TestIntermediatePrecision` only.

One divergence is masked in that replay. When the quotient of a
`DIVIDE ... REMAINDER` overflows its receiver, GnuCOBOL still stores a
remainder. `Divide` reports a size error and returns a zero remainder. All
those golden cases have ON SIZE ERROR, and the replay keeps both receivers
unchanged (Chosen). The remainder column of those cases is not compared.

See [Golden files](../golden-files.md) for how the cases were produced.
