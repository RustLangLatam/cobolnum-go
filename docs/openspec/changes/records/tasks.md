# Tasks: copybooks and records

- [x] Tests first for the copybook: offsets, REDEFINES, OCCURS, ODO, 88, 66,
      inheritance, SYNC, formats, errors with positions, limits.
- [x] `copybook` lexer (fixed and free), parser, layout, lookup, ODO functions.
- [x] `ApplyReplacing`, `ParseReplacing` (ADR-021), checked against `cobc` 3.1.2 on
      word boundaries.
- [x] Fuzz tests (Go 1.18 tag): `FuzzParse`, `FuzzReplacing`.
- [x] Public corpus: 30 AWS CardDemo copybooks, source and commit in
      `copybook/testdata/README.md`; sizes checked against `RECLN`.
- [x] `record` schema, fields, references, SetNum, SetText.
- [x] MOVE and INITIALIZE on top of `edit` (merged from main); edited items in a
      record are de-edited on read and edited on write. No hook is left: `edit` is
      wired directly.
- [x] Conditions, trees, REDEFINES views, validation per field.
- [x] Streams: F, FB, V, VB, line sequential, flat, framing by counts.
- [x] Golden generator (build tag `cobc`) and replay: 575 records, 15 copybooks,
      fixed and line sequential files.
- [x] EBCDIC images from this module's encoders, cross-checked with `ebcdic`.
- [x] Fuzz tests: `FuzzRecord`, `FuzzStreams`. Benchmark: 1 million fixed records.
- [x] Book pages `copybook.md` and `records.md`, ADR-020 to ADR-026, Fidelity rows,
      examples, changelog, minimal SUMMARY and README edits.
- [x] Gate: `gofmt -l`, `go vet`, `staticcheck`, `go test -race ./...` on the current
      toolchain and Go 1.17, 20 s of fuzzing per target, `mdbook build docs/book`.
- [x] Pre-release review fixes, test-first: H1 floats over 31 digits, H2 subscript
      below 1, H3 FILLER in `Schema.New`, M1 block size, M2 OCCURS on 01 and 77
      with the fuzz regression, M3 token budget, M4 streaming `Validate` and
      documented `Tree` memory, M5 huge record lengths, M6 sentinels, M7 comment
      text in REPLACING, M8 `OmittedMinZero`, and the LOW items.
- [x] H4: a count of 0 removes the children of a table (`absent`, `ActualTotal`, `RecordSize`); 4 golden cases with count 0.
- [ ] Run IBM Enterprise COBOL on the SYNC, larger REDEFINES and ODO cases, and read
      a real VB file from z/OS, to move the IBM rows to Verified.
- [ ] Spanned records (VS, VBS) and undefined format.
- [ ] COMP-X, COMP-6 and the GnuCOBOL BINARY-CHAR family.
- [ ] OCCURS DEPENDING ON inside a table (variable-length elements).
- [ ] A COPY expander that finds library members, if a caller needs one.
