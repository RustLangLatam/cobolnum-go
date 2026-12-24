<h1 align="center">cobolnum-go</h1>

<p align="center">
  <strong>COBOL fixed-point decimal arithmetic for Go and Java. The same digits as the original program, never a float.</strong>
</p>

<p align="center">
  <a href="https://github.com/RustLangLatam/cobolnum-go/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/RustLangLatam/cobolnum-go/ci.yml?branch=main&label=build" alt="Build Status" /></a>
  <a href="https://pkg.go.dev/github.com/RustLangLatam/cobolnum-go"><img src="https://pkg.go.dev/badge/github.com/RustLangLatam/cobolnum-go.svg" alt="Go Reference" /></a>
  <a href="https://goreportcard.com/report/github.com/RustLangLatam/cobolnum-go"><img src="https://goreportcard.com/badge/github.com/RustLangLatam/cobolnum-go" alt="Go Report Card" /></a>
  <a href="LICENSE-APACHE"><img src="https://img.shields.io/badge/license-MIT%20OR%20Apache%202.0-blue.svg" alt="License" /></a>
  <a href="docs/book/src/architecture/decisions/ADR-003-go-floor.md"><img src="https://img.shields.io/badge/Go-1.17%2B-00ADD8?logo=go" alt="Go 1.17+" /></a>
  <a href="java/README.md"><img src="https://img.shields.io/badge/Java-17%2B-b07219?logo=openjdk&logoColor=white" alt="Java 17+" /></a>
  <a href="docs/book/src/golden-files.md"><img src="https://img.shields.io/badge/GnuCOBOL%203.1.2-740%2F740-15803d" alt="GnuCOBOL 3.1.2 golden cases: 740 of 740" /></a>
</p>

<p align="center">
  <a href="docs/book/src/introduction.md">Docs</a> ·
  <a href="docs/book/src/getting-started.md">Quick start</a> ·
  <a href="docs/book/src/dialects/index.md">Dialects</a> ·
  <a href="docs/book/src/fidelity.md">Fidelity</a> ·
  <a href="docs/book/src/architecture/overview.md">Architecture</a> ·
  <a href="java/docs/README.md">Java docs</a>
</p>

---

`cobolnum` reproduces COBOL fixed-point decimal arithmetic on `math/big` (Go)
and `BigInteger` (Java): PIC-typed items, exact intermediates, the
intermediate-results rules of GnuCOBOL, IBM Enterprise COBOL and ILE COBOL,
every ROUNDED mode, ON SIZE ERROR, and the COMP-3, zoned and binary storage
formats. The two implementations live in this repository and replay the same
golden files.

> An independent project. It is not affiliated with or endorsed by IBM or by
> the GnuCOBOL project.

## Installation

### Go

```sh
go get github.com/RustLangLatam/cobolnum-go
```

### Java

Java 17 or later. Until the Maven Central release, JitPack builds the `java/`
module from a GitHub tag. Replace `TAG` with a release tag that contains the
`java/` directory.

Maven:

```xml
<repositories>
  <repository>
    <id>jitpack.io</id>
    <url>https://jitpack.io</url>
  </repository>
</repositories>

<dependency>
  <groupId>com.github.RustLangLatam</groupId>
  <artifactId>cobolnum-go</artifactId>
  <version>TAG</version>
</dependency>
```

Gradle:

```groovy
repositories { maven { url 'https://jitpack.io' } }
dependencies { implementation 'com.github.RustLangLatam:cobolnum-go:TAG' }
```

Once released to Maven Central, the coordinates are
`io.github.rustlanglatam:cobolnum` with no extra repository. The module name
is `io.github.rustlanglatam.cobolnum`.

## Quick start

COMPUTE TOTAL ROUNDED = PRICE * QTY, with TOTAL PIC S9(7)V99.

### Go

```go
package main

import (
	"fmt"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

func main() {
	price, _, _ := cobolnum.Pic{Digits: 7, Scale: 3, Signed: true}.ParseDec("19.995", cobolnum.Truncation)
	qty, _, _ := cobolnum.Pic{Digits: 5}.ParseDec("3", cobolnum.Truncation)
	total := cobolnum.Pic{Digits: 9, Scale: 2, Signed: true}.Zero()

	// COMPUTE TOTAL ROUNDED = PRICE * QTY
	total, sizeErr := total.Set(cobolnum.GnuExtend.Mul(price.Num(), qty.Num()), cobolnum.Rounded, false)
	fmt.Println(total.Plain(), sizeErr) // 59.99 false
}
```

### Java

```java
Pic price = new Pic(7, 3, true);
Pic qty = new Pic(5, 0, false);
Dec total = new Pic(9, 2, true).zero();

Dec p = price.parseDec("19.995", Rounding.TRUNCATION).value();
Dec q = qty.parseDec("3", Rounding.TRUNCATION).value();

// COMPUTE TOTAL ROUNDED = PRICE * QTY
StoreResult r = total.set(Ctx.GNU_EXTEND.mul(p.num(), q.num()), Rounding.ROUNDED, false);
// r.value().plain() is "59.99", r.sizeError() is false
```

This snippet is `NumericExamplesTest.computeRounded`.

## Why

Code migrated from COBOL has to give the same digits as the program it
replaces. A general-purpose decimal type is not enough for that:

- **Each COBOL item has a fixed picture.** `PIC S9(7)V99` holds 9 digits with
  2 implied decimals. A store truncates (or rounds, with ROUNDED) to the
  picture's scale and drops high-order digits that do not fit.
- **Intermediates follow compiler rules.** GnuCOBOL keeps a quotient to the
  full digit limit. IBM Enterprise COBOL and ILE COBOL carry a fixed number of
  integer and decimal places per operation, so `A / B * C` can differ in the
  last cents between the two compilers.
- **Failures have COBOL meaning.** A size error leaves the receiver unchanged
  under ON SIZE ERROR and stores the truncated value without it. A zero
  divisor never stores.
- **Data arrives in COBOL formats.** Packed decimal (COMP-3), zoned decimal
  with overpunched signs, and binary items with TRUNC semantics.

This module does those things once, with tests that replay real GnuCOBOL
output. Floats are never used: values are `big.Int` coefficients with a
decimal scale ([ADR-001](docs/book/src/architecture/decisions/ADR-001-scaled-big-int.md));
the Java module uses `BigInteger` coefficients the same way.

## Features

Both languages implement every row. The Java column names the Java type or
call.

| Feature | Go | Java |
|---|---|---|
| PIC items, store with high-order truncation, P scaling | `Pic`, `Dec`, `ParsePic` | `Pic`, `Dec`, `Pic.parse` |
| Exact intermediates, sticky failure flags | `Num` | `Num` |
| Dialect per statement | `Ctx` | `Ctx` |
| Every ROUNDED MODE | `Rounding` | `Rounding` |
| ON SIZE ERROR, zero divisors never store | `Dec.Set` | `Dec.set`, `StoreResult` |
| DIVIDE ... REMAINDER, exact beyond 31 digits | `Divide` | `Pic.divide`, `DivideResult` |
| COMP-3, zoned, COMP, COMP-5, TRUNC(STD) and TRUNC(BIN) | `Packed`, `ZonedAs`, `BinaryAs` | `packed`, `zoned`, `binary` |
| COMP-1 and COMP-2, exact decode | `DecodeFloat` | `FloatFormat.decode` |
| Power, intrinsics, NUMVAL, class tests | `Ctx.Pow`, `Mod`, `Numval` | `Ctx.pow`, `Intrinsics`, `Numval` |
| Edited pictures and category MOVE | `edit` | `edit` |
| EBCDIC code pages | `ebcdic` | `ebcdic` |
| Copybooks, REDEFINES, ODO, SYNCHRONIZED, COPY REPLACING | `copybook` | `copybook` |
| Records, MOVE, INITIALIZE, F, FB, V, VB and line files | `record` | `record` |
| Invalid pictures never crash | invalid `Dec`, error | invalid `Dec`, exception |
| Dependencies | standard library only | JDK only |

- **Three dialects, chosen per statement**, never through global state
  ([ADR-002](docs/book/src/architecture/decisions/ADR-002-explicit-dialects.md)):

  | Context | Dialect | Digit limit | Source |
  |---|---|---|---|
  | Go `GnuExtend`, `GnuCompat`; Java `Ctx.GNU_EXTEND`, `GNU_COMPAT` | `Exact` (GnuCOBOL) | 31, 30 | GnuCOBOL 3.1.2 output |
  | Go `IBMExtend`, `IBMCompat`; Java `Ctx.IBM_EXTEND`, `IBM_COMPAT` | `IBM` (Enterprise COBOL for z/OS) | 31 ARITH(EXTEND), 30 ARITH(COMPAT) | SC27-8714-03, Appendix A |
  | Go `ILE`, `Ctx{Digits: 31 or 63, Dialect: IBMILE}`; Java `Ctx.ILE`, `Ctx.of(31 or 63, Dialect.IBM_ILE)` | `IBMILE` (ILE COBOL for IBM i) | 30 default, 31, 63 | SC09-2539-05, Appendix B |

- **Every ROUNDED MODE**: TRUNCATION (the default), NEAREST-AWAY-FROM-ZERO
  (plain ROUNDED), NEAREST-EVEN, NEAREST-TOWARD-ZERO, AWAY-FROM-ZERO,
  TOWARD-GREATER, TOWARD-LESSER and PROHIBITED. The table is in
  [Rounding and size errors](java/docs/rounding-and-size-errors.md).
- **COBOL failure semantics**: sticky size-error and zero-divisor flags, so
  one check at the store covers a whole COMPUTE. A zero divisor never stores.
  An IBM-family context used without `Stmt` (Java `stmt`) makes every result
  invalid instead of a silent dmax of 0.
- **DIVIDE ... REMAINDER** with the remainder computed exactly, beyond 31
  digits.
- **Codecs**: COMP-3 (packed), USAGE DISPLAY (zoned) in EBCDIC, ASCII and
  translated ASCII with leading, trailing or separate signs, COMP/BINARY
  under TRUNC(STD) and TRUNC(BIN), and plain decimal text.
- **EBCDIC code pages** (`ebcdic` package): exact tables for CCSIDs 37, 273,
  277, 278, 280, 284, 285, 297, 500, 871, 1047 and 1140 to 1149, to and from
  text, for `PIC X` data. See the book page "EBCDIC code pages".
- **Copybooks and records** (`copybook` and `record` packages): parse a
  copybook into a layout with offsets, REDEFINES, OCCURS DEPENDING ON and
  SYNCHRONIZED, then decode, validate, MOVE, INITIALIZE and encode records and read
  and write F, FB, V, VB and line sequential files. See the book pages
  "Copybooks" and "Records".
- **Invalid pictures never panic**: they give an invalid `Dec` and a size
  error or an error. `ParseNum` (and so `Pic.ParseDec`) is bounded to 80
  characters. `Numval`, `ParsePic` and `edit.Parse` accept longer input but
  work in time linear in it, with caps on digits (38), repeat counts (1000)
  and picture size (65536). Only `MustNum`, meant for literals, panics on bad
  text. In Java, `Num.parse` throws `FormatException` on bad text.
- **No third-party code**: Go uses `math/big` with no cgo and no module.
  Java uses `BigInteger` and `BigDecimal` with no runtime dependency.

## Architecture

### Go

```text
 Pic ── ParseDec / Store / Zero ──► Dec ── Num() ──► Num
                                                     │
                       Ctx{Digits, Dialect}.Stmt(Dmax(...))
                                                     │  Add / Sub / Mul / Div
                                                     ▼
                                          Num (exact or IBM-carried,
                                           sticky flags)
                                                     │
                                  Dec.Set / Pic.Store (ROUNDED, ON SIZE ERROR)
                                                     ▼
                                                    Dec ── Packed / ZonedAs / Plain
```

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

### Java

One Java package per Go package. Each has a `package-info.java` with its
purpose, the COBOL concepts it covers, and an example.

| Java package | Go package | Holds |
|---|---|---|
| `io.github.rustlanglatam.cobolnum` | root | `Pic`, `Dec`, `Num`, `Ctx`, codecs, intrinsics |
| `...cobolnum.edit` | `edit` | `Picture`, `EditOptions` |
| `...cobolnum.ebcdic` | `ebcdic` | `CodePage`, `EbcdicReader`, `EbcdicWriter` |
| `...cobolnum.copybook` | `copybook` | `Copybooks`, `Layout`, `Item` |
| `...cobolnum.record` | `record` | `Schema`, `CobolRecord`, `Field`, stream readers and writers |

Every Go identifier and its Java name is in
[Go to Java names](java/docs/names.md).

See [Architecture](docs/book/src/architecture/overview.md) and the
[decision records](docs/book/src/architecture/decisions/index.md).

## Examples

### Go

Runnable examples live in `example_test.go` and appear in `go doc` and on
pkg.go.dev:

| Example | Shows |
|---|---|
| `Example` | COMPUTE with ROUNDED into a signed picture |
| `ExampleRounding` | every ROUNDED MODE on 2.5 and -2.5 |
| `ExampleDec_Set` | a store with and without ON SIZE ERROR |
| `ExampleCtx_Div_zeroDivisor` | a zero divisor never stores |
| `ExampleDmax` | the same COMPUTE under GnuCOBOL (1.33) and IBM (1.29) |
| `ExampleCtx_Stmt` | an IBM-family context without `Stmt` is invalid |
| `ExampleDivide` | DIVIDE ... GIVING ... REMAINDER |
| `ExampleDec_Packed` | a COMP-3 image and its decoding |
| `ExampleDec_ZonedAs` | zoned images in each character set |
| `ExamplePic_UnpackZonedAs` | strict and lenient decoding of leading blanks |
| `ExamplePic_StoreBinaryAs_trunc` | TRUNC(STD) and TRUNC(BIN) on a halfword |
| `ExampleMax_failureFlags` | MAX keeps the failure flags of every argument |
| `ExampleCtx_zero` | the zero `Ctx` is invalid |
| `ExampleDec_Cmp_invalid` | an invalid `Dec` is invalid as a `Num` and sorts first |
| `ExampleCtx_Pow_unitBase` | `-1.00 ** 100001` is -1 |
| `ExampleParseNum` | the accepted text syntax |

```sh
go test -run Example -v .
```

### Java

Runnable examples live in `java/src/test/java/io/github/rustlanglatam/cobolnum/examples`
and run under `mvn verify`. Each snippet in this README and in `java/docs/` is
copied from one of them.

| Class | Shows |
|---|---|
| `NumericExamplesTest` | COMPUTE with ROUNDED, every ROUNDED mode, size errors, dialects, DIVIDE REMAINDER, COMP-3, zoned, binary, floats, intrinsics, class tests |
| `EditEbcdicExamplesTest` | edited pictures, de-editing, code pages, strict and substitute encoding |
| `CopybookRecordExamplesTest` | layouts, COPY REPLACING, fields and subscripts, conditions, REDEFINES views, validation, VB and line files |

```sh
cd java && mvn -B test -Dtest='*ExamplesTest'
```

## Testing

### Go

- **GnuCOBOL golden cases**: `testdata/golden.jsonl` holds 740 statements
  (ADD, SUBTRACT, MULTIPLY, DIVIDE, DIVIDE REMAINDER, COMPUTE, zero divisors,
  COMP-3, zoned and COMP stores) with the DISPLAY output of GnuCOBOL 3.1.2.
  The replay needs no COBOL compiler and must match all 740 byte for byte.
- **IBM expectations**: `testdata/golden_ibm.jsonl` holds 589 expected results
  under the Enterprise COBOL rules, derived by `testdata/gen_golden_ibm.py`,
  an independent Python implementation with exact fractions. It checks the
  Go code against a second reading of the same rules, not against an IBM
  compiler.
- **Hand-derived tables** cite the IBM manual page for each case and label
  it Documented or Chosen (`ibm_test.go`, `ibm_ile_test.go`).
- **Hardening tests**: invalid pictures, bounded scales, exact remainders,
  strict codecs, and a round-trip property over 2000 random pictures.
- **Benchmarks**: `go test -run x -bench . -benchmem`.

```sh
go test -race ./...
```

### Java

The JUnit tests read the same golden files from the repository and must
match them case for case.

| Golden file | Cases | Go test | Java test |
|---|---|---|---|
| `testdata/golden.jsonl` | 740 | `TestGoldenAgainstGnuCOBOL` | `GoldenArithmeticTest` |
| `testdata/golden_ibm.jsonl` | 589 | `TestGoldenIBMMode` | `GoldenArithmeticTest` |
| `edit/testdata/golden_edit.jsonl` | 4668 | `TestGoldenEdit` | `GoldenEditTest` |
| `record/testdata/golden_record.jsonl` | 575 | `TestGoldenRecords` | `GoldenRecordTest` |

The numeric golden files for P scaling, binary, power, intrinsics, NUMVAL,
class tests and floats are replayed by `GoldenNumericTest`. JaCoCo fails the
build below 90 percent line and instruction coverage, and `javadoc` runs with
`-Xdoclint:all` and `failOnWarnings`.

```sh
cd java && mvn -B verify
```

How the golden files were made, and how to regenerate them:
[Golden files](docs/book/src/golden-files.md).

## Compatibility

- Java 17 or later. CI runs Temurin 17 and 21. The module is a JPMS module
  with no runtime dependency.
- Go 1.17 or later ([ADR-003](docs/book/src/architecture/decisions/ADR-003-go-floor.md)).
  CI tests the floor and the latest stable release.
- No cgo; builds with `CGO_ENABLED=0`.
- No third-party dependencies
  ([ADR-004](docs/book/src/architecture/decisions/ADR-004-no-third-party-decimal.md)
  explains why not shopspring/decimal, cockroachdb/apd, govalues/decimal or
  CobGo).
- Which rules are verified against GnuCOBOL, which are documented by IBM,
  and which are choices of this module: [Fidelity](docs/book/src/fidelity.md).

## Documentation

- The Go API: [pkg.go.dev/github.com/RustLangLatam/cobolnum-go](https://pkg.go.dev/github.com/RustLangLatam/cobolnum-go).
- The Java API: `cd java && mvn javadoc:javadoc`, then `target/reports/apidocs`.
- The book: `mdbook serve docs/book`. Dialects, rounding and size errors,
  codecs, the fidelity table, the golden files and the decision records.
- Java: [concepts](java/docs/concepts.md), [dialects](java/docs/dialects.md),
  [rounding and size errors](java/docs/rounding-and-size-errors.md),
  [from COBOL PIC to cobolnum](java/docs/migration-from-pic.md),
  [Go to Java names](java/docs/names.md) and the [FAQ](java/docs/faq.md).

## Contributing

Work happens on branches with pull requests to `main`; see
[CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md).

## License

Licensed under either of [Apache License, Version 2.0](LICENSE-APACHE) or
[MIT license](LICENSE-MIT), at your option.

Third-party material (ICU mapping data, CardDemo test copybooks, GnuCOBOL
golden outputs) is listed in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
