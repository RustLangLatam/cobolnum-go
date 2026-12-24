package io.github.rustlanglatam.cobolnum;

/** The character set of a zoned decimal (USAGE DISPLAY) item. */
public enum ZonedCharset {
  /** Digit bytes F0 to F9; an overpunched sign is the zone nibble C (plus) or D (minus). */
  EBCDIC,
  /**
   * Digit bytes 30 to 39; a negative sign overpunches the sign digit as 'p' to 'y'
   * (0x70 plus the digit) and a positive one stays a plain digit. This is the
   * GnuCOBOL default.
   */
  ASCII,
  /**
   * The EBCDIC overpunch characters as ASCII text, as written by mainframe to ASCII
   * file transfers: positive '{' (0) and 'A' to 'I' (1 to 9), negative '}' (0) and
   * 'J' to 'R' (1 to 9). Plain digits decode as positive.
   */
  ASCII_TRANSLATED
}
