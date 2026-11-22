// Package cobolnum is COBOL fixed-point decimal arithmetic for Go, built on
// math/big. It is meant for code migrated from COBOL, where money and quantity
// fields must give the same digits as the original program and must never
// pass through float32 or float64.
//
// # Model
//
// A COBOL numeric item is a [Dec]: a value of a [Pic] (PIC [S]9(n)V9(m)).
// An arithmetic expression works on [Num] values, the exact intermediates. A
// [Ctx] evaluates the operations of one statement (Add, Sub, Mul, Div) and
// bounds the intermediates the way the chosen compiler does. The result is
// stored into a receiving item with [Dec.Set] or [Pic.Store], which applies
// the ROUNDED phrase ([Rounding]) and the size-error rule.
//
//	price, _, _ := cobolnum.Pic{Digits: 7, Scale: 3, Signed: true}.ParseDec("19.995", cobolnum.Truncation)
//	qty, _, _ := cobolnum.Pic{Digits: 5}.ParseDec("3", cobolnum.Truncation)
//	total := cobolnum.Pic{Digits: 9, Scale: 2, Signed: true}.Zero()
//	// COMPUTE TOTAL ROUNDED = PRICE * QTY ON SIZE ERROR ...
//	total, sizeErr := total.Set(cobolnum.GnuExtend.Mul(price.Num(), qty.Num()), cobolnum.Rounded, true)
//
// # Dialects
//
// [Exact] (the contexts [GnuExtend] and [GnuCompat]) reproduces GnuCOBOL:
// addition, subtraction and multiplication are exact, a quotient keeps every
// digit the limit allows, and only the total digit count is capped. It is
// checked against 740 cases produced by GnuCOBOL 3.1.2 (testdata/golden.jsonl).
//
// [IBM] (the contexts [IBMExtend] and [IBMCompat]) follows the intermediate
// results rules of IBM Enterprise COBOL for z/OS 6.4, Programming Guide
// SC27-8714-03, Appendix A. [IBMILE] (the context [ILE]) follows ILE COBOL
// for IBM i, Language Reference SC09-2539-05, Appendix B. Both carry a fixed
// number of integer and decimal places per operation, computed from the
// operands and the statement's dmax, so an inner quotient is truncated before
// the next operation uses it. An IBM-family context must be prepared for each
// statement with [Ctx.Stmt] and [Dmax]; without it every result is
// [Num.Invalid] and never stores. The IBM dialects are implemented from the
// manuals and have not been run against an IBM compiler; the comments in
// ibm.go label each rule Documented (stated by the manual) or Chosen (left
// open by the manual, decided here).
//
// # Failures
//
// A size error (overflow of an intermediate or of the receiver) is sticky: it
// travels through every later operation, so one check at the store covers the
// whole expression. A zero divisor ([Num.DivideByZero]) is also sticky and
// never stores, with or without ON SIZE ERROR. A misused context
// (an IBM-family context without Stmt, or a zero [Ctx]) is [Num.Invalid], which
// behaves the same way; the selection functions [Max], [Min], [OrdMax],
// [OrdMin] and [Ctx.Median] keep the failure flags of every argument. Invalid
// pictures never panic: they yield an invalid [Dec] (see [Dec.Valid]) and a size error or an error.
//
// # Codecs
//
// [Dec.Packed] and [Pic.UnpackPacked] encode and decode COMP-3 (packed
// decimal). [Dec.ZonedAs] and [Pic.UnpackZonedAs] encode and decode USAGE
// DISPLAY items in EBCDIC, ASCII or the ASCII rendering of EBCDIC overpunch
// characters, with leading, trailing or separate signs. [Pic.StoreBinaryAs]
// stores into COMP/BINARY items under TRUNC(STD) or TRUNC(BIN). [ParseNum],
// [Pic.ParseDec] and [Dec.Plain] read and write plain decimal text.
//
// # Numeric surface
//
// [ParsePic] reads pictures with P scaling positions. [BinaryFormat],
// [Pic.StoreBinaryAs], [Dec.SetBinaryAs], [Dec.BinaryAs] and [Pic.UnpackBinaryAs]
// cover COMP, COMP-4, BINARY and COMP-5 with the GnuCOBOL and IBM width rules,
// TRUNC(STD) and TRUNC(BIN), and both byte orders. [Ctx.Pow] is the ** operator:
// exact, or Invalid when the result is irrational. [Abs], [Mod], [Rem],
// [Ctx.Mean], [Ctx.Median], [Numval] and the rest are the intrinsic functions
// that are exact in fixed point; the transcendental and date functions are left
// out on purpose. [DecodeFloat] and [EncodeFloat] convert COMP-1 and COMP-2 in
// IBM hexadecimal or IEEE 754 form to and from exact decimals, with no float
// arithmetic. [Pic.ClassifyPackedAs] and [Pic.ClassifyZonedAs] implement IS NUMERIC,
// POSITIVE, NEGATIVE and ZERO under an explicit [SignPolicy].
//
// # Naming
//
// A function that takes an explicit format or policy ends in As: [Dec.ZonedAs],
// [Pic.UnpackZonedAs], [Pic.UnpackPackedAs], [Pic.StoreBinaryAs],
// [Dec.SetBinaryAs], [Dec.BinaryAs], [Pic.UnpackBinaryAs], [Pic.ClassifyPackedAs]
// and [Pic.ClassifyZonedAs]. The short forms [Dec.Zoned], [Pic.UnpackZoned] and
// [Pic.UnpackPacked] exist only where the module's own written form is the
// common default.
//
// # Scope
//
// The package depends only on the standard library and needs no cgo. It is an
// independent project, not affiliated with IBM or with the GnuCOBOL project.
package cobolnum
