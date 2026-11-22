---
id: ADR-021
title: COPY REPLACING works on text-words
date: 2026-11-22
status: accepted
relates-to:
  - copybook/replacing.go
  - copybook/source.go
---

# ADR-021: COPY REPLACING works on text-words

## Context

Copybooks are usually included with `COPY name REPLACING ==:TAG:== BY ==X==`.
A tool that parses them has to apply the phrase the way a compiler does, or
the layout differs from the one the program has. Getting it wrong is silent:
a name changes in the middle of another name, or a replacement is applied
twice.

## Decision

`ApplyReplacing` takes library text and the pairs and returns free-format text.
The caller finds and reads the library member; `Parse` does not expand `COPY`.

1. **Tokens, not substrings.** The text is split into text-words, literals and
   periods. A pair matches a run of whole tokens. `A` never matches in `AB`.
   Measured with `cobc` 3.1.2: `==ID== BY ==QQ==` changes the word `ID` and not
   `ID-X` or `MYID`.
2. **Parentheses and colons are separators in this step.** `PIC 9(:N:)` has the
   tokens `9`, `(`, `:`, `N`, `:` and `)`, so `==:N:== BY ==6==` works inside a
   picture and `==:TAG:== BY ==ORD==` turns `:TAG:-REC` into `ORD-REC`. GnuCOBOL
   3.1.2 does both (Verified: `X(:N:)` and `REC-:T:` were changed). White space is
   remembered, so `9(6)` and `ORD-REC` are written back glued.
3. **Declared order.** At each position the pairs are tried in the order they
   are written, and the first that matches wins.
4. **Single pass.** After a match the scan resumes after the matched text, and
   the replacement text is not scanned again.
5. **Comparison.** Words match without regard to case. Literals match by
   content and prefix, so `'x'` matches `"x"` but not `X'78'`. A period matches
   a period.
6. **LEADING and TRAILING** replace the first or last characters of a word.
   They are an extension: GnuCOBOL 3.1.2 refuses them with a syntax error
   (Verified), and they are documented here from later standards and other
   compilers, not tested against one. Each side must be a single word as it is
   written between spaces (colons and parentheses included, so `==:T:-==` is
   one word); the match is on the whole glued word, which must start at a
   space. An empty replacement removes the characters. A word equal to the From
   text matches.
7. **An empty To text** deletes the matched tokens. An empty From text is an
   error.
8. **Output** is free format. Comments, the sequence area and columns after 72
   are dropped and continuation lines joined. Each token is written on its
   source line, so the line of an error found in the output is the line of
   the source. Columns change when a replacement has another length.
9. **Deterministic.** There is no map iteration and no global state. The
   work is bounded: at most 1024 pairs, and the product of tokens and pairs is
   capped.

## Not decided

- Whether a continued literal that a replacement lengthens beyond column 72
  stays valid in fixed format. The output is free format, which has no limit,
  so the question does not arise here.
- Nested COPY inside a library member. The caller expands them one by one.

## Evidence

Unit tests for each rule, the example `ExampleApplyReplacing`, the fuzz test
`FuzzReplacing` (no panic, deterministic). The rules are from the COBOL
standard and the way IBM and GnuCOBOL document pseudo-text. They were not
compared with the output of a compiler's preprocessor.
