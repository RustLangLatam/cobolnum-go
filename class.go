package cobolnum

// SignPolicy decides which sign nibbles and overpunch zones are valid when
// decoding packed and zoned items and when classifying them (IS NUMERIC).
//
// SignLenient is the historical decoding of this module and the IBM hardware
// set: a packed signed item accepts A, C, E, F as plus and B, D as minus, an
// unsigned one F or C; an EBCDIC overpunch accepts zones A, C, E, F as plus and B,
// D as minus. Chosen (the cited manuals do not list the valid nibbles).
//
// SignStrict accepts only what this module writes: a packed signed item C or D,
// an unsigned one F; an EBCDIC overpunch zone C or D. For packed items this is
// GnuCOBOL's IS NUMERIC test (Verified: A, B, E and F on a signed item, and C
// or D on an unsigned one, are not numeric). ASCII overpunch has no ambiguous
// zones, so both policies agree there (Verified).
//
// The zero value is SignLenient so existing callers keep their behaviour; pass
// SignStrict to test data from an untrusted source.
type SignPolicy int

const (
	// SignLenient accepts every sign nibble or overpunch zone the IBM hardware
	// reads (the zero value).
	SignLenient SignPolicy = iota
	// SignStrict accepts only the signs this module writes.
	SignStrict
)

// Class is the result of the numeric class tests on stored bytes.
type Class int

const (
	// ClassNotNumeric: the bytes are not a valid number of the picture. IS NUMERIC
	// is false, and so are IS POSITIVE, IS NEGATIVE and IS ZERO (Chosen: GnuCOBOL
	// evaluates garbage bytes to an arbitrary sign, which is not a fact worth
	// copying).
	ClassNotNumeric Class = iota
	// ClassZero: a valid number equal to zero, including a negative zero.
	ClassZero
	// ClassPositive: a valid number greater than zero.
	ClassPositive
	// ClassNegative: a valid number less than zero.
	ClassNegative
)

// Numeric reports IS NUMERIC.
func (c Class) Numeric() bool { return c != ClassNotNumeric }

// Positive reports IS POSITIVE (value greater than zero).
func (c Class) Positive() bool { return c == ClassPositive }

// Negative reports IS NEGATIVE (value less than zero). A negative zero (sign D on
// zero digits) is ClassZero, as in GnuCOBOL (Verified).
func (c Class) Negative() bool { return c == ClassNegative }

// Zero reports IS ZERO.
func (c Class) Zero() bool { return c == ClassZero }

func classOf(d Dec) Class {
	switch d.unscaledOrZero().Sign() {
	case 1:
		return ClassPositive
	case -1:
		return ClassNegative
	}
	return ClassZero
}

// ClassifyPackedAs runs the class tests on a COMP-3 image under pol.
func (p Pic) ClassifyPackedAs(b []byte, pol SignPolicy) Class {
	d, err := p.UnpackPackedAs(b, pol)
	if err != nil {
		return ClassNotNumeric
	}
	return classOf(d)
}

// ClassifyZonedAs runs the class tests on a USAGE DISPLAY image under f, including
// f.Policy.
func (p Pic) ClassifyZonedAs(b []byte, f ZonedFormat) Class {
	d, err := p.UnpackZonedAs(b, f)
	if err != nil {
		return ClassNotNumeric
	}
	return classOf(d)
}
