# cobolnum for Java: documentation

The Java module has the same scope and the same rules as the Go module. The
GnuCOBOL golden files in `testdata/` are replayed by the JUnit tests, so a
result that differs between the two languages is a bug.

| Page | Holds |
|---|---|
| [Concepts](concepts.md) | `Pic`, `Dec`, `Num`, `Ctx`, and how a store works |
| [Dialects](dialects.md) | GnuCOBOL, IBM Enterprise COBOL and ILE COBOL contexts |
| [Rounding and size errors](rounding-and-size-errors.md) | The ROUNDED modes table, ON SIZE ERROR, zero divisors |
| [From COBOL PIC to cobolnum](migration-from-pic.md) | A COBOL item and the Java call that matches it |
| [Go to Java names](names.md) | Every Go identifier and its Java name |
| [FAQ](faq.md) | Limits, divergences from Go, and known costs |

The rules themselves (dialect arithmetic, codecs, fidelity table, golden
files) are written once, in the [Go book](../../docs/book/src/introduction.md).
These pages cover what differs in Java.

Runnable examples are in `src/test/java/io/github/rustlanglatam/cobolnum/examples`.
The code in the README and in these pages is copied from them and runs in
`mvn verify`.
