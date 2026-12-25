# Changelog

All notable changes to this module are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module uses
[Semantic Versioning](https://semver.org/).

## [0.2.1] - 2026-12-25

### Changed

- The Java implementation moved to its own repository,
  [cobolnum-java](https://github.com/RustLangLatam/cobolnum-java), with its
  history. This repository is Go only again. The `v0.2.0` tag still holds the
  `java/` directory, and its JitPack artifact stays available.

## [0.2.0] - 2026-12-25

### Fixed

- `numDigits` over-counted by one for values with a bit length past about 13300
  (2^13301, 10^11369 minus 1), because 0.30103 is slightly above log10(2). It now
  corrects the estimate on both sides. Callers are `positions`, the IBM rules and
  the intrinsics, so results near 4000 digits could differ.

### Added

- Java port, in `java/`: the same scope as the Go module, in the packages
  `io.github.rustlanglatam.cobolnum` (numeric types, codecs, intrinsics),
  `.edit`, `.ebcdic`, `.copybook` and `.record`. Java 17 or later, a JPMS
  module, no runtime dependency.
  - JUnit replays every golden file: 740 and 589 arithmetic cases, the
    P-scaling, binary, power, intrinsic, NUMVAL, class and float files, 4668
    edit cases, 575 golden records and the CardDemo copybooks.
  - JaCoCo requires 90 percent line and instruction coverage; Javadoc builds
    with `-Xdoclint:all` and fails on a warning.
  - `jitpack.yml` builds the module from a GitHub tag as
    `com.github.RustLangLatam:cobolnum-go:<tag>`. The Maven Central
    configuration (`-Prelease`) is in `java/pom.xml` and is not used yet.
  - A `java` CI job runs `mvn verify` on Temurin 17 and 21.
  - `README.md` shows Go and Java side by side; `java/docs/` has the concepts,
    dialects, rounding table, a guide from COBOL PIC, the Go to Java names and
    a FAQ.
  - Differences from Go: `CobolRecord` replaces `Record`, readers return `null`
    at the end of a stream, `Field.bytes()` returns a copy, text uses
    ISO-8859-1 in ASCII configurations, and `AppendEncode` and `AppendDecode`
    are not ported. See `java/docs/faq.md`.

## [0.1.0] - 2026-11-22

First public release.

### Fixed

- `copybook`: the children of a table whose count is 0 no longer add bytes to
  the record. `RecordSize`, `MinSize`, `ActualTotal`, `Record.Wrap`,
  `Schema.New` and `SchemaReader` gave a length of 5 instead of 2 for
  `OCCURS 0 TO 3 DEPENDING ON` with a child. 60 GnuCOBOL golden records with a
  count of 0 cover it. The `ebcdic` image of the 25 `nested` golden records
  changed because `Schema.New` now fills FILLER; their ASCII bytes and values are
  unchanged.

### Added

- Pre-release review of `record` and `copybook`:
  - COMP-1 and COMP-2 values over 31 digits are valid. `Validate` no longer
    reports them, `Node.SizeError` is new, and `Field.Num` returns an error for
    which `errors.Is(err, cobolnum.ErrSizeError)` is true.
  - `Record.Get` and every subscript path refuse subscripts below 1.
  - `Schema.New` applies VALUE clauses on FILLER and defaults the rest; a new
    record validates clean.
  - `NewVBWriter` refuses `BlockSize` above `MaxBlockSize` (32767), and the
    reader and writer agree on the 15-bit BDW length.
  - `copybook` refuses OCCURS on level 01 and 77, and `MaxTokens` (1048576)
    bounds memory: an 8 MiB source allocated 1.9 GB and now allocates 56 MB.
  - `Validate` streams and builds no tree; the memory of `Tree` is documented.
  - `NewFixedReader` and `LineOptions.Size` refuse lengths above
    `copybook.MaxRecordSize` from `Next`.
  - Errors keep their sentinels and causes (`ErrReference` with `ErrNotFound`
    or `ErrAmbiguous`, `ErrInvalidData` with `cobolnum.ErrFormat`, `ErrCount`
    through `SchemaReader`).
  - `ApplyReplacing` refuses replacement text that would be read as a comment
    or a directive.
  - `copybook.Options.OmittedMinZero` gives `OCCURS n DEPENDING ON` a minimum of
    0 (default off).
  - `ErrCountChange` is a plain sentinel, the `FieldError` message no longer
    repeats the path, and the readers allocate nothing per record.

- `copybook` package: parses a COBOL copybook or DATA DIVISION record
  description, in fixed or free format, into a layout tree with the offset,
  size and slack bytes of every item. Levels 01 to 49, 66, 77 and 88, REDEFINES,
  OCCURS and OCCURS DEPENDING ON, every USAGE of the numeric codecs, SIGN,
  SYNCHRONIZED (IBM and GnuCOBOL rules, ADR-022), JUSTIFIED, BLANK WHEN ZERO and
  VALUE. `ApplyReplacing` and `ParseReplacing` apply COPY REPLACING on text-words
  (ADR-021). Errors carry a line and a column, and the limits are documented.
  Parse-only corpus of 30 AWS CardDemo copybooks.
- `record` package: decodes and encodes records with a copybook layout. Typed
  value tree, fields by qualified reference with subscripts, level 88
  conditions, REDEFINES views chosen by name, group and elementary MOVE and
  INITIALIZE (on package `edit`), per-field validation under the sign policy, and
  readers and writers for RECFM F, FB, V and VB, line sequential and flat files,
  with framing by OCCURS DEPENDING ON counts. 575 golden records written by
  GnuCOBOL 3.1.2 replay without a compiler.

- `ebcdic` package: exact conversion between EBCDIC single-byte code pages
  (CCSIDs 37, 273, 277, 278, 280, 284, 285, 297, 500, 871, 1047 and the euro
  pages 1140 to 1149) and UTF-8 for `PIC X` data, plus an explicit CCSID 65535
  pass-through. `Decode`, `Encode`, zero-allocation `AppendDecode` and
  `AppendEncode`, a strict or substitute policy for unmappable characters, and
  `NewReader` and `NewWriter` for streams. Tables are generated from the ICU
  mapping files (see ADR-009) and cross-checked with x/text and CPython.
- `edit` package: COBOL MOVE for edited and alphanumeric receivers. `Parse`
  reads numeric-edited, alphanumeric-edited, alphanumeric, alphabetic and
  numeric pictures and rejects invalid ones with `ErrPicture`. `MoveNum` and
  `MoveDec` edit a value (zero suppression, check protection, floating
  insertion, sign editing, BLANK WHEN ZERO, DECIMAL-POINT IS COMMA, CURRENCY
  SIGN), `Deedit` reads it back, `MoveText` and `ToNumeric` move between the
  alphanumeric, alphabetic and numeric categories, with JUSTIFIED RIGHT.
  4668 golden cases from GnuCOBOL 3.1.2, 309 recorded divergences, a fuzz
  test (Go 1.18 and later). Group MOVE is not included.
- `Pic`, `Dec` and `Num`: COBOL fixed-point items and exact intermediates on
  `math/big`.
- `Ctx` with three dialects: `Exact` (GnuCOBOL), `IBM` (Enterprise COBOL for
  z/OS, ARITH(EXTEND) and ARITH(COMPAT)) and `IBMILE` (ILE COBOL for IBM i).
  `Dmax` and `Ctx.Stmt` prepare an IBM-family context per statement.
- All ROUNDED MODE phrases, PROHIBITED, ON SIZE ERROR, sticky size-error,
  zero-divisor and invalid-context flags.
- `Divide` for DIVIDE ... GIVING ... REMAINDER.
- Codecs: COMP-3 (`Packed`, `UnpackPacked`), zoned DISPLAY in EBCDIC, ASCII
  and translated ASCII with every sign placement (`ZonedAs`,
  `UnpackZonedAs`), COMP/BINARY under TRUNC(STD) and TRUNC(BIN)
  (`StoreBinaryAs`), plain text (`ParseNum`, `ParseDec`, `Plain`).
- 740 golden cases produced by GnuCOBOL 3.1.2 and 589 IBM expectations derived
  by an independent Python implementation of the Enterprise COBOL rules.
- P scaling: `ParsePic` reads `9(3)PP`, `PPP999`, `SVPP9` and similar into a
  `Pic` whose `Digits` are the stored digits; `Pic.Picture` writes it back.
- Binary items: `BinaryFormat`, `BinarySize`, `Pic.BinaryBytes`,
  `Pic.StoreBinaryAs`, `Dec.SetBinaryAs`, `Dec.BinaryAs` and `Pic.UnpackBinaryAs` for
  COMP, COMP-4, BINARY and COMP-5, big-endian and little-endian, with the
  GnuCOBOL 1-2-4-8, 2-4-8 and 1--8 width rules, TRUNC(STD) and TRUNC(BIN), and
  wrapped storage on overflow.
- `Ctx.Pow`: COMPUTE `**` with integer and negative exponents and exact
  fractional exponents. An irrational power is `Invalid`.
- Intrinsic functions: `Abs`, `Sign`, `Integer`, `IntegerPart`, `Mod`, `Rem`,
  `Max`, `Min`, `OrdMax`, `OrdMin`, `Ctx.Sum`, `Ctx.Range`, `Ctx.Mean`,
  `Ctx.Median`, `Numval`, `NumvalC`, `TestNumval`, `TestNumvalC`. The
  transcendental and date functions are out of scope.
- COMP-1 and COMP-2: `FloatFormat` (IBM hexadecimal and IEEE 754, short and
  long, both byte orders), `DecodeFloat`, `DecodeFloatRounded` and
  `EncodeFloat`, exact and with no float arithmetic. `ErrSizeError`.
- Class tests: `Pic.ClassifyPackedAs`, `Pic.ClassifyZonedAs`, `Class`, and the
  explicit invalid-sign `SignPolicy` (`SignLenient`, `SignStrict`) also used by
  `Pic.UnpackPackedAs` and `ZonedFormat.Policy`.
- 2,347 more GnuCOBOL 3.1.2 golden cases in nine `testdata/golden_*.jsonl`
  files, with their generator, and book pages, ADR-005 to ADR-008 and Example
  functions for each feature.

### Changed

- `Dec` remembers the byte width and the declared picture of a binary store.
  `Dec.Packed` and every existing result are unchanged.
- Pre-release API decisions (ADR-011), before the first tag: `Pic.StoreBinary`
  is removed (use `StoreBinaryAs`); one `As` suffix for explicit formats and
  policies: `UnpackPackedWith` is `UnpackPackedAs`, `SetBinary` is
  `SetBinaryAs`, `Dec.Binary` is `BinaryAs`, `UnpackBinary` is
  `UnpackBinaryAs`, `ClassifyPacked` is `ClassifyPackedAs`, `ClassifyZoned` is
  `ClassifyZonedAs`; `Ctx.Dmax` is unexported (`Ctx.Stmt` sets it); `OrdMax` and
  `OrdMin` return a `Num`.
- `Dec.Num` of an invalid `Dec` is Invalid, `Dec.Cmp` orders an invalid `Dec`
  before every valid one, and a zero `Ctx` makes every result Invalid. The
  documentation of `Num.Invalid` lists every source.
- Exported constants, `edit.Category.String` and `ebcdic.UnmappableError.Error`
  are documented; the README file table lists every source file and its bounds
  claim is exact.

### Fixed

- `Ctx.Pow`: an exponent near 2^62 overflowed a size check and never returned
  (`4 ** 3000000000000000000.5`); every bound now divides. A base equal to 1 or
  -1 by value (`1.0`, `-1.00`) takes the shortcut instead of a size error
  (golden cases 155 to 164). `int(k)` is exact on 32-bit platforms.
- `Max`, `Min`, `Median`, `OrdMax` and `OrdMin` lose no failure flag of an
  argument they did not select.
- `StoreBinaryAs` rejects an invalid picture; `SetBinaryAs` stores into the
  declared picture of a TRUNC(BIN) receiver.
- A lenient all-blank zoned field is no longer NUMERIC.
- The `ebcdic` reader keeps the capacity of its output buffer.

[0.2.1]: https://github.com/RustLangLatam/cobolnum-go/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/RustLangLatam/cobolnum-go/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/RustLangLatam/cobolnum-go/releases/tag/v0.1.0
