# Codecs

## Plain text

`ParseNum` reads `[+-]digits[.digits]`: no exponent, no grouping, no
spaces, at most 80 characters (`Pic.ParseDec` shares the limit; the other parsers
are linear in their input with caps on digits and repeat counts). The scale of the result is the number of
fraction digits written. `Pic.ParseDec` parses and stores with the COBOL
store rule. `Dec.Plain` writes the value with exactly `Scale` fraction
digits, for example `-12.30`.

## COMP-3 (packed decimal)

`Dec.Packed` writes `Digits/2 + 1` bytes: two digits per byte, the last
nibble is the sign. An even digit count gets a leading zero nibble.

| Item | Sign nibble written |
|---|---|
| signed, positive or zero | `C` |
| signed, negative | `D` |
| unsigned | `F` |

`PIC S9(5)V99 COMP-3` holding -12345.67 is `12 34 56 7D`.

`Pic.UnpackPacked` checks the length and that every digit nibble is 0-9. A
signed picture accepts the sign nibbles `A`, `C`, `E`, `F` (plus) and `B`,
`D` (minus). An unsigned picture accepts only `F` and `C`, so a negative or
corrupt image is not read as an amount. A non-zero padding nibble is an
error.

## USAGE DISPLAY (zoned decimal)

`Dec.ZonedAs(f)` and `Pic.UnpackZonedAs(b, f)` take a `ZonedFormat`:

| Field | Meaning |
|---|---|
| `Charset` | `EBCDIC`, `ASCII` or `ASCIITranslated` |
| `Sign` | `SignTrailing` (default) or `SignLeading` |
| `Separate` | SIGN IS SEPARATE CHARACTER: one extra `+` or `-` byte |
| `Lenient` | decode leading blanks as zeros |

Overpunched sign digit, per character set:

| Charset | Digits | Positive sign digit | Negative sign digit |
|---|---|---|---|
| `EBCDIC` | `F0`-`F9` | zone `C` (`C0`-`C9`) | zone `D` (`D0`-`D9`) |
| `ASCII` | `30`-`39` | plain digit | `p`-`y` (`0x70` + digit) |
| `ASCIITranslated` | `30`-`39` | `{` for 0, `A`-`I` for 1-9 | `}` for 0, `J`-`R` for 1-9 |

`ASCIITranslated` is the text that EBCDIC overpunch characters become after
a mainframe-to-ASCII file transfer. On decode, EBCDIC also accepts zones `A`,
`E`, `F` (plus) and `B` (minus) on the sign digit. A separate sign is `+` or
`-` in ASCII, and `4E` or `60` in EBCDIC.

Decoding is strict by default: only digits and the one allowed sign form.
With `Lenient`, leading blanks (space, or `40` in EBCDIC) decode as zeros. A
blank anywhere else, including the sign digit, is always an error.

`Dec.Zoned(cs)` and `Pic.UnpackZoned(b, cs)` use the default format: sign
trailing, overpunched, strict.

## COMP and BINARY

`Pic.StoreBinaryAs(n, mode, f)` is the one store into a binary item (the
former `StoreBinary` is gone). `f` is a `BinaryFormat`: `BinaryFormat{Size: 2}`
is a halfword, and the zero value derives the width from the picture:

- `TruncSTD` truncates to the picture's digits, like a DISPLAY item
  (IBM TRUNC(STD)). `PIC 9(4) COMP` storing 12345 gives 2345 and a size
  error.
- `TruncBIN` lets the value use the full binary capacity (IBM TRUNC(BIN)). A
  halfword unsigned item holds up to 65535. The returned `Dec` carries a
  picture widened to the capacity (5 digits for a halfword), so the `Dec`
  invariant holds. A value outside the capacity wraps in two's complement and
  raises the size error.
- TRUNC(OPT) leaves the result undefined above the picture. It is modelled
  as `TruncBIN` (Chosen).

`StoreBinaryAs` stores values. For the bytes, byte order, the width rules and
COMP-5 see [Binary items](./binary.md); for P scaling see
[P scaling](./pscale.md); for COMP-1 and COMP-2 see
[COMP-1 and COMP-2](./floating-point.md); for the class tests and the
sign-nibble policy see [Numeric class tests](./class-tests.md).

## Evidence

The GnuCOBOL golden file checks the COMP-3 image (25 cases), the ASCII
trailing overpunch (30 cases) and stores into COMP items under GnuCOBOL's
default truncation to the picture (21 cases), the rule `TruncSTD` applies. EBCDIC, `ASCIITranslated`, separate and leading signs, lenient
decoding, alternate sign nibbles and `TruncBIN` are covered by unit tests
(`TestPackedIBMImages`, `TestZonedImages`, `TestZonedFormats`,
`TestZonedStrictByDefaultLenientOnRequest`, `TestStoreBinaryAs`) and by a
round-trip property over 2000 random pictures (`TestCodecRoundTripProperty`).
