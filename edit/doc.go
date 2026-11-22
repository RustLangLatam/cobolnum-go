// Package edit implements the COBOL MOVE rules for edited, alphanumeric and
// alphabetic receivers on top of package cobolnum: numeric-edited pictures
// (zero suppression, check protection, floating insertion, sign editing,
// BLANK WHEN ZERO, DECIMAL-POINT IS COMMA, CURRENCY SIGN), de-editing, and
// MOVE between the alphanumeric, alphabetic and numeric categories.
//
// Parse reads a PICTURE and returns a Picture. Its methods are the MOVE
// statements:
//
//	pic, _ := edit.Parse("$$,$$9.99CR", edit.Options{})
//	n, _ := cobolnum.ParseNum("-1234.5")
//	s, _ := pic.MoveNum(n) // "$1,234.50CR"
//
// Group MOVE is not here: it belongs to a record package.
package edit
