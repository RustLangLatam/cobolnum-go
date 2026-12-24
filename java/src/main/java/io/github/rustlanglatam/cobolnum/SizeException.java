package io.github.rustlanglatam.cobolnum;

/**
 * A value does not fit the target of an encoder or decoder: a binary item that is
 * too narrow, a float outside its range, a decoded value with more than 31 digit
 * positions. The Go module calls this {@code ErrSizeError}.
 *
 * <p>Some decoders still have a meaningful value when they fail, such as an exact
 * float that needs 38 digits. {@link #value()} returns it with its size-error flag
 * set, or null when there is none.
 */
public final class SizeException extends CobolNumException {
  private static final long serialVersionUID = 1L;

  private final transient Num value;

  /**
   * Creates the exception without a value.
   *
   * @param message the detail message
   */
  public SizeException(String message) {
    this(message, null);
  }

  /**
   * Creates the exception with the value that was computed before the failure.
   *
   * @param message the detail message
   * @param value the exact value with its size-error flag set, or null
   */
  public SizeException(String message, Num value) {
    super(message);
    this.value = value;
  }

  /**
   * Returns the value that was decoded before the size error was found.
   *
   * @return the value, flagged as a size error, or null when there is none
   */
  public Num value() {
    return value;
  }
}
