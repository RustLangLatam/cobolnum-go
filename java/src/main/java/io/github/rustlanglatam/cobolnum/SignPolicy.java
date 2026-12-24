package io.github.rustlanglatam.cobolnum;

/**
 * Decides which sign nibbles and overpunch zones are valid when decoding packed and
 * zoned items and when classifying them (IS NUMERIC).
 */
public enum SignPolicy {
  /**
   * Accepts every sign the IBM hardware reads. A signed packed item takes A, C, E, F
   * as plus and B, D as minus; an unsigned one takes F or C. An EBCDIC overpunch takes
   * zones A, C, E, F as plus and B, D as minus. The manuals cited by the module do not
   * list the valid nibbles, so this is a choice of the module.
   */
  LENIENT,
  /**
   * Accepts only the signs this library writes: C or D on a signed packed item, F on
   * an unsigned one, zone C or D on an EBCDIC overpunch. For packed items this is the
   * GnuCOBOL IS NUMERIC test (verified against GnuCOBOL 3.1.2). ASCII overpunch has no
   * ambiguous zones, so both policies agree there.
   */
  STRICT
}
