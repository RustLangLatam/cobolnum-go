# IBM ILE COBOL

`Dialect: IBMILE`, for ILE COBOL on IBM i. The context `ILE` uses the
default MAXLENGTH of 30. Build `Ctx{Digits: 31, Dialect: IBMILE}` or
`Ctx{Digits: 63, Dialect: IBMILE}` for the extended limits.

Source: *ILE COBOL Language Reference*, SC09-2539-05, Appendix B,
Tables 42 and 43, pp. 637-640. This module is not affiliated with IBM, and
these rules have not been run against an IBM compiler.

## Same as Enterprise COBOL

`Stmt`, `Dmax`, the places of `+`, `-` and `*`, the truncation table, and
truncation toward zero work as described in
[IBM Enterprise COBOL](./ibm-enterprise.md).

## Different from Enterprise COBOL

**Integer places of a division.** Table 42 (p. 639) prints i = i1 + d2 for
`/` (divisor integers plus dividend decimals). Enterprise COBOL prints
i = i2 + d1. The ILE text on p. 638 sizes a division by the smallest
non-zero divisor, which gives i2 + d1 again, so the table disagrees with its
own text. `IBMILE` implements the table as printed (Documented). The two
readings differ only when the operands have unequal shapes and the integer
places reach the digit limit. Treat ILE division results near the limit as
unverified.

**Even sums are made odd.** When i + d is even and below MAXLENGTH, one
place is added (Documented, Table 43 note 2, p. 640). The manual does not
say whether it is an integer or a decimal place. This module adds a decimal
place (Chosen). At the limit the rule does not apply.

## Evidence

`TestDivisionIntegerPlacesPerBook` and `TestILEEvenSumIsMadeOdd`
(`ibm_ile_test.go`), plus the invalid-context tests shared with the IBM
dialect. There is no golden file for ILE.
