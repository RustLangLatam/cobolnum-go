# Contributing to cobolnum-go

Thanks for your interest. Bug reports with a COBOL statement, its pictures
and the output of a real compiler are the most useful contribution of all.

All PRs target **`main`**; never push to it directly.

1. **Find the source of the rule.** Every behaviour comes from one of three
   places: the output of GnuCOBOL, an IBM manual (cite it by title, form
   number and page, never by copying its text), or a choice of this module.
   Say which in the code comment and in
   [docs/book/src/fidelity.md](docs/book/src/fidelity.md).
2. **Branch.** `feat/*`, `fix/*` or `docs/*` from `main`.
3. **Change, test, document.** Follow [AGENTS.md](AGENTS.md). A change of
   arithmetic needs a test that fails before it: a golden case, a
   hand-derived table row, or both.
4. **Open the PR** with the template filled in and conventional commit titles
   (`feat: …`, `fix: …`, `docs: …`). Add what changed for users to
   `CHANGELOG.md`.

## Checks

```sh
gofmt -l .
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
go test -race ./...
python3 -I testdata/gen_golden_ibm.py testdata/golden.jsonl | diff - testdata/golden_ibm.jsonl
mdbook build docs/book
```

## Reporting a wrong result

Include:

- the compiler and version (GnuCOBOL 3.x, Enterprise COBOL 6.x, ILE COBOL)
  and the relevant options (ARITH, TRUNC, MAXLENGTH);
- the data description of every item (`PIC`, `USAGE`, `SIGN`);
- the statement, the input values, the compiler's result and this module's
  result.

A report backed by a real compiler run can become a golden case. That is the
only way an IBM rule moves from Documented or Chosen to Verified.

## Regenerating the golden files

See [docs/book/src/golden-files.md](docs/book/src/golden-files.md). Do not
edit `testdata/*.jsonl` by hand.
