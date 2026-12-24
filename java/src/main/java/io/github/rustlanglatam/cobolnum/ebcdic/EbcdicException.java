package io.github.rustlanglatam.cobolnum.ebcdic;

import io.github.rustlanglatam.cobolnum.CobolNumException;

/**
 * Root of the errors of package {@code ebcdic}.
 */
public abstract sealed class EbcdicException extends CobolNumException
    permits UnmappableException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  protected EbcdicException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  protected EbcdicException(String message, Throwable cause) {
    super(message, cause);
  }
}
