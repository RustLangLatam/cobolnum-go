package io.github.rustlanglatam.cobolnum.edit;

/**
 * The category of the receiver does not take the source a method was given. The Go module calls this {@code ErrCategory}.
 */
public final class ReceiverCategoryException extends EditException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public ReceiverCategoryException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public ReceiverCategoryException(String message, Throwable cause) {
    super(message, cause);
  }
}
