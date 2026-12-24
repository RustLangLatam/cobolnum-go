package io.github.rustlanglatam.cobolnum.edit;

import io.github.rustlanglatam.cobolnum.CobolNumException;

/**
 * Root of the errors of package {@code edit}.
 */
public abstract sealed class EditException extends CobolNumException
    permits PictureException, ReceiverCategoryException, InvalidSourceException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  protected EditException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  protected EditException(String message, Throwable cause) {
    super(message, cause);
  }
}
