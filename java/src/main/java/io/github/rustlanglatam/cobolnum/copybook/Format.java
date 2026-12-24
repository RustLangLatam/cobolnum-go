package io.github.rustlanglatam.cobolnum.copybook;

/** The source format of a copybook. */
public enum Format {
  /**
   * Reference format: columns 1 to 6 are the sequence area, column 7 the indicator,
   * columns 8 to 72 the text. Columns after 72 are ignored. The indicator {@code *} or
   * {@code /} marks a comment line, {@code D} a debugging line (treated as a comment, as
   * if WITH DEBUGGING MODE were off), {@code -} a continuation line and a space a normal
   * line. A tab counts as one column and is white space.
   */
  FIXED,
  /**
   * Free format: the whole line is text, {@code *>} starts a comment that runs to the end
   * of the line, and a line that starts with {@code *} in column 1 is a comment. A literal
   * cannot continue on the next line.
   */
  FREE
}
