# Introduction

`cobolnum` is COBOL fixed-point decimal arithmetic for Go, built on
`math/big`. It is meant for code migrated from COBOL: programs whose money
and quantity fields must give the same digits as the COBOL original.

It is an independent project, not affiliated with IBM or with the GnuCOBOL
project.

## What it models

| COBOL | cobolnum |
|---|---|
| `PIC S9(7)V99` | `Pic{Digits: 9, Scale: 2, Signed: true}` |
| a numeric item | `Dec`, a value of a `Pic` |
| an intermediate result | `Num`, exact or carried by the dialect's rules |
| the compiler and its ARITH or MAXLENGTH option | `Ctx` |
| `ADD`, `SUBTRACT`, `MULTIPLY`, `DIVIDE`, `COMPUTE` | `Ctx.Add`, `Sub`, `Mul`, `Div` |
| `DIVIDE ... GIVING ... REMAINDER` | `Divide` |
| `ROUNDED`, `ROUNDED MODE ...` | `Rounding` |
| storing into the receiver, `ON SIZE ERROR` | `Dec.Set`, `Pic.Store` |
| `USAGE COMP-3`, `DISPLAY`, `COMP` | `Packed`, `ZonedAs`, `StoreBinary` |

## What it does not model

There is no exponentiation (`**`), no intrinsic function, no floating-point
item (COMP-1, COMP-2), no numeric-edited picture and no MOVE between
alphanumeric and numeric items. A picture has at most 31 digits
(`MaxDigits`).

## How it is checked

- The GnuCOBOL dialect replays 740 statements run with GnuCOBOL 3.1.2 and
  matches all of them byte for byte.
- The IBM dialects are implemented from the manuals. Each rule is labelled
  Documented or Chosen, and the Enterprise rules are cross-checked against
  an independent Python implementation. They have not been run against an
  IBM compiler.

The [Fidelity](./fidelity.md) page lists every rule with its source and
status.
