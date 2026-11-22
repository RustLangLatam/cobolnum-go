# Tasks: numeric completion

Every task was done test first: the GnuCOBOL generator and replay or the unit
test failed before the code existed.

- [x] 1. P scaling: `ParsePic`, `Pic.Picture`, tests, 160 golden cases
- [x] 2. Binary codecs: `BinaryFormat`, `StoreBinaryAs`, `SetBinaryAs`, `BinaryAs`,
      `UnpackBinaryAs`, `BinaryBytes`; 550 golden cases under five cobc flag sets
- [x] 3. `Ctx.Pow` for the Exact, IBM and ILE contexts; 154 golden cases
- [x] 4. Intrinsic functions and the NUMVAL family; 826 golden cases
- [x] 5. COMP-1 and COMP-2: HFP and IEEE decode and encode; 408 golden cases,
      independent big.Float check, round-trip properties
- [x] 6. Class tests and `SignPolicy`; 249 golden cases
- [x] 7. Book pages: P scaling, binary items, exponentiation, intrinsic
      functions, COMP-1 and COMP-2, class tests
- [x] 8. Fidelity table, golden-file page, introduction, codecs page
- [x] 9. ADR-005 to ADR-008
- [x] 10. Example functions, package documentation, CHANGELOG
- [x] 11. Gate: gofmt, vet, staticcheck, `go test -race ./...`, Go 1.17
      toolchain, `mdbook build docs/book`

## Open

- Run the hexadecimal floating-point, EBCDIC sign policy and IBM `**` rules on
  an IBM compiler and move them from Chosen to Verified.
- Decide whether to approximate irrational powers (ADR-007).
- Add `FACTORIAL` if a caller needs it.
