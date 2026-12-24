package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigInteger;

/**
 * Exponentiation ({@code COMPUTE ... = base ** exponent}).
 *
 * <p>Exact dialect, verified against GnuCOBOL 3.1.2 by the golden cases:
 * an integer exponent is exact and a negative one is 1 divided by the power;
 * {@code 0 ** 0} is 1 with the size-error condition; {@code 0 ** x} is 0 for a
 * non-zero x; a negative base with a fractional exponent is a size error; a positive
 * base with a fractional exponent is exact when the result is rational and invalid
 * otherwise (GnuCOBOL approximates, this library never does).
 *
 * <p>IBM and ILE (Chosen: the manuals state the places of + - * / only): a positive
 * integer exponent n is n-1 multiplications under the statement's context, so each
 * step follows the places and truncation table; a negative exponent is 1 divided by
 * that power, and {@code 0 ** negative} is a zero divisor.
 */
final class Powers {
  /** Bounds the size of an exact power before it is computed. */
  private static final int MAX_POW_BITS = 16384;

  /** Bounds the repeated multiplications of the IBM path. */
  private static final int MAX_POW_ITER = 4096;

  private Powers() {}

  static Num pow(Ctx c, Num base, Num exp) {
    if (base.isSizeError() || exp.isSizeError() || base.divZeroFlag() || exp.divZeroFlag()) {
      return Num.failed(true, base.divZeroFlag() || exp.divZeroFlag(), false);
    }
    BigInteger[] trimmed = new BigInteger[1];
    int ed = trim(exp, trimmed);
    BigInteger en = trimmed[0];
    if (en.signum() == 0) {
      Num one = Num.of(1);
      return base.signum() == 0 ? one.withSizeError() : one;
    }
    if (base.signum() == 0) {
      if (en.signum() < 0 && c.dialect != Dialect.EXACT) {
        return Num.failed(true, true, false);
      }
      return Num.placed(BigInteger.ZERO, 0, 1);
    }
    if (ed == 0) {
      return powInt(c, base, en);
    }
    if (base.signum() < 0) {
      return Num.failed(true, false, false);
    }
    if (base.unitSign() == 1) {
      return Num.of(1);
    }
    return powFrac(c, base, en, ed);
  }

  /** Reduces the exponent to p / 10^s without trailing zeros; returns s and stores p. */
  private static int trim(Num e, BigInteger[] out) {
    BigInteger p = e.unscaled();
    int s = e.scale();
    while (s > 0) {
      BigInteger[] qr = p.divideAndRemainder(BigInteger.TEN);
      if (qr[1].signum() != 0) {
        break;
      }
      p = qr[0];
      s--;
    }
    if (s < 0) {
      p = p.multiply(Decimals.pow10(-s));
      s = 0;
    }
    out[0] = p;
    return s;
  }

  private static Num powInt(Ctx c, Num base, BigInteger n) {
    int us = base.unitSign();
    if (us != 0) {
      return us < 0 && n.testBit(0) ? Num.of(-1) : Num.of(1);
    }
    if (n.bitLength() > 63 || n.longValue() > (1L << 40) || n.longValue() < -(1L << 40)) {
      return Num.failed(true, false, false);
    }
    long k = n.longValue();
    boolean neg = k < 0;
    if (neg) {
      k = -k;
    }
    Num pw;
    if (c.dialect == Dialect.EXACT) {
      pw = exactPow(base, k);
      if (!neg) {
        return c.limit(pw);
      }
    } else {
      pw = ibmPow(c, base, k);
    }
    if (!neg || pw.isSizeError()) {
      return pw;
    }
    return c.divRaw(Num.of(1), pw);
  }

  private static Num exactPow(Num base, long k) {
    BigInteger u = base.unscaled();
    int us = base.unitSign();
    if (us != 0) {
      return us < 0 && k % 2 == 1 ? Num.of(-1) : Num.of(1);
    }
    long sc = Math.abs((long) base.scale());
    if (sc > 0 && k > Decimals.MAX_SCALE_ABS / sc) {
      return Num.failed(true, false, false);
    }
    long bl = u.abs().bitLength() - 1L;
    if (bl > 0 && k > MAX_POW_BITS / bl) {
      return Num.failed(true, false, false);
    }
    BigInteger r = u.pow((int) k);
    Num n = Num.raw(r, base.scale() * (int) k);
    return Num.placed(r, n.scale(), n.intPlaces());
  }

  private static Num ibmPow(Ctx c, Num base, long k) {
    if (k > MAX_POW_ITER) {
      return Num.failed(true, false, false);
    }
    Num acc = base;
    for (long i = 1; i < k; i++) {
      acc = c.mulRaw(acc, base);
      if (acc.isSizeError()) {
        return acc;
      }
    }
    return acc;
  }

  /** Computes base ** (p / 10^s): exact when rational, invalid when irrational. */
  private static Num powFrac(Ctx c, Num base, BigInteger p, int s) {
    BigInteger den = Decimals.pow10(s);
    BigInteger g = p.abs().gcd(den);
    BigInteger pp = p.divide(g);
    BigInteger q = den.divide(g);
    if (q.bitLength() > 63 || pp.bitLength() > 63) {
      return Num.failed(true, false, true);
    }
    BigInteger[] nd = ratio(base);
    long qi = q.longValue();
    BigInteger rn = exactRoot(nd[0], qi);
    BigInteger rd = exactRoot(nd[1], qi);
    if (rn == null || rd == null) {
      return Num.failed(true, false, true);
    }
    long e = pp.longValue();
    boolean neg = e < 0;
    if (neg) {
      e = -e;
    }
    long bl = rn.bitLength() + (long) rd.bitLength();
    if (e > MAX_POW_BITS * 2L / bl) {
      return Num.failed(true, false, false);
    }
    BigInteger a = rn.pow((int) e);
    BigInteger b = rd.pow((int) e);
    if (neg) {
      BigInteger t = a;
      a = b;
      b = t;
    }
    Num na = Num.placed(a, 0, Decimals.numDigits(a));
    Num nb = Num.placed(b, 0, Decimals.numDigits(b));
    return c.divRaw(na, nb);
  }

  /** Returns the positive value of n as numerator and denominator in lowest terms. */
  private static BigInteger[] ratio(Num n) {
    BigInteger num = n.unscaled().abs();
    BigInteger den = BigInteger.ONE;
    if (n.scale() >= 0) {
      den = Decimals.pow10(n.scale());
    } else {
      num = num.multiply(Decimals.pow10(-n.scale()));
    }
    BigInteger g = num.gcd(den);
    return new BigInteger[] {num.divide(g), den.divide(g)};
  }

  /** Returns the integer q-th root of v when v is a perfect q-th power, else null. */
  private static BigInteger exactRoot(BigInteger v, long q) {
    if (q == 1 || v.equals(BigInteger.ONE)) {
      return v;
    }
    if (q >= v.bitLength()) {
      return null;
    }
    BigInteger lo = BigInteger.ZERO;
    BigInteger hi = BigInteger.ONE.shiftLeft((int) (v.bitLength() / q + 1));
    int qi = (int) q;
    while (lo.compareTo(hi) < 0) {
      BigInteger mid = lo.add(hi).shiftRight(1);
      if (mid.pow(qi).compareTo(v) >= 0) {
        hi = mid;
      } else {
        lo = mid.add(BigInteger.ONE);
      }
    }
    return lo.pow(qi).equals(v) ? lo : null;
  }
}
