/**
 * Reads and writes COBOL records described by a copybook layout (the {@code copybook}
 * package): fixed-length and variable-length records, field by field and as a whole, and the
 * files that hold them.
 *
 * <p>A {@link io.github.rustlanglatam.cobolnum.record.Schema} binds one record of a layout to
 * a {@link io.github.rustlanglatam.cobolnum.record.RecordConfig}, which says how the platform
 * stores each USAGE (ASCII or EBCDIC, byte order, floating point format, TRUNC option, sign
 * policy). {@link io.github.rustlanglatam.cobolnum.record.Schema#wrap} makes a
 * {@link io.github.rustlanglatam.cobolnum.record.CobolRecord} over bytes without copying
 * them. Fields are views: a field is found by a reference such as
 * {@code AMOUNT OF LINE (3)} and decoded on request, so a bad field never stops the others
 * from being read.
 *
 * <pre>{@code
 * Schema schema = Schema.of(layout.roots().get(0), RecordConfig.GNU_COBOL);
 * CobolRecord rec = schema.wrap(raw);
 * Field f = rec.field("AMOUNT OF LINE (3)");
 * Dec dec = f.dec();   // a Dec, never a double
 * }</pre>
 *
 * <p>The package covers the statements that act on a record: MOVE between fields and between
 * groups ({@code Field.move}), INITIALIZE ({@code CobolRecord.initialize}), level 88
 * conditions ({@code CobolRecord.cond}), the class tests ({@code Field.numericClass}) and
 * validation of every field ({@code CobolRecord.validate}). REDEFINES views are chosen
 * explicitly, by name, when a tree or a validation is asked for. Edited pictures and the
 * category rules of MOVE are those of the {@code edit} package.
 *
 * <p>Streams: {@code FixedReader} and {@code FixedWriter} (RECFM F and FB, and IBM i flat
 * files), {@code VBReader} and {@code VBWriter} (RECFM V and VB with RDW and BDW),
 * {@code LineReader} and {@code LineWriter} (LINE SEQUENTIAL), and {@code SchemaReader},
 * which frames records that have no length field from the counts inside them.
 *
 * <p>No value passes through {@code float} or {@code double}. A record is not safe for
 * concurrent writes; a schema is immutable and safe for concurrent use. Text in an ASCII
 * configuration is ISO 8859-1, one byte per character.
 *
 * <p>Unless a method says otherwise, a {@code null} argument throws
 * {@link NullPointerException}.
 */
package io.github.rustlanglatam.cobolnum.record;
