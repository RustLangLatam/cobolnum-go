package io.github.rustlanglatam.cobolnum.copybook;

import java.nio.charset.StandardCharsets;
import java.util.List;

/**
 * Entry points of the copybook package: parsing a copybook into a {@link Layout}, and the
 * COPY ... REPLACING phrase. All methods are static and thread-safe.
 *
 * <pre>{@code
 * Layout l = Copybooks.parse(src, CopybookOptions.DEFAULT.withFormat(Format.FREE));
 * Item amount = l.root("ORDER").orElseThrow().lookup("AMOUNT", "LINE");
 * int offset = amount.offset();
 * }</pre>
 */
public final class Copybooks {
  private Copybooks() {}

  /**
   * Reads a copybook or a DATA DIVISION record description and returns its layout.
   *
   * <p>COPY statements are not expanded: expand them first (and apply REPLACING with
   * {@link #applyReplacing}), then parse the result. Entries that are not data descriptions
   * are skipped: DATA DIVISION and SECTION headers, FD and SD entries, and EJECT, SKIP1,
   * SKIP2 and SKIP3. No input makes this method throw anything but a
   * {@link CopybookSyntaxException}.
   *
   * @param src the source text
   * @param options the format, dialect and picture options
   * @return the layout
   * @throws CopybookSyntaxException with a line and column, for any syntax or layout error
   */
  public static Layout parse(String src, CopybookOptions options) {
    return Parser.parse(src, options);
  }

  /**
   * Reads a copybook from bytes, decoding them as ISO 8859-1 so every byte becomes one
   * character (the columns of an error then count bytes, as in the Go module).
   *
   * @param src the source bytes in an ASCII-compatible code page
   * @param options the format, dialect and picture options
   * @return the layout
   * @throws CopybookSyntaxException for any syntax or layout error
   */
  public static Layout parse(byte[] src, CopybookOptions options) {
    return Parser.parse(new String(src, StandardCharsets.ISO_8859_1), options);
  }

  /**
   * Applies a REPLACING phrase to library text, as a COPY statement does, and returns the
   * result in free format.
   *
   * <p>It works on text-words, never on substrings: "A" does not match inside "AB" and
   * {@code ==A B==} matches the words A and B on one line or on two. At each position the
   * pairs are tried in the order they are declared and the first that matches wins. It is
   * a single pass: replacement text is never scanned again. Comment lines, the sequence
   * area and the columns after 72 of a fixed source are dropped; continuation lines are
   * joined. The output keeps one line for each source line that carries a token, so the
   * line of an error found by {@link #parse} in the output is the line of the source.
   *
   * @param src the library text
   * @param format the format of {@code src}
   * @param reps the pairs, at most {@link Limits#MAX_REPLACEMENTS}
   * @return the replaced text, in free format
   * @throws CopybookSyntaxException for a lexical error or an invalid pair
   */
  public static String applyReplacing(String src, Format format, List<Replacement> reps) {
    return Replacing.apply(src, format, reps);
  }

  /**
   * Reads the text of a REPLACING phrase, with or without the leading word REPLACING and a
   * closing period, into pairs. Each operand is pseudo-text between {@code ==}, a literal or
   * a word.
   *
   * <pre>{@code
   * Copybooks.parseReplacing("==:TAG:== BY ==ORD== LEADING ==X== BY ==Y== OLD BY NEW");
   * }</pre>
   *
   * @param clause the phrase
   * @return the pairs
   * @throws CopybookSyntaxException when the phrase is malformed
   */
  public static List<Replacement> parseReplacing(String clause) {
    return Replacing.parse(clause);
  }
}
