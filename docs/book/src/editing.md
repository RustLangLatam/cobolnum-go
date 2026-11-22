# Edited pictures and category MOVE

Package `github.com/RustLangLatam/cobolnum-go/edit` implements the COBOL
MOVE rules for receivers that are not plain numeric items: numeric-edited,
alphanumeric-edited, alphanumeric and alphabetic. It also reads an edited
value back (de-editing) and moves between the numeric and alphanumeric
categories. It has no dependency except the root package.

```go
pic, _ := edit.Parse("ZZ,ZZ9.99CR", edit.Options{})
s, _ := pic.MoveNum(cobolnum.MustNum("-42")) // "    42.00CR"
d, _ := pic.Deedit(s)                        // -42.00
```

Group MOVE is out of scope. Moving a group item copies bytes and applies the
elementary rules field by field (MOVE CORRESPONDING); that belongs to a later
record package. Everything here moves one elementary item.

## API

| Call | COBOL | Receiver |
|---|---|---|
| `Parse(pic, Options)` | the PICTURE clause and its companions | any |
| `Picture.MoveNum(Num)` | MOVE numeric TO edited | numeric-edited |
| `Picture.MoveDec(Dec)` | MOVE numeric TO edited, alphanumeric or alphanumeric-edited | see below |
| `Picture.MoveText(string)` | MOVE alphanumeric TO alphanumeric, alphabetic, alphanumeric-edited or numeric-edited | see below |
| `Picture.Deedit(string)` | MOVE numeric-edited TO numeric | numeric-edited source |
| `ToNumeric(string, Pic)` | MOVE alphanumeric TO numeric | a root `Pic` |
| `Picture.Category`, `Size`, `NumericPic` | | |

`Options` carries the clauses that are not in the picture: `DecimalPointIsComma`
(SPECIAL-NAMES), `Currency` and `CurrencySymbol` (CURRENCY SIGN),
`BlankWhenZero` and `JustifiedRight`. A numeric receiver is filled with
`Pic.Store` from the root package; `edit` does not duplicate it.

Errors wrap one of three values: `ErrPicture` (an invalid picture or option),
`ErrCategory` (the receiver's category does not take that source) and
`ErrSource` (a value that cannot be moved). Nothing panics, including for
hostile pictures (`FuzzParsePicture`).

## Categories

`Parse` sorts a picture into one of five categories.

| Category | Picture holds | Example |
|---|---|---|
| Alphabetic | only `A` | `A(10)` |
| Alphanumeric | `X`, `A`, `9`, not all `A` | `X(20)`, `9(3)X` |
| AlphanumericEdited | as above plus `B`, `0` or `/` | `XXBXX`, `XX/XX/XXXX` |
| Numeric | `9`, `S`, `V`, `P` only | `S9(5)V99` |
| NumericEdited | at least one editing symbol | `ZZ,ZZ9.99CR` |

Symbols are case-insensitive and take repetition counts (`Z(5)9`).

## Symbols

Each example is a case from `testdata/golden_edit.jsonl`: the source value was
a `PIC S9(7)V99` item, and the result is what GnuCOBOL 3.1.2 printed.

| Symbol | Meaning | Picture | Value | Result |
|---|---|---|---|---|
| `9` | A digit position, always shows its digit | `9(7).99` | 12345.67 | `0012345.67` |
| `Z` | A digit position, leading zeros become spaces | `ZZZ,ZZ9.99` | 12345.67 | ` 12,345.67` |
| `Z` | The same, value zero | `ZZZ,ZZ9.99` | 0 | `      0.00` |
| `*` | As `Z`, but the fill is an asterisk (check protection) | `***,***,**9.99` | 12345.67 | `*****12,345.67` |
| `+` | Fixed sign: `+` for positive, `-` for negative | `+9(5).99` | -42 | `-00042.00` |
| `+` | Fixed, trailing | `9(5).99+` | -42 | `00042.00-` |
| `+` | Floating: a string of two or more | `+++,++9.99` | -42 | `    -42.00` |
| `-` | Fixed sign: a space for positive, `-` for negative | `-9(5).99` | 12345.67 | ` 12345.67` |
| `-` | Floating | `---,--9.99` | 12345.67 | ` 12,345.67` |
| `CR` | `CR` for negative, two spaces otherwise | `ZZ,ZZ9.99CR` | -42 | `    42.00CR` |
| `CR` | positive | `ZZ,ZZ9.99CR` | 12345.67 | `12,345.67  ` |
| `DB` | As `CR`, with `DB` | `ZZ,ZZ9.99DB` | -42 | `    42.00DB` |
| `$` | Currency, fixed (one symbol) | `$9(5).99` | 12345.67 | `$12345.67` |
| `$` | Currency, floating (two or more) | `$$$,$$9.99` | 7 | `     $7.00` |
| `B` | Inserts a space | `99B99B99` | 12345.67 | `01 23 45` |
| `0` | Inserts a zero | `9(3)09(3)` | 12345.67 | `0120345` |
| `/` | Inserts a slash | `99/99/99` | 12345.67 | `01/23/45` |
| `,` | Inserts a comma; suppressed inside a `Z`, `*` or floating zone | `9,999,999` | 12345.67 | `0,012,345` |
| `.` | The decimal point, printed | `ZZZ.ZZ` | 0.05 | `   .05` |
| `V` | The implied decimal point, takes no space | `ZZ9V99` | 1.5 | `  150` |
| `P` | Trailing scaling position, takes no space | `ZZ9PP` | 12345.67 | `123` |

A floating string of n symbols has n-1 digit positions: the first symbol
never holds a digit. The symbol is written immediately left of the first
position that shows something.

| Picture | Value | Result |
|---|---|---|
| `$$$,$$9.99` | 12345.67 | `$12,345.67` |
| `$$$,$$9.99` | -42 | `    $42.00` |
| `$ZZZ,ZZ9.99` | 1.5 | `$      1.50` |
| `$***,**9.99` | 1.5 | `$******1.50` |

## How a numeric MOVE edits

1. **Store.** The source is stored into the receiver's digit positions with the
   MOVE rule: decimals that do not fit are truncated, never rounded, and
   high-order digits that do not fit are dropped, with no size error.
2. **Sign.** A negative value whose stored digits are all zero is positive.
3. **Digits.** The digits are written left to right, one per digit position.
   Digit positions are `9`, `Z`, `*` and every floating symbol except the first
   of its string.
4. **Suppression.** `Z` and `*` replace a zero with a space or an asterisk until
   the first non-zero digit or the first `9`. When the value is not zero, the
   positions after the decimal point always show their digits.
5. **Insertion.** `,` and `B` inside the suppressed zone take the fill
   character. `0` and `/` are never replaced. After the zone they print as
   themselves. With DECIMAL-POINT IS COMMA the period is the grouping
   character and behaves as the comma does.
6. **Floating.** The currency string or sign sits immediately left of the first
   position that shows something, never right of its own string and never
   over a `0` or `/` insertion.
7. **All suppressed.** When no digit shows (no `9`, value zero), `Z` gives
   spaces for the whole field including the point, and `*` gives asterisks for
   every position except the point.
8. **BLANK WHEN ZERO.** A zero value gives spaces for the whole field, whatever
   the picture.

### DECIMAL-POINT IS COMMA and CURRENCY SIGN

```go
pic, _ := edit.Parse("$$$.$$9,99", edit.Options{DecimalPointIsComma: true})
// 12345.67 -> "$12.345,67"
pic, _ = edit.Parse("###,##9.99", edit.Options{Currency: "#"})
// 12345.67 -> "#12,345.67"
```

The currency picture symbol is any printable ASCII character except a digit,
`A B C D E N P R S V X Z`, `+ - , . * /`, `; ( ) " ' =` and the space.
A currency string longer than one character needs `CurrencySymbol` for the
picture:

```go
edit.Options{Currency: "EUR", CurrencySymbol: 'U'}
// "UUU9" with 5   -> "  EUR5"
// "UUU9" with 123 -> "EUR123"
```

A fixed currency string takes as many positions as it has characters. In a
floating string the first symbol takes them all and the others are one digit
position each. GnuCOBOL 3.1.2 does not implement this: it compiles
`CURRENCY SIGN IS "EUR" WITH PICTURE SYMBOL "U"` with a warning ("separate
currency symbol and currency string is not implemented") and prints the symbol
`U` where the string belongs (`  U5` for `UUU9` and 5). The multi-character
rule is therefore **Chosen** and checked only by unit tests.

## Picture validation

`Parse` rejects, with `ErrPicture`:

| Rule | Example rejected |
|---|---|
| Empty, unknown symbol, bad or zero repetition, a picture longer than 65536 characters | `9(0)`, `Q`, `9(` |
| `S` anywhere but first, or in an edited picture | `99S` |
| More than 31 digit positions | `9(32)` |
| `V` or the point twice, or both | `9V9V9`, `9.V9` |
| More than one of `+ - CR DB`, or a trailing sign followed by anything | `+9CR`, `99CR9` |
| A fixed leading sign that is not first, or a fixed currency after other symbols | `B+9`, `B$9` |
| A currency symbol after a digit position | `9$` |
| `Z` and `*` together, `Z` or `*` after `9`, `9` after `Z` past the point | `Z*9`, `9Z`, `ZZ.Z9` |
| Two floating strings, or `Z`/`*` after a floating string | `--$$9`, `$$ZZ9` |
| A floating string followed by `9` after it crossed the point | `$$$.$$9` |
| Fewer than one digit position | `$`, `B`, `V` |
| `P` anywhere but after the integer positions | `PPZZ9`, `9P9` |
| `X` or `A` mixed with `Z * + - $ . , V P S CR DB` | `X+` |
| BLANK WHEN ZERO with `*`, or on a non-edited item; JUSTIFIED RIGHT on anything but alphabetic and alphanumeric | |

A picture that ends in a period or comma is accepted. In source text the
period would end the sentence, so a COBOL program writes the PICTURE
separately; an API call has no such ambiguity.

Against GnuCOBOL: `testdata/pictures.jsonl` holds 1600 pictures, each compiled
by GnuCOBOL 3.1.2 and parsed here. GnuCOBOL accepts 638. The two sides agree on
all but 23, which are one family: a floating string that reaches past the
decimal point and is followed by a trailing sign, `CR` or `DB` (`$$.$$-`), or
has a single symbol before the point (`$.$`). GnuCOBOL rejects them and this
package accepts them. The standard text was not available to check which side
is right, so this is **Chosen**: not rejecting a picture that a program might
carry is the safer error.

## De-editing

`Deedit` reads text laid out by the picture and returns a `Dec` with the
picture's digit positions, its scale (a trailing `P` gives a negative scale),
and a sign when the picture has a sign symbol. Store it into the real receiver
with `Pic.Store`, which truncates as a MOVE does.

- A digit position takes a digit, a space, an asterisk or the floating
  symbol, and nothing else.
- A sign position takes what the picture can write. `CR` and `DB` need both
  letters, or two spaces.
- Insertion characters, the currency and the point are not inspected. The
  picture, not the text, says where the point is.
- A floating sign may stand where an insertion comma would be (`-1,234`
  under `--,---`), and is found there.
- A field of only spaces, which is what a zero suppressed to nothing looks
  like, is zero.
- The length must equal `Size()`.
- On the text both can read, `Deedit` agrees with the root `Numval` (a test
  checks this). Numeric pictures (`9`, `S`, `V`, `P`) are parsed by the root
  `ParsePic`, so P scaling is the root's rule.

## MOVE between the alphanumeric and numeric categories

| Source | Receiver | What happens |
|---|---|---|
| Alphanumeric | Alphanumeric, alphabetic | Left-justified. Shorter: space-padded on the right. Longer: cut on the right. |
| Alphanumeric | with JUSTIFIED RIGHT | Right-justified. Shorter: padded on the left. Longer: cut on the left. |
| Alphanumeric | Alphanumeric-edited | The characters fill the `X`, `A`, `9` positions in order. `B` inserts a space, `0` and `/` insert themselves. |
| Numeric integer | Alphanumeric, alphanumeric-edited | The unsigned digit string, one character per digit of the source picture, leading zeros included. `S9(5)` holding -42 sends `00042`. Then as the first row. |
| Numeric, scale other than 0 | Alphanumeric | `ErrSource`. The standard does not allow it and GnuCOBOL rejects it at compile time (36 cases in `rejected.jsonl`). |
| Numeric | Alphabetic | `ErrCategory`. GnuCOBOL rejects it at compile time (2 cases). |
| Alphanumeric | Numeric (`ToNumeric`) | The text is an unsigned integer whose last digit is at the units position. The receiver keeps the low-order digits: `12345` into `9(3)` gives `345`; into `9(3)V99` gives `345.00`. |
| Alphanumeric | Numeric-edited | As the previous row, then edited. |
| Numeric-edited | Alphanumeric | It is an alphanumeric value: pass the edited text to `MoveText`. |
| Numeric-edited | Numeric | `Deedit`, then `Pic.Store`. |
| Numeric-edited | Numeric-edited | `Deedit`, then `MoveDec`. |

Sizes are in bytes, as COBOL storage is. A multi-byte UTF-8 character can be
cut in the middle.

## Where implementations differ

### GnuCOBOL 3.1.2 against this package

For every case where the two disagree, the generator records GnuCOBOL's output
and the class of the difference in `testdata/divergence.jsonl`. A test checks
that each case still differs and still has its class. This package follows the
standard's reading where GnuCOBOL's output is plainly damaged (wrong sign,
a NUL byte, a dropped currency symbol), and follows GnuCOBOL where the
standard is silent and the output is coherent.

| Class | Cases | What GnuCOBOL does | Example |
|---|---|---|---|
| `sign-then-currency` | 97 | A fixed leading `+` or `-` followed by a currency symbol: a positive value gets `-`, a negative one gets `+`, a NUL byte or a lost currency symbol appears. | `-$9,999V9` with 9: GnuCOBOL `-$0,0090`, here ` $0,0090` |
| `currency-then-floating-sign` | 11 | A fixed currency symbol followed by a floating sign: the sign is lost. | `@++++` with 8506 and `CURRENCY SIGN IS "@"`: GnuCOBOL `@8506`, here `@+506` |
| `currency-digit-overflow` | 13 | A floating or leading currency symbol counts as a digit position when it reads the source, so a non-zero digit dropped from the high end changes the suppression. | `$,$(3)99.9999` with 240493.0433: GnuCOBOL `$,40493.0433`, here ` $40493.0433` |
| `leading-sign-overflow` | 2 | The same for a fixed leading sign. | `+ZZZ9` with 190471.8 and a decimal comma: GnuCOBOL `+0471`, here `+ 471` |
| `trailing-sign-dropped-digit` | 10 | A trailing `+` or `-` reads the first dropped decimal digit: a negative value truncated to zero is shown negative, and BLANK WHEN ZERO is not applied. | `**99V99+` with -0.008: GnuCOBOL `**0000-`, here `**0000+`. `ZZ9+` BLANK WHEN ZERO with 0.6: GnuCOBOL `  0+`, here four spaces |
| `trailing-sign-after-floating-only` | 8 | A trailing `+` or `-` after a floating string with no `9`, `Z` or `*`: the sign is mistaken for a floating symbol. | `$$$$$$$+` with -9: GnuCOBOL `     $$9`, here `     $9-` |
| `leading-insertion-asterisk` | 2 | A comma before the first `*` becomes a space, not an asterisk. | `,****99` with 590524: GnuCOBOL ` 590524`, here `*590524` |
| `decimal-comma-grouping-after-point` | 4 | With DECIMAL-POINT IS COMMA, a period after the decimal comma is printed as `0`. | `99B9,.9` with 7068: GnuCOBOL `06 8,00`, here `06 8,.0` |
| `deedit-v` | 28 | De-editing a picture with `V` does not find the point. | `++V++` with -6.3 and a decimal comma: de-edits to GnuCOBOL +0,00, here -6,30 |
| `deedit-zero-insertion` | 43 | De-editing counts an inserted `0` as a digit. | `+99099/99,` with 343607.5: de-edits to GnuCOBOL +403607, here +343607 |
| `deedit-db` | 29 | De-editing `DB` gives a positive value; `CR` works. | `$ZDB` with -9: de-edits to GnuCOBOL +9, here -9 |
| `justified-numeric-source` | 2 | JUSTIFIED RIGHT is ignored when the source is numeric. | `PIC 9(2)X JUSTIFIED RIGHT` from 00000003: GnuCOBOL `000`, here `003` |
| `nondigit-source` | 60 | An alphanumeric source is read as a number: see below. | |

#### Alphanumeric source to numeric receiver

The standard says the source is an unsigned integer. `ToNumeric` accepts digits
only and returns `ErrSource` for anything else. GnuCOBOL 3.1.2 reads the text
as a number. Measured with `X(n)` sources:

| Source | into `S9(3)V99` | into `9(5)` | into `S9(5)` |
|---|---|---|---|
| `+12` | +012.00 | 00012 | +00012 |
| `-12` | -012.00 | 00012 | -00012 |
| `1.5` | +001.50 | 00001 | +00001 |
| `1 2` | +012.00 | 00012 | +00012 |
| `12A` | +000.00 | 00012 | +00012 |
| `1,000` | +000.00 | 01000 | +01000 |
| `--1` | +000.00 | 00000 | +00000 |

The same text moved to `ZZ9.99` gives ` 12.00` for `+12`, `-12` and `1 2`
(the sign is lost) and `  1.50` for `1.5`. A program that relies on this is
relying on a GnuCOBOL extension. The behaviour of IBM compilers for such data
is unverified here, and the results for non-numeric content are
implementation-defined.

### IBM Enterprise COBOL

Nothing in this package has been run on an IBM compiler. The manual this
repository cites, *Enterprise COBOL for z/OS 6.4 Programming Guide*,
SC27-8714-03, covers arithmetic; the rules for PICTURE symbols and editing are
in the Language Reference, which this module has not been checked against, so
no row below is **Documented**.

| Rule | Status |
|---|---|
| The editing algorithm above is the standard's, as GnuCOBOL implements it | **Chosen** (GnuCOBOL **Verified**, IBM not run) |
| 31 digit positions at most in a numeric-edited picture | **Chosen**, the root package's `MaxDigits` |
| Behaviour for out-of-range or non-numeric source data | **Chosen** (error), undefined in the standard |
| JUSTIFIED RIGHT applies to a numeric source moved to an alphanumeric receiver | **Chosen**, GnuCOBOL differs |
| Scale other than 0 in a numeric source moved to alphanumeric is an error | **Chosen**, as GnuCOBOL |

A report with a real Enterprise COBOL run of the cases in
`testdata/golden_edit.jsonl` is the way to move these rows.

## Evidence

All four files are under `edit/testdata/` and are replayed by `go test` with no
COBOL compiler.

| File | Cases | Content |
|---|---|---|
| `golden_edit.jsonl` | 4668 | `EDIT` 2238 (numeric to edited), `DEEDIT` 2138 (edit, then de-edit into a numeric item), `A2A` 109, `N2A` 40, `A2N` 75, `A2E` 68. Agreement with GnuCOBOL is exact. |
| `divergence.jsonl` | 309 | Cases that differ, with the class above. |
| `rejected.jsonl` | 38 | Cases `cobc` refuses to compile; this package refuses them too. |
| `pictures.jsonl` | 1600 | Pictures and whether GnuCOBOL accepted them. |

The 2238 `EDIT` cases use 699 distinct pictures in four environments:
default, DECIMAL-POINT IS COMMA, CURRENCY SIGN IS "#" and "@". They include
861 negative values, zero values, truncation at both ends, 136 BLANK WHEN ZERO
cases and every symbol in the table.

`edit/golden_gen_test.go` (build tag `cobc`) writes them from a fixed seed:

```sh
COBC_BIN=$(command -v cobc) go test -tags cobc -run TestGenerateGolden ./edit
```

`COBC_INCLUDE` and `COBC_LIB` add `-I` and `-L` as for the root generator.
The generator refuses to write a disagreement that no class explains, so a bug
in this package cannot hide in the divergence file.

Not verified against any compiler: multi-character currency strings, trailing
`P` with signs beyond the cases in the golden file, and everything IBM.
