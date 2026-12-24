package io.github.rustlanglatam.cobolnum;

/**
 * The rule that gives the byte width of a COMP, BINARY or COMP-5 item from its
 * digit count. Compilers differ; the three rules are the values of the GnuCOBOL
 * {@code binary-size} option.
 */
public enum BinarySize {
  /** GnuCOBOL default: 1 to 2 digits take 1 byte, 3 to 4 take 2, 5 to 9 take 4, 10 to 18 take 8. */
  SIZE_1_2_4_8,
  /**
   * Starts at the halfword: 1 to 4 digits take 2 bytes, 5 to 9 take 4, 10 to 18
   * take 8. IBM Enterprise COBOL sizes binary items this way, and so does GnuCOBOL
   * with {@code -std=ibm}, {@code -std=mvs} or {@code -std=rm}.
   */
  SIZE_2_4_8,
  /** GnuCOBOL "1-8" ({@code -std=mf}): the smallest width of 1 to 8 bytes that holds every PIC value. */
  SIZE_1_TO_8
}
