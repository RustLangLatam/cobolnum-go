/**
 * The COBOL MOVE rules for edited, alphanumeric and alphabetic receivers, on top of the
 * numeric types of the root package.
 *
 * <p>{@link io.github.rustlanglatam.cobolnum.edit.Picture#parse} reads a PICTURE string
 * and returns a {@link io.github.rustlanglatam.cobolnum.edit.Picture}. Its methods are
 * the MOVE statements: numeric-edited pictures with zero suppression (Z), check
 * protection (*), floating insertion of currency and signs, sign editing (+, -, CR, DB),
 * BLANK WHEN ZERO, DECIMAL-POINT IS COMMA and CURRENCY SIGN, de-editing, and MOVE between
 * the alphanumeric, alphabetic and numeric categories.
 *
 * <pre>{@code
 * Picture pic = Picture.parse("$$,$$9.99CR", EditOptions.DEFAULT);
 * pic.moveNum(Num.parse("-1234.5"));   // "$1,234.50CR"
 * }</pre>
 *
 * <p>A group MOVE is not here: it belongs to the {@code record} package. Text is handled
 * one {@code char} per position, so the sizes of a picture are in characters; use ASCII
 * or Latin-1 text for byte-exact results.
 *
 * <p>Unless a method says otherwise, a {@code null} argument throws
 * {@link NullPointerException}.
 */
package io.github.rustlanglatam.cobolnum.edit;
