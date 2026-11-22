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
| COMP store truncates to the picture (TRUNC(STD)) | GnuCOBOL | Verified | 21 golden cases, `TestStoreBinary` |
| TRUNC(BIN) uses the binary capacity | this module | Chosen | `TestStoreBinary`, `TestBinaryBINKeepsTheDecInvariant` |
| TRUNC(OPT) is modelled as TRUNC(BIN) | this module | Chosen | `TruncBIN` doc comment |

## Known gaps

- Nothing here has been run on an IBM compiler. A report with a real
  Enterprise COBOL or ILE COBOL run is the way to move a row to Verified
  (see `CONTRIBUTING.md`).
- The IBM golden file covers ARITH(EXTEND) only, and there is none for ILE.
