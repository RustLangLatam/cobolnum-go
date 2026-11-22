# Fidelity

Every rule the module implements, where it comes from, and how far it is
checked.

| Status | Meaning |
|---|---|
| **Verified** | Matches the output of GnuCOBOL 3.1.2 on the golden cases. |
| **Documented** | Stated by the cited IBM manual. Checked by hand-derived tests and, for Enterprise COBOL, by an independent second implementation. Not run on an IBM compiler. |
| **Chosen** | The source leaves the point open, or the module adds a guard of its own. Checked by unit tests only. |

Manuals: *Enterprise COBOL for z/OS 6.4 Programming Guide*, SC27-8714-03
("Enterprise"), and *ILE COBOL Language Reference*, SC09-2539-05 ("ILE").

## Storing values (all dialects)

| Rule | Source | Status | Evidence |
|---|---|---|---|
| Store truncates to the receiver's scale when there is no ROUNDED | GnuCOBOL | Verified | golden cases |
| High-order digits that do not fit are dropped, with a size error | GnuCOBOL | Verified | golden cases |
| An unsigned receiver stores the absolute value | GnuCOBOL | Verified | golden cases |
| Plain ROUNDED is NEAREST-AWAY-FROM-ZERO | GnuCOBOL | Verified | golden cases |
| ROUNDED MODE NEAREST-EVEN, NEAREST-TOWARD-ZERO, AWAY-FROM-ZERO, TOWARD-GREATER, TOWARD-LESSER, TRUNCATION | GnuCOBOL | Verified | golden cases |
| ROUNDED MODE PROHIBITED raises a size error when a non-zero digit is dropped | none cited | Chosen | `TestProhibitedRaisesOnLostDigits` |
| With ON SIZE ERROR a size error keeps the receiver; without it the truncated value is stored | GnuCOBOL | Verified | golden cases |
| A zero divisor never stores, with or without ON SIZE ERROR | GnuCOBOL | Verified | 40 golden cases |
| A misused IBM-family context gives Invalid results that never store | this module | Chosen | `TestIBMFamilyWithoutStmtIsInvalid`, `TestInvalidPropagatesThroughEveryOperation` |
| DIVIDE REMAINDER: quotient truncated, remainder from the signed quotient | GnuCOBOL | Verified | 75 golden cases |
| DIVIDE REMAINDER with a quotient size error: zero remainder, receivers kept | this module | Chosen | GnuCOBOL stores a remainder here; the column is masked |
| An invalid picture never panics | this module | Chosen | `TestInvalidPicNeverPanics` |
| A zero or unusable `Ctx` gives Invalid results | this module | Chosen | `TestZeroCtxIsInvalid` |
| `Dec.Num` of an invalid `Dec` is Invalid; `Dec.Cmp` orders it first | this module | Chosen | `TestInvalidDecNumIsInvalid`, `TestInvalidDecCmpIsATotalOrder` |
| Selection functions keep the flags of every argument | this module | Chosen | `TestSelectionFunctionsKeepArgumentFlags` |
| A lenient all-blank zoned field is not numeric | GnuCOBOL IS NUMERIC on spaces | Chosen | `TestLenientZonedBlankFieldIsNotNumeric` |

## GnuCOBOL dialect (`Exact`)

| Rule | Source | Status | Evidence |
|---|---|---|---|
| `+`, `-`, `*` are exact | GnuCOBOL | Verified | golden cases |
| A quotient keeps at least `Digits` significant digits, truncated toward zero | GnuCOBOL | Verified | golden cases |
| An intermediate is limited to `Digits` positions; low-order digits are truncated | GnuCOBOL | Verified | golden cases with 31 digits; `TestIntermediatePrecision` for 30 |
| An integer part longer than `Digits` is a size error | GnuCOBOL | Verified | golden cases, `TestNegativeScaleLimitCountsIntegerDigits` |

## IBM Enterprise COBOL dialect (`IBM`)

| Rule | Source | Status | Evidence |
|---|---|---|---|
| 31 digits under ARITH(EXTEND), 30 under ARITH(COMPAT) | Enterprise p. 793 | Documented | `IBMExtend`, `IBMCompat` |
| dmax: receivers and operands, excluding divisors and exponents | Enterprise p. 794 | Documented | `TestIBMDmaxExcludesDivisors` |
| ROUNDED adds one guard decimal per receiver to dmax | Enterprise p. 794 leaves it open | Chosen | `TestIBMRoundedGuardDigit` |
| Places of `+`, `-`, `*` | Enterprise p. 795 | Documented | `TestIBMPlacesPerOperation`, IBM golden file |
| Places of `/`: i = i2 + d1, d = max(d2 - d1, dmax) | Enterprise p. 795 | Documented | `TestIBMPlacesPerOperation`, `TestIBMCase596`, IBM golden file |
| Truncation table when i + d exceeds the limit | Enterprise pp. 795-796 | Documented | `TestIBMTruncationTable`, `TestIBMLimitTruncatesLowOrder` |
| Intermediates truncated toward zero, never rounded | Enterprise p. 797 | Documented | `TestIBMInnerQuotientIsTruncatedTowardZero` |
| A literal counts as a picture of its digits as written | Enterprise sets no other rule | Chosen | `ParseNum` |
| Directed ROUNDED modes see the quotient cut to dmax decimals | Documented truncation plus the Chosen guard digit | Chosen | golden cases 384, 410, 495, 621 differ from GnuCOBOL |

## IBM ILE COBOL dialect (`IBMILE`)

| Rule | Source | Status | Evidence |
|---|---|---|---|
| MAXLENGTH 30 by default; 31 and 63 by building a `Ctx` | ILE Appendix B | Documented | `ILE` |
| Places of `+`, `-`, `*` and the truncation table, as in Enterprise | ILE Tables 42-43, pp. 639-640 | Documented | shared code with `IBM` |
| Places of `/`: i = i1 + d2, as printed | ILE Table 42, p. 639 | Documented, but contradicted by ILE p. 638; unverified near the limit | `TestDivisionIntegerPlacesPerBook` |
| An even i + d below MAXLENGTH is made odd | ILE Table 43 note 2, p. 640 | Documented | `TestILEEvenSumIsMadeOdd` |
| The extra place of that rule is a decimal place | ILE does not say | Chosen | `TestILEEvenSumIsMadeOdd` |

## Codecs

| Rule | Source | Status | Evidence |
|---|---|---|---|
| COMP-3 image: two digits per byte, sign nibble C, D or F, leading zero nibble for even digit counts | GnuCOBOL | Verified | 25 golden cases, `TestPackedIBMImages` |
| COMP-3 decode accepts A, C, E, F and B, D on signed pictures | this module | Chosen | `TestPackedIBMImages` |
| COMP-3 decode accepts only F and C on unsigned pictures | this module | Chosen | `TestUnsignedPackedAcceptsOnlyFAndC` |
| ASCII zoned, trailing sign: negative overpunch `p`-`y` | GnuCOBOL | Verified | 30 golden cases, `TestZonedImages` |
| EBCDIC zoned overpunch, zone C or D | this module | Chosen | `TestZonedImages`, `TestZonedFormats` |
| ASCII translated overpunch `{` `A`-`I`, `}` `J`-`R` | this module | Chosen | `TestZonedFormats` |
| Leading and separate signs | this module | Chosen | `TestZonedFormats` |
| Strict decoding; leading blanks only with `Lenient` | this module | Chosen | `TestZonedStrictByDefaultLenientOnRequest` |
| COMP store truncates to the picture (TRUNC(STD)) | GnuCOBOL | Verified | 21 golden cases, `TestStoreBinaryAs` |
| TRUNC(BIN) uses the binary capacity | this module | Chosen | `TestStoreBinaryAs`, `TestBinaryBINKeepsTheDecInvariant` |
| TRUNC(OPT) is modelled as TRUNC(BIN) | this module | Chosen | `TruncBIN` doc comment |

## P scaling

| Rule | Source | Status | Evidence |
|---|---|---|---|
| Only the non-P digits are stored; the value is the stored digits scaled by the P positions | GnuCOBOL | Verified for DISPLAY and for COMP with trailing P | 160 golden cases |
| COMP-3 images of an item with P hold the non-P digits only | this module | Chosen | `TestPScalingStore`; GnuCOBOL 3.1.2 stores these wrongly |
| COMP images of an item with leading P hold the non-P digits, truncated to `Digits` | this module | Chosen | GnuCOBOL 3.1.2 truncates at 10^Scale |
| `ParsePic` refuses a decimal point before trailing P or after leading P | GnuCOBOL | Verified | the compiler rejects both |
| No negative zero: a negative value truncated to zero stores a positive zero | this module | Chosen | GnuCOBOL keeps the sign byte |

## Binary items

| Rule | Source | Status | Evidence |
|---|---|---|---|
| Widths 1-2-4-8, 2-4-8 and 1--8 from the digit count | GnuCOBOL `binary-size` | Verified | 550 golden cases under five flag sets |
| IBM sizing is 2-4-8 | GnuCOBOL `-std=ibm`; IBM manual not cited | Verified for GnuCOBOL, unverified for IBM | golden cases |
| TRUNC(STD) truncates to the picture; size error | GnuCOBOL | Verified | golden cases |
| TRUNC(BIN) and COMP-5 are limited by the width only | GnuCOBOL `-fnotrunc` | Verified | golden cases |
| An out-of-range TRUNC(BIN) value wraps in two's complement, with the size error | GnuCOBOL | Verified | golden cases |
| An unsigned item stores the absolute value | GnuCOBOL | Verified | golden cases |
| COMP-5 is 1-2-4-8 whatever `binary-size` says | GnuCOBOL | Verified | golden cases |
| Little-endian COMP-5, big-endian COMP | GnuCOBOL on x86 | Verified | golden cases |
| `UnpackBinaryAs` under TRUNC(STD) refuses a value beyond the picture | this module | Chosen | `TestBinaryErrors` |
| IBM TRUNC(OPT) behaves as TRUNC(BIN) | this module | Chosen | `TruncMode` |

## Exponentiation

| Rule | Source | Status | Evidence |
|---|---|---|---|
| Integer exponents are exact; negative is 1 over the power | GnuCOBOL | Verified | 164 golden cases |
| `0 ** 0` is 1 with the size error; `0 ** x` is 0 | GnuCOBOL | Verified | golden cases |
| A base equal to +-1 by value (`1.0`, `-1.00`) is 1 or -1 for any exponent, never a size error | GnuCOBOL | Verified | golden cases 155 to 164, `TestPowUnitBaseWrittenWithDecimals` |
| An exponent too large to compute is a size error, never a hang | this module | Chosen | `TestPowHugeFractionalExponentIsBounded`, `TestPowNegativeScaleBaseHugeExponent` (also under GOARCH=386) |
| Negative base with a fractional exponent is a size error | GnuCOBOL | Verified | golden cases |
| A fractional exponent gives the exact result when one exists | GnuCOBOL | Verified | 111 exact cases |
| A fractional exponent without an exact result is Invalid | this module | Chosen | GnuCOBOL approximates; 42 cases differ by design |
| IBM and ILE: repeated multiplication under the statement's places | this module | Chosen | `TestPowIBM`; the cited manuals do not give places for `**` |
| IBM and ILE: `0 ** negative` is a zero divisor | this module | Chosen | `TestPowIBM` |
| Exponents are excluded from dmax | Enterprise p. 794 | Documented | `Dmax` |

## Intrinsic functions

| Rule | Source | Status | Evidence |
|---|---|---|---|
| ABS, SIGN, INTEGER, INTEGER-PART, MOD, REM, MAX, MIN, SUM, RANGE, MEDIAN, MEAN, ORD-MAX, ORD-MIN | GnuCOBOL | Verified | 392 golden cases |
| Ties pick the first for MAX, MIN, ORD-MAX, ORD-MIN | GnuCOBOL | Verified | golden cases |
| MEAN is a division under the context | GnuCOBOL | Verified | golden cases; 38 digits there |
| MOD and REM with a zero divisor are flagged DivideByZero | this module | Chosen | GnuCOBOL returns 0 |
| NUMVAL, NUMVAL-C, TEST-NUMVAL, TEST-NUMVAL-C on standard syntax | GnuCOBOL | Verified | 419 golden cases |
| Error position: first bad character, or length plus 1 | GnuCOBOL | Verified | golden cases |
| 38 digits at most | GnuCOBOL | Verified | golden cases |
| CR and DB uppercase only | GnuCOBOL | Verified | golden cases |
| A sign between digits is invalid | the standard syntax | Chosen | GnuCOBOL accepts it (15 cases) |
| `12CR` with no trailing space is negative | this module | Chosen | GnuCOBOL 3.1.2 returns positive |
| One currency string; explicit currency | this module | Chosen | not covered by the oracle |
| SQRT, LOG, trigonometric and date functions | none | Out of scope | see [Intrinsic functions](./intrinsic-functions.md) |

## COMP-1 and COMP-2

| Rule | Source | Status | Evidence |
|---|---|---|---|
| IEEE binary32 and binary64 decode to the exact decimal | GnuCOBOL | Verified | 200 golden cases, `TestIEEEDecodeMatchesBigFloat` |
| IEEE encode with Truncation (double) and NearestEven (float) | GnuCOBOL | Verified | 208 golden cases |
| Hexadecimal floating point layout (short and long) | IBM floating-point format, no page cited | Chosen | vectors, `TestHFPRoundTripProperty` |
| A value over `MaxDigits` positions is a size error that keeps the exact value | this module | Chosen | `TestDecodeFloatLimits` |
| Infinity and NaN are errors | this module | Chosen | `TestDecodeFloatLimits` |
| Overflow is a size error, never an infinity | this module | Chosen | `TestEncodeFloatRanges` |

## Numeric class tests

| Rule | Source | Status | Evidence |
|---|---|---|---|
| Packed: signed accepts C and D, unsigned accepts F (`SignStrict`) | GnuCOBOL | Verified | 152 golden cases |
| Zoned ASCII, leading, trailing and separate signs | GnuCOBOL | Verified | 97 golden cases |
| Negative zero is ZERO | GnuCOBOL | Verified | golden cases |
| `SignLenient` accepts the IBM sign set | this module | Chosen | `TestPackedPolicies` |
| EBCDIC strict zones C and D | this module | Chosen | `TestZonedPolicies` |
| POSITIVE, NEGATIVE and ZERO are false on non-numeric bytes | this module | Chosen | GnuCOBOL answers arbitrarily |

## Copybooks and records

| Rule | Source | Status | Evidence |
|---|---|---|---|
| Field values, bytes and sizes of DISPLAY (every sign form), P scaling, COMP, COMP-5, COMP-3 (4 sizes, 31 digits), COMP-1, COMP-2, text and JUSTIFIED RIGHT in a record | GnuCOBOL | Verified | 575 golden records in 15 copybooks |
| Offsets of nested groups, FILLER, OCCURS in OCCURS, qualified names | GnuCOBOL | Verified | `nested`, `occurs` golden cases |
| OCCURS DEPENDING ON record length, and items sliding after a table (`-fodoslide`) | GnuCOBOL | Verified | `odo`, `odo_slide` golden cases (80 records), and `odo0_end`, `odo0_mid_long`, `odo0_mid_short`, `odo0_two` (170 records, 60 with a count of 0) |
| A table with a count of 0 (`OCCURS 0 TO n`): the length of the record, the slide of the items after it and the absence of its children | GnuCOBOL | Verified | 60 zero-count golden records in 4 cases, with and without `-fodoslide` |
| REDEFINES overlays and the views that choose them | GnuCOBOL | Verified | `redefines` golden case |
| SYNCHRONIZED offsets, slack bytes and padding of a group with OCCURS, GnuCOBOL dialect | GnuCOBOL | Verified | `sync` golden case, binary 2, 4, 8, COMP-1, COMP-2, COMP-5, group in a table |
| SYNCHRONIZED offsets, IBM dialect | Language Reference SC27-8713-03, pp. 231 to 235 | Documented | `TestSyncIBM` reproduces the manual's example |
| Binary sizes: IBM from the halfword, GnuCOBOL 1, 2, 4, 8 | ADR-008 | Verified (GnuCOBOL) | golden cases |
| Level 88 conditions with lists, THRU, ZERO, SPACES, text padding, subscripts | GnuCOBOL | Verified | 60 `cond88` records |
| RENAMES offsets and bytes | GnuCOBOL | Verified | 15 `renames` records |
| Numeric-edited items in a record, MOVE of numbers and de-editing through a field | GnuCOBOL (package edit) | Verified | 50 `edited` records |
| Alphanumeric-edited MOVE (`XXBXX`) through a field | GnuCOBOL | Verified | `edited` records |
| COPY REPLACING: whole words, parentheses and colons separate words, `==ID==` does not touch `ID-X` | GnuCOBOL | Verified | measured with `cobc` 3.1.2; `TestReplacingAgreesWithGnuCOBOLOnWordBoundaries` |
| COPY REPLACING: declared order, single pass | the standard | Chosen | unit tests; not compared with a preprocessor |
| COPY REPLACING LEADING and TRAILING | later standards | Chosen | `cobc` 3.1.2 refuses them |
| Fixed format: columns 7 to 72, comment and continuation lines | Language Reference SC27-8713-03, ch. 6, pp. 55 to 61 | Documented | unit tests and the CardDemo files |
| ODO minimum is 1 when `TO` is omitted | Language Reference SC27-8713-03, p. 204 | Documented | `TestODO` |
| REDEFINES: operands cannot hold ODO; the object cannot have OCCURS (IBM) | Language Reference SC27-8713-03, pp. 225 and 226 | Documented | `TestRedefinesErrors` |
| A redefining item larger than the redefined one: accepted (IBM), refused (GnuCOBOL) | CardDemo copybooks; `cobc` 3.1.2 | Verified (GnuCOBOL), Chosen (IBM) | no IBM compiler run |
| Record sizes of 11 public copybooks equal their `RECLN` comments | AWS CardDemo | Verified | `TestCardDemoCorpus` |
| ODO nested in a table, ODO object after its table, and the other limits of ADR-023 | this module | Chosen | `TestODOErrors` |
| Counts of a record cannot change after it is made; INITIALIZE keeps them | this module | Chosen | `TestODORecord` |
| Group MOVE, elementary MOVE categories, INITIALIZE defaults and REPLACING | Language Reference and package edit | Chosen | unit tests; GnuCOBOL golden cases cover the stored values |
| Decimal moved into COMP-1 or COMP-2 rounds to nearest-even | this module | Chosen | `TestFloatFormats` |
| RDW and BDW layout, V and VB streams | Programming Guide SC27-8714-03, p. 171 | Documented | round-trip tests; no z/OS file was read |
| Spanned records are refused | this module | Chosen | `TestVariableAndBlockedStreams` |
| LINE SEQUENTIAL read padding and write trimming | GnuCOBOL | Verified | `golden_lines.txt` written by `cobc` |
| RECFM F and FB, IBM i flat files | GnuCOBOL (F layout) | Verified | `golden_flat.dat` written by `cobc` |
| EBCDIC record images | this module | Chosen | cross-checked with package ebcdic; no IBM compiler run |
| `copybook.Parse` and the stream readers never panic | this module | Chosen | `FuzzParse`, `FuzzReplacing`, `FuzzRecord`, `FuzzStreams` |
| COMP-1 and COMP-2 values over 31 digits are valid, with a size-error condition and an exact value | this module | Chosen | `TestH1FloatBeyond31DigitsIsNotInvalidData` |
| A fresh record applies every VALUE clause including FILLER and defaults the rest, so it validates | this module | Chosen | `TestH3NewAppliesFillerValues`, `TestH3NewThenValidateIsCleanForEveryCopybook` |
| Subscripts below 1 are refused everywhere | this module | Chosen | `TestH2SubscriptBelowOne` |
| BDW length is 15 bits: block sizes above 32767 are refused by the writer, extended BDW by the reader | Programming Guide SC27-8714-03, p. 171 (4-byte BDW with a 2-byte length) | Chosen | `TestM1BlockSizeBounds`; no z/OS file was read |
| OCCURS on level 01 and 77 is refused | this module | Chosen | `TestM2OccursOnRootLevelsIsRefused`, fuzz regression |
| REPLACING text that lexes as a comment or directive is an error | this module | Chosen | `TestM7ReplacementTextThatLexesAsComment` |
| `OCCURS n DEPENDING ON` has a minimum of 0 only with `OmittedMinZero` | Language Reference SC27-8713-03, p. 204 (default); this module (option) | Documented, Chosen | `TestM8OmittedMinimumZero`, `TestM8ZeroCountRecord` |
| Token budget of 1048576 per source | this module | Chosen | `TestM3TokenBudget` |
| Errors keep their sentinels and causes | this module | Chosen | `TestM6SentinelsSurvive` |

## Known gaps

- Records, copybooks and streams: IBM storage rules (SYNCHRONIZED, binary
  sizes, a larger REDEFINES) and the RDW and BDW formats come from the manuals
  and were not run on an IBM compiler or read from a z/OS file. The `ebcdic`
  field of the golden records is this module's own encoding.
- Nothing here has been run on an IBM compiler. A report with a real
  Enterprise COBOL or ILE COBOL run is the way to move a row to Verified
  (see `CONTRIBUTING.md`).
- The IBM golden file covers ARITH(EXTEND) only, and there is none for ILE.
- The new numeric surface has GnuCOBOL golden files only. Hexadecimal floating
  point, the EBCDIC sign policy and the IBM `**` rules have no compiler
  evidence at all.

## Edited pictures and category MOVE (package `edit`)

| Rule | Source | Status | Evidence |
|---|---|---|---|
| Numeric MOVE to numeric-edited: Z, `*`, floating `$ + -`, fixed `+ -`, CR, DB, B, 0, /, comma, point, V, trailing P | GnuCOBOL | Verified | 2238 `EDIT` cases |
| De-editing a numeric-edited value | GnuCOBOL | Verified | 2138 `DEEDIT` cases; V, inserted 0 and DB differ, see `divergence.jsonl` |
| BLANK WHEN ZERO, DECIMAL-POINT IS COMMA, single-character CURRENCY SIGN | GnuCOBOL | Verified | `EDIT` cases in 4 environments |
| Alphanumeric, alphabetic and numeric category MOVE, JUSTIFIED RIGHT | GnuCOBOL | Verified | 292 cases; JUSTIFIED RIGHT with a numeric source differs |
| Alphanumeric source to numeric must be digits only | the standard | Chosen | GnuCOBOL reads signs and points: 60 probes |
| Scaled numeric source to alphanumeric, or any numeric to alphabetic, is an error | GnuCOBOL | Verified | 38 cases refused by `cobc` |
| Multi-character CURRENCY SIGN string | the standard | Chosen | unit tests; GnuCOBOL 3.1.2 prints the symbol |
| Picture validation (symbol order, floating and suppression exclusions) | GnuCOBOL | Verified | 1600 pictures, 23 accepted here and refused there |
| 31 digit positions, 65536 characters, leading `P` refused in an edited picture | this module | Chosen | `TestParseRejects` |
| Anything about IBM Enterprise or ILE editing | none cited | Chosen, not run | see the book page |
