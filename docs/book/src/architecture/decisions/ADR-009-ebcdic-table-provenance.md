---
id: ADR-009
title: EBCDIC table provenance and zero dependencies
date: 2026-11-22
status: accepted
relates-to:
  - ebcdic/tables_gen.go
  - ebcdic/internal/gen/main.go
---

# ADR-009: EBCDIC Table Provenance and Zero Dependencies

## Context

The `ebcdic` package needs exact 256-byte tables for 21 code pages. A wrong
byte in a table corrupts text without any error, and the pages differ in only
a few bytes, so a table copied from a neighbouring page looks right.
[AGENTS.md](https://github.com/RustLangLatam/cobolnum-go/blob/main/AGENTS.md)
also requires the standard library only.

## Options considered

**Write the tables by hand.** Rejected. The pages share most bytes and differ
in the places that matter (0x4A, 0x4F, 0x5A, 0x5F, 0xB0, 0xBA to 0xBD, the
euro byte). Hand edits cannot be told from errors.

**Depend on golang.org/x/text.** It has only CCSIDs 37, 1047 and 1140 and
would add a module to a library that has none.

**Generate from the ICU mapping files.** The files
`ibm-<ccsid>_P100-*.ucm` in `unicode-org/icu-data` cover all 21 pages. Each
has exactly 256 round-trip entries, which the generator checks. Their data
licence is the Unicode License V3.

## Decision

1. Generate `ebcdic/tables_gen.go` from the ICU UCM files with
   `ebcdic/internal/gen`. The commit is pinned and the generator verifies the
   Git blob SHA-1 of every file, so upstream changes cannot alter the tables
   silently. The file header, `ebcdic.SourceRevision` and `CodePage.Source`
   record the commit, file name and blob.
2. Commit the generated Go source. The library imports only the standard
   library; building or testing it needs no network.
3. Keep the generator and its cross-check in a nested module with its own
   `go.mod`. It is outside `./...` of the root module, so `golang.org/x/text`
   (used to cross-check 37, 1047 and 1140) is not a dependency of the library.
4. Use round-trip entries only. The one-way fallbacks in the ICU files are not
   encoded, so `Encode` never accepts a character that `Decode` cannot return.
5. Cross-check with two other implementations: x/text (live, in the nested
   module) and CPython codecs (recorded in `ebcdic/testdata/python_codecs.json`,
   compared by an ordinary test).

## Consequences

- Tables are data, reproducible with `go generate`, and reviewable by diffing
  the generated file.
- Pages without a second implementation (most of the national pages) rest on
  ICU plus structural tests. This is stated in the book page.
- ICU choices carry over: U+00AF at the overline position, and the line-end
  bytes 0x15 and 0x25 as NEL and LF. A page variant that swaps them is not
  provided.
- The Go 1.17 floor holds: the code avoids `utf8.AppendRune` and generics, and
  the fuzz test is behind a `go1.18` build tag.
