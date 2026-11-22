## Summary

- **Base branch:** `main`
- **What changed and why:** (2 to 5 bullets; the diff shows *what*, you explain *why*)
- **Source of the rule:** (GnuCOBOL output, or the IBM manual by title, form number and page)
- **Fidelity status:** (Documented, Chosen or Verified; update `docs/book/src/fidelity.md`)
- **Scope boundary:** (what this PR explicitly does NOT change)
- **Breaking change?** (`Yes` / `No`; if `Yes`, what callers must change)
- **Linked issue(s):** Use `Closes #` only for issues this PR fully resolves;
  `Related #` otherwise.

## Testing (required)

Paste the tails of the commands you ran, not "all passed".

```sh
gofmt -l .
go vet ./... && staticcheck ./...
go test -race ./...
python3 -I testdata/gen_golden_ibm.py testdata/golden.jsonl | diff - testdata/golden_ibm.jsonl
```

- **Commands run and tail output:**
- **Golden files changed?** (`Yes/No`; if `Yes`, how they were regenerated and why)
- **If any check was skipped, why:**

## Rollback

- **How to revert:** (usually `git revert`; note anything else)
