package io.github.rustlanglatam.cobolnum.record;

/**
 * An operation does not apply to the kind of the item. The Go module calls this {@code ErrCategory}.
 */
public final class ItemCategoryException extends RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public ItemCategoryException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public ItemCategoryException(String message, Throwable cause) {
    super(message, cause);
  }
}
