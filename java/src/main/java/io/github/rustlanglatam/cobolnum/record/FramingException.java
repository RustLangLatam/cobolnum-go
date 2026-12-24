package io.github.rustlanglatam.cobolnum.record;

/**
 * A stream is not laid out as asked: a bad RDW or BDW, a length that does not add up, a spanned record. The Go module calls this {@code ErrFraming}.
 */
public final class FramingException extends RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public FramingException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public FramingException(String message, Throwable cause) {
    super(message, cause);
  }
}
