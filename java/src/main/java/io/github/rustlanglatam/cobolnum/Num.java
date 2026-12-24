package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigDecimal;
import java.math.BigInteger;

/**
 * An exact decimal intermediate: {@code unscaled * 10^-scale}. It is the value of a
 * COBOL expression before it is stored into a picture.
 *
 * <p>A {@code Num} is immutable. Its failure flags are sticky: once an operation
 * overflows or divides by zero, every {@code Num} derived from it carries the flag,
 * and a store reports it. A whole {@code COMPUTE} is therefore checked once, at the
 * store. A division by zero additionally sets the zero-divisor flag: such a result
 * has no value and is never stored, unlike an overflow, which COBOL stores
 * truncated.
 *
 * <pre>{@code
 * Num a = Num.parse("12.50");
 * Num b = Num.of(3);
 * Ctx.GNU_EXTEND.mul(a, b).toBigDecimal();   // 37.50
 * }</pre>
 */
public final class Num implements Comparable<Num> {
  /** The value 0 with no declared places. */
  /** The value zero, with no flags set. */
  public static final Num ZERO = new Num(BigInteger.ZERO, 0, false, false, false, 0, false);

  private static final int MAX_PARSE_LEN = 80;

  private final BigInteger u;
  private final int scale;
  private final boolean sizeErr;
  private final boolean divZero;
  private final boolean invalid;
  private final int ip;
  private final boolean ipSet;

  private Num(
      BigInteger u,
      int scale,
      boolean sizeErr,
      boolean divZero,
      boolean invalid,
      int ip,
      boolean ipSet) {
    this.u = u;
    this.scale = scale;
    this.sizeErr = sizeErr;
    this.divZero = divZero;
    this.invalid = invalid;
    this.ip = ip;
    this.ipSet = ipSet;
  }

  /** Builds a value with every field given; used inside the package. */
  static Num make(
      BigInteger u,
      int scale,
      boolean sizeErr,
      boolean divZero,
      boolean invalid,
      int ip,
      boolean ipSet) {
    return new Num(u == null ? BigInteger.ZERO : u, scale, sizeErr, divZero, invalid, ip, ipSet);
  }

  /** A value with no flags and no declared places. */
  static Num raw(BigInteger u, int scale) {
    return new Num(u, scale, false, false, false, 0, false);
  }

  /** A value with no flags and the given declared integer places. */
  static Num placed(BigInteger u, int scale, int ip) {
    return new Num(u, scale, false, false, false, ip, true);
  }

  /** A value whose only content is failure flags. */
  static Num failed(boolean sizeErr, boolean divZero, boolean invalid) {
    return new Num(BigInteger.ZERO, 0, sizeErr, divZero, invalid, 0, false);
  }

  /**
   * Returns {@code v} as a scale-0 number.
   *
   * @param v the integer value
   * @return the number
   */
  public static Num of(long v) {
    BigInteger u = BigInteger.valueOf(v);
    return placed(u, 0, Decimals.numDigits(u));
  }

  /**
   * Reads plain decimal text: an optional sign, digits, and an optional point with
   * digits. No exponent, no grouping, no float syntax. The scale of the result is the
   * number of fraction digits written, so "0.040" has scale 3. Text longer than 80
   * characters is refused.
   *
   * @param s the text, for example "-12.30"
   * @return the exact value
   * @throws FormatException when the text is empty, too long or not a plain decimal
   */
  public static Num parse(String s) {
    if (s.isEmpty() || s.length() > MAX_PARSE_LEN) {
      throw new FormatException("malformed numeric: length " + s.length());
    }
    int i = 0;
    boolean neg = false;
    if (s.charAt(0) == '+' || s.charAt(0) == '-') {
      neg = s.charAt(0) == '-';
      i = 1;
    }
    StringBuilder digits = new StringBuilder();
    int scale = 0;
    boolean seenDot = false;
    for (; i < s.length(); i++) {
      char c = s.charAt(i);
      if (c >= '0' && c <= '9') {
        digits.append(c);
        if (seenDot) {
          scale++;
        }
      } else if (c == '.' && !seenDot) {
        seenDot = true;
      } else {
        throw new FormatException("malformed numeric: \"" + s + "\"");
      }
    }
    if (digits.length() == 0) {
      throw new FormatException("malformed numeric: \"" + s + "\"");
    }
    BigInteger u = new BigInteger(digits.toString());
    if (neg) {
      u = u.negate();
    }
    // A literal has the picture of the digits as written: "0.040" has 1 integer and 3 decimal places.
    return placed(u, scale, digits.length() - scale);
  }

  /**
   * Converts a {@link BigDecimal} to a number with the same value and scale.
   *
   * @param d the decimal
   * @return the exact value
   * @throws FormatException when the scale is beyond plus or minus 4096 or the value has
   *     more than 4096 digits
   */
  public static Num of(BigDecimal d) {
    if (Math.abs((long) d.scale()) > Decimals.MAX_SCALE_ABS
        || d.precision() > Decimals.MAX_SCALE_ABS) {
      throw new FormatException(
          "malformed numeric: scale " + d.scale() + " or precision " + d.precision() + " is too large");
    }
    BigInteger unscaled = d.unscaledValue();
    return placed(unscaled, d.scale(), Math.max(0, Decimals.numDigits(unscaled) - d.scale()));
  }

  BigInteger unscaled() {
    return u;
  }

  int scale() {
    return scale;
  }

  int ip() {
    return ip;
  }

  boolean ipSet() {
    return ipSet;
  }

  /**
   * Reports whether the value is the result of a division by zero or of an
   * intermediate overflow.
   *
   * @return true when the size-error flag is set
   */
  public boolean isSizeError() {
    return sizeErr;
  }

  /**
   * Reports whether a division by zero produced (or fed) the value. Such a value
   * must not be stored: {@link Dec#set} leaves the receiver unchanged.
   *
   * @return true for a zero-divisor result
   */
  public boolean isDivideByZero() {
    return divZero && !invalid;
  }

  /**
   * Reports whether the value is the result of a programming error rather than of the
   * data. It is never stored and is reported as a size error, but it is not a
   * zero-divisor result. The sources of an invalid value are an IBM-family
   * {@link Ctx} used without {@link Ctx#stmt}, a zero or unusable {@code Ctx},
   * {@link Ctx#pow} with an irrational result, {@link Ctx#sum}, {@link Ctx#mean},
   * {@link Ctx#range} or {@link Ctx#median} without arguments, {@link Dec#num} of an
   * invalid {@code Dec}, and any value derived from an invalid one.
   *
   * @return true when the value is invalid
   */
  public boolean isInvalid() {
    return invalid;
  }

  boolean divZeroFlag() {
    return divZero;
  }

  /**
   * Returns the sign of the value.
   *
   * @return -1, 0 or 1
   */
  public int signum() {
    return u.signum();
  }

  /**
   * Compares two numbers by value, ignoring scale. A COBOL relational condition is
   * exactly this: numeric comparison, never string comparison. Failure flags are not
   * compared, so this order is not consistent with {@link #equals}: a size-error
   * {@code 5} and a clean {@code 5} compare as 0 and are not equal. Do not use a
   * {@code Num} as a key of a sorted set or map when flags can differ.
   *
   * @param o the other number
   * @return -1, 0 or 1
   */
  @Override
  public int compareTo(Num o) {
    BigInteger[] ab = align(this, o);
    return ab[0].compareTo(ab[1]);
  }

  /**
   * Returns the negated number, with the same flags and places.
   *
   * @return {@code -this}
   */
  public Num negate() {
    return new Num(u.negate(), scale, sizeErr, divZero, invalid, ip, ipSet);
  }

  /**
   * Converts to a {@link BigDecimal} of the same value and scale. A negative scale
   * (trailing P positions) is kept.
   *
   * @return the exact value; failure flags are dropped
   */
  public BigDecimal toBigDecimal() {
    return new BigDecimal(u, scale);
  }

  /** Returns a copy with the size-error flag set. */
  Num withSizeError() {
    return new Num(u, scale, true, divZero, invalid, ip, ipSet);
  }

  /** Returns a copy with the given unscaled value and the other fields kept. */
  Num withUnscaled(BigInteger value) {
    return new Num(value, scale, sizeErr, divZero, invalid, ip, ipSet);
  }

  /** Returns a copy with the given failure flags OR-ed in. */
  Num withFlags(boolean se, boolean dz, boolean inv) {
    return new Num(u, scale, sizeErr || se, divZero || dz, invalid || inv, ip, ipSet);
  }

  /** Returns a copy with the failure flags of two operands OR-ed in. */
  Num inherit(Num a, Num b) {
    return withFlags(a.sizeErr || b.sizeErr, a.divZero || b.divZero, a.invalid || b.invalid);
  }

  /** Returns a copy with the sticky flags cleared. */
  Num clearedFlags() {
    return new Num(u, scale, false, false, false, ip, ipSet);
  }

  /** Both unscaled values at the larger scale. */
  static BigInteger[] align(Num a, Num b) {
    if (a.scale == b.scale) {
      return new BigInteger[] {a.u, b.u};
    }
    if (a.scale < b.scale) {
      return new BigInteger[] {a.u.multiply(Decimals.pow10(b.scale - a.scale)), b.u};
    }
    return new BigInteger[] {a.u, b.u.multiply(Decimals.pow10(a.scale - b.scale))};
  }

  static int maxScale(Num a, Num b) {
    return Math.max(a.scale, b.scale);
  }

  /**
   * Integer digits and total digit positions. Leading fraction zeros occupy
   * positions, and a negative scale adds integer positions.
   */
  int[] positions() {
    int d = Decimals.numDigits(u);
    int intDigits = Math.max(0, d - scale);
    int total = intDigits + (scale > 0 ? scale : 0);
    return new int[] {intDigits, total};
  }

  int intPlaces() {
    return positions()[0];
  }

  /** The declared integer and decimal places (IBM rules). */
  int[] places() {
    int d = Math.max(0, scale);
    if (ipSet) {
      return new int[] {ip, d};
    }
    return new int[] {Math.max(0, Decimals.numDigits(u) - scale), d};
  }

  /** Reports a value equal to +1 or -1 however many decimals it has: 1 or -1, else 0. */
  int unitSign() {
    if (scale < 0 || scale > Decimals.MAX_SCALE_ABS || u.abs().compareTo(Decimals.pow10(scale)) != 0) {
      return 0;
    }
    return u.signum();
  }

  /**
   * Compares by value and flags. The value ignores scale (2.0 equals 2.00) and the
   * flags are size error, divide by zero and invalid; {@link #compareTo} ignores the flags.
   *
   * @param o the other object
   * @return true for a {@code Num} with the same value and the same failure flags
   */
  @Override
  public boolean equals(Object o) {
    if (this == o) {
      return true;
    }
    return o instanceof Num n
        && compareTo(n) == 0
        && sizeErr == n.sizeErr
        && divZero == n.divZero
        && invalid == n.invalid;
  }

  @Override
  public int hashCode() {
    return u.signum() == 0 ? 0 : toBigDecimal().stripTrailingZeros().hashCode();
  }

  /**
   * Renders the value as plain decimal text, with a flag suffix when a failure flag is set.
   *
   * @return text such as "12.50" or "0 [size error]"
   */
  @Override
  public String toString() {
    String s = toBigDecimal().toPlainString();
    if (invalid) {
      return s + " [invalid]";
    }
    if (divZero) {
      return s + " [divide by zero]";
    }
    return sizeErr ? s + " [size error]" : s;
  }
}
