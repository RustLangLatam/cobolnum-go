# EBCDIC code pages

Package `github.com/RustLangLatam/cobolnum-go/ebcdic` converts between EBCDIC
single-byte code pages and UTF-8 for `PIC X` (alphanumeric) data. It has no
dependencies and does not touch the numeric types: use it for the text fields
of a record, next to the [codecs](./codecs.md) that handle the numeric ones.

```go
cp, ok := ebcdic.Lookup(37)          // by CCSID
s, _ := cp.Decode(record[0:20])      // EBCDIC bytes to a UTF-8 string
b, err := cp.Strict().Encode("Ana")  // UTF-8 to EBCDIC bytes
```

## Supported pages

| CCSID | Name | Region | Euro | Source file | Git blob |
|---|---|---|---|---|---|
| 37 | IBM037 | US, Canada | no | `ibm-37_P100-1999.ucm` | `e2f1d294445b` |
| 273 | IBM273 | Germany, Austria | no | `ibm-273_P100-1999.ucm` | `31b66560c417` |
| 277 | IBM277 | Denmark, Norway | no | `ibm-277_P100-1999.ucm` | `8928122c739c` |
| 278 | IBM278 | Finland, Sweden | no | `ibm-278_P100-1999.ucm` | `869802ab97a1` |
| 280 | IBM280 | Italy | no | `ibm-280_P100-1999.ucm` | `5650e4eebb35` |
| 284 | IBM284 | Spain, Latin America | no | `ibm-284_P100-1999.ucm` | `61e814a0694d` |
| 285 | IBM285 | United Kingdom | no | `ibm-285_P100-1999.ucm` | `f9a0631fc6f1` |
| 297 | IBM297 | France | no | `ibm-297_P100-1999.ucm` | `405a1380b1f0` |
| 500 | IBM500 | International | no | `ibm-500_P100-1999.ucm` | `9652df3525f9` |
| 871 | IBM871 | Iceland | no | `ibm-871_P100-1999.ucm` | `45b0e576b2cf` |
| 1047 | IBM1047 | Open Systems, z/OS UNIX | no | `ibm-1047_P100-1995.ucm` | `ac87a3cb2ce4` |
| 1140 | IBM1140 | US, Canada, euro (037) | yes | `ibm-1140_P100-1997.ucm` | `45c0e65335df` |
| 1141 | IBM1141 | Germany, Austria, euro (273) | yes | `ibm-1141_P100-1997.ucm` | `5af386b92e74` |
| 1142 | IBM1142 | Denmark, Norway, euro (277) | yes | `ibm-1142_P100-1997.ucm` | `f42448ef37f4` |
| 1143 | IBM1143 | Finland, Sweden, euro (278) | yes | `ibm-1143_P100-1997.ucm` | `6db7726544ee` |
| 1144 | IBM1144 | Italy, euro (280) | yes | `ibm-1144_P100-1997.ucm` | `3468fce69576` |
| 1145 | IBM1145 | Spain, Latin America, euro (284) | yes | `ibm-1145_P100-1997.ucm` | `7f3f8e9c7bf5` |
| 1146 | IBM1146 | United Kingdom, euro (285) | yes | `ibm-1146_P100-1997.ucm` | `d3b877fb339a` |
| 1147 | IBM1147 | France, euro (297) | yes | `ibm-1147_P100-1997.ucm` | `4722ebb995aa` |
| 1148 | IBM1148 | International, euro (500) | yes | `ibm-1148_P100-1997.ucm` | `8a791c6f705e` |
| 1149 | IBM1149 | Iceland, euro (871) | yes | `ibm-1149_P100-1997.ucm` | `201363f148ac` |
| 65535 | IBM65535 | No conversion (IBM i job CCSID) | no | none (identity) | none |

The Source column names the file in the ICU data repository
(see [ADR-005](./architecture/decisions/ADR-005-ebcdic-table-provenance.md)).
The repository and commit are in the constant `ebcdic.SourceRevision`:
`unicode-org/icu-data` at `6eac2f4d349d9f4a0825103bb41845d8e5ab7add`, directory
`charset/data/ucm`. The Git blob column is the first 12 digits of the file's
Git blob SHA-1 at that commit; the generator checks the full hash.

CCSID 65535 is the IBM i job CCSID that means "no conversion". The page is an
explicit pass-through: `Decode` returns the bytes as a string and `Encode`
returns the bytes of the string, unchanged. The result of `Decode` is then
not necessarily valid UTF-8.

## Behavior

- Every table page maps the 256 byte values to 256 distinct code points, so
  `Decode` never fails, and `Decode` followed by a strict `Encode` returns the
  original bytes. The tests check this for every byte of every page.
- Control bytes map to the C0 and C1 control characters of the ICU table. The
  bytes 0x15 and 0x25 are U+0085 (NEL) and U+000A (LF) in every page here,
  including 1047.
- `Encode` uses the round-trip entries only. The one-way fallbacks in the ICU
  files (fullwidth Latin letters and punctuation, U+0110, and U+203E where a
  page has the macron at that position) are not encoded, so they count as
  unmappable.
- Output sizes: `Encode` writes one byte per character. `Decode` writes 1 to 3
  UTF-8 bytes per input byte (the C1 controls take 2, the euro 3).

## Unmappable characters

The policy belongs to the `CodePage` value. `Lookup` returns a page that
substitutes the EBCDIC SUB byte 0x3F. Invalid UTF-8 follows the same policy,
one substitute per bad byte.

| Call | Effect |
|---|---|
| `cp.Encode(s)` | default: write 0x3F for each unmappable character |
| `cp.Substitute(b).Encode(s)` | write `b` instead (any byte, including 0x00) |
| `cp.Strict().Encode(s)` | return `*UnmappableError` with CCSID, byte offset and character |

## API

| Function | Use |
|---|---|
| `Lookup(ccsid)`, `All()` | find a page, list the pages |
| `Decode`, `Encode` | convert a whole value |
| `AppendDecode`, `AppendEncode` | append to a caller buffer; no allocation when it has room |
| `NewReader(cp, r)` | decode a large EBCDIC stream to UTF-8 |
| `NewWriter(cp, w)` | encode UTF-8 to EBCDIC; keeps a character split across writes; call `Close` at the end |
| `CCSID`, `Name`, `Region`, `Euro`, `PassThrough`, `Source` | describe a page |

A `CodePage` is an immutable value and is safe for concurrent use. The zero
value is not usable and its methods return `ErrInvalidCodePage`. The `Writer`
and the reader returned by `NewReader` are not safe for concurrent use.

## Traps that the tables settle

These are properties of the ICU tables, covered by tests.

- **0x4F and 0x5A.** CCSIDs 37 and 1047 have `|` at 0x4F and `!` at 0x5A.
  CCSID 500 has `!` at 0x4F and `]` at 0x5A, and its `[` is at 0x4A.
- **Brackets.** In 037 the characters `[` `]` `^` `¬` are 0xBA 0xBB 0xB0 0x5F;
  in 1047 they are 0xAD 0xBD 0x5F 0xB0.
- **The euro byte.** In the euro pages 1140, 1141 and 1144 to 1149 the euro
  sign replaces the currency sign `¤` at 0x9F. In 1142 and 1143 (Danish,
  Norwegian, Finnish, Swedish) it replaces the `¤` at 0x5A instead, and 0x9F
  stays `]`. Each euro page differs from its base page (see the table) at that
  one byte only.
- **Line ends.** The ICU tables put LF at 0x25 and NEL at 0x15 for 037, 500
  and 1047 alike. Some z/OS UNIX conversions of 1047 swap the two. That
  variant is not provided; if a file uses it, swap the bytes 0x15 and 0x25
  before `Decode`.
- **Overline and macron.** At the position of the overline in several pages
  ICU decodes U+00AF. CPython's `cp273` decodes U+203E there. This is the
  only disagreement found in the cross-checks below.

## Verification

| Check | Pages | Result |
|---|---|---|
| Round trip of all 256 bytes, one byte at a time and as one buffer | all 21 table pages | pass |
| 256 distinct code points per page, all pages distinct from each other | all 21 | pass |
| Invariant characters (digits, letters, `. < ( + & * ) ; - / , % _ > ? : ' = "` and space) | all 21 | pass |
| `golang.org/x/text/encoding/charmap`, decode and encode, 256 bytes each (`internal/gen`) | 37, 1047, 1140 | identical |
| CPython codecs `cp037`, `cp273`, `cp500`, `cp1140` (`testdata/python_codecs.json`) | 37, 273, 500, 1140 | identical except 273 at 0xBC |
| Euro pages against base pages | 1140 to 1149 | differ only at the euro byte |
| GnuCOBOL EBCDIC tables | none | not compared, see below |

The x/text check lives in its own module (`ebcdic/internal/gen`) so that
`golang.org/x/text` is never a dependency of the library. Run it with
`cd ebcdic/internal/gen && go test ./...`.

Not verified: GnuCOBOL's own tables were not available when this package was
written, and no page was compared against IBM's CDRA tables directly. The
pages 277, 278, 280, 284, 285, 297 and 871 have no independent comparison;
they rest on the ICU files and the structural checks above. Pages 1141 to 1149
(except through 1148's base 500) are checked against their base pages only,
which are themselves ICU data.

## Regenerating the tables

```sh
cd ebcdic && go generate
```

The generator downloads the pinned files, checks each against its pinned Git
blob SHA-1 and rewrites `tables_gen.go`. Changing the pinned commit means
updating the SHA-1 values in `internal/gen/main.go`, then this page and
ADR-005.

## Zoned decimals

The zoned codec in the root package uses `Charset` values `EBCDIC`, `ASCII`
and `ASCIITranslated`. It reads and writes only the digit and sign bytes F0 to
F9, C0 to C9 and D0 to D9, which are the same in every page in this package.
So it needs no code page, and there is nothing to connect.
