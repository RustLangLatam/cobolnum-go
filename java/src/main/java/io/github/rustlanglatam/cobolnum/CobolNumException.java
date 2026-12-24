package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.copybook.CopybookException;
import io.github.rustlanglatam.cobolnum.ebcdic.EbcdicException;
import io.github.rustlanglatam.cobolnum.edit.EditException;
import io.github.rustlanglatam.cobolnum.record.RecordException;

/**
 * Root of every error this library throws. The hierarchy is sealed, so a
 * {@code switch} over the direct subclasses is exhaustive.
 *
 * <p>The subclasses mirror the sentinel errors of the Go module: malformed text
 * or bytes ({@link FormatException}), a value that does not fit
 * ({@link SizeException}), an unusable picture ({@link InvalidPictureException})
 * and one family per sub-package.
 */
public abstract sealed class CobolNumException extends RuntimeException
    permits FormatException,
        SizeException,
        InvalidPictureException,
        EditException,
        EbcdicException,
        CopybookException,
        RecordException {
  private static final long serialVersionUID = 1L;

  /**
   * Creates an exception with a message.
   *
   * @param message the detail message
   */
  protected CobolNumException(String message) {
    super(message);
  }

  /**
   * Creates an exception with a message and a cause.
   *
   * @param message the detail message
   * @param cause the underlying error, or null
   */
  protected CobolNumException(String message, Throwable cause) {
    super(message, cause);
  }

  /**
   * Tells whether this exception or one of its causes is an instance of a type.
   *
   * @param type the exception type to look for
   * @return true when the chain holds an instance of {@code type}
   */
  public final boolean isCausedBy(Class<? extends Throwable> type) {
    for (Throwable t = this; t != null; t = t.getCause()) {
      if (type.isInstance(t)) {
        return true;
      }
    }
    return false;
  }
}
