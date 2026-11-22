# Tasks: edited MOVE

- [x] Probe GnuCOBOL 3.1.2 for picture validity and for the output of the
      editing symbols before writing code.
- [x] Tests first: picture categories and rejections, option validation,
      editing table, de-editing, round trip, category moves, `ToNumeric`,
      concurrency, hostile pictures.
- [x] `Parse` for all five categories, with the validation rules.
- [x] `MoveNum`, `MoveDec`, `Deedit`, `MoveText`, `ToNumeric`.
- [x] Seeded generator behind the `cobc` tag: pictures, EDIT and DEEDIT,
      alphanumeric and numeric category moves, non-digit probes.
- [x] Golden files `golden_edit.jsonl`, `divergence.jsonl`, `rejected.jsonl`,
      `pictures.jsonl`, and replay tests that run without `cobc`.
- [x] Classify every disagreement with GnuCOBOL; document each class.
- [x] `Example` functions in `edit/example_test.go`.
- [x] `FuzzParsePicture` (Go 1.18 tag). A fuzz run found a panic on `.$$`
      (floating string after the point); fixed, regression input kept in
      `testdata/fuzz`.
- [x] Book page `editing.md`, ADR-010, fidelity rows, changelog, minimal
      SUMMARY edits.
- [x] Gate: `gofmt -l`, `go vet`, `staticcheck`, `go test -race ./...` on the
      current toolchain and Go 1.17, `mdbook build docs/book`.
- [ ] Replay the golden cases on an IBM Enterprise COBOL compiler and set the
      IBM rows.
- [ ] Check multi-character CURRENCY SIGN against a compiler that implements it.
- [ ] Check the 23 pictures GnuCOBOL refuses and this package accepts against
      the standard text.
- [ ] Group MOVE and MOVE CORRESPONDING, in the record package.
