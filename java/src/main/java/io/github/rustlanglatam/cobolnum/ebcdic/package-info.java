/**
 * Conversion between EBCDIC single-byte code pages and Java strings, for COBOL
 * {@code PIC X} (alphanumeric) data.
 *
 * <p>A {@link io.github.rustlanglatam.cobolnum.ebcdic.CodePage} is looked up by CCSID
 * with {@link io.github.rustlanglatam.cobolnum.ebcdic.CodePage#lookup(int)}. The
 * supported pages are 37, 273, 277, 278, 280, 284, 285, 297, 500, 871, 1047, the euro
 * pages 1140 to 1149, and CCSID 65535, the IBM i "no conversion" job CCSID, which is an
 * explicit pass-through.
 *
 * <p>Every table page is a bijection of the 256 byte values onto 256 distinct code
 * points, so decoding never fails and a decode followed by a strict encode returns the
 * original bytes. Control bytes map to C0 and C1 control characters as the ICU tables
 * define them: NEL (0x15) is U+0085 and LF (0x25) is U+000A in every supported page.
 *
 * <p>Encoding a character the page does not hold follows the page's policy. The default
 * substitutes the EBCDIC SUB byte 0x3F, {@code strict()} throws an
 * {@link io.github.rustlanglatam.cobolnum.ebcdic.UnmappableException}, and
 * {@code substitute(b)} picks another byte.
 *
 * <pre>{@code
 * CodePage cp = CodePage.lookup(1148).orElseThrow();
 * byte[] ebcdic = cp.strict().encode("Price: 100 EUR");
 * String text = cp.decode(ebcdic);
 * }</pre>
 *
 * <p>The tables are generated from the ICU mapping files named by
 * {@code CodePage.SOURCE_REVISION}. The zoned-decimal codec in the root package only
 * handles the digit and sign bytes F0 to F9, C0 to C9 and D0 to D9, which are the same
 * in every page here, so it needs no code page.
 *
 * <p>Unless a method says otherwise, a {@code null} argument throws
 * {@link NullPointerException}.
 */
package io.github.rustlanglatam.cobolnum.ebcdic;
