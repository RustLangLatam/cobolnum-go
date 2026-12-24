package io.github.rustlanglatam.cobolnum.copybook;

/** Several items match the name. The Go module calls this {@code ErrAmbiguous}. */
public final class AmbiguousException extends CopybookException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public AmbiguousException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public AmbiguousException(String message, Throwable cause) {
    super(message, cause);
  }
}
