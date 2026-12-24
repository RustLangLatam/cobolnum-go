package io.github.rustlanglatam.cobolnum.edit;

/**
 * A PICTURE string or an {@code Options} set that is not valid. The Go module calls this {@code ErrPicture}.
 */
public final class PictureException extends EditException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public PictureException(String message) {
    super(message);
  }

  /**
   * Creates the exception with a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  public PictureException(String message, Throwable cause) {
    super(message, cause);
  }
}
