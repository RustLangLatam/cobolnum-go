package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.Num;

/**
 * The source of an INITIALIZE ... REPLACING category: a number or text.
 *
 * @param number the numeric literal, null for text
 * @param text the text literal, used when {@code number} is null
 */
public record Value(Num number, String text) {
  /**
   * Creates a numeric literal.
   *
   * @param n the number
   * @return the value
   */
  public static Value number(Num n) {
    return new Value(n, "");
  }

  /**
   * Creates a text literal.
   *
   * @param s the text
   * @return the value
   */
  public static Value text(String s) {
    return new Value(null, s);
  }

  /**
   * Reports a numeric literal.
   *
   * @return true when this is a number
   */
  public boolean isNumber() {
    return number != null;
  }
}
