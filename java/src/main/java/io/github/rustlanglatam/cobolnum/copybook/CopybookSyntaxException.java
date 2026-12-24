package io.github.rustlanglatam.cobolnum.copybook;

/**
 * A syntax or layout error with its position. {@link #line()} and {@link #col()} are
 * 1-based and refer to the source text given to {@code Copybooks.parse} or
 * {@code Copybooks.applyReplacing}; the column counts characters. A zero line means the position
 * is unknown. The Go module calls this {@code *Error}.
 */
public final class CopybookSyntaxException extends CopybookException {
  private static final long serialVersionUID = 1L;

  /** The 1-based line, or 0 when unknown. */
  private final int line;

  /** The 1-based column. */
  private final int col;

  /**
   * Creates an error with a position.
   *
   * @param line the 1-based line, or 0 when unknown
   * @param col the 1-based column
   * @param message the problem, without the position
   */
  public CopybookSyntaxException(int line, int col, String message) {
    super(line == 0 ? "copybook: " + message : "copybook: line " + line + ", column " + col + ": " + message);
    this.line = line;
    this.col = col;
  }

  /**
   * Creates an error without a position.
   *
   * @param message the problem
   */
  public CopybookSyntaxException(String message) {
    this(0, 0, message);
  }

  /**
   * Returns the line.
   *
   * @return the 1-based line, or 0 when unknown
   */
  public int line() {
    return line;
  }

  /**
   * Returns the column.
   *
   * @return the 1-based column
   */
  public int col() {
    return col;
  }
}
