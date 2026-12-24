# Concepts

## The four types

| Type | COBOL meaning | Java form |
|---|---|---|
| `Pic` | The picture of an item: `PIC S9(7)V99` | record `Pic(digits, scale, signed)` |
| `Dec` | A value held by an item of that picture | immutable class |
| `Num` | An exact intermediate result of an expression | immutable class |
| `Ctx` | The compiler rules that evaluate an expression | immutable class with constants |

A `Dec` is `Num` plus the `Pic` it was stored under. Arithmetic runs on `Num`
through a `Ctx`. A store converts a `Num` back to a `Dec`.

```java
Pic price = new Pic(7, 3, true);
Pic qty = new Pic(5, 0, false);
Dec total = new Pic(9, 2, true).zero();

Dec p = price.parseDec("19.995", Rounding.TRUNCATION).value();
Dec q = qty.parseDec("3", Rounding.TRUNCATION).value();

// COMPUTE TOTAL ROUNDED = PRICE * QTY
StoreResult r = total.set(Ctx.GNU_EXTEND.mul(p.num(), q.num()), Rounding.ROUNDED, false);
// r.value().plain() is "59.99", r.sizeError() is false
```

## The store rule

`Pic.store(n, mode)` and `Dec.set(n, mode, onSizeError)` do this, in order:

1. Express the value at the scale of the picture, rounding with `mode`.
2. If the result has more digits than the picture, drop the high-order digits
   and raise a size error.
3. An unsigned picture stores the absolute value.

`Dec.set` with `onSizeError` true returns the receiver unchanged when a size
error occurs, as an `ON SIZE ERROR` phrase does. With it false, the truncated
value is stored. Both return a `StoreResult(value, sizeError)`.

## Flags are sticky

An operation that overflows its intermediate limit returns a `Num` whose
`isSizeError()` is true. Every later operation that uses it carries the flag,
so one check at the store covers the whole `COMPUTE`. `isDivideByZero()` and
`isInvalid()` work the same way.

## Results, exceptions, and where Go returns an error

Go returns `(value, error)`. Java uses the form that fits the case:

- A condition that COBOL itself reports (a size error in a store, a divide
  remainder) is a field of a result record: `StoreResult`, `DivideResult`.
- Bad input, such as malformed text or an invalid picture, throws an unchecked
  exception from the sealed hierarchy under `CobolNumException`:
  `FormatException`, `SizeException`, `InvalidPictureException`, and one
  family per package.
- Where Go wraps a sentinel with `%w` and callers use `errors.Is`, Java
  keeps the wrapped exception as the cause. `CobolNumException.isCausedBy(type)`
  walks the chain.
- `SizeException.value()` carries the value that was computed before the
  failure, where Go returns it next to the error.

## Immutability

`Pic`, `Dec`, `Num`, `Ctx`, and every options type are immutable. Options
types have `with*` methods that return a copy, and a `DEFAULT` constant:

```java
EditOptions opts = EditOptions.DEFAULT.withBlankWhenZero(true);
```

The one mutable type is `CobolRecord`, which is a view over a `byte[]` and
changes the bytes when you set a field.

## Packages

| Package | Go package | Holds |
|---|---|---|
| `io.github.rustlanglatam.cobolnum` | root | numeric types, codecs, intrinsics |
| `...cobolnum.edit` | `edit` | numeric-edited pictures and category MOVE |
| `...cobolnum.ebcdic` | `ebcdic` | code pages, `Reader` and `Writer` adapters |
| `...cobolnum.copybook` | `copybook` | copybook parser and layout |
| `...cobolnum.record` | `record` | records, fields, record streams |

Each package has a `package-info.java` with its purpose, the COBOL concepts it
covers, and an example. The `internal` package is not exported by
`module-info.java`.
