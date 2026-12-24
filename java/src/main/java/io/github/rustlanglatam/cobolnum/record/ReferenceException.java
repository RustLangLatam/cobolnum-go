package io.github.rustlanglatam.cobolnum.record;

/**
 * A reference that cannot be parsed, names no item, or has the wrong subscripts. The cause is the lookup error when there is one. The Go module calls this {@code ErrReference}.
 */
public final class ReferenceException extends RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public ReferenceException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public ReferenceException(String message, Throwable cause) {
    super(message, cause);
  }
}
