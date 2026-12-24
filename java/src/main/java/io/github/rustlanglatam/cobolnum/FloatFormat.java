package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigInteger;

/**
 * The byte layout of a COMP-1 (4 bytes) or COMP-2 (8 bytes) item. The platform
 * decides the format, so the caller states it.
 *
 * <p>Hexadecimal and binary floating-point values are dyadic fractions, so each one is
 * exactly a finite decimal. Decoding returns that exact decimal in a {@link Num}; no
 * {@code double} arithmetic is involved anywhere.
 *
 * <pre>{@code
 * Num n = FloatFormat.IEEE64_LE.decode(bytes);                 // exact value of the double
 * byte[] hfp = FloatFormat.HFP_SHORT.encode(Num.parse("0.1"), Rounding.TRUNCATION);
 * }</pre>
 */
public enum FloatFormat {
  /**
   * IBM hexadecimal floating point, 4 bytes (COMP-1 on z/OS): sign bit, 7-bit
   * characteristic with excess 64, 6 hexadecimal digits of fraction, big-endian.
   */
  HFP_SHORT(4),
  /** IBM hexadecimal floating point, 8 bytes (COMP-2 on z/OS), 14 hexadecimal fraction digits. */
  HFP_LONG(8),
  /** IEEE 754 binary32, big-endian. */
  IEEE32_BE(4),
  /** IEEE 754 binary32, little-endian (COMP-1 under GnuCOBOL on x86). */
  IEEE32_LE(4),
  /** IEEE 754 binary64, big-endian. */
  IEEE64_BE(8),
  /** IEEE 754 binary64, little-endian (COMP-2 under GnuCOBOL on x86). */
  IEEE64_LE(8);

  private final int size;

  FloatFormat(int size) {
    this.size = size;
  }

  /**
   * Returns the width in bytes.
   *
   * @return 4 or 8
   */
  public int size() {
    return size;
  }

  private boolean isHfp() {
    return this == HFP_SHORT || this == HFP_LONG;
  }

  private boolean isLittle() {
    return this == IEEE32_LE || this == IEEE64_LE;
  }

  /** Returns m * 2^e2 as an exact decimal number. */
  private static Num dyadic(boolean neg, BigInteger m, int e2) {
    if (m.signum() == 0) {
      return Num.placed(BigInteger.ZERO, 0, 1);
    }
    int tz = m.getLowestSetBit();
    if (tz > 0) {
      m = m.shiftRight(tz);
      e2 += tz;
    }
    int scale = 0;
    if (e2 >= 0) {
      m = m.shiftLeft(e2);
    } else {
      scale = -e2;
      m = m.multiply(BigInteger.valueOf(5).pow(scale));
    }
    if (neg) {
      m = m.negate();
    }
    return Num.placed(m, scale, Num.raw(m, scale).intPlaces());
  }

  private static boolean exceedsDigits(Num n) {
    int[] p = n.positions();
    return p[0] > Pic.MAX_DIGITS || p[1] > Pic.MAX_DIGITS;
  }

  private Num decodeExact(byte[] b) {
    if (b.length != size) {
      throw new FormatException("malformed numeric: float length " + b.length + ", want " + size);
    }
    byte[] raw = b.clone();
    if (isLittle()) {
      Decimals.reverse(raw);
    }
    BigInteger bits = new BigInteger(1, raw);
    int total = b.length * 8;
    boolean neg = bits.testBit(total - 1);
    if (isHfp()) {
      BigInteger frac = bits.and(BigInteger.ONE.shiftLeft(total - 8).subtract(BigInteger.ONE));
      int ch = bits.shiftRight(total - 8).intValue() & 0x7F;
      return dyadic(neg, frac, 4 * (ch - 64) - (total - 8));
    }
    int fracBits = 23;
    int bias = 127;
    if (total == 64) {
      fracBits = 52;
      bias = 1023;
    }
    BigInteger frac = bits.and(BigInteger.ONE.shiftLeft(fracBits).subtract(BigInteger.ONE));
    int expMax = (1 << (total - 1 - fracBits)) - 1;
    int exp = bits.shiftRight(fracBits).intValue() & expMax;
    if (exp == expMax) {
      throw new FormatException("malformed numeric: IEEE infinity or NaN has no decimal value");
    }
    if (exp == 0) {
      return dyadic(neg, frac, 1 - bias - fracBits);
    }
    return dyadic(neg, frac.setBit(fracBits), exp - bias - fracBits);
  }

  /**
   * Reads a COMP-1 or COMP-2 value as the exact decimal it equals.
   *
   * <p>A value that needs more than 31 digit positions (0.00001 as binary32 is
   * 0.00000999999974737875163555145263671875, 38 positions) cannot be a COBOL
   * intermediate. The exception then carries the exact value with the size-error flag
   * set, see {@link SizeException#value()}. Use {@link #decodeRounded} to choose how the
   * digits are cut. IEEE infinities and NaN have no decimal value; negative zero
   * decodes as 0.
   *
   * @param b the bytes, {@link #size()} of them
   * @return the exact value
   * @throws FormatException for a wrong length, an infinity or a NaN
   * @throws SizeException when the value needs more than 31 digit positions
   */
  public Num decode(byte[] b) {
    Num n = decodeExact(b);
    if (exceedsDigits(n)) {
      throw new SizeException(
          "size error: value needs " + n.positions()[1] + " digit positions, limit "
              + Pic.MAX_DIGITS,
          n.withSizeError());
    }
    return n;
  }

  /**
   * Decodes and rounds the exact value to {@code scale} decimals under {@code mode}.
   *
   * @param b the bytes
   * @param scale the number of decimals to keep
   * @param mode the rounding mode
   * @return the rounded value
   * @throws FormatException for a wrong length, an infinity or a NaN
   * @throws SizeException when the integer part is too large, or when the mode is
   *     {@link Rounding#PROHIBITED} and a digit would be dropped; the exception carries
   *     the flagged value
   */
  public Num decodeRounded(byte[] b, int scale, Rounding mode) {
    Num n = decodeExact(b);
    if (scale < -Decimals.MAX_SCALE_ABS || scale > Decimals.MAX_SCALE_ABS) {
      throw new SizeException("size error: scale " + scale + " out of range");
    }
    Decimals.Scaled s = Decimals.roundScale(n.unscaled(), n.scale(), scale, mode);
    Num r = Num.raw(s.value(), scale);
    r = Num.placed(s.value(), scale, r.intPlaces());
    if (exceedsDigits(r) || (mode == Rounding.PROHIBITED && s.dropped())) {
      throw new SizeException(
          "size error: rounded value does not fit " + Pic.MAX_DIGITS + " digits",
          r.withSizeError());
    }
    return r;
  }

  private static BigInteger[] roundQuo(BigInteger num, BigInteger den, boolean neg, Rounding mode) {
    BigInteger[] qr = num.divideAndRemainder(den);
    BigInteger q = qr[0];
    if (qr[1].signum() == 0) {
      return new BigInteger[] {q, BigInteger.ZERO};
    }
    int half = qr[1].shiftLeft(1).compareTo(den);
    if (Decimals.roundUp(mode, neg ? -1 : 1, half, q.testBit(0))) {
      q = q.add(BigInteger.ONE);
    }
    return new BigInteger[] {q, BigInteger.ONE};
  }

  /** Returns e with 2^e <= num/den < 2^(e+1). */
  private static int log2Floor(BigInteger num, BigInteger den) {
    int e = num.bitLength() - den.bitLength();
    BigInteger a = num;
    BigInteger b = den;
    if (e >= 0) {
      b = den.shiftLeft(e);
    } else {
      a = num.shiftLeft(-e);
    }
    return a.compareTo(b) >= 0 ? e : e - 1;
  }

  /** Returns round(num / (den * 2^q)) and, in the second slot, 1 when inexact. */
  private static BigInteger[] scaledQuo(
      BigInteger num, BigInteger den, int q, boolean neg, Rounding mode) {
    if (q >= 0) {
      return roundQuo(num, den.shiftLeft(q), neg, mode);
    }
    return roundQuo(num.shiftLeft(-q), den, neg, mode);
  }

  /**
   * Writes a number as a COMP-1 or COMP-2 value. Most decimals are not dyadic, so the
   * caller chooses the rounding: {@link Rounding#NEAREST_EVEN} is the IEEE default,
   * {@link Rounding#TRUNCATION} (toward zero) is what hexadecimal hardware does.
   * {@link Rounding#PROHIBITED} fails when the value is not exactly representable. A
   * value too small for a normal IEEE number becomes a subnormal, or zero.
   *
   * @param n the value
   * @param mode the rounding mode
   * @return the bytes, {@link #size()} of them
   * @throws SizeException when the value is outside the format's range (no infinity is
   *     written), when the number carries a failure flag, or under PROHIBITED when it is
   *     inexact
   */
  public byte[] encode(Num n, Rounding mode) {
    if (n.isSizeError() || n.divZeroFlag() || n.isInvalid()) {
      throw new SizeException("size error: operand carries a failure flag");
    }
    boolean neg = n.signum() < 0;
    BigInteger num = n.unscaled().abs();
    BigInteger den = BigInteger.ONE;
    if (n.scale() >= 0) {
      den = Decimals.pow10(n.scale());
    } else {
      num = num.multiply(Decimals.pow10(-n.scale()));
    }
    BigInteger bits;
    if (num.signum() == 0) {
      bits = BigInteger.ZERO;
    } else if (isHfp()) {
      bits = encodeHfp(num, den, neg, mode);
    } else {
      bits = encodeIeee(num, den, neg, mode);
    }
    byte[] out = new byte[size];
    Decimals.fillBytes(bits, out);
    if (isLittle()) {
      Decimals.reverse(out);
    }
    return out;
  }

  private BigInteger encodeIeee(BigInteger num, BigInteger den, boolean neg, Rounding mode) {
    int p = 24;
    int bias = 127;
    int expBits = 8;
    if (size == 8) {
      p = 53;
      bias = 1023;
      expBits = 11;
    }
    int qmin = 1 - bias - (p - 1);
    int q = Math.max(log2Floor(num, den) - (p - 1), qmin);
    BigInteger[] mi = scaledQuo(num, den, q, neg, mode);
    BigInteger m = mi[0];
    if (mode == Rounding.PROHIBITED && mi[1].signum() != 0) {
      throw new SizeException("size error: value is not exactly representable");
    }
    if (m.bitLength() > p) {
      m = m.shiftRight(1);
      q++;
    }
    long exp = 0;
    BigInteger frac = m;
    if (m.bitLength() == p) {
      exp = (long) q + p - 1 + bias;
      if (exp >= (1L << expBits) - 1) {
        throw new SizeException("size error: value exceeds the IEEE range");
      }
      frac = m.clearBit(p - 1);
    }
    BigInteger bits = BigInteger.valueOf(exp).shiftLeft(p - 1).or(frac);
    return neg ? bits.setBit(size * 8 - 1) : bits;
  }

  private BigInteger encodeHfp(BigInteger num, BigInteger den, boolean neg, Rounding mode) {
    int k = size == 8 ? 14 : 6;
    int e2 = log2Floor(num, den);
    int e16 = e2 < 0 ? -((-e2 + 3) / 4) + 1 : e2 / 4 + 1;
    BigInteger[] mi = scaledQuo(num, den, 4 * (e16 - k), neg, mode);
    BigInteger m = mi[0];
    if (mode == Rounding.PROHIBITED && mi[1].signum() != 0) {
      throw new SizeException("size error: value is not exactly representable");
    }
    if (m.bitLength() > 4 * k) {
      m = m.shiftRight(4);
      e16++;
    }
    int ch = e16 + 64;
    if (m.signum() == 0 || ch < 0 || ch > 127) {
      throw new SizeException("size error: value exceeds the hexadecimal float range");
    }
    BigInteger bits = BigInteger.valueOf(ch).shiftLeft(4 * k).or(m);
    return neg ? bits.setBit(size * 8 - 1) : bits;
  }
}
