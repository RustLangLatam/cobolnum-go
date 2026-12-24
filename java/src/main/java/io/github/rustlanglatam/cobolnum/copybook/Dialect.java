package io.github.rustlanglatam.cobolnum.copybook;

/** The compiler whose storage rules a layout follows. */
public enum Dialect {
  /**
   * IBM Enterprise COBOL for z/OS: binary items are sized from the halfword (1 to 4
   * digits 2 bytes, 5 to 9 digits 4, 10 to 18 digits 8), a POINTER is 4 bytes (LP(32)),
   * and SYNCHRONIZED follows the slack-byte algorithm of the Language Reference.
   */
  IBM,
  /**
   * GnuCOBOL 3.1.2 with its default options: binary items are sized 1, 2, 4, 8, a POINTER
   * is 8 bytes, each synchronized item sits on a boundary equal to its size, and SYNC on
   * a group is not inherited.
   */
  GNU_COBOL
}
