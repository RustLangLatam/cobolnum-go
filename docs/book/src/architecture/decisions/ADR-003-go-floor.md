---
id: ADR-003
title: Go 1.17 floor
date: 2026-11-22
status: accepted
relates-to:
  - go.mod
  - .github/workflows/ci.yml
---

# ADR-003: Go 1.17 Floor

## Context

Code migrated from COBOL often lands in organisations that pin older Go
toolchains. The package needs only `math/big`, `errors`, `fmt`, `strings`
and `sync`. The newest things the module uses are:

| Feature | Since | Used in |
|---|---|---|
| `big.Int.CmpAbs` | Go 1.10 | `num.go`, `dec.go` |
| `%w` in `fmt.Errorf` | Go 1.13 | `codec.go`, `packed.go`, `zoned.go` |
| `big.Int.FillBytes` | Go 1.15 | `binary.go`, `float.go` |
| `testing.T.TempDir` | Go 1.15 | `golden_gen_test.go` |
| `os.WriteFile` | Go 1.16 | `golden_gen_test.go` |
| `//go:build` constraint lines | Go 1.17 | `golden_gen_test.go` |

## Decision

`go.mod` declares `go 1.17`. CI tests on Go 1.17 and on the latest stable
release. `go vet ./...` and `go test ./...` were run with Go 1.17.13 and
Go 1.25.0 before the first commit.

## Consequences

- Generics, `min`/`max` builtins, `range` over integers and newer standard
  library packages (`slices`, `maps`, `cmp`) are not used.
- Doc comment links and headings in `doc.go` render on pkg.go.dev; older
  `go doc` binaries show them as plain text.
- The floor moves only in a recorded change.
