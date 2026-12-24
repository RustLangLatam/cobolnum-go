package io.github.rustlanglatam.cobolnum;

/**
 * Describes a USAGE DISPLAY numeric item: the character set, where the sign lives,
 * whether it is a separate character, and how strictly bytes are read.
 *
 * <p>Decoding is strict by default: digits and the one allowed sign form only. Leading
 * spaces, which fixed-width files often carry in numeric fields, decode as zeros only
 * when {@link #isLenient()} is set and at least one digit follows them. A blank in any
 * other position is an error, and so is a field of nothing but blanks (spaces are not
 * numeric, so IS NUMERIC is false).
 *
 * <p>Instances are immutable; the {@code with} methods return modified copies.
 *
 * <pre>{@code
 * ZonedFormat f = ZonedFormat.of(ZonedCharset.EBCDIC).withSign(SignPlace.LEADING);
 * }</pre>
 */
public final class ZonedFormat {
  private final ZonedCharset charset;
  private final SignPlace sign;
  private final boolean separate;
  private final boolean lenient;
  private final SignPolicy policy;

  private ZonedFormat(
      ZonedCharset charset, SignPlace sign, boolean separate, boolean lenient, SignPolicy policy) {
    this.charset = charset;
    this.sign = sign;
    this.separate = separate;
    this.lenient = lenient;
    this.policy = policy;
  }

  /**
   * Returns the default format of a character set: sign trailing and overpunched,
   * strict digits, lenient sign policy.
   *
   * @param charset the character set
   * @return the format
   */
  public static ZonedFormat of(ZonedCharset charset) {
    return new ZonedFormat(charset, SignPlace.TRAILING, false, false, SignPolicy.LENIENT);
  }

  /**
   * Returns the character set.
   *
   * @return the character set
   */
  public ZonedCharset charset() {
    return charset;
  }

  /**
   * Returns where the sign lives.
   *
   * @return the sign place (SIGN IS LEADING or TRAILING)
   */
  public SignPlace sign() {
    return sign;
  }

  /**
   * Reports SIGN IS SEPARATE CHARACTER: one extra '+' or '-' byte, digits plain.
   *
   * @return true for a separate sign
   */
  public boolean isSeparate() {
    return separate;
  }

  /**
   * Reports whether leading blanks decode as zeros.
   *
   * @return true when lenient
   */
  public boolean isLenient() {
    return lenient;
  }

  /**
   * Returns the invalid-sign policy of decoding and class tests.
   *
   * @return the policy
   */
  public SignPolicy policy() {
    return policy;
  }

  /**
   * Returns a copy with another character set.
   *
   * @param value the character set
   * @return the new format
   */
  public ZonedFormat withCharset(ZonedCharset value) {
    return new ZonedFormat(value, sign, separate, lenient, policy);
  }

  /**
   * Returns a copy with another sign place.
   *
   * @param value the sign place
   * @return the new format
   */
  public ZonedFormat withSign(SignPlace value) {
    return new ZonedFormat(charset, value, separate, lenient, policy);
  }

  /**
   * Returns a copy with or without a separate sign character.
   *
   * @param value true for SIGN IS SEPARATE CHARACTER
   * @return the new format
   */
  public ZonedFormat withSeparate(boolean value) {
    return new ZonedFormat(charset, sign, value, lenient, policy);
  }

  /**
   * Returns a copy that accepts, or refuses, leading blanks.
   *
   * @param value true to decode leading blanks as zeros
   * @return the new format
   */
  public ZonedFormat withLenient(boolean value) {
    return new ZonedFormat(charset, sign, separate, value, policy);
  }

  /**
   * Returns a copy with another sign policy.
   *
   * @param value the policy
   * @return the new format
   */
  public ZonedFormat withPolicy(SignPolicy value) {
    return new ZonedFormat(charset, sign, separate, lenient, value);
  }
}
