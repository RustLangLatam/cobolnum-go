package io.github.rustlanglatam.cobolnum;

/**
 * Malformed decimal text or malformed stored bytes: a bad digit, a wrong length,
 * an invalid sign nibble. The Go module calls this {@code ErrFormat}.
 */
public final class FormatException extends CobolNumException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public FormatException(String message) {
    super(message);
  }
}
