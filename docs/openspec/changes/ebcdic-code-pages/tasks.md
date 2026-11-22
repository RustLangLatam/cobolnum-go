# Tasks: EBCDIC code pages

- [x] Tests first: lookup, round trip of 256 bytes per page, invariant
      characters, known differences, euro pages, policies, stream edge cases,
      allocation check, examples, fuzz (Go 1.18 tag), benchmark.
- [x] Generator `ebcdic/internal/gen` (nested module): pinned ICU commit,
      blob SHA-1 check, 256-entry validation.
- [x] Generate `ebcdic/tables_gen.go` for 21 pages.
- [x] `CodePage`, `Lookup`, `All`, `Decode`, `Encode`, append variants,
      `UnmappableError`.
- [x] `NewReader`, `NewWriter`, `Close`.
- [x] Cross-check with x/text (37, 1047, 1140) in the nested module.
- [x] Cross-check with CPython codecs (37, 273, 500, 1140) from
      `testdata/python_codecs.json`.
- [x] Book page `ebcdic.md`, ADR-005, changelog, minimal SUMMARY and README
      edits.
- [x] Gate: `gofmt -l`, `go vet`, `staticcheck`, `go test -race ./...` on the
      current toolchain and Go 1.17, fuzz run, `mdbook build docs/book`.
- [ ] Compare against GnuCOBOL's EBCDIC tables (not available when written).
- [ ] Compare the national pages 277, 278, 280, 284, 285, 297, 871 with a
      second implementation.
- [ ] Optional: 1047 line-end swap variant, if a user needs it.
