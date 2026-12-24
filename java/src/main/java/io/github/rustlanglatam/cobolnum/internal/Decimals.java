package io.github.rustlanglatam.cobolnum.internal;

import io.github.rustlanglatam.cobolnum.Rounding;
import java.math.BigInteger;

/** Integer helpers for scaled decimals: powers of ten, digit counts and rounding. */
public final class Decimals {
  /** Largest absolute scale of a number; a resource guard, not a COBOL limit. */
  public static final int MAX_SCALE_ABS = 4096;

  private static final int CACHED = 96;
  private static final BigInteger[] TABLE = new BigInteger[CACHED + 1];

  static {
    BigInteger v = BigInteger.ONE;
    for (int i = 0; i <= CACHED; i++) {
      TABLE[i] = v;
      v = v.multiply(BigInteger.TEN);
    }
  }

  private Decimals() {}

  /** The result of {@link #roundScale}: the value and whether digits were dropped. */
  public record Scaled(BigInteger value, boolean dropped) {}

  /**
   * Returns 10 raised to {@code e}; a negative {@code e} is treated as 0.
   *
   * @param e the exponent
   * @return the power of ten (a shared, immutable value)
   */
  public static BigInteger pow10(int e) {
    if (e < 0) {
      e = 0;
    }
    if (e <= CACHED) {
      return TABLE[e];
    }
    return BigInteger.TEN.pow(e);
  }

  /**
   * Counts the decimal digits of {@code |u|}, 1 for zero.
   *
   * @param u the value
   * @return the digit count
   */
  public static int numDigits(BigInteger u) {
    if (u.signum() == 0) {
      return 1;
    }
    BigInteger a = u.abs();
    // 0.30103 is slightly above log10(2), so the estimate can be one too high
    // for bit lengths past about 13300: correct it on both sides.
    int est = (int) ((a.bitLength() - 1) * 30103L / 100000L) + 1;
    if (est > 1 && a.compareTo(pow10(est - 1)) < 0) {
      return est - 1;
    }
    return a.compareTo(pow10(est)) >= 0 ? est + 1 : est;
  }

  /**
   * Re-expresses {@code u} (at scale {@code from}) at scale {@code to}.
   *
   * @param u the unscaled value, never modified
   * @param from the current scale
   * @param to the target scale
   * @param mode the rounding applied when digits are dropped
   * @return the new unscaled value and whether non-zero digits were dropped
   */
  public static Scaled roundScale(BigInteger u, int from, int to, Rounding mode) {
    if (to >= from) {
      return new Scaled(u.multiply(pow10(to - from)), false);
    }
    if (u.signum() == 0) {
      return new Scaled(BigInteger.ZERO, false);
    }
    BigInteger q;
    BigInteger r;
    BigInteger div = null;
    int drop = from - to;
    if (drop > numDigits(u) + 1) {
      q = BigInteger.ZERO;
      r = u;
    } else {
      div = pow10(drop);
      BigInteger[] qr = u.divideAndRemainder(div);
      q = qr[0];
      r = qr[1];
    }
    if (r.signum() == 0) {
      return new Scaled(q, false);
    }
    int sign = u.signum();
    int half = -1;
    if (div != null) {
      half = r.abs().shiftLeft(1).compareTo(div);
    }
    if (roundUp(mode, sign, half, q.testBit(0))) {
      q = q.add(BigInteger.valueOf(sign));
    }
    return new Scaled(q, true);
  }

  /**
   * Says whether a truncated quotient moves one unit away from zero.
   *
   * @param mode the rounding mode
   * @param sign the sign of the value
   * @param half the comparison of the dropped part with one half (-1, 0, 1)
   * @param odd whether the truncated quotient is odd
   * @return true when the magnitude grows by one unit
   */
  public static boolean roundUp(Rounding mode, int sign, int half, boolean odd) {
    switch (mode) {
      case NEAREST_AWAY_FROM_ZERO:
        return half >= 0;
      case AWAY_FROM_ZERO:
        return true;
      case NEAREST_EVEN:
        return half > 0 || (half == 0 && odd);
      case NEAREST_TOWARD_ZERO:
        return half > 0;
      case TOWARD_GREATER:
        return sign > 0;
      case TOWARD_LESSER:
        return sign < 0;
      default:
        return false;
    }
  }

  /**
   * Reverses a byte array in place.
   *
   * @param b the array
   */
  public static void reverse(byte[] b) {
    for (int i = 0, j = b.length - 1; i < j; i++, j--) {
      byte t = b[i];
      b[i] = b[j];
      b[j] = t;
    }
  }

  /**
   * Writes {@code value} into {@code out} big-endian, left-padded with zeros.
   *
   * @param value a non-negative value that fits {@code out}
   * @param out the destination
   */
  public static void fillBytes(BigInteger value, byte[] out) {
    byte[] raw = value.toByteArray();
    int skip = raw.length > 1 && raw[0] == 0 ? 1 : 0;
    int n = raw.length - skip;
    System.arraycopy(raw, skip, out, out.length - n, n);
  }
}
