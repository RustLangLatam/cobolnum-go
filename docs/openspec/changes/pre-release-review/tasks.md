# Tasks: pre-release review fixes

- [x] HIGH 1: bound `exactPow` and `powFrac` by division; hostile test with a
      time limit; `int(k)` exact on 32-bit (`GOARCH=386`).
- [x] HIGH 2: +-1 by value shortcut; ten GnuCOBOL golden cases (155-164);
      Fidelity rows.
- [x] MEDIUM 3: `Max`, `Min`, `Median`, `OrdMax`, `OrdMin` keep flags; audit of
      `Sum`, `Range`, `Mean`, `Mod`, `Rem`, `Divide`, `Abs`, `Sign`, `Integer`.
- [x] MEDIUM 4: `Dec.Num` Invalid, `Dec.Cmp` order.
- [x] MEDIUM 5: `Ctx.Dmax` unexported, zero `Ctx` Invalid.
- [x] MEDIUM 6: remove `StoreBinary`; `SetBinaryAs` consistent.
- [x] MEDIUM 7: `As` suffix everywhere; ADR-011.
- [x] MEDIUM 8: `Num.Invalid` lists every source.
- [x] LOW: constant docs, `Category.String`, `UnmappableError.Error`, ebcdic
      reader buffer, blank zoned field, README table and bounds claim.
- [x] Book pages, Example functions, CHANGELOG.
- [x] Gate: `gofmt -l`, `go vet`, `staticcheck`, `go test -race ./...`,
      `GOARCH=386 go test ./...`, Go 1.17, fuzz targets 20 s each,
      `mdbook build docs/book`.
- [ ] Publish v0.1.0.
