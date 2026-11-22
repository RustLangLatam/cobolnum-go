# Numeric class tests

`IS NUMERIC`, `IS POSITIVE`, `IS NEGATIVE` and `IS ZERO` over the stored bytes
of packed and zoned items.

```go
c := pic.ClassifyPackedAs(raw, cobolnum.SignStrict)
c.Numeric()  // IS NUMERIC
c.Positive() // IS POSITIVE
c.Negative() // IS NEGATIVE
c.Zero()     // IS ZERO
```

`Pic.ClassifyPackedAs(b, policy)` takes a COMP-3 image. `Pic.ClassifyZonedAs(b, f)`
takes a USAGE DISPLAY image and a `ZonedFormat`, whose `Policy` field is the
policy. The result is a `Class`: `ClassNotNumeric`, `ClassZero`,
`ClassPositive` or `ClassNegative`.

## Rules

- Bytes that are not a valid number of the picture are `ClassNotNumeric`:
  `IS NUMERIC` is false, and so are `IS POSITIVE`, `IS NEGATIVE` and `IS ZERO`.
  This is **Chosen**. GnuCOBOL evaluates those on garbage bytes and answers
  with an arbitrary sign, which is not worth copying.
- A negative zero (sign `D` on zero digits) is `ClassZero`, not
  `ClassNegative` (Verified).
- An unsigned item is never negative.
- A wrong length is not numeric.

## The invalid-sign-nibble policy

Which sign nibbles are valid is not the same everywhere, so the policy is an
explicit argument ([ADR-006](./architecture/decisions/ADR-006-invalid-sign-policy.md)).

| Sign nibble | Signed, `SignLenient` | Signed, `SignStrict` | Unsigned, `SignLenient` | Unsigned, `SignStrict` |
|---|---|---|---|---|
| `C` | plus | plus | plus | not numeric |
| `D` | minus | minus | not numeric | not numeric |
| `F` | plus | not numeric | plus | plus |
| `A`, `E` | plus | not numeric | not numeric | not numeric |
| `B` | minus | not numeric | not numeric | not numeric |
| `0`-`9` | not numeric | not numeric | not numeric | not numeric |

`SignStrict` is exactly what GnuCOBOL 3.1.2 accepts for packed items
(Verified by 152 packed cases: every sign nibble on valid digits, and every
invalid digit nibble). It is also exactly what `Dec.Packed` writes.

`SignLenient` is the decoding this module always had: the IBM sign set. It is
**Chosen**; the manuals cited here do not list the valid nibbles. It is the
zero value, so `UnpackPacked` and every existing caller keep their behaviour.

For zoned items:

- ASCII and `ASCIITranslated`: the policies agree. A signed trailing item
  accepts a plain digit or `p`-`y` (ASCII); the sign digit of an unsigned item
  must be a plain digit (Verified by 97 zoned cases, including leading,
  trailing and separate signs).
- EBCDIC: `SignStrict` accepts the overpunch zones `C` and `D`;
  `SignLenient` also accepts `A`, `E`, `F` (plus) and `B` (minus). **Chosen**;
  not run on a mainframe.

The policy applies to decoding as well: `Pic.UnpackPackedAs(b, policy)` and
the `Policy` field of the `ZonedFormat` given to `UnpackZonedAs` make
decoding strict, so untrusted data is not read as an amount.
