# FAQ

## Which Java versions does it need?

Java 17 or later. CI runs Temurin 17 and 21. The module has no runtime
dependency; tests use JUnit 5.

## Why not `BigDecimal` directly?

A `BigDecimal` has no picture. A COBOL store drops high-order digits, raises
a size error, applies ROUNDED modes by name, and the IBM dialects cut
intermediate quotients at a statement-dependent number of decimals. `Num` and
`Dec` hold a `BigInteger` coefficient and a scale, so the digits match the
COBOL program. `Dec.toBigDecimal()` converts when you need to leave the
module.

## Does anything use `float` or `double`?

No value passes through them. COMP-1 and COMP-2 are decoded from their bit
patterns to the exact decimal value.

## Where does Java differ from Go?

| Area | Go | Java |
|---|---|---|
| `Record` | `record.Record` | `CobolRecord`, because `java.lang.Record` exists |
| End of a stream | `io.EOF` | `next()` returns `null` |
| Truncated stream | `io.ErrUnexpectedEOF` | `java.io.EOFException` |
| `Field.Bytes` | aliases the record | `Field.bytes()` returns a copy; write with `setBytes` |
| `CobolRecord.bytes()` | aliases the record | returns the live array |
| Text of `PIC X` in ASCII configs | bytes of UTF-8 | ISO-8859-1: one char per byte; `encode` throws `InvalidDataException` above U+00FF |
| EBCDIC offsets in errors | byte offsets in UTF-8 | UTF-16 indexes |
| Copybook error columns | bytes | chars; the `byte[]` overload decodes ISO-8859-1 |
| `AppendEncode`, `AppendDecode` | present | not ported; Java strings are immutable |
| Zero `CodePage` | `ErrInvalidCodePage` | cannot exist, so no exception |
| Sentinel errors | `errors.Is` | `isCausedBy(type)` on the cause chain |

The golden files fix the numeric behavior. These differences are in the I/O
and text types only.

## Are the types thread-safe?

`Pic`, `Dec`, `Num`, `Ctx`, `CodePage`, `Schema`, `Layout`, `Item`, and every
options type are immutable and safe to share. `CobolRecord`, `Field`, and the
stream readers and writers hold mutable state and are not synchronized.

## How large can a picture be?

31 digits (`Pic.MAX_DIGITS`) in every dialect. Intermediates are limited by
the `Ctx` (30, 31 or 63 digits). Invalid pictures give an invalid `Dec` and a
size error, or throw `InvalidPictureException`, and do not hang: parsing is
linear in the input with caps on digits, repeat counts and picture size.

## How fast is it?

No benchmark is published for the Java module. Nothing in the numeric core
is tuned for speed beyond `BigInteger`, and a store allocates.

## How do I use it from Gradle or Maven?

Through JitPack until the Maven Central release; see the root README.
The artifact is built from the `java/` directory of a GitHub tag.

## Is it affiliated with IBM or GnuCOBOL?

No. It is an independent project.
