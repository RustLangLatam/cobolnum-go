package io.github.rustlanglatam.cobolnum.copybook;

/** An OCCURS DEPENDING ON object holds a value outside the bounds of its table. The Go module calls this {@code ErrCount}. */
public final class CountException extends CopybookException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public CountException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public CountException(String message, Throwable cause) {
    super(message, cause);
  }
}
