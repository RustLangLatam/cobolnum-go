package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigInteger;

/**
 * The numeric intrinsic functions that are exact in fixed point: ABS, SIGN, INTEGER,
 * INTEGER-PART, MOD, REM, MAX, MIN, ORD-MAX and ORD-MIN. SUM, RANGE, MEAN and MEDIAN
 * do arithmetic and are methods of {@link Ctx}; NUMVAL and its relatives are in
 * {@link Numval}.
 *
 * <p>The transcendental functions (SQRT, EXP, LOG, SIN and the others) have irrational
 * results and are out of scope, as are the date and time functions.
 */
public final class Intrinsics {
  private Intrinsics() {}

  /** ORs the failure flags of every argument into r. */
  static Num withFlags(Num r, Num... args) {
    Num out = r;
    for (Num a : args) {
      out = out.withFlags(a.isSizeError(), a.divZeroFlag(), a.isInvalid());
    }
    return out;
  }

  /** The result of a function called without its required arguments. */
  static Num invalidArgs() {
    return Num.failed(true, false, true);
  }

  private static Num intNum(BigInteger u) {
    return Num.placed(u, 0, Decimals.numDigits(u));
  }

  /**
   * FUNCTION ABS.
   *
   * @param n the argument
   * @return the absolute value, with the flags of {@code n}
   */
  public static Num abs(Num n) {
    return n.withUnscaled(n.unscaled().abs());
  }

  /**
   * FUNCTION SIGN.
   *
   * @param n the argument
   * @return -1, 0 or 1 as a number
   */
  public static Num sign(Num n) {
    return Num.of(n.signum()).inherit(n, n);
  }

  /**
   * FUNCTION INTEGER: the greatest integer not greater than the argument.
   * {@code INTEGER(-0.5)} is -1.
   *
   * @param n the argument
   * @return the integer
   */
  public static Num integer(Num n) {
    BigInteger u = Decimals.roundScale(n.unscaled(), n.scale(), 0, Rounding.TOWARD_LESSER).value();
    return intNum(u).inherit(n, n);
  }

  /**
   * FUNCTION INTEGER-PART: the argument with the fraction dropped, toward zero.
   *
   * @param n the argument
   * @return the integer part
   */
  public static Num integerPart(Num n) {
    BigInteger u = Decimals.roundScale(n.unscaled(), n.scale(), 0, Rounding.TRUNCATION).value();
    return intNum(u).inherit(n, n);
  }

  /**
   * FUNCTION MOD: {@code a - b * INTEGER(a / b)}. The result has the sign of
   * {@code b}, and operands may have decimals ({@code MOD(7.5, 2)} is 1.5).
   *
   * @param a the dividend
   * @param b the divisor
   * @return the modulus; a zero divisor gives a value flagged as divide by zero
   */
  public static Num mod(Num a, Num b) {
    if (b.signum() == 0 || Math.abs(a.scale() - b.scale()) > Decimals.MAX_SCALE_ABS) {
      return Num.failed(true, true, false).inherit(a, b);
    }
    BigInteger[] xy = Num.align(a, b);
    BigInteger r = xy[0].remainder(xy[1]);
    if (r.signum() != 0 && r.signum() != xy[1].signum()) {
      r = r.add(xy[1]);
    }
    return modResult(r, a, b);
  }

  /**
   * FUNCTION REM: {@code a - b * INTEGER-PART(a / b)}. The result has the sign of
   * {@code a}.
   *
   * @param a the dividend
   * @param b the divisor
   * @return the remainder; a zero divisor gives a value flagged as divide by zero
   */
  public static Num rem(Num a, Num b) {
    if (b.signum() == 0 || Math.abs(a.scale() - b.scale()) > Decimals.MAX_SCALE_ABS) {
      return Num.failed(true, true, false).inherit(a, b);
    }
    BigInteger[] xy = Num.align(a, b);
    return modResult(xy[0].remainder(xy[1]), a, b);
  }

  private static Num modResult(BigInteger r, Num a, Num b) {
    Num n = Num.raw(r, Num.maxScale(a, b));
    return Num.placed(r, n.scale(), n.intPlaces()).inherit(a, b);
  }

  /**
   * FUNCTION MAX: the greatest argument. With equal values the first wins. The
   * result carries the failure flags of every argument, not only of the selected one.
   *
   * @param first the first argument
   * @param rest the other arguments
   * @return the maximum
   */
  public static Num max(Num first, Num... rest) {
    Num m = first;
    for (Num n : rest) {
      if (n.compareTo(m) > 0) {
        m = n;
      }
    }
    return withFlags(withFlags(m, first), rest);
  }

  /**
   * FUNCTION MIN: the least argument. With equal values the first wins. Like
   * {@link #max}, the result carries the failure flags of every argument.
   *
   * @param first the first argument
   * @param rest the other arguments
   * @return the minimum
   */
  public static Num min(Num first, Num... rest) {
    Num m = first;
    for (Num n : rest) {
      if (n.compareTo(m) < 0) {
        m = n;
      }
    }
    return withFlags(withFlags(m, first), rest);
  }

  private static Num ordOf(Num[] args, boolean greatest) {
    if (args.length == 0) {
      return Num.of(0);
    }
    int at = 0;
    for (int i = 1; i < args.length; i++) {
      int c = args[i].compareTo(args[at]);
      if (greatest ? c > 0 : c < 0) {
        at = i;
      }
    }
    return withFlags(Num.of(at + 1L), args);
  }

  /**
   * FUNCTION ORD-MAX: the 1-based position of the greatest argument, the first one
   * when values tie (verified against GnuCOBOL). It is 0 without arguments.
   *
   * @param args the arguments
   * @return the position, as a number so that failure flags reach the result
   */
  public static Num ordMax(Num... args) {
    return ordOf(args, true);
  }

  /**
   * FUNCTION ORD-MIN: the 1-based position of the least argument, the first one when
   * values tie. It is 0 without arguments.
   *
   * @param args the arguments
   * @return the position, as a number so that failure flags reach the result
   */
  public static Num ordMin(Num... args) {
    return ordOf(args, false);
  }
}
