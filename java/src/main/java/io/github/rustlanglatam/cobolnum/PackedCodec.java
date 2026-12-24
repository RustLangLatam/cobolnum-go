package io.github.rustlanglatam.cobolnum;

import java.math.BigInteger;

/** COMP-3 (packed decimal) images. */
final class PackedCodec {
  private static final int SIGN_PLUS = 0xC;
  private static final int SIGN_MINUS = 0xD;
  private static final int SIGN_UNSIGNED = 0xF;

  private PackedCodec() {}

  static byte[] pack(Dec d) {
    String ds = d.digitString();
    if (ds.isEmpty()) {
      throw new FormatException("malformed numeric: invalid value has no image");
    }
    if (ds.length() % 2 == 0) {
      ds = "0" + ds;
    }
    int sign = !d.pic().signed() ? SIGN_UNSIGNED : d.isNegative() ? SIGN_MINUS : SIGN_PLUS;
    int[] nib = new int[ds.length() + 1];
    for (int i = 0; i < ds.length(); i++) {
      nib[i] = ds.charAt(i) - '0';
    }
    nib[nib.length - 1] = sign;
    byte[] out = new byte[nib.length / 2];
    for (int i = 0; i < nib.length; i += 2) {
      out[i / 2] = (byte) (nib[i] << 4 | nib[i + 1]);
    }
    return out;
  }

  static Dec unpack(Pic p, byte[] b, SignPolicy pol) {
    p.validate();
    if (b.length != p.digits() / 2 + 1) {
      throw new FormatException(
          "malformed numeric: packed length " + b.length + " for " + p.digits() + " digits");
    }
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < b.length; i++) {
      int hi = (b[i] & 0xFF) >> 4;
      int lo = b[i] & 0xF;
      if (hi > 9) {
        throw new FormatException("malformed numeric: packed nibble " + Integer.toHexString(hi));
      }
      sb.append((char) ('0' + hi));
      if (i == b.length - 1) {
        if (!p.signed() && lo != 0xF && (lo != 0xC || pol == SignPolicy.STRICT)) {
          throw new FormatException(
              "malformed numeric: sign nibble " + Integer.toHexString(lo) + " on an unsigned item");
        }
        if (pol == SignPolicy.STRICT && p.signed() && lo != 0xC && lo != 0xD) {
          throw new FormatException(
              "malformed numeric: sign nibble " + Integer.toHexString(lo) + " is not C or D");
        }
        return finish(p, sb.toString(), lo);
      }
      if (lo > 9) {
        throw new FormatException("malformed numeric: packed nibble " + Integer.toHexString(lo));
      }
      sb.append((char) ('0' + lo));
    }
    throw new FormatException("malformed numeric");
  }

  private static Dec finish(Pic p, String digits, int sign) {
    if (digits.length() > p.digits()) {
      String pad = digits.substring(0, digits.length() - p.digits());
      if (!pad.chars().allMatch(c -> c == '0')) {
        throw new FormatException("malformed numeric: padding nibble not zero");
      }
      digits = digits.substring(digits.length() - p.digits());
    }
    BigInteger u = new BigInteger(digits);
    switch (sign) {
      case 0xB, 0xD -> {
        if (!p.signed()) {
          throw new FormatException("malformed numeric: negative sign on unsigned item");
        }
        u = u.negate();
      }
      case 0xA, 0xC, 0xE, 0xF -> { }
      default ->
          throw new FormatException("malformed numeric: sign nibble " + Integer.toHexString(sign));
    }
    return Dec.of(p, u, 0, 0);
  }
}
