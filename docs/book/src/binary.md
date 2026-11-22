# Binary items (COMP, COMP-4, BINARY, COMP-5)

`StoreBinaryAs` stores a value into a binary item, `Dec.BinaryAs` writes its
bytes, and `Pic.UnpackBinaryAs` reads them back. `BinaryFormat` describes the
item.

```go
type BinaryFormat struct {
	Size   int        // bytes, 1 to 8; 0 derives the width from the picture
	Rule   BinarySize // Size1248, Size248 or Size1to8; used when Size is 0
	Trunc  TruncMode  // TruncSTD or TruncBIN
	Little bool       // little-endian; the default is big-endian
}
```

## Width

`Pic.BinaryBytes(rule)` gives the width from the digit count. The rules are
GnuCOBOL's `binary-size` values:

| Digits | `Size1248` (default) | `Size248` (IBM, `-std=ibm`, `-std=mvs`, `-std=rm`) | `Size1to8` (`-std=mf`) |
|---|---|---|---|
| 1-2 | 1 | 2 | 1 |
| 3-4 | 2 | 2 | 2 |
| 5-9 | 4 | 4 | 3 (5-6 signed, 5-7 unsigned) or 4 |
| 10-18 | 8 | 8 | 5, 6, 7 or 8, the smallest width that holds every value |

A picture over 18 digits has no binary width (GnuCOBOL refuses it too).
GnuCOBOL sizes COMP-5 as 1-2-4-8 even when `binary-size` is 2-4-8; pass
`Size1248` for COMP-5 when you model GnuCOBOL.

## Truncation

| Option | Format |
|---|---|
| COMP, COMP-4, BINARY under IBM TRUNC(STD), GnuCOBOL default | `BinaryFormat{}` |
| IBM TRUNC(BIN), TRUNC(OPT) (modelled as BIN), GnuCOBOL `-fnotrunc`, `-std=ibm` | `BinaryFormat{Trunc: TruncBIN}` |
| COMP-5, big-endian machine | `BinaryFormat{Trunc: TruncBIN}` |
| COMP-5, little-endian machine | `BinaryFormat{Trunc: TruncBIN, Little: true}` |

`TruncSTD` truncates to the picture like a DISPLAY item: 12345 into
`PIC 9(4) COMP` gives 2345 and a size error. `TruncBIN` limits the value by
the capacity of the width only. COMP-5 never truncates to the picture.

When the value does not fit the width under `TruncBIN`, the size-error
condition is raised and the stored value wraps in two's complement, as
GnuCOBOL does when the statement has no ON SIZE ERROR phrase: 70000 into a
2-byte unsigned item stores 4464. With ON SIZE ERROR the receiver is kept.
`Dec.SetBinaryAs` does both, like `Dec.Set` does for DISPLAY items. An unsigned
item stores the absolute value.

The `Dec` of a TRUNC(BIN) store carries a picture widened to the binary
capacity (5 digits for an unsigned halfword), so its invariant holds, and it
remembers the width it was stored with and the picture it was declared with.
`StoreBinaryAs` is the only binary store; an invalid picture returns the invalid
`Dec{}` and a size error. `SetBinaryAs` stores into the declared picture at the
width the receiver has, so under TRUNC(STD) a receiver that TRUNC(BIN) widened is
still cut to its declared digits, exactly as `StoreBinaryAs` does.

## Reading bytes

`UnpackBinaryAs(b, f)` needs `len(b)` equal to the width. Under `TruncBIN`
every bit pattern is a value. Under `TruncSTD` a value with more digits than
the picture is an error wrapping `ErrFormat`. That is **Chosen**: for a
halfword holding 12345 in `PIC 9(4) COMP`, GnuCOBOL 3.1.2 shows 2345 in
DISPLAY and 12345 in a MOVE, so there is no single answer to copy.

`Dec.BinaryAs` returns an error wrapping `ErrSizeError` when the value does not
fit the width.

## Evidence

`testdata/golden_binary.jsonl` has 350 store cases and
`testdata/golden_binary_decode.jsonl` has 200 decode cases. They run under five
cobc flag sets (default, `-fnotrunc`, `-std=rm`, `-std=ibm`, `-std=mf`) and
cover COMP, COMP-4, BINARY and COMP-5, signed and unsigned, with and without
ON SIZE ERROR and ROUNDED, with values at the capacity boundaries. All match
byte for byte, including the wrapped values. The IBM sizes (2-4-8) and
TRUNC(BIN) behaviour are the GnuCOBOL `-std=ibm` behaviour, not an IBM
compiler run.
