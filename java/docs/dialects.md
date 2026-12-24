# Dialects

COBOL compilers agree on how a value is stored into a receiving item. They
differ on how the intermediate results of an expression are kept. A `Ctx`
selects the rule.

| Constant | `Dialect` | Digits | Needs `stmt(dmax)` |
|---|---|---|---|
| `Ctx.GNU_EXTEND` | `EXACT` (GnuCOBOL 3.1.2) | 31 | no |
| `Ctx.GNU_COMPAT` | `EXACT` | 30 | no |
| `Ctx.IBM_EXTEND` | `IBM` (Enterprise COBOL for z/OS 6.4, ARITH(EXTEND)) | 31 | yes |
| `Ctx.IBM_COMPAT` | `IBM` (ARITH(COMPAT)) | 30 | yes |
| `Ctx.ILE` | `IBM_ILE` (ILE COBOL for IBM i, default MAXLENGTH) | 30 | yes |
| `Ctx.of(31, Dialect.IBM_ILE)` | `IBM_ILE` | 31 | yes |
| `Ctx.of(63, Dialect.IBM_ILE)` | `IBM_ILE` | 63 | yes |

Digits bound intermediates only. A picture has at most 31 digits in every
dialect (`Pic.MAX_DIGITS`).

## The dmax rule

The IBM dialects carry a fixed number of decimal places per operation, derived
from the statement. Compute it with `Ctx.dmax` and bind it with `Ctx.stmt`:

```java
Dec a = new Pic(4, 3, false).parseDec("0.040", Rounding.TRUNCATION).value();
Dec b = new Pic(4, 1, true).parseDec("-27.6", Rounding.TRUNCATION).value();
Dec c = new Pic(8, 4, true).parseDec("-918.2705", Rounding.TRUNCATION).value();
Pic x = new Pic(9, 2, true);

// dmax: receivers and every operand except the divisor b.
int dmax = Ctx.dmax(List.of(x), true, a.num(), c.num());
Ctx ibm = Ctx.IBM_EXTEND.stmt(dmax);
Ctx gnu = Ctx.GNU_EXTEND;

Dec ibmX = x.store(ibm.mul(ibm.div(a.num(), b.num()), c.num()), Rounding.ROUNDED).value();
Dec gnuX = x.store(gnu.mul(gnu.div(a.num(), b.num()), c.num()), Rounding.ROUNDED).value();
// dmax is 4, ibmX is 1.29, gnuX is 1.33
```

An IBM-family `Ctx` used without `stmt` makes every result invalid, so the
store reports a size error instead of using a silent dmax of 0. The zero
digit context is invalid in the same way.

## Where the rules are written

- [GnuCOBOL](../../docs/book/src/dialects/gnucobol.md)
- [IBM Enterprise COBOL](../../docs/book/src/dialects/ibm-enterprise.md)
- [IBM ILE COBOL](../../docs/book/src/dialects/ibm-ile.md)
- [Fidelity](../../docs/book/src/fidelity.md): which rules a golden file
  verifies, which an IBM manual documents, and which this module chose.

The IBM cases are checked against `testdata/golden_ibm.jsonl`, derived by an
independent Python implementation, and not against an IBM compiler. The Java
tests replay all 589 cases.

## Constants are shared

`Ctx` constants are immutable, so unlike the Go package variables they cannot
be reassigned by accident.
