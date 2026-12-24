package io.github.rustlanglatam.cobolnum.copybook;

import io.github.rustlanglatam.cobolnum.CobolNumException;

/** Root of the errors of package {@code copybook}. */
public abstract sealed class CopybookException extends CobolNumException
    permits CopybookSyntaxException, NotFoundException, AmbiguousException, CountException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  protected CopybookException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  protected CopybookException(String message, Throwable cause) {
    super(message, cause);
  }
}
