/**
 * COBOL fixed-point decimal arithmetic on {@link java.math.BigInteger}.
 *
 * <p>The package models what a COBOL compiler does with numeric items: a
 * {@link io.github.rustlanglatam.cobolnum.Pic} describes the picture of an item
 * ({@code PIC S9(7)V99}), a {@link io.github.rustlanglatam.cobolnum.Dec} holds a
 * value of that picture, and a {@link io.github.rustlanglatam.cobolnum.Num} is an
 * exact intermediate result. A {@link io.github.rustlanglatam.cobolnum.Ctx} says
 * which compiler's rules evaluate a {@code COMPUTE}: GnuCOBOL, IBM Enterprise
 * COBOL for z/OS, or ILE COBOL for IBM i.
 *
 * <p>Values never pass through {@code float} or {@code double}. A store follows
 * the COBOL rule: round or truncate to the scale of the receiving picture, then
 * drop the high-order digits that do not fit, reporting a size error.
 *
 * <pre>{@code
 * Dec price = Pic.parse("S9(4)V999").parseDec("19.995", Rounding.TRUNCATION).value();
 * Dec qty   = Pic.parse("9(5)").parseDec("3", Rounding.TRUNCATION).value();
 * Dec total = Pic.parse("S9(7)V99").zero();
 * // COMPUTE TOTAL ROUNDED = PRICE * QTY
 * StoreResult r = total.set(Ctx.GNU_EXTEND.mul(price.num(), qty.num()), Rounding.ROUNDED, false);
 * r.value().plain();   // "59.99"
 * r.sizeError();       // false
 * }</pre>
 *
 * <p>Storage codecs live on {@link io.github.rustlanglatam.cobolnum.Dec} and
 * {@link io.github.rustlanglatam.cobolnum.Pic}: COMP-3 (packed), USAGE DISPLAY
 * (zoned), COMP, COMP-4, BINARY and COMP-5 (binary), and COMP-1 and COMP-2
 * ({@link io.github.rustlanglatam.cobolnum.FloatFormat}).
 *
 * <p>Errors are unchecked and form the sealed hierarchy rooted at
 * {@link io.github.rustlanglatam.cobolnum.CobolNumException}.
 *
 * <p>Unless a method says otherwise, a {@code null} argument throws
 * {@link NullPointerException}.
 */
package io.github.rustlanglatam.cobolnum;
