# Go to Java names

Every exported Go identifier has one Java name. The rule behind the table:
types and constants keep the Go name or its spelled-out form; methods are
lower camel case; `Is`-style booleans read as claims (`isSizeError`);
a Go `(value, error)` return becomes a result record or an exception.

## Root package `io.github.rustlanglatam.cobolnum`

| Go | Java |
|---|---|
| `Pic{Digits, Scale, Signed}` | `Pic(digits, scale, signed)` record |
| `ParsePic(s)` | `Pic.parse(s)` |
| `Pic.Store(n, mode)` | `Pic.store(n, mode)`, returns `StoreResult` |
| `Pic.ParseDec(s, mode)` | `Pic.parseDec(s, mode)`, returns `StoreResult` |
| `Pic.Zero()` | `Pic.zero()` |
| `Pic.Picture()` | `Pic.picture()` |
| `Pic.BinaryBytes(rule)` | `Pic.binaryBytes(rule)` |
| `Pic.UnpackPacked`, `UnpackPackedAs` | `Pic.unpackPacked(bytes)`, `unpackPacked(bytes, policy)` |
| `Pic.UnpackZoned`, `UnpackZonedAs` | `Pic.unpackZoned(bytes, charset)`, `unpackZoned(bytes, format)` |
| `Pic.StoreBinaryAs`, `UnpackBinaryAs` | `Pic.storeBinary`, `Pic.unpackBinary` |
| `Pic.ClassifyPackedAs`, `ClassifyZonedAs` | `Pic.classifyPacked`, `Pic.classifyZoned` |
| `Divide(a, b, q)` | `Pic.divide(a, b)`, returns `DivideResult` |
| `MaxDigits` | `Pic.MAX_DIGITS` |
| `Dec` | `Dec` |
| `Dec{}` (zero value) | `Dec.INVALID` |
| `Dec.Set(n, mode, onSizeError)` | `Dec.set(n, mode, onSizeError)`, returns `StoreResult` |
| `Dec.SetBinaryAs` | `Dec.setBinary` |
| `Dec.Num()`, `Dec.Pic()` | `Dec.num()`, `Dec.pic()` |
| `Dec.Plain()` | `Dec.plain()` |
| `Dec.Cmp(o)` | `Dec.compareTo(o)` |
| `Dec.Valid()` | `Dec.isValid()` |
| `Dec.Packed()`, `Zoned`, `ZonedAs`, `BinaryAs` | `Dec.packed()`, `zoned(charset)`, `zoned(format)`, `binary(format)`; Go returns nil for an invalid `Dec`, Java throws `FormatException` and never returns null |
| `Num` | `Num` |
| `MustNum(s)`, `ParseNum(s)` | `Num.parse(s)`, which throws `FormatException` |
| `FromInt64(v)` | `Num.of(long)` |
| `Num.SizeError()`, `DivideByZero()`, `Invalid()` | `isSizeError()`, `isDivideByZero()`, `isInvalid()` |
| `Num.Sign()`, `Neg()`, `Cmp()` | `signum()`, `negate()`, `compareTo()` |
| `Ctx`, `GnuExtend`, `GnuCompat` | `Ctx`, `Ctx.GNU_EXTEND`, `Ctx.GNU_COMPAT` |
| `IBMExtend`, `IBMCompat`, `ILE` | `Ctx.IBM_EXTEND`, `Ctx.IBM_COMPAT`, `Ctx.ILE` |
| `Ctx{Digits, Dialect}` | `Ctx.of(digits, dialect)` |
| `Ctx.Stmt(dmax)`, `Dmax(...)` | `Ctx.stmt(dmax)`, `Ctx.dmax(...)` |
| `Ctx.Add`, `Sub`, `Mul`, `Div`, `Pow` | `add`, `sub`, `mul`, `div`, `pow` |
| `Ctx.Sum`, `Mean`, `Range`, `Median` | `sum`, `mean`, `range`, `median` |
| `Dialect` (`Exact`, `IBM`, `IBMILE`) | `Dialect` (`EXACT`, `IBM`, `IBM_ILE`) |
| `Rounding` (`Truncation`, `Rounded`, ...) | `Rounding` (`TRUNCATION`, `ROUNDED`, ...) |
| `Abs`, `Sign`, `Integer`, `IntegerPart`, `Mod`, `Rem` | `Intrinsics.abs`, `sign`, `integer`, `integerPart`, `mod`, `rem` |
| `Max`, `Min`, `OrdMax`, `OrdMin` | `Intrinsics.max`, `min`, `ordMax`, `ordMin` |
| `Numval`, `NumvalC` | `Numval.numval`, `Numval.numvalC` |
| `TestNumval`, `TestNumvalC` | `Numval.test`, `Numval.testC` |
| `FloatFormat` (`HFPShort`, `IEEE32BE`, ...) | `FloatFormat` (`HFP_SHORT`, `IEEE32_BE`, ...) |
| `DecodeFloat`, `DecodeFloatRounded`, `EncodeFloat` | `FloatFormat.decode`, `decodeRounded`, `encode` |
| `Class` (`ClassNotNumeric`, ...) | `NumericClass` (`NOT_NUMERIC`, ...) |
| `SignPolicy` (`SignLenient`, `SignStrict`) | `SignPolicy` (`LENIENT`, `STRICT`) |
| `SignPlace` | `SignPlace` (`TRAILING`, `LEADING`) |
| `Charset` (`EBCDIC`, `ASCII`, `ASCIITranslated`) | `ZonedCharset` (`EBCDIC`, `ASCII`, `ASCII_TRANSLATED`) |
| `ZonedFormat{...}` | `ZonedFormat.of(charset).withSign(...)` |
| `BinaryFormat{...}` | `BinaryFormat.DEFAULT.withTrunc(...)` |
| `BinarySize`, `TruncMode` (`TruncSTD`, `TruncBIN`) | `BinarySize`, `TruncMode` (`STD`, `BIN`) |
| `ErrFormat` | `FormatException` |
| `ErrSizeError` | `SizeException` |
| an invalid `Pic` giving an invalid `Dec` | `Pic.validate()` throws `InvalidPictureException` |

## `edit`

| Go | Java |
|---|---|
| `edit.Parse(pic, opt)` | `Picture.parse(pic, options)` |
| `edit.Options` | `EditOptions`, with `DEFAULT` and `with*` methods |
| `Picture.MoveNum`, `MoveDec`, `MoveText` | `moveNum`, `moveDec`, `moveText` |
| `Picture.Deedit` | `Picture.deedit` |
| `edit.ToNumeric` | `Picture.toNumeric` |
| `Category` | `Category` |
| `ErrPicture`, `ErrSource` | `PictureException`, `InvalidSourceException` |

## `ebcdic`

| Go | Java |
|---|---|
| `Lookup(ccsid)` | `CodePage.lookup(ccsid)`, returns `Optional` |
| `All()` | `CodePage.all()` |
| `CodePage.Decode`, `Encode` | `decode(byte[])`, `encode(String)` |
| `CodePage.Strict`, `Substitute` | `strict()`, `substitute(byte)` |
| `CodePage.Euro()`, `PassThrough()` | `isEuro()`, `isPassThrough()` |
| `NewReader`, `NewWriter` | `new EbcdicReader(page, in)`, `new EbcdicWriter(page, out)` |
| `UnmappableError` | `UnmappableException` |
| `DefaultSub`, `PassThroughCCSID`, `SourceRevision` | `CodePage.DEFAULT_SUB`, `PASS_THROUGH_CCSID`, `SOURCE_REVISION` |
| `AppendDecode`, `AppendEncode`, `ErrInvalidCodePage` | not ported |

## `copybook`

| Go | Java |
|---|---|
| `Parse`, `ParseString` | `Copybooks.parse(byte[] or String, options)` |
| `ApplyReplacing`, `ParseReplacing` | `Copybooks.applyReplacing`, `Copybooks.parseReplacing` |
| `Options` | `CopybookOptions` |
| `Error` | `CopybookSyntaxException` |
| `ErrNotFound`, `ErrAmbiguous`, `ErrCount` | `NotFoundException`, `AmbiguousException`, `CountException` |
| `Counts` (func type) | `Counts` (functional interface, `count(Item)`) |
| `Item.Lookup`, `Walk`, `RecordSize` | `lookup`, `walk`, `recordSize` |
| `Item.Offset`, `Size` fields | `offset()`, `size()` |
| `Format`, `Dialect`, `Kind`, `Usage`, `LitKind`, `Match` | same names, constants in upper snake case |

## `record`

| Go | Java |
|---|---|
| `Record` | `CobolRecord` |
| `Config`, `GnuCOBOL()`, `IBM(ccsid)` | `RecordConfig`, `RecordConfig.GNU_COBOL`, `RecordConfig.ibm(ccsid)` |
| `NewSchema`, `SchemaFor` | `Schema.of`, `Schema.forLayout` |
| `Schema.New`, `Wrap` | `Schema.newRecord`, `Schema.wrap` |
| `Record.Field`, `Get`, `Cond`, `Tree`, `Validate` | `field`, `get`, `cond`, `tree`, `validate` |
| `Field.SetNum`, `SetString`, `SetText`, `SetBytes` | `setNum`, `setString`, `setText`, `setBytes` |
| `Reader`, `Writer` interfaces | `RecordReader`, `RecordWriter` |
| `NewFixedReader`, `NewVBReader`, `NewLineReader`, `NewSchemaReader` | constructors of `FixedReader`, `VBReader`, `LineReader`, `SchemaReader` |
| `NumberValue`, `TextValue` | `Value.number`, `Value.text` |
| `MaxVBRecord` | `VBWriter.MAX_RECORD` |
| `ErrLength`, `ErrReference`, `ErrItemCategory` | `RecordLengthException`, `ReferenceException`, `ItemCategoryException` |
| `ErrInvalidData`, `ErrCountChange`, `ErrFraming` | `InvalidDataException`, `CountChangeException`, `FramingException` |
