package io.github.rustlanglatam.cobolnum.record;

/**
 * A byte array does not have the length the layout needs. The Go module calls this {@code ErrLength}.
 */
public final class RecordLengthException extends RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public RecordLengthException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public RecordLengthException(String message, Throwable cause) {
    super(message, cause);
  }
}
