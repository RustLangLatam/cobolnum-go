package io.github.rustlanglatam.cobolnum;

/** The compiler whose rules evaluate the intermediate results of a COMPUTE. */
public enum Dialect {
  /**
   * GnuCOBOL behavior: addition, subtraction and multiplication are exact, a
   * quotient keeps every digit the limit allows, and only the total is capped at
   * the digit limit of the {@link Ctx}.
   */
  EXACT,
  /**
   * IBM Enterprise COBOL for z/OS 6.4 Programming Guide, Appendix A: every
   * operation carries a computed number of integer and decimal places, so an inner
   * quotient is truncated before the next operation.
   */
  IBM,
  /**
   * ILE COBOL for IBM i, Language Reference Appendix B, Tables 42 and 43: the
   * places of {@link #IBM} with the integer places of a division and the
   * even-to-odd rule of Table 43 note 2.
   */
  IBM_ILE
}
