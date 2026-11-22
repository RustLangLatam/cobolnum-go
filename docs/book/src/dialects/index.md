# Dialects

COBOL compilers agree on how a value is stored into a receiving item. They
disagree on how the intermediate results of an expression are kept. A
`Ctx` selects the rule:

| Context | `Dialect` | `Digits` | Needs `Stmt` |
|---|---|---|---|
| `GnuExtend` | `Exact` | 31 | no |
| `GnuCompat` | `Exact` | 30 | no |
| `IBMExtend` | `IBM` | 31 (ARITH(EXTEND)) | yes |
| `IBMCompat` | `IBM` | 30 (ARITH(COMPAT)) | yes |
| `ILE` | `IBMILE` | 30 (default MAXLENGTH) | yes |
| `Ctx{Digits: 31, Dialect: IBMILE}` | `IBMILE` | 31 | yes |
| `Ctx{Digits: 63, Dialect: IBMILE}` | `IBMILE` | 63 | yes |

`Digits` bounds intermediates only. A picture has at most 31 digits in every
dialect (`MaxDigits`).

The predefined contexts are package variables. The package never writes
them. Treat them as constants: reassigning one changes it for the whole
process.

The dialects agree on addition, subtraction and multiplication as long as
the exact result fits the digit limit. They differ on division:

```text
COMPUTE X ROUNDED = A / B * C
  A PIC 9V999 = 0.040, B PIC S99V9 = -27.6, C PIC S9(4)V9(4) = -918.2705
  X PIC S9(7)V99

GnuCOBOL   X = 1.33   (the quotient keeps 31 digits)
IBM        X = 1.29   (the quotient is cut to 4 decimals: -0.0014)
```

This case is golden case 596; `ExampleDmax` and `TestIBMCase596` reproduce
it.

- [GnuCOBOL](./gnucobol.md)
- [IBM Enterprise COBOL](./ibm-enterprise.md)
- [IBM ILE COBOL](./ibm-ile.md)

A `Ctx` needs `Digits` of at least 1. The zero `Ctx{}` is not a dialect: every
result under it is `Invalid`.
