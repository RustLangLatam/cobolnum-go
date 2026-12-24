package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.CobolNumException;

/**
 * Root of the errors of package {@code record}.
 */
public abstract sealed class RecordException extends CobolNumException
    permits RecordLengthException, ReferenceException, ItemCategoryException, InvalidDataException, CountChangeException, FramingException, LineTooLongException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  protected RecordException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  protected RecordException(String message, Throwable cause) {
    super(message, cause);
  }
}
