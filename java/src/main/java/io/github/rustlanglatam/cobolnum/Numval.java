package io.github.rustlanglatam.cobolnum;

import java.math.BigInteger;

/**
 * FUNCTION NUMVAL, NUMVAL-C, TEST-NUMVAL and TEST-NUMVAL-C.
 *
 * <p>NUMVAL reads a free-form numeric string:
 *
 * <pre>
 * spaces [sign spaces] digits [. digits] spaces
 * spaces digits [. digits] spaces [sign | CR | DB] spaces
 * </pre>
 *
 * <p>where sign is + or -, and CR or DB (uppercase only, verified against GnuCOBOL
 * 3.1.2) mean negative. A digit string has at most 38 digits and at least one. The scale
 * of the result is the number of fraction digits written. GnuCOBOL accepts a sign
 * between digits ("5.-1" is -5.1); the standard syntax, and this class, do not.
 */
public final class Numval {
  /** The longest digit string: the GnuCOBOL numeric literal length. */
  private static final int MAX_DIGITS = 38;

  private final String s;
  private final String currency;
  private final boolean c;
  private int i;

  private Numval(String s, String currency, boolean c) {
    this.s = s.isEmpty() ? " " : s;
    this.c = c;
    this.currency = c && currency.isEmpty() ? "$" : currency;
  }

  /**
   * FUNCTION NUMVAL.
   *
   * @param s the text
   * @return the value, with the scale of the fraction digits written
   * @throws FormatException when the text is invalid; the message names the position
   *     that {@link #test} reports (GnuCOBOL returns 0 instead)
   */
  public static Num numval(String s) {
    return value(s, "", false);
  }

  /**
   * FUNCTION NUMVAL-C: {@link #numval} plus an optional currency string before or after
   * the leading sign, and commas between integer digits, which are ignored
   * ({@code "$1,234.50"} is 1234.50). Several currency strings in one value are
   * rejected (GnuCOBOL accepts them; a choice of this library).
   *
   * @param s the text
   * @param currency the currency string; empty means "$"
   * @return the value
   * @throws FormatException when the text is invalid
   */
  public static Num numvalC(String s, String currency) {
    return value(s, currency, true);
  }

  /**
   * FUNCTION TEST-NUMVAL.
   *
   * @param s the text
   * @return 0 when {@code s} is valid for {@link #numval}, else the 1-based position of
   *     the first character that makes it invalid, or {@code length + 1} when it ends
   *     too soon; an empty string counts as one space
   */
  public static int test(String s) {
    return new Numval(s, "", false).parse().pos;
  }

  /**
   * FUNCTION TEST-NUMVAL-C.
   *
   * @param s the text
   * @param currency the currency string; empty means "$"
   * @return 0 when valid for {@link #numvalC}, else the position of the first bad character
   */
  public static int testC(String s, String currency) {
    return new Numval(s, currency, true).parse().pos;
  }

  private static Num value(String s, String currency, boolean c) {
    Result r = new Numval(s, currency, c).parse();
    if (r.pos != 0) {
      throw new FormatException("malformed numeric: NUMVAL string invalid at position " + r.pos);
    }
    return r.num;
  }

  private record Result(Num num, int pos) {}

  private static Result fail(int pos) {
    return new Result(Num.ZERO, pos);
  }

  private void spaces() {
    while (i < s.length() && s.charAt(i) == ' ') {
      i++;
    }
  }

  private int sign() {
    if (i < s.length() && (s.charAt(i) == '+' || s.charAt(i) == '-')) {
      int v = s.charAt(i) == '-' ? -1 : 1;
      i++;
      return v;
    }
    return 0;
  }

  private Result parse() {
    StringBuilder digits = new StringBuilder();
    int scale = 0;
    boolean seenDot = false;
    spaces();
    int lead = sign();
    spaces();
    int cur = -1;
    if (c && s.startsWith(currency, i)) {
      cur = i;
      i += currency.length();
      spaces();
      if (lead == 0) {
        lead = sign();
        spaces();
      }
    }
    boolean neg = lead < 0;
    int numChars = 0;
    scan:
    for (; i < s.length(); i++) {
      char ch = s.charAt(i);
      if (ch >= '0' && ch <= '9') {
        if (digits.length() == MAX_DIGITS) {
          return fail(i + 1);
        }
        digits.append(ch);
        numChars++;
        if (seenDot) {
          scale++;
        }
      } else if (ch == '.' && !seenDot) {
        seenDot = true;
        numChars++;
      } else if (!(c && ch == ',' && !seenDot && digits.length() > 0)) {
        break scan;
      }
    }
    if (numChars == 0) {
      if (cur >= 0 && i == s.length()) {
        return fail(cur + 1);
      }
      return fail(i + 1);
    }
    spaces();
    if (lead == 0 && i < s.length()) {
      if (s.charAt(i) == '+') {
        i++;
      } else if (s.charAt(i) == '-') {
        neg = true;
        i++;
      } else if (s.startsWith("CR", i) || s.startsWith("DB", i)) {
        neg = true;
        i += 2;
      } else if (s.charAt(i) == 'C' || s.charAt(i) == 'D') {
        return fail(i + 2);
      }
      spaces();
    }
    if (i < s.length()) {
      return fail(i + 1);
    }
    if (digits.length() == 0) {
      return fail(i + 1);
    }
    BigInteger u = new BigInteger(digits.toString());
    return new Result(Num.placed(neg ? u.negate() : u, scale, digits.length() - scale), 0);
  }
}
