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
  mapping files (see ADR-005) and cross-checked with x/text and CPython.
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
