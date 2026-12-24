package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigInteger;
import java.util.ArrayList;
import java.util.List;

/**
 * The evaluation context of a COBOL arithmetic expression: a digit limit and the
 * {@link Dialect} whose intermediate-results rules apply.
 *
 * <p>IBM Enterprise COBOL keeps 31 digits under ARITH(EXTEND) and 30 under
 * ARITH(COMPAT); digits beyond the limit are dropped from the low-order end (never
 * rounded) and an overflow of the integer part is a size error. A context is usable
 * when {@link #digits()} is at least 1 and, for the IBM family, {@link #stmt} has
 * been called. Any other context is a programming error: every operation under it
 * returns an invalid {@link Num} instead of a silent size error or a silent zero.
 *
 * <pre>{@code
 * Ctx ctx = Ctx.IBM_EXTEND.stmt(Ctx.dmax(List.of(receiverPic), true, a, b));
 * Num q = ctx.div(a, b);
 * }</pre>
 *
 * <p>The context never changes; {@link #stmt} returns a new one.
 */
public final class Ctx {
  /** The largest digit limit of a context, the ILE COBOL maximum. */
  public static final int MAX_CTX_DIGITS = 63;

  /** GnuCOBOL-style evaluation with a 31-digit cap. */
  public static final Ctx GNU_EXTEND = new Ctx(31, Dialect.EXACT, 0, false);

  /** GnuCOBOL-style evaluation with a 30-digit cap. */
  public static final Ctx GNU_COMPAT = new Ctx(30, Dialect.EXACT, 0, false);

  /** IBM ARITH(EXTEND), 31 digits. Call {@link #stmt} for every statement. */
  public static final Ctx IBM_EXTEND = new Ctx(31, Dialect.IBM, 0, false);

  /** IBM ARITH(COMPAT), 30 digits. Call {@link #stmt} for every statement. */
  public static final Ctx IBM_COMPAT = new Ctx(30, Dialect.IBM, 0, false);

  /**
   * ILE COBOL for IBM i with the default MAXLENGTH of 30 (*NOEXTEND). Use
   * {@code Ctx.of(31, Dialect.IBM_ILE)} or {@code Ctx.of(63, Dialect.IBM_ILE)} for
   * EXTEND31 and EXTEND63. Call {@link #stmt} for every statement.
   */
  public static final Ctx ILE = new Ctx(30, Dialect.IBM_ILE, 0, false);

  final int digits;
  final Dialect dialect;
  final int dmax;
  final boolean stmt;

  private Ctx(int digits, Dialect dialect, int dmax, boolean stmt) {
    this.digits = digits;
    this.dialect = dialect;
    this.dmax = dmax;
    this.stmt = stmt;
  }

  /**
   * Creates a context with an explicit digit limit.
   *
   * @param digits the digit limit of intermediate results, up to 63 (the ILE COBOL
   *     maximum); below 1 the context is unusable and every result is invalid
   * @param dialect the rules that evaluate each operation
   * @return the context; an IBM-family one still needs {@link #stmt}
   * @throws IllegalArgumentException when {@code digits} is above 63
   */
  public static Ctx of(int digits, Dialect dialect) {
    if (digits > MAX_CTX_DIGITS) {
      throw new IllegalArgumentException("digits above " + MAX_CTX_DIGITS + ": " + digits);
    }
    return new Ctx(digits, dialect, 0, false);
  }

  /**
   * Returns the digit limit of intermediate results.
   *
   * @return the limit
   */
  public int digits() {
    return digits;
  }

  /**
   * Returns the dialect.
   *
   * @return the dialect
   */
  public Dialect dialect() {
    return dialect;
  }

  /**
   * Returns this context with the statement's dmax. IBM-family contexts must go
   * through this method: without it every result is invalid. Only the IBM dialects
   * use the value.
   *
   * @param dmax the statement's dmax, see {@link #dmax}
   * @return a new context
   */
  public Ctx stmt(int dmax) {
    return new Ctx(digits, dialect, dmax, true);
  }

  /**
   * Computes the statement's dmax (IBM Enterprise COBOL Programming Guide, p. 794): the
   * largest number of decimal places among the receiving fields and every operand
   * except divisors and exponents. Pass only the non-divisor, non-exponent operands.
   * With ROUNDED each receiver counts one extra decimal place (a choice of this
   * library: the guard digit is what makes the rounding correct).
   *
   * @param receivers the pictures of the receiving fields
   * @param rounded whether the statement has ROUNDED
   * @param operands the operands that are neither divisors nor exponents
   * @return the dmax to pass to {@link #stmt}
   */
  public static int dmax(List<Pic> receivers, boolean rounded, Num... operands) {
    int m = 0;
    for (Pic r : receivers) {
      m = Math.max(m, r.scale() + (rounded ? 1 : 0));
    }
    for (Num o : operands) {
      m = Math.max(m, o.places()[1]);
    }
    return m;
  }

  /** Returns an invalid result when the context is unusable, otherwise null. */
  Num misuse() {
    if (digits >= 1 && (dialect == Dialect.EXACT || stmt)) {
      return null;
    }
    return Num.failed(true, true, true);
  }

  /** Applies the intermediate-precision rule to an exact result. */
  Num limit(Num n) {
    if (n.scale() > Decimals.MAX_SCALE_ABS || n.scale() < -Decimals.MAX_SCALE_ABS) {
      return Num.failed(true, n.divZeroFlag(), false);
    }
    if (n.unscaled().signum() == 0) {
      return n;
    }
    int[] pos = n.positions();
    if (pos[0] > digits) {
      return n.withSizeError();
    }
    int drop = pos[1] - digits;
    if (drop > 0) {
      BigInteger q =
          Decimals.roundScale(n.unscaled(), n.scale(), n.scale() - drop, Rounding.TRUNCATION)
              .value();
      return Num.make(q, n.scale() - drop, n.isSizeError(), n.divZeroFlag(), false, 0, false);
    }
    return n;
  }

  Num addRaw(Num a, Num b) {
    Num bad = misuse();
    if (bad != null) {
      return bad;
    }
    if (dialect != Dialect.EXACT) {
      return IbmRules.addSub(this, a, b);
    }
    boolean se = a.isSizeError() || b.isSizeError();
    boolean dz = a.divZeroFlag() || b.divZeroFlag();
    if (Math.abs(a.scale() - b.scale()) > Decimals.MAX_SCALE_ABS) {
      return Num.failed(true, dz, false);
    }
    BigInteger[] xy = Num.align(a, b);
    return limit(Num.make(xy[0].add(xy[1]), Num.maxScale(a, b), se, dz, false, 0, false));
  }

  Num mulRaw(Num a, Num b) {
    Num bad = misuse();
    if (bad != null) {
      return bad;
    }
    if (dialect != Dialect.EXACT) {
      return IbmRules.mul(this, a, b);
    }
    boolean se = a.isSizeError() || b.isSizeError();
    boolean dz = a.divZeroFlag() || b.divZeroFlag();
    return limit(
        Num.make(
            a.unscaled().multiply(b.unscaled()), a.scale() + b.scale(), se, dz, false, 0, false));
  }

  Num divRaw(Num a, Num b) {
    Num bad = misuse();
    if (bad != null) {
      return bad;
    }
    if (dialect != Dialect.EXACT) {
      return IbmRules.div(this, a, b);
    }
    boolean se = a.isSizeError() || b.isSizeError();
    boolean dz = a.divZeroFlag() || b.divZeroFlag();
    if (b.signum() == 0) {
      return Num.failed(true, true, false);
    }
    if (se || dz) {
      return Num.failed(se, dz, false);
    }
    // Enough shift for at least `digits` significant quotient digits.
    int k = Math.max(0, digits + Decimals.numDigits(b.unscaled()) - Decimals.numDigits(a.unscaled()) + 1);
    BigInteger q = a.unscaled().multiply(Decimals.pow10(k)).divide(b.unscaled());
    return limit(Num.raw(q, a.scale() - b.scale() + k));
  }

  /**
   * Returns {@code a + b} under the context.
   *
   * @param a the first operand
   * @param b the second operand
   * @return the sum; carries the failure flags of both operands
   */
  public Num add(Num a, Num b) {
    return addRaw(a, b).inherit(a, b);
  }

  /**
   * Returns {@code a - b} under the context.
   *
   * @param a the minuend
   * @param b the subtrahend
   * @return the difference; carries the failure flags of both operands
   */
  public Num sub(Num a, Num b) {
    return add(a, b.negate());
  }

  /**
   * Returns {@code a * b} under the context.
   *
   * @param a the first factor
   * @param b the second factor
   * @return the product; carries the failure flags of both operands
   */
  public Num mul(Num a, Num b) {
    return mulRaw(a, b).inherit(a, b);
  }

  /**
   * Returns {@code a / b} under the context. A zero divisor yields a value flagged
   * {@link Num#isDivideByZero()} (and size error): it has no value and
   * {@link Dec#set} never stores it.
   *
   * @param a the dividend
   * @param b the divisor
   * @return the quotient, truncated to the context's digits (GnuCOBOL) or to the
   *     carried decimals (IBM)
   */
  public Num div(Num a, Num b) {
    return divRaw(a, b).inherit(a, b);
  }

  /**
   * Raises {@code base} to {@code exp} (COMPUTE with the {@code **} operator). The rules
   * of each dialect are in {@code docs/book/src/exponentiation.md}. A result
   * that is irrational is invalid: this library never approximates.
   *
   * @param base the base
   * @param exp the exponent
   * @return the power
   */
  public Num pow(Num base, Num exp) {
    Num bad = misuse();
    if (bad != null) {
      return bad.inherit(base, exp);
    }
    return Powers.pow(this, base, exp).inherit(base, exp);
  }

  /**
   * FUNCTION SUM under the context.
   *
   * @param args the values to add
   * @return the sum; invalid without arguments and under an unusable context
   */
  public Num sum(Num... args) {
    Num bad = misuse();
    if (bad != null) {
      return Intrinsics.withFlags(bad, args);
    }
    if (args.length == 0) {
      return Intrinsics.invalidArgs();
    }
    Num acc = args[0];
    for (int i = 1; i < args.length; i++) {
      acc = add(acc, args[i]);
    }
    return acc;
  }

  /**
   * FUNCTION RANGE: MAX minus MIN under the context.
   *
   * @param args the values
   * @return the range; invalid without arguments
   */
  public Num range(Num... args) {
    Num bad = misuse();
    if (bad != null) {
      return Intrinsics.withFlags(bad, args);
    }
    if (args.length == 0) {
      return Intrinsics.invalidArgs();
    }
    Num[] rest = java.util.Arrays.copyOfRange(args, 1, args.length);
    return sub(Intrinsics.max(args[0], rest), Intrinsics.min(args[0], rest));
  }

  /**
   * FUNCTION MEAN: SUM divided by the count, a division under the context. It is
   * exact when the quotient is finite and truncated to the context's digits when it
   * is not.
   *
   * @param args the values
   * @return the mean; invalid without arguments
   */
  public Num mean(Num... args) {
    Num bad = misuse();
    if (bad != null) {
      return Intrinsics.withFlags(bad, args);
    }
    if (args.length == 0) {
      return Intrinsics.invalidArgs();
    }
    return div(sum(args), Num.of(args.length));
  }

  /**
   * FUNCTION MEDIAN: the middle argument, or for an even count the mean of the two
   * middle ones. The result carries the failure flags of every argument.
   *
   * @param args the values
   * @return the median; invalid without arguments
   */
  public Num median(Num... args) {
    Num bad = misuse();
    if (bad != null) {
      return Intrinsics.withFlags(bad, args);
    }
    if (args.length == 0) {
      return Intrinsics.invalidArgs();
    }
    List<Num> s = new ArrayList<>(List.of(args));
    s.sort(Num::compareTo);
    int mid = s.size() / 2;
    if (s.size() % 2 == 1) {
      return Intrinsics.withFlags(s.get(mid), args);
    }
    return Intrinsics.withFlags(div(add(s.get(mid - 1), s.get(mid)), Num.of(2)), args);
  }

  @Override
  public String toString() {
    return "Ctx[" + dialect + ", " + digits + " digits" + (stmt ? ", dmax " + dmax : "") + "]";
  }
}
