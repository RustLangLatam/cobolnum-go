# Spec: package ebcdic

The words MUST and SHOULD are used as in RFC 2119.

## Requirement: page lookup

`Lookup(ccsid)` MUST return a usable page for each of 37, 273, 277, 278, 280,
284, 285, 297, 500, 871, 1047, 1140 to 1149 and 65535, and `false` for any
other number. `All()` MUST list those pages in CCSID order, 65535 last.

#### Scenario: known and unknown CCSID

- Given CCSID 1140, `Lookup` returns a page with `Euro()` true.
- Given CCSID 36, 1139, 1150 or 0, `Lookup` returns false.

## Requirement: exact tables

For every table page, byte-to-character mapping MUST be a bijection of the 256
byte values onto 256 distinct code points, taken from the round-trip entries
of the pinned ICU file.

#### Scenario: round trip

- For every page and every byte `b`, `Decode([b])` returns one valid UTF-8
  character `c`, and `Strict().Encode(c)` returns `[b]`.

#### Scenario: known differences

- CCSID 37 has `|` at 0x4F and `!` at 0x5A; CCSID 500 has `!` at 0x4F and `]`
  at 0x5A.
- The euro sign is at 0x9F in 1140, 1141 and 1144 to 1149, and at 0x5A in 1142
  and 1143. Each euro page equals its base page except at that byte.

## Requirement: unmappable characters

`Encode` MUST apply the page's policy to a character with no round-trip
mapping and to each invalid UTF-8 byte. The default MUST write 0x3F.
`Substitute(b)` MUST write `b`. `Strict()` MUST return `*UnmappableError`
carrying the CCSID, the byte offset and the character, and the `Append`
variants MUST then return `dst` unchanged.

#### Scenario: euro in CCSID 37

- `Encode("5€")` returns `F5 3F`; `Strict().Encode("5€")` returns an error at
  offset 1.

## Requirement: pass-through

CCSID 65535 MUST copy bytes unchanged in both directions, including bytes that
are not valid UTF-8.

## Requirement: no allocation

`AppendDecode` and `AppendEncode` MUST NOT allocate when `dst` has capacity
for the output.

## Requirement: streams

`NewReader` MUST return the same bytes as `Decode` over the whole input for
any read sizes. `NewWriter` MUST return the same bytes as `Encode` for any
split of the input, including a split inside a UTF-8 sequence. `Close` MUST
apply the policy to a truncated trailing sequence. Error offsets MUST count
from the start of the stream.

## Requirement: zero dependencies

The package MUST import only the standard library and MUST build with Go 1.17.
