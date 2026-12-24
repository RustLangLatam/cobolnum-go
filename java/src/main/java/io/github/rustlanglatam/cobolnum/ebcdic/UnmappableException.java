package io.github.rustlanglatam.cobolnum.ebcdic;

/**
 * A character that {@code CodePage.encode} could not map under a strict policy.
 *
 * <p>The offset is a UTF-16 index into the string given to the encoder, or into the
 * whole stream for {@link EbcdicWriter}. The Go module counts UTF-8 bytes instead.
 */
public final class UnmappableException extends EbcdicException {
  private static final long serialVersionUID = 1L;

  /** The CCSID of the page. */
  private final int ccsid;

  /** The UTF-16 index of the character. */
  private final int offset;

  /** The code point, or U+FFFD for an unpaired surrogate. */
  private final int codePoint;

  /** Whether the input held an unpaired surrogate. */
  private final boolean invalid;

  /**
   * Creates the exception.
   *
   * @param ccsid the CCSID of the page
   * @param offset the UTF-16 index of the character in the input
   * @param codePoint the character, or U+FFFD when invalid
   * @param invalid true when the input held an unpaired surrogate
   */
  public UnmappableException(int ccsid, int offset, int codePoint, boolean invalid) {
    super(
        invalid
            ? "ebcdic: invalid UTF-16 at index " + offset + " (CCSID " + ccsid + ")"
            : String.format(
                "ebcdic: U+%04X at index %d has no mapping in CCSID %d", codePoint, offset, ccsid));
    this.ccsid = ccsid;
    this.offset = offset;
    this.codePoint = codePoint;
    this.invalid = invalid;
  }

  /**
   * Returns the CCSID of the page.
   *
   * @return the CCSID
   */
  public int ccsid() {
    return ccsid;
  }

  /**
   * Returns the UTF-16 index of the character.
   *
   * @return the offset
   */
  public int offset() {
    return offset;
  }

  /**
   * Returns the character that has no mapping.
   *
   * @return the code point, U+FFFD when {@link #isInvalid()}
   */
  public int codePoint() {
    return codePoint;
  }

  /**
   * Reports an unpaired surrogate in the input.
   *
   * @return true when the input was not valid UTF-16
   */
  public boolean isInvalid() {
    return invalid;
  }
}
