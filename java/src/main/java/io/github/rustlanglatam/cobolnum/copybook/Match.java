package io.github.rustlanglatam.cobolnum.copybook;

/** How a {@link Replacement} compares its text with the source. */
public enum Match {
  /**
   * Replaces a run of text-words equal to the {@code from} text (REPLACING ==a== BY
   * ==b==). Words compare without regard to case; literals compare by content and prefix,
   * not by their delimiter.
   */
  WHOLE,
  /**
   * Replaces the leading characters of a word (REPLACING LEADING ==a== BY ==b==). It is a
   * COBOL 2002 and IBM feature that older compilers lack, so this module treats it as an
   * extension: both texts must be a single word.
   */
  LEADING,
  /** Like {@link #LEADING}, for the trailing characters of a word. */
  TRAILING
}
