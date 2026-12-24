package io.github.rustlanglatam.cobolnum;

/**
 * A numeric picture the runtime cannot honor: digits outside 1 to 31, a scale
 * outside -62 to 62, or a picture string that is not valid.
 */
public final class InvalidPictureException extends CobolNumException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates the exception.
   *
   * @param message the detail message
   */
  public InvalidPictureException(String message) {
    super(message);
  }
}
