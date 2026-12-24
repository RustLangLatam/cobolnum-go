package io.github.rustlanglatam.cobolnum.record;

/**
 * Describes a line sequential file.
 *
 * <pre>{@code
 * LineOptions o = LineOptions.DEFAULT.withSize(80).withCrlf(true);
 * }</pre>
 */
public final class LineOptions {
  /** The defaults. */
  public static final LineOptions DEFAULT = new LineOptions(0, 0, (byte) 0, false, false);

  private final int size;
  private final int maxLine;
  private final byte space;
  private final boolean crlf;
  private final boolean keepTrailingSpaces;

  private LineOptions(int size, int maxLine, byte space, boolean crlf, boolean keepTrailingSpaces) {
    this.size = size;
    this.maxLine = maxLine;
    this.space = space;
    this.crlf = crlf;
    this.keepTrailingSpaces = keepTrailingSpaces;
  }

  /**
   * Returns the size a reader pads each line to with the pad byte, or cuts it at, as a LINE
   * SEQUENTIAL read into a fixed record area does. Zero returns lines as they are. A size
   * above {@code Limits.MAX_RECORD_SIZE} makes the reader throw {@link RecordLengthException}.
   *
   * @return the value
   */
  public int size() {
    return size;
  }

  /**
   * Returns the longest line a reader accepts; zero means 1 MiB.
   *
   * @return the value
   */
  public int maxLine() {
    return maxLine;
  }

  /**
   * Returns the pad byte; zero means a space.
   *
   * @return the value
   */
  public byte space() {
    return space;
  }

  /**
   * Returns whether a writer ends lines with CR LF.
   *
   * @return the value
   */
  public boolean isCrlf() {
    return crlf;
  }

  /**
   * Returns whether a writer keeps trailing spaces, which LINE SEQUENTIAL output trims by default.
   *
   * @return the value
   */
  public boolean isKeepTrailingSpaces() {
    return keepTrailingSpaces;
  }

  /**
   * Returns a copy with another line size.
   *
   * @param value the new value
   * @return the new options
   */
  public LineOptions withSize(int value) {
    return new LineOptions(value, maxLine, space, crlf, keepTrailingSpaces);
  }

  /**
   * Returns a copy with another line limit.
   *
   * @param value the longest accepted line, or 0 for the default of 1 MiB
   * @return the new options
   * @throws IllegalArgumentException when {@code value} is negative
   */
  public LineOptions withMaxLine(int value) {
    if (value < 0) {
      throw new IllegalArgumentException("maxLine is negative: " + value);
    }
    return new LineOptions(size, value, space, crlf, keepTrailingSpaces);
  }

  /**
   * Returns a copy with another pad byte.
   *
   * @param value the new value
   * @return the new options
   */
  public LineOptions withSpace(byte value) {
    return new LineOptions(size, maxLine, value, crlf, keepTrailingSpaces);
  }

  /**
   * Returns a copy with the CR LF flag set.
   *
   * @param value the new value
   * @return the new options
   */
  public LineOptions withCrlf(boolean value) {
    return new LineOptions(size, maxLine, space, value, keepTrailingSpaces);
  }

  /**
   * Returns a copy with the keep-trailing-spaces flag set.
   *
   * @param value the new value
   * @return the new options
   */
  public LineOptions withKeepTrailingSpaces(boolean value) {
    return new LineOptions(size, maxLine, space, crlf, value);
  }
}
