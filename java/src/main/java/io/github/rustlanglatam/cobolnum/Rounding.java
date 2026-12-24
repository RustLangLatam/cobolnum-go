package io.github.rustlanglatam.cobolnum;

/**
 * The ROUNDED phrase of a COBOL arithmetic statement. A store without the phrase
 * uses {@link #TRUNCATION}.
 *
 * <p>Examples for the value 2.5 stored with no decimals (the table for -2.5 is in
 * {@code java/docs/rounding-and-size-errors.md}): TRUNCATION gives 2, NEAREST_AWAY_FROM_ZERO gives 3, NEAREST_EVEN
 * gives 2, NEAREST_TOWARD_ZERO gives 2, AWAY_FROM_ZERO gives 3, TOWARD_GREATER
 * gives 3, TOWARD_LESSER gives 2.
 */
public enum Rounding {
  /** Drops the low-order digits. This is the default store. */
  TRUNCATION,
  /** Rounds to the nearest value; a tie goes away from zero. This is plain ROUNDED. */
  NEAREST_AWAY_FROM_ZERO,
  /** Rounds any dropped non-zero digit up in magnitude. */
  AWAY_FROM_ZERO,
  /** Rounds to the nearest value; a tie goes to the even neighbor. */
  NEAREST_EVEN,
  /** Rounds to the nearest value; a tie goes toward zero. */
  NEAREST_TOWARD_ZERO,
  /** Rounds toward positive infinity (ROUNDED MODE TOWARD-GREATER). */
  TOWARD_GREATER,
  /** Rounds toward negative infinity (ROUNDED MODE TOWARD-LESSER). */
  TOWARD_LESSER,
  /** Raises a size error when any non-zero digit would be dropped. */
  PROHIBITED;

  /**
   * Plain {@code ROUNDED}: IBM Enterprise COBOL and COBOL 2014 default to
   * NEAREST-AWAY-FROM-ZERO.
   */
  public static final Rounding ROUNDED = NEAREST_AWAY_FROM_ZERO;
}
