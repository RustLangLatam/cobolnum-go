# Spec: package edit

The words MUST and SHOULD are used as in RFC 2119.

## Requirement: picture parsing

`Parse` MUST return a `Picture` for a valid picture and an error wrapping
`ErrPicture` for every other input, including an empty string, an unknown
symbol, a bad repetition count, a picture over 65536 characters, more than 31
digit positions in a numeric or numeric-edited picture, and options that do not
fit the category. It MUST NOT panic.

#### Scenario: categories

- `X(5)` is Alphanumeric of size 5, `A(3)` Alphabetic, `XXBXX` AlphanumericEdited,
  `S9(5)V99` Numeric, `ZZ,ZZ9.99CR` NumericEdited.
- `ZZ9V99` has size 5 and `ZZ9PP` size 3: V and P take no space. `CR` takes 2.

#### Scenario: invalid pictures

- `Z*9`, `9Z`, `--$$9`, `$$ZZ9`, `B$9`, `99CR9`, `9V9V9`, `PPZZ9` and `9(0)`
  return `ErrPicture`.
- BLANK WHEN ZERO with `*`, JUSTIFIED RIGHT on a numeric-edited picture and a
  currency symbol that is a digit or `+` return `ErrPicture`.

## Requirement: numeric MOVE to numeric-edited

`MoveNum` MUST store the value into the picture's digit positions with
truncation (decimals cut, high-order digits dropped, no rounding), then edit
it. The result MUST be exactly `Size()` characters. A negative value whose
stored digits are all zero MUST be edited as positive.

#### Scenario: suppression and fill

- `ZZ,ZZ9.99` with 1234.5 gives ` 1,234.50`; with 12.5 gives `    12.50`.
- `***,**9.99` with 0 gives `******0.00`; `***.**` with 0 gives `***.**`.
- `ZZ.ZZ` with 0 gives five spaces; with 0.05 gives `  .05`.

#### Scenario: floating insertion

- `$$$,$$9.99` with 1234.5 gives ` $1,234.50`, with 0 gives `     $0.00`.
- `--,--9.99` with -12.5 gives `   -12.50`; `--,---` with -1234 gives `-1,234`.
- A floating string that starts after the decimal point never writes left of
  its own first position.

#### Scenario: signs

- `+999.99` with -12.3 gives `-012.30`; `-999.99` with 12.3 gives ` 012.30`.
- `999.99CR` with -12.3 gives `012.30CR`, with 12.3 gives `012.30  `.
- `999.99CR` with -0.004 gives `000.00  `.

#### Scenario: BLANK WHEN ZERO, comma point, currency

- `ZZ9.99` with BLANK WHEN ZERO and 0 gives six spaces.
- `ZZ.ZZ9,99` with DECIMAL-POINT IS COMMA and 1234.5 gives ` 1.234,50`.
- Currency string `EUR` with symbol `U`: `UUU9` and 5 gives `  EUR5`.

#### Scenario: no value

- A `Num` from a division by zero or an invalid IBM-family context returns
  `ErrSource`. A non-edited receiver returns `ErrCategory`.

## Requirement: de-editing

`Deedit` MUST accept any text that `MoveNum` can produce for the same picture
and return the value the text holds, signed when the picture has a sign
symbol. It MUST return `ErrSource` for text of the wrong length or with a
character a position cannot hold.

#### Scenario: signs and zones

- `---,--9.99` reads ` -1,234.50` as -1234.50. `--,---` reads `-1,234` as -1234.
- `999.99CR` reads `012.30CR` as -12.30 and `012.30  ` as 12.30.
- A field of spaces is zero.

## Requirement: alphanumeric and numeric categories

`MoveText` MUST left-justify (or right-justify with JUSTIFIED RIGHT), pad with
spaces and truncate on the unaligned side. For an alphanumeric-edited receiver
it MUST fill the `X`, `A` and `9` positions in order and insert `B` as a space,
`0` and `/` as themselves. `MoveDec` MUST send an integer item as its unsigned
digit string, and MUST return `ErrSource` for a scaled item and `ErrCategory`
for an alphabetic or numeric receiver. `ToNumeric` MUST treat digits as an
unsigned integer, keep the low-order digits, and return `ErrSource` for any
other text.

#### Scenario: moves

- `X(5)` from `ABCDEFG` gives `ABCDE`; with JUSTIFIED RIGHT gives `CDEFG`.
- `XX/XX/XXXX` from `31122026` gives `31/12/2026`.
- `S9(5)` holding -42 into `X(8)` gives `00042   `.
- `12345` into `9(3)` gives 345; into `9(3)V99` gives 345.00.

## Requirement: evidence

The golden files MUST be produced by GnuCOBOL 3.1.2 from a seeded generator,
replayed without a compiler, and agree with the package on every case in
`golden_edit.jsonl`. Every case in `divergence.jsonl` MUST differ from the
package and carry a class that a predicate in the test confirms.

#### Scenario: replay

- `go test ./edit` passes with no `cobc` installed.
- An unexplained disagreement makes `TestGenerateGolden` fail.
