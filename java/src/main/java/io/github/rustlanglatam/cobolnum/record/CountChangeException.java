package io.github.rustlanglatam.cobolnum.record;

/**
 * A write would change the value of an OCCURS DEPENDING ON object, on which the record length depends. The Go module calls this {@code ErrCountChange}.
 */
public final class CountChangeException extends RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public CountChangeException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public CountChangeException(String message, Throwable cause) {
    super(message, cause);
  }
}
