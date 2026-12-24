package io.github.rustlanglatam.cobolnum.copybook;

/**
 * How a copybook is read and laid out. {@link #DEFAULT} is fixed format, IBM storage
 * rules and the default currency sign. Instances are immutable; the {@code with} methods
 * return modified copies.
 *
 * <pre>{@code
 * CopybookOptions o = CopybookOptions.DEFAULT.withFormat(Format.FREE).withDialect(Dialect.GNU_COBOL);
 * }</pre>
 */
public final class CopybookOptions {
  /** Fixed format, {@link Dialect#IBM}, default pointer size, default currency. */
  public static final CopybookOptions DEFAULT =
      new CopybookOptions(Format.FIXED, Dialect.IBM, 0, false, false, "", (char) 0);

  private final Format format;
  private final Dialect dialect;
  private final int pointerSize;
  private final boolean omittedMinZero;
  private final boolean decimalPointIsComma;
  private final String currency;
  private final char currencySymbol;

  private CopybookOptions(
      Format format,
      Dialect dialect,
      int pointerSize,
      boolean omittedMinZero,
      boolean decimalPointIsComma,
      String currency,
      char currencySymbol) {
    this.format = format;
    this.dialect = dialect;
    this.pointerSize = pointerSize;
    this.omittedMinZero = omittedMinZero;
    this.decimalPointIsComma = decimalPointIsComma;
    this.currency = currency;
    this.currencySymbol = currencySymbol;
  }

  /**
   * Returns the source format.
   *
   * @return the format
   */
  public Format format() {
    return format;
  }

  /**
   * Returns the compiler whose storage rules apply.
   *
   * @return the dialect
   */
  public Dialect dialect() {
    return dialect;
  }

  /**
   * Returns the size override of POINTER items.
   *
   * @return the size in bytes; 0 means 4 for IBM and 8 for GnuCOBOL
   */
  public int pointerSize() {
    return pointerSize;
  }

  /**
   * Reports whether {@code OCCURS n DEPENDING ON} (without TO) has a minimum of 0.
   *
   * @return true for a minimum of 0, false for the Language Reference's 1
   */
  public boolean isOmittedMinZero() {
    return omittedMinZero;
  }

  /**
   * Reports DECIMAL-POINT IS COMMA, passed to the picture parser.
   *
   * @return true when the comma is the decimal point
   */
  public boolean isDecimalPointComma() {
    return decimalPointIsComma;
  }

  /**
   * Returns the CURRENCY SIGN string passed to the picture parser.
   *
   * @return the string, empty for "$"
   */
  public String currency() {
    return currency;
  }

  /**
   * Returns the PICTURE SYMBOL of the currency sign.
   *
   * @return the symbol, 0 for none
   */
  public char currencySymbol() {
    return currencySymbol;
  }

  /**
   * Returns a copy with another source format.
   *
   * @param value the format
   * @return the new options
   */
  public CopybookOptions withFormat(Format value) {
    return new CopybookOptions(
        value, dialect, pointerSize, omittedMinZero, decimalPointIsComma, currency, currencySymbol);
  }

  /**
   * Returns a copy with another dialect.
   *
   * @param value the dialect
   * @return the new options
   */
  public CopybookOptions withDialect(Dialect value) {
    return new CopybookOptions(
        format, value, pointerSize, omittedMinZero, decimalPointIsComma, currency, currencySymbol);
  }

  /**
   * Returns a copy with another POINTER size.
   *
   * @param bytes the size in bytes, 0 for the dialect default
   * @return the new options
   */
  public CopybookOptions withPointerSize(int bytes) {
    return new CopybookOptions(
        format, dialect, bytes, omittedMinZero, decimalPointIsComma, currency, currencySymbol);
  }

  /**
   * Returns a copy that gives {@code OCCURS n DEPENDING ON}, written without TO, a minimum
   * of 0 instead of 1. The IBM Enterprise COBOL for z/OS 6.4 Language Reference assumes 1;
   * real files often hold a count of 0. The TO form is not affected.
   *
   * @param value true for a minimum of 0
   * @return the new options
   */
  public CopybookOptions withOmittedMinZero(boolean value) {
    return new CopybookOptions(
        format, dialect, pointerSize, value, decimalPointIsComma, currency, currencySymbol);
  }

  /**
   * Returns a copy with DECIMAL-POINT IS COMMA set or cleared.
   *
   * @param value true for the comma as decimal point
   * @return the new options
   */
  public CopybookOptions withDecimalPointIsComma(boolean value) {
    return new CopybookOptions(
        format, dialect, pointerSize, omittedMinZero, value, currency, currencySymbol);
  }

  /**
   * Returns a copy with a CURRENCY SIGN and its PICTURE SYMBOL.
   *
   * @param value the currency string, empty for "$"
   * @param symbol the picture symbol, 0 for none
   * @return the new options
   */
  public CopybookOptions withCurrency(String value, char symbol) {
    return new CopybookOptions(
        format, dialect, pointerSize, omittedMinZero, decimalPointIsComma, value, symbol);
  }
}
