package io.github.rustlanglatam.cobolnum.record;

/** Byte helpers shared by fields and streams. */
final class Bytes {
  private Bytes() {}

  /** Fills dst with the repeating unit. */
  static void fill(byte[] dst, int from, int to, byte[] unit) {
    for (int i = from; i < to; i++) {
      dst[i] = unit[(i - from) % unit.length];
    }
  }

  /**
   * Pads {@code b} with the repeating {@code pad} or truncates it to {@code size}. Left
   * justified keeps the leading bytes; right justified keeps the trailing ones.
   */
  static byte[] fit(byte[] b, int size, boolean right, byte[] pad) {
    if (b.length == size) {
      return b;
    }
    byte[] out = new byte[size];
    if (b.length > size) {
      System.arraycopy(b, right ? b.length - size : 0, out, 0, size);
      return out;
    }
    int gap = size - b.length;
    if (right) {
      fill(out, 0, gap, pad);
      System.arraycopy(b, 0, out, gap, b.length);
    } else {
      System.arraycopy(b, 0, out, 0, b.length);
      fill(out, b.length, size, pad);
    }
    return out;
  }
}
