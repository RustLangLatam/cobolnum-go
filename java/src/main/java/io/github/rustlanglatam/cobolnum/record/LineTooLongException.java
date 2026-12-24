package io.github.rustlanglatam.cobolnum.record;

/**
 * A line is longer than the limit. The Go module calls this {@code ErrTooLong}.
 */
public final class LineTooLongException extends RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public LineTooLongException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public LineTooLongException(String message, Throwable cause) {
    super(message, cause);
  }
}
