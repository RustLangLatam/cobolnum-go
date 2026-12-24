# From COBOL PIC to cobolnum

Each row shows a COBOL data item or statement and the Java call that gives
the same bytes or digits. Every call is covered by a test in
`NumericExamplesTest`, `EditEbcdicExamplesTest` or `CopybookRecordExamplesTest`.

## Pictures and storage

| COBOL | Java |
|---|---|
| `PIC S9(7)V99` | `new Pic(9, 2, true)` or `Pic.parse("S9(7)V99")` |
| `PIC 9(3)PP` (P scaling) | `Pic.parse("9(3)PP")`: digits 3, scale -2 |
| `PIC S9(7)V99 COMP-3` image | `dec.packed()`; read with `pic.unpackPacked(bytes)` |
| `PIC S9(3)` DISPLAY, EBCDIC | `dec.zoned(ZonedCharset.EBCDIC)` |
| `PIC S9(3)` DISPLAY, ASCII | `dec.zoned(ZonedCharset.ASCII)` |
| `SIGN LEADING SEPARATE` | `ZonedFormat.of(ZonedCharset.ASCII).withSign(SignPlace.LEADING).withSeparate(true)` |
| `PIC 9(4) COMP`, TRUNC(STD) | `pic.storeBinary(n, mode, BinaryFormat.DEFAULT)` |
| `PIC 9(4) COMP`, TRUNC(BIN) | `BinaryFormat.DEFAULT.withTrunc(TruncMode.BIN)` |
| `PIC 9(4) COMP-5`, little-endian | `BinaryFormat.DEFAULT.withTrunc(TruncMode.BIN).withLittle(true)` |
| `COMP-1`, `COMP-2` | `FloatFormat.IEEE32_BE`, `IEEE64_LE`, `HFP_SHORT`, and the others |

## Statements

| COBOL | Java |
|---|---|
| `COMPUTE T ROUNDED = A * B` | `t.set(Ctx.GNU_EXTEND.mul(a.num(), b.num()), Rounding.ROUNDED, false)` |
| `... ON SIZE ERROR` | pass `true` as the third argument of `set` |
| `ADD`, `SUBTRACT`, `MULTIPLY`, `DIVIDE` | `Ctx.add`, `sub`, `mul`, `div` |
| `DIVIDE A INTO B GIVING Q REMAINDER R` | `qPic.divide(b, a)` returns quotient and remainder |
| `A ** B` | `Ctx.pow(a, b)`; only exact results are valid |
| `FUNCTION MOD`, `REM`, `MAX`, `MEDIAN` | `Intrinsics.mod`, `rem`, `max`; `Ctx.median` |
| `FUNCTION NUMVAL` | `Numval.numval(text)` |
| `IF X IS NUMERIC` | `pic.classifyPacked(bytes, SignPolicy.STRICT).isNumeric()` |

`DIVIDE 7 INTO -100 GIVING Q REMAINDER R` with `Q PIC S99`:

```java
Pic quotientPic = new Pic(2, 0, true);
DivideResult d = quotientPic.divide(Num.of(-100), Num.of(7));
Dec r = quotientPic.store(d.remainder(), Rounding.TRUNCATION).value();
// d.quotient() is -14, r is -2
```

## Edited pictures and MOVE

| COBOL | Java |
|---|---|
| `MOVE AMT TO ED` with `PIC ZZ,ZZ9.99CR` | `Picture.parse("ZZ,ZZ9.99CR", EditOptions.DEFAULT).moveNum(n)` |
| `DECIMAL-POINT IS COMMA` | `EditOptions.DEFAULT.withDecimalPointIsComma(true)` |
| `CURRENCY SIGN IS "#"` | `EditOptions.DEFAULT.withCurrency("#")` |
| `BLANK WHEN ZERO` | `withBlankWhenZero(true)` |
| `JUSTIFIED RIGHT` | `withJustifiedRight(true)` |
| de-edit an edited item | `picture.deedit(text)` |

```java
Picture pic = Picture.parse("ZZ,ZZ9.99CR", EditOptions.DEFAULT);
String a = pic.moveNum(Num.parse("1234.5"));   // " 1,234.50  "
String b = pic.moveNum(Num.parse("-42"));      // "    42.00CR"
```

## Copybooks and records

```java
Layout layout = Copybooks.parse(copybookText, CopybookOptions.DEFAULT);
Schema schema = Schema.of(layout.roots().get(0), RecordConfig.ibm(37));
CobolRecord rec = schema.wrap(bytesFromFile);
String name = rec.field("CUST-NAME").text();
boolean active = rec.cond("ACTIVE");
```

| COBOL | Java |
|---|---|
| `COPY ... REPLACING` | `Copybooks.applyReplacing(src, format, Copybooks.parseReplacing(clause))` |
| qualified name `AMOUNT OF LN (2)` | `rec.field("AMOUNT OF LN (2)")`; subscripts start at 1 |
| level-88 condition | `rec.cond("ACTIVE")` |
| `INITIALIZE G` | `rec.initialize("G", InitOptions.DEFAULT)` |
| `MOVE A TO B` between fields | `b.move(a)`; a group move copies bytes |
| `OCCURS 1 TO 5 DEPENDING ON N` | `schema.newRecord(Map.of("N", 3))`; `schema.wrap` reads the count |
| `RECFM=VB` file | `VBReader` and `VBWriter` with `VBOptions.DEFAULT.withBlocked(true)` |
| `LINE SEQUENTIAL` | `LineReader` and `LineWriter` |
| `RECFM=F` | `FixedReader` and `FixedWriter` |

`RecordConfig.GNU_COBOL` is the GnuCOBOL x86-64 platform. `RecordConfig.ibm(ccsid)`
is IBM storage with an EBCDIC code page and throws `IllegalArgumentException`
for an unsupported CCSID.
