package io.github.rustlanglatam.cobolnum.edit;

/**
 * The compile-time clauses that change how a picture reads and how a receiver behaves:
 * SPECIAL-NAMES DECIMAL-POINT IS COMMA, CURRENCY SIGN, BLANK WHEN ZERO and JUSTIFIED
 * RIGHT. Instances are immutable; the {@code with} methods return modified copies.
 *
 * <pre>{@code
 * EditOptions o = EditOptions.DEFAULT.withDecimalPointIsComma(true).withCurrency("EUR", 'U');
 * }</pre>
 */
public final class EditOptions {
  /** The defaults: point as decimal point, currency "$", no BLANK WHEN ZERO, no JUSTIFIED. */
  public static final EditOptions DEFAULT = new EditOptions(false, "", (char) 0, false, false);

  private final boolean decimalPointIsComma;
  private final String currency;
  private final char currencySymbol;
  private final boolean blankWhenZero;
  private final boolean justifiedRight;

  private EditOptions(
      boolean decimalPointIsComma,
      String currency,
      char currencySymbol,
      boolean blankWhenZero,
      boolean justifiedRight) {
    this.decimalPointIsComma = decimalPointIsComma;
    this.currency = currency;
    this.currencySymbol = currencySymbol;
    this.blankWhenZero = blankWhenZero;
    this.justifiedRight = justifiedRight;
  }

  /**
   * Reports DECIMAL-POINT IS COMMA: the comma is the decimal point and the period the
   * grouping insertion character.
   *
   * @return true when the comma is the decimal point
   */
  public boolean isDecimalPointComma() {
    return decimalPointIsComma;
  }

  /**
   * Returns the CURRENCY SIGN string.
   *
   * @return the string; empty means "$"
   */
  public String currency() {
    return currency;
  }

  /**
   * Returns the PICTURE SYMBOL character of the currency sign.
   *
   * @return the symbol; 0 means the currency itself when it is one character
   */
  public char currencySymbol() {
    return currencySymbol;
  }

  /**
   * Reports the BLANK WHEN ZERO clause (numeric-edited only).
   *
   * @return true when the clause is present
   */
  public boolean isBlankWhenZero() {
    return blankWhenZero;
  }

  /**
   * Reports JUSTIFIED RIGHT (alphabetic and alphanumeric only).
   *
   * @return true when the clause is present
   */
  public boolean isJustifiedRight() {
    return justifiedRight;
  }

  /**
   * Returns a copy with DECIMAL-POINT IS COMMA set or cleared.
   *
   * @param value true for the comma as decimal point
   * @return the new options
   */
  public EditOptions withDecimalPointIsComma(boolean value) {
    return new EditOptions(value, currency, currencySymbol, blankWhenZero, justifiedRight);
  }

  /**
   * Returns a copy with a CURRENCY SIGN that is also its own picture symbol. The string
   * may be one printable ASCII character.
   *
   * @param value the currency string; empty means "$"
   * @return the new options
   */
  public EditOptions withCurrency(String value) {
    return new EditOptions(decimalPointIsComma, value, (char) 0, blankWhenZero, justifiedRight);
  }

  /**
   * Returns a copy with a CURRENCY SIGN string and its PICTURE SYMBOL character, as in
   * {@code CURRENCY SIGN IS "EUR" WITH PICTURE SYMBOL "U"}.
   *
   * @param value the currency string, printable ASCII
   * @param symbol the picture symbol; required when the string is longer than one character
   * @return the new options
   */
  public EditOptions withCurrency(String value, char symbol) {
    return new EditOptions(decimalPointIsComma, value, symbol, blankWhenZero, justifiedRight);
  }

  /**
   * Returns a copy with BLANK WHEN ZERO set or cleared.
   *
   * @param value true for the clause
   * @return the new options
   */
  public EditOptions withBlankWhenZero(boolean value) {
    return new EditOptions(decimalPointIsComma, currency, currencySymbol, value, justifiedRight);
  }

  /**
   * Returns a copy with JUSTIFIED RIGHT set or cleared.
   *
   * @param value true for the clause
   * @return the new options
   */
  public EditOptions withJustifiedRight(boolean value) {
    return new EditOptions(decimalPointIsComma, currency, currencySymbol, blankWhenZero, value);
  }
}
