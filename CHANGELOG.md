# Changelog

All notable changes to this module are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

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
  (`StoreBinary`), plain text (`ParseNum`, `ParseDec`, `Plain`).
- 740 golden cases produced by GnuCOBOL 3.1.2 and 589 IBM expectations derived
  by an independent Python implementation of the Enterprise COBOL rules.
- P scaling: `ParsePic` reads `9(3)PP`, `PPP999`, `SVPP9` and similar into a
  `Pic` whose `Digits` are the stored digits; `Pic.Picture` writes it back.
- Binary items: `BinaryFormat`, `BinarySize`, `Pic.BinaryBytes`,
  `Pic.StoreBinaryAs`, `Dec.SetBinary`, `Dec.Binary` and `Pic.UnpackBinary` for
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
- Class tests: `Pic.ClassifyPacked`, `Pic.ClassifyZoned`, `Class`, and the
  explicit invalid-sign `SignPolicy` (`SignLenient`, `SignStrict`) also used by
  `Pic.UnpackPackedWith` and `ZonedFormat.Policy`.
- 2,347 more GnuCOBOL 3.1.2 golden cases in nine `testdata/golden_*.jsonl`
  files, with their generator, and book pages, ADR-005 to ADR-008 and Example
  functions for each feature.

### Changed

- `Dec` remembers the byte width of a binary store. `StoreBinary`, `Dec.Packed`
  and every existing result are unchanged.
