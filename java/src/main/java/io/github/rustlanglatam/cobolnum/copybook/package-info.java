/**
 * Parses a COBOL copybook or DATA DIVISION record description into a layout tree and
 * computes the byte offset and size of every item.
 *
 * <p>{@link io.github.rustlanglatam.cobolnum.copybook.Copybooks#parse} reads fixed or free
 * format source. It understands level numbers 01 to 49, 66 RENAMES, 77 and 88 (with VALUE
 * lists and THRU ranges), FILLER and unnamed items, REDEFINES, OCCURS (fixed, and TO ...
 * DEPENDING ON), INDEXED BY, ASCENDING and DESCENDING KEY, PICTURE with repetition, every
 * USAGE the numeric codecs of the root package implement (DISPLAY, COMP, COMP-4, BINARY,
 * COMP-5, COMP-3, PACKED-DECIMAL, COMP-1, COMP-2), POINTER and INDEX (size only), NATIONAL,
 * SIGN, SYNCHRONIZED, JUSTIFIED, BLANK WHEN ZERO and VALUE. A USAGE, SIGN or SYNC on a
 * group is inherited by the items below it. PICTURE strings are parsed by the
 * {@code edit} package.
 *
 * <pre>{@code
 * Layout l = Copybooks.parse(src, CopybookOptions.DEFAULT.withFormat(Format.FREE));
 * Item rec = l.root("ORDER").orElseThrow();
 * Item amount = rec.lookup("AMOUNT", "LINE");
 * System.out.println(amount.offset() + " " + amount.size());
 * }</pre>
 *
 * <p>COPY statements are not expanded. A caller that resolves COPY applies the REPLACING
 * phrase with {@link io.github.rustlanglatam.cobolnum.copybook.Copybooks#applyReplacing},
 * which works on text-words.
 *
 * <p>{@code offset}, {@code size} and {@code total} describe a record at the maximum length
 * of every OCCURS DEPENDING ON table. {@code actualOffset}, {@code actualSize} and
 * {@code recordSize} give the values for the counts a caller supplies.
 *
 * <p>Every syntax or layout error is a
 * {@link io.github.rustlanglatam.cobolnum.copybook.CopybookSyntaxException} with a line and
 * a column. The limits are the constants of
 * {@link io.github.rustlanglatam.cobolnum.copybook.Limits}; each is a hard stop.
 *
 * <p>Unless a method says otherwise, a {@code null} argument throws
 * {@link NullPointerException}.
 */
package io.github.rustlanglatam.cobolnum.copybook;
