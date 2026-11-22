# COMP-1 and COMP-2

A COMP-1 item is 4 bytes and a COMP-2 item is 8 bytes. The bytes mean
different things on different platforms, so the caller names the format.

| `FloatFormat` | Layout |
|---|---|
| `HFPShort`, `HFPLong` | IBM hexadecimal floating point: sign bit, 7-bit characteristic (excess 64), 6 or 14 hexadecimal digits of fraction. Value: fraction times 16^(characteristic-64). Big-endian. |
| `IEEE32BE`, `IEEE32LE` | IEEE 754 binary32 |
| `IEEE64BE`, `IEEE64LE` | IEEE 754 binary64 |

Every one of these values is a dyadic fraction (an integer over a power of 2),
so it is exactly a finite decimal. Nothing in the module converts through
`float32` or `float64`: the bytes are read as big integers and the decimal is
built with `math/big` (the value is `m * 2^e`, which is `m * 5^-e / 10^-e`).

## Decoding

```go
n, err := cobolnum.DecodeFloat(raw, cobolnum.HFPShort)
```

`DecodeFloat` returns the exact decimal. If it needs more than `MaxDigits`
(31) digit positions, the returned `Num` still holds the exact value but
carries the size-error flag, and the error wraps `ErrSizeError`; the digits are
never lost silently. Most binary fractions need many digits: 0.00001 as a
binary32 is `0.00000999999974737875163555145263671875`, 38 positions.

`DecodeFloatRounded(raw, f, scale, mode)` decodes and rounds to `scale`
decimals under any `Rounding`. It fails only when the integer part is still
too large, or when the mode is `Prohibited` and a digit would be dropped.

Other cases:

- IEEE infinity and NaN have no decimal value: an error wrapping `ErrFormat`.
- Negative zero decodes as 0.
- IEEE subnormal numbers decode exactly.
- Hexadecimal values need not be normalized; any fraction decodes.
- A wrong length or an unknown format is an error wrapping `ErrFormat`.

## Encoding

```go
raw, err := cobolnum.EncodeFloat(n, cobolnum.IEEE64LE, cobolnum.NearestEven)
```

Most decimals are not dyadic, so the `Rounding` is explicit. `NearestEven` is
the IEEE default. `Truncation` (toward zero) is what hexadecimal hardware and
GnuCOBOL's decimal-to-double conversion do. `Prohibited` fails with an error
wrapping `ErrSizeError` unless the value is exactly representable. A value
outside the format's range is also `ErrSizeError`; no infinity is written. A
value too small for a normal IEEE number becomes a subnormal, or zero with
the sign kept.

For hexadecimal output the value is normalized (first fraction digit not
zero), and a characteristic outside 0..127 is `ErrSizeError`.

## Evidence

- **Decode, GnuCOBOL**: `testdata/golden_float_decode.jsonl`, 200 random
  COMP-1 and COMP-2 bit patterns, read by GnuCOBOL 3.1.2 and truncated to 16
  decimals. All match, so GnuCOBOL's float-to-decimal conversion is exact.
- **Decode, independent**: `TestIEEEDecodeMatchesBigFloat` compares 2000 random
  binary32 and binary64 values with the exact expansion that `math/big`
  produces from the standard library's own bit conversion (test code only; the
  library has no float path).
- **Encode, GnuCOBOL**: `testdata/golden_float.jsonl`, 208 decimals stored in
  COMP-1 and COMP-2. GnuCOBOL converts a decimal to a double with truncation
  toward zero and a COMP-1 item takes that double through a cast to float
  (nearest even). `TestGoldenFloatEncode` composes `EncodeFloat` the same two
  ways and matches all 208, so `Truncation` and `NearestEven` are verified for
  IEEE.
- **Hexadecimal**: **Chosen**. The layout above is the standard IBM format, but
  no page of the manuals cited in this repository states it, and GnuCOBOL
  3.1.2 has no hexadecimal float, so no compiler checked it. Checked
  by vectors (`41100000` is 1, `C276A000` is -118.625, `40800000` is 0.5,
  the `4019999999999999` long value) and by a 2000-case round trip
  (`TestHFPRoundTripProperty`) that decodes and re-encodes random normalized
  values with `Prohibited`.

The choice of explicit formats is [ADR-005](./architecture/decisions/ADR-005-explicit-float-formats.md).
