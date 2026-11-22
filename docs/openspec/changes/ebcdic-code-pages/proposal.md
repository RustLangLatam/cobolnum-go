# Proposal: EBCDIC code pages

## Problem

Mainframe files carry alphanumeric (`PIC X`) fields in EBCDIC, and the code
page varies by country and by system. The module converts the numeric
codecs only. A caller that reads a record with this module still needs a
correct, dependency-free way to turn the text fields into UTF-8 and back.

## Change

Add the package `github.com/RustLangLatam/cobolnum-go/ebcdic`:

- A `CodePage` value, looked up by CCSID, for 37, 273, 277, 278, 280, 284,
  285, 297, 500, 871, 1047, 1140 to 1149, plus CCSID 65535 as an explicit
  pass-through.
- `Decode`, `Encode`, `AppendDecode`, `AppendEncode`, with a per-page policy
  for unmappable characters (substitute, default 0x3F, or error).
- `NewReader` and `NewWriter` for large files.
- Tables generated from the ICU mapping files by a generator in a nested
  module, committed as Go source (ADR-009).

## Not in scope

- Multi-byte EBCDIC pages (for example CCSID 930, 939, 1388).
- A line-end swapping variant of 1047.
- Encoding the one-way fallbacks of the ICU files.
- Any change to the root package. The zoned codec needs no hook: it reads
  only the digit and sign bytes, which are equal in every page.

## Risks

- A wrong table byte corrupts text silently. Mitigation: pinned and hashed
  sources, round-trip tests for every byte of every page, two independent
  cross-checks, and a book page that says which pages lack one.

## Verification

See `tasks.md` and the book page `ebcdic.md`.
