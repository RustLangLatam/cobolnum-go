# Spec: pre-release review

The words MUST and SHOULD are used as in RFC 2119.

## Requirement: exponentiation is bounded

`Ctx.Pow` MUST return a size error or Invalid in bounded time for any exponent,
and MUST NOT overflow a size computation. A base equal to 1 or -1 by value
(`1.00`, `-1.0`) MUST give 1 or -1 by the parity of an integer exponent, and `1`
for a fractional one.

#### Scenario: hostile exponent

- `4 ** 3000000000000000000.5` returns a size error within seconds.
- `1.0 ** 100000` is 1, `-1.00 ** 100001` is -1 (Verified, golden cases 155-164).

## Requirement: sticky flags

`Max`, `Min`, `OrdMax`, `OrdMin`, `Ctx.Median`, `Ctx.Range`, `Ctx.Sum` and
`Ctx.Mean` MUST carry the size-error, divide-by-zero and invalid flags of every
argument. `OrdMax` and `OrdMin` MUST return a `Num`.

## Requirement: invalid values

- `Dec.Num` of an invalid `Dec` MUST be Invalid.
- `Dec.Cmp` MUST order an invalid `Dec` before every valid one and treat two
  invalid ones as equal.
- Every operation under a `Ctx` with `Digits` below 1 MUST be Invalid.
- `Num.Invalid` MUST document every source of an invalid value.

## Requirement: one binary store

- `Pic.StoreBinary` MUST NOT exist. `Pic.StoreBinaryAs` MUST return the invalid
  `Dec{}` and a size error for an invalid picture.
- `Dec.SetBinaryAs` MUST give the result of `StoreBinaryAs` for the receiver's
  declared picture and stored width.

## Requirement: naming

A function taking a `BinaryFormat`, `ZonedFormat` or `SignPolicy` MUST end in
`As`.

## Requirement: zoned blanks

A zoned field of nothing but blanks MUST NOT decode and MUST NOT be NUMERIC,
also with `Lenient`.
