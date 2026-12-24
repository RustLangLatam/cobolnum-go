package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigInteger;

/** COMP, COMP-4, BINARY and COMP-5 items. */
final class BinaryCodec {
  /** GnuCOBOL refuses more digits, and 18 digits are the most an 8-byte item holds. */
  private static final int MAX_BINARY_DIGITS = 18;

  private BinaryCodec() {}

  /** The range of a width as {lo inclusive, hi exclusive}. */
  private static BigInteger[] range(Pic p, int w) {
    int bits = w * 8;
    if (!p.signed()) {
      return new BigInteger[] {BigInteger.ZERO, BigInteger.ONE.shiftLeft(bits)};
    }
    BigInteger hi = BigInteger.ONE.shiftLeft(bits - 1);
    return new BigInteger[] {hi.negate(), hi};
  }

  private static boolean fits(BigInteger[] r, BigInteger m, boolean signed) {
    if (m.compareTo(r[1]) >= 0) {
      return false;
    }
    return !signed || m.negate().compareTo(r[0]) >= 0;
  }

  static int bytes(Pic p, BinarySize rule) {
    if (!p.isValid() || p.digits() > MAX_BINARY_DIGITS) {
      return 0;
    }
    switch (rule) {
      case SIZE_2_4_8:
        return p.digits() <= 4 ? 2 : p.digits() <= 9 ? 4 : 8;
      case SIZE_1_TO_8:
        BigInteger max = Decimals.pow10(p.digits()).subtract(BigInteger.ONE);
        for (int w = 1; w <= 8; w++) {
          if (fits(range(p, w), max, p.signed())) {
            return w;
          }
        }
        return 8;
      default:
        return p.digits() <= 2 ? 1 : p.digits() <= 4 ? 2 : p.digits() <= 9 ? 4 : 8;
    }
  }

  private static int width(Pic p, BinaryFormat f) {
    if (f.size() != 0) {
      return f.size() < 1 || f.size() > 8 ? 0 : f.size();
    }
    return bytes(p, f.rule());
  }

  /** The picture of a TRUNC(BIN) item: digits widened to the capacity of w bytes. */
  private static Pic wide(Pic p, int w) {
    BigInteger[] r = range(p, w);
    BigInteger m = r[1].subtract(BigInteger.ONE);
    if (p.signed()) {
      BigInteger a = r[0].negate();
      if (a.compareTo(m) > 0) {
        m = a;
      }
    }
    int d = Decimals.numDigits(m);
    return d > p.digits() ? new Pic(d, p.scale(), p.signed()) : p;
  }

  static StoreResult store(Pic p, Num n, Rounding mode, BinaryFormat f) {
    int w = width(p, f);
    if (!p.isValid() || w == 0 || n.divZeroFlag()) {
      return new StoreResult(Dec.INVALID, true);
    }
    if (f.trunc() == TruncMode.STD) {
      StoreResult r = p.store(n, mode);
      return new StoreResult(Dec.of(r.value().pic(), r.value().unscaled(), w, 0), r.sizeError());
    }
    Decimals.Scaled s = Decimals.roundScale(n.unscaled(), n.scale(), p.scale(), mode);
    boolean se = n.isSizeError() || (mode == Rounding.PROHIBITED && s.dropped());
    BigInteger scaled = s.value();
    if (!p.signed() && scaled.signum() < 0) {
      scaled = scaled.negate();
    }
    BigInteger[] r = range(p, w);
    if (scaled.compareTo(r[0]) < 0 || scaled.compareTo(r[1]) >= 0) {
      se = true;
      BigInteger span = BigInteger.ONE.shiftLeft(w * 8);
      scaled = scaled.mod(span);
      if (p.signed() && scaled.compareTo(r[1]) >= 0) {
        scaled = scaled.subtract(span);
      }
    }
    return new StoreResult(Dec.of(wide(p, w), scaled, w, p.digits()), se);
  }

  static byte[] pack(Dec d, BinaryFormat f) {
    if (!d.isValid()) {
      throw new FormatException("malformed numeric: invalid Dec");
    }
    int w = f.size();
    if (w == 0) {
      w = d.bin();
    }
    if (w == 0) {
      w = d.pic().binaryBytes(f.rule());
    }
    if (w < 1 || w > 8) {
      throw new FormatException("malformed numeric: no binary width for " + d.pic().picture());
    }
    BigInteger[] r = range(d.pic(), w);
    BigInteger v = d.unscaled();
    if (v.compareTo(r[0]) < 0 || v.compareTo(r[1]) >= 0) {
      throw new SizeException("size error: " + d.plain() + " does not fit " + w + " bytes");
    }
    if (v.signum() < 0) {
      v = v.add(BigInteger.ONE.shiftLeft(w * 8));
    }
    byte[] out = new byte[w];
    Decimals.fillBytes(v, out);
    if (f.isLittle()) {
      Decimals.reverse(out);
    }
    return out;
  }

  static Dec unpack(Pic p, byte[] b, BinaryFormat f) {
    p.validate();
    int w = width(p, f);
    if (w == 0) {
      throw new FormatException("malformed numeric: no binary width for " + p.picture());
    }
    if (b.length != w) {
      throw new FormatException(
          "malformed numeric: binary length " + b.length + ", want " + w);
    }
    byte[] raw = b.clone();
    if (f.isLittle()) {
      Decimals.reverse(raw);
    }
    BigInteger v = new BigInteger(1, raw);
    if (p.signed() && v.compareTo(range(p, w)[1]) >= 0) {
      v = v.subtract(BigInteger.ONE.shiftLeft(w * 8));
    }
    if (f.trunc() == TruncMode.STD) {
      if (v.abs().compareTo(Decimals.pow10(p.digits())) >= 0) {
        throw new FormatException(
            "malformed numeric: binary value " + v + " exceeds " + p.digits()
                + " digits under TRUNC(STD)");
      }
      return Dec.of(p, v, w, 0);
    }
    return Dec.of(wide(p, w), v, w, p.digits());
  }
}
