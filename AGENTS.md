# AGENTS.md - cobolnum-go

Core instructions for AI coding assistants working in this repository.

## Sources Of Truth

1. **GnuCOBOL output** is the oracle for the `Exact` dialect. It lives in
   `testdata/golden.jsonl`, produced by a real GnuCOBOL 3.1.2 run. Never edit
   it by hand and never change an expected value to make a test pass.
2. **IBM manuals** are the source of the `IBM` and `IBMILE` dialects:
   Enterprise COBOL for z/OS 6.4 Programming Guide (SC27-8714-03), Appendix A,
   and ILE COBOL Language Reference (SC09-2539-05), Appendix B. Cite them by
   title, form number and page. Do not copy manual text.
3. Every IBM rule is labelled in a comment: **Documented** (stated by the
   manual) or **Chosen** (left open by the manual, decided here). Keep the
   label and update `docs/book/src/fidelity.md` when a rule changes.
4. `testdata/golden_ibm.jsonl` is derived by `testdata/gen_golden_ibm.py`,
   an independent implementation of the Enterprise rules. A rule change goes
   into both implementations, written separately, and the file is
   regenerated.

## Working Rules

1. Read the owning file and its tests before editing.
2. Values never pass through `float32` or `float64`. No float constructor is
   added.
3. The package never writes package-level state after initialisation (the
   power-of-ten table is filled once under `sync.Once`). A dialect or a limit
   is a `Ctx` value passed by the caller.
4. `Num` and `Dec` are immutable: never mutate a `*big.Int` that a value
   holds or that `pow10` returns.
5. Library code returns flags or errors. No `panic` except `MustNum`. Invalid
   pictures yield an invalid `Dec`.
6. Standard library only. A new dependency needs an ADR.
7. Keep the Go floor in `go.mod` (ADR-003). No standard-library API or
   language feature newer than the floor.
8. Logic gets table-driven tests. A new behaviour visible to callers gets a
   runnable `Example` in `example_test.go` when it helps a reader.
9. Work on a non-`main` branch, open a PR to `main`, and use conventional
   commits. Commits are authored by the repository owner; do not add bot or
   AI attribution footers or files.

## User-Facing Text

- Code, comments, errors and documentation are in English.
- Docs state only what code or tests prove. Say where behaviour is Chosen or
  unverified.
- `docs/book/` is the documentation source; Go doc comments cover each
  exported identifier.

## Validation

```bash
gofmt -l .            # prints nothing
go vet ./...
staticcheck ./...
go test -race ./...
python3 -I testdata/gen_golden_ibm.py testdata/golden.jsonl | diff - testdata/golden_ibm.jsonl
```

Docs changes also build the book: `mdbook build docs/book`.
