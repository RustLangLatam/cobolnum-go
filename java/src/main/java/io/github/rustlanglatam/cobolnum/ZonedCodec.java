package io.github.rustlanglatam.cobolnum;

import java.math.BigInteger;

/** USAGE DISPLAY (zoned decimal) images. */
final class ZonedCodec {
  private ZonedCodec() {}

  private static int blank(ZonedFormat f) {
    return f.charset() == ZonedCharset.EBCDIC ? 0x40 : ' ';
  }

  private static int digitByte(ZonedFormat f, int v) {
    return f.charset() == ZonedCharset.EBCDIC ? 0xF0 | v : '0' + v;
  }

  private static int signByte(ZonedFormat f, boolean neg) {
    if (f.charset() == ZonedCharset.EBCDIC) {
      return neg ? 0x60 : 0x4E;
    }
    return neg ? '-' : '+';
  }

  /** Returns the sign-digit byte of a signed, non-separate item. */
  private static int overpunch(ZonedFormat f, int v, boolean neg) {
    switch (f.charset()) {
      case EBCDIC:
        return (neg ? 0xD0 : 0xC0) | v;
      case ASCII:
        return neg ? 0x70 + v : '0' + v;
      default:
        break;
    }
    if (!neg) {
      return v == 0 ? '{' : 'A' + v - 1;
    }
    return v == 0 ? '}' : 'J' + v - 1;
  }

  /** Decodes a sign-digit byte: digit in the low bits, 0x100 when negative, -1 when invalid. */
  private static int unpunch(ZonedFormat f, int x) {
    boolean lenient = f.policy() == SignPolicy.LENIENT;
    switch (f.charset()) {
      case EBCDIC:
        {
          int v = x & 0xF;
          int zone = x >> 4;
          if (zone == 0xC || (lenient && (zone == 0xF || zone == 0xA || zone == 0xE))) {
            return v <= 9 ? v : -1;
          }
          if (zone == 0xD || (lenient && zone == 0xB)) {
            return v <= 9 ? v | 0x100 : -1;
          }
          return -1;
        }
      case ASCII:
        if (x >= '0' && x <= '9') {
          return x - '0';
        }
        return x >= 'p' && x <= 'y' ? (x - 'p') | 0x100 : -1;
      default:
        if (x >= '0' && x <= '9') {
          return x - '0';
        }
        if (x == '{') {
          return 0;
        }
        if (x >= 'A' && x <= 'I') {
          return x - 'A' + 1;
        }
        if (x == '}') {
          return 0x100;
        }
        return x >= 'J' && x <= 'R' ? (x - 'J' + 1) | 0x100 : -1;
    }
  }

  static byte[] pack(Dec d, ZonedFormat f) {
    String ds = d.digitString();
    if (ds.isEmpty()) {
      throw new FormatException("malformed numeric: invalid value has no image");
    }
    byte[] out = new byte[ds.length()];
    for (int i = 0; i < out.length; i++) {
      out[i] = (byte) digitByte(f, ds.charAt(i) - '0');
    }
    if (!d.pic().signed()) {
      return out;
    }
    boolean neg = d.isNegative();
    if (f.isSeparate()) {
      byte[] sep = new byte[out.length + 1];
      int at = f.sign() == SignPlace.LEADING ? 0 : out.length;
      System.arraycopy(out, 0, sep, f.sign() == SignPlace.LEADING ? 1 : 0, out.length);
      sep[at] = (byte) signByte(f, neg);
      return sep;
    }
    int at = f.sign() == SignPlace.LEADING ? 0 : out.length - 1;
    out[at] = (byte) overpunch(f, ds.charAt(at) - '0', neg);
    return out;
  }

  static Dec unpack(Pic p, byte[] bytes, ZonedFormat f) {
    p.validate();
    boolean sep = f.isSeparate() && p.signed();
    int want = p.digits() + (sep ? 1 : 0);
    if (bytes.length != want) {
      throw new FormatException(
          "malformed numeric: zoned length " + bytes.length + ", want " + want);
    }
    boolean neg = false;
    int from = 0;
    int to = bytes.length;
    if (sep) {
      int sb;
      if (f.sign() == SignPlace.LEADING) {
        sb = bytes[0] & 0xFF;
        from = 1;
      } else {
        sb = bytes[to - 1] & 0xFF;
        to--;
      }
      if (sb == signByte(f, false)) {
        neg = false;
      } else if (sb == signByte(f, true)) {
        neg = true;
      } else {
        throw new FormatException(
            "malformed numeric: separate sign byte " + String.format("%02X", sb));
      }
    }
    int n = to - from;
    int signAt = -1;
    if (p.signed() && !sep) {
      signAt = f.sign() == SignPlace.LEADING ? 0 : n - 1;
    }
    StringBuilder digits = new StringBuilder(n);
    boolean leading = f.isLenient();
    int blanks = 0;
    for (int i = 0; i < n; i++) {
      int x = bytes[from + i] & 0xFF;
      if (leading && x == blank(f) && i != signAt) {
        digits.append('0');
        blanks++;
        continue;
      }
      leading = false;
      int v;
      if (i == signAt) {
        int r = unpunch(f, x);
        if (r < 0) {
          throw new FormatException("malformed numeric: sign digit " + String.format("%02X", x));
        }
        v = r & 0xFF;
        neg = (r & 0x100) != 0;
      } else if (f.charset() == ZonedCharset.EBCDIC && x >> 4 == 0xF && (x & 0xF) <= 9) {
        v = x & 0xF;
      } else if (f.charset() != ZonedCharset.EBCDIC && x >= '0' && x <= '9') {
        v = x - '0';
      } else {
        throw new FormatException("malformed numeric: zoned byte " + String.format("%02X", x));
      }
      digits.append((char) ('0' + v));
    }
    if (blanks == n) {
      throw new FormatException("malformed numeric: zoned field is all blanks");
    }
    BigInteger u = new BigInteger(digits.toString());
    return Dec.of(p, neg ? u.negate() : u, 0, 0);
  }
}
