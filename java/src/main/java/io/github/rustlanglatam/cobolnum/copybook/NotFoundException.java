package io.github.rustlanglatam.cobolnum.copybook;

/** No item has the name. The Go module calls this {@code ErrNotFound}. */
public final class NotFoundException extends CopybookException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public NotFoundException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public NotFoundException(String message, Throwable cause) {
    super(message, cause);
  }
}
