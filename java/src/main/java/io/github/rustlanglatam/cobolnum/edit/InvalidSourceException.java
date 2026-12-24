package io.github.rustlanglatam.cobolnum.edit;

/**
 * A source value that cannot be moved: a numeric that carries no value, or text that is not what the receiver needs. The Go module calls this {@code ErrSource}.
 */
public final class InvalidSourceException extends EditException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public InvalidSourceException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public InvalidSourceException(String message, Throwable cause) {
    super(message, cause);
  }
}
