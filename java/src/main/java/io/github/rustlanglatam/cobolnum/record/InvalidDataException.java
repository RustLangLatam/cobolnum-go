package io.github.rustlanglatam.cobolnum.record;

/**
 * The bytes of a field are not a valid value of its picture and usage. The cause is the codec error. The Go module calls this {@code ErrInvalidData}.
 */
public final class InvalidDataException extends RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public InvalidDataException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public InvalidDataException(String message, Throwable cause) {
    super(message, cause);
  }
}
