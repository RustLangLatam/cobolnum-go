package io.github.rustlanglatam.cobolnum;

/** The result of the numeric class tests (IS NUMERIC, POSITIVE, NEGATIVE, ZERO) on stored bytes. */
public enum NumericClass {
  /**
   * The bytes are not a valid number of the picture. IS NUMERIC is false, and so are
   * IS POSITIVE, IS NEGATIVE and IS ZERO. GnuCOBOL evaluates garbage bytes to an
   * arbitrary sign; this library does not copy that.
   */
  NOT_NUMERIC,
  /** A valid number equal to zero, including a negative zero. */
  ZERO,
  /** A valid number greater than zero. */
  POSITIVE,
  /** A valid number less than zero. */
  NEGATIVE;

  /**
   * Reports IS NUMERIC.
   *
   * @return true unless the bytes are not a valid number
   */
  public boolean isNumeric() {
    return this != NOT_NUMERIC;
  }

  /**
   * Reports IS POSITIVE.
   *
   * @return true when the value is greater than zero
   */
  public boolean isPositive() {
    return this == POSITIVE;
  }

  /**
   * Reports IS NEGATIVE. A negative zero (sign D on zero digits) is {@link #ZERO}, as
   * in GnuCOBOL.
   *
   * @return true when the value is less than zero
   */
  public boolean isNegative() {
    return this == NEGATIVE;
  }

  /**
   * Reports IS ZERO.
   *
   * @return true when the value is a valid zero
   */
  public boolean isZero() {
    return this == ZERO;
  }
}
