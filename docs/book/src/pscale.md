# P scaling

A P in a PICTURE is a scaling position: it moves the decimal point without
being stored. `PIC 9(3)PP` holds three digits and means the stored value times
100. `PIC PPP999` holds three digits and means the stored value divided by
10^6.

## Pictures

`ParsePic` reads a numeric picture string and returns a `Pic`. P positions
become part of `Scale`; `Digits` is the number of stored digits only.

| Picture | `Pic` |
|---|---|
| `9(3)PP` | `Digits: 3, Scale: -2` |
| `S9(3)PP` | `Digits: 3, Scale: -2, Signed: true` |
| `PPP999` | `Digits: 3, Scale: 6` |
| `SVPP9` | `Digits: 1, Scale: 3, Signed: true` |
| `S9(5)V99` | `Digits: 7, Scale: 2, Signed: true` |

A negative `Scale` is trailing P, and a `Scale` above `Digits` is leading P.
Both were already expressible; the module did not need a new field. What was
missing was a way to read the picture, and the tests that pin the storage.

Rules of `ParsePic`:

- An optional `S`, then `9`, `V` and `P`, each with an optional `(n)` repeat
  count of at most 1000.
- The P positions form one run: all leading (before every 9) or all trailing
  (after every 9).
- One `V` at most. A `V` after leading P, or before trailing P, is refused
  because GnuCOBOL refuses both.
- Anything else is an error. `Pic.Validate` still limits `Digits` to 1..31 and
  `Scale` to -62..62.

`Pic.Picture` writes the canonical form back: `S9(3)P(2)`, `VP(3)9(3)`.

## What is stored

Only the non-P digits are stored, in every format:

| Item | Image |
|---|---|
| `9(3)PP`, DISPLAY | 3 bytes |
| `S9(3)PP`, COMP-3 | `Digits/2 + 1` = 2 bytes |
| `9(3)PP`, COMP | 2 bytes (3 digits) |

Storing 4567 into `PIC 9(3)PP` truncates to 4500, so the stored digits are
`045`. Storing 123456 keeps the low three digits: 23400, with a size error.
`PPP999` receiving 0.0004999 with ROUNDED stores 0.000500. `Pic.Store`,
`Dec.Set`, `ParseDec` and `Plain` apply the same rules as for any other scale.

## Evidence

`testdata/golden_pscale.jsonl` has 160 GnuCOBOL 3.1.2 cases with random P
pictures, rounding modes and values: 125 USAGE DISPLAY items (all forms) and
35 COMP items with trailing P. Each case compares the stored bytes and the
value read back through a MOVE to a plain item.

GnuCOBOL 3.1.2 is not the oracle for everything here, and the book says so:

- A COMP-3 item with any P gets wrong bytes (a store of 540619124 into
  `9(4)P(5)` gives zero instead of 5406), and a MOVE out of one corrupts the
  digits. No COMP-3 case is in the fixture.
- A COMP item with a leading P is truncated at 10^Scale instead of 10^Digits,
  so the stored digits are the wrong ones. No such case is in the fixture.
- COMPUTE into a COMP item with a trailing P wraps at the binary width instead
  of truncating the digits, so only cases that fit are in the fixture.
- GnuCOBOL stores a negative sign on a DISPLAY item that truncated to zero (the
  byte `p`). `Dec` has no negative zero; such cases are not in the fixture.

This module follows the plain rule (store only the non-P digits, truncate to
`Digits`) in all of them. The COMP-3 and leading-P COMP images are therefore
**Chosen**, checked by `TestPScalingStore` and not by a compiler.
