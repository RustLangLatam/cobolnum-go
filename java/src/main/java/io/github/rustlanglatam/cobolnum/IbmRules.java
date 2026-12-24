package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigInteger;

/**
 * IBM intermediate results.
 *
 * <p>Sources: Enterprise COBOL for z/OS 6.4 Programming Guide, SC27-8714-03, Appendix A,
 * pp. 793-797 (dialect IBM), and ILE COBOL Language Reference V5, SC09-2539-05,
 * Appendix B, Tables 42-43, pp. 637-640 (dialect IBM_ILE).
 *
 * <p>Rules are labeled Documented (stated by the text cited above) or Chosen (left
 * open by the text, decided by this library). Every operation produces a result with
 * {@code i} integer and {@code d} decimal places:
 *
 * <pre>
 * + or -   i = max(i1, i2) + 1      d = max(d1, d2)
 * *        i = i1 + i2              d = d1 + d2
 * /        d = max(d2 - d1, dmax)   (op1 is the divisor, op2 the dividend)
 * /        i = i2 + d1              Enterprise COBOL, p. 795
 * /        i = i1 + d2              ILE COBOL Table 42, p. 639, as printed
 * </pre>
 *
 * <p>The two books print different integer places for a division. Dialect IBM uses
 * the Enterprise rule, dialect IBM_ILE the ILE table as printed. Treat IBM_ILE
 * division results near the digit limit as unverified.
 *
 * <p>When {@code i + d} exceeds the digit limit the carried places are reduced by the
 * table on pp. 795-796 (Enterprise) or Table 43 (ILE). ILE only (Table 43 note 2): an
 * even {@code i + d} below MAXLENGTH is made odd by adding 1; the text does not say to
 * which part, so one extra decimal is added (Chosen). The value is truncated, never
 * rounded, to the carried decimals (p. 797).
 */
final class IbmRules {
  private IbmRules() {}

  /** Applies the truncation table; returns the carried integer and decimal places. */
  static int[] carry(Ctx c, int i, int d) {
    int limit = c.digits;
    int dm = c.dmax;
    if (c.dialect == Dialect.IBM_ILE && (i + d) % 2 == 0 && i + d < limit) {
      d++;
    }
    int ci;
    int cd;
    if (i + d <= limit) {
      ci = i;
      cd = d;
    } else if (d <= dm) {
      ci = limit - d;
      cd = d;
    } else if (i + dm <= limit) {
      ci = i;
      cd = limit - i;
    } else {
      ci = limit - dm;
      cd = dm;
    }
    return new int[] {Math.max(ci, 0), Math.max(cd, 0)};
  }

  /** Builds the carried intermediate from an exact value, truncated to the carried decimals. */
  static Num result(Ctx c, BigInteger x, int scale, int i, int d, boolean se, boolean dz) {
    int[] cc = carry(c, i, d);
    BigInteger u = Decimals.roundScale(x, scale, cc[1], Rounding.TRUNCATION).value();
    boolean over = u.signum() != 0 && Decimals.numDigits(u) - cc[1] > cc[0];
    return Num.make(u, cc[1], se || over, dz, false, cc[0], true);
  }

  private static boolean badScale(Num a, Num b) {
    return Math.abs(a.scale() - b.scale()) > Decimals.MAX_SCALE_ABS
        || Math.abs(a.scale()) > Decimals.MAX_SCALE_ABS
        || Math.abs(b.scale()) > Decimals.MAX_SCALE_ABS;
  }

  static Num addSub(Ctx c, Num a, Num b) {
    Num bad = c.misuse();
    if (bad != null) {
      return bad;
    }
    boolean se = a.isSizeError() || b.isSizeError();
    boolean dz = a.divZeroFlag() || b.divZeroFlag();
    if (badScale(a, b)) {
      return Num.failed(true, dz, false);
    }
    int[] p1 = a.places();
    int[] p2 = b.places();
    BigInteger[] xy = Num.align(a, b);
    return result(
        c,
        xy[0].add(xy[1]),
        Num.maxScale(a, b),
        Math.max(p1[0], p2[0]) + 1,
        Math.max(p1[1], p2[1]),
        se,
        dz);
  }

  static Num mul(Ctx c, Num a, Num b) {
    Num bad = c.misuse();
    if (bad != null) {
      return bad;
    }
    boolean se = a.isSizeError() || b.isSizeError();
    boolean dz = a.divZeroFlag() || b.divZeroFlag();
    if (badScale(a, b)) {
      return Num.failed(true, dz, false);
    }
    int[] p1 = a.places();
    int[] p2 = b.places();
    return result(
        c,
        a.unscaled().multiply(b.unscaled()),
        a.scale() + b.scale(),
        p1[0] + p2[0],
        p1[1] + p2[1],
        se,
        dz);
  }

  /** Divides a (the dividend, op2) by b (the divisor, op1). */
  static Num div(Ctx c, Num a, Num b) {
    Num bad = c.misuse();
    if (bad != null) {
      return bad;
    }
    boolean se = a.isSizeError() || b.isSizeError();
    boolean dz = a.divZeroFlag() || b.divZeroFlag();
    if (b.signum() == 0) {
      return Num.failed(true, true, false);
    }
    if (se || dz) {
      return Num.failed(se, dz, false);
    }
    if (badScale(a, b)) {
      return Num.failed(true, false, false);
    }
    int[] dividend = a.places();
    int[] divisor = b.places();
    int i = dividend[0] + divisor[1];
    if (c.dialect == Dialect.IBM_ILE) {
      i = divisor[0] + dividend[1];
    }
    int d = Math.max(dividend[1] - divisor[1], c.dmax);
    int cd = carry(c, i, d)[1];
    int e = cd - a.scale() + b.scale();
    BigInteger num = a.unscaled();
    BigInteger den = b.unscaled();
    if (e >= 0) {
      num = num.multiply(Decimals.pow10(e));
    } else {
      den = den.multiply(Decimals.pow10(-e));
    }
    return result(c, num.divide(den), cd, i, d, false, false);
  }
}
