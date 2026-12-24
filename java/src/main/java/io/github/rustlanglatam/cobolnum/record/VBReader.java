package io.github.rustlanglatam.cobolnum.record;

import java.io.BufferedInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.util.Arrays;

/**
 * Reads RECFM V and VB streams as laid out in the IBM Enterprise COBOL for z/OS 6.4
 * Programming Guide, "Layout of format-V records". An RDW and a BDW are both 4 bytes: a
 * big-endian length that includes the 4 bytes, then two reserved bytes that must be zero
 * here. A spanned record or a block that does not add up throws {@link FramingException}.
 */
public final class VBReader implements RecordReader {
  private final InputStream in;
  private final VBOptions opt;
  private byte[] block = new byte[0];
  private int pos;
  private boolean done;

  /**
   * Reads records written with an RDW, and a BDW when {@code opt} is blocked.
   *
   * @param in the stream
   * @param opt the format
   */
  public VBReader(InputStream in, VBOptions opt) {
    this.in = new BufferedInputStream(in);
    this.opt = opt;
  }

  /** Reads a BDW or RDW and returns its length, or -1 at a clean end. */
  private int readDescriptor(String what) throws IOException {
    byte[] d = new byte[4];
    int got = in.readNBytes(d, 0, 4);
    if (got == 0) {
      return -1;
    }
    if (got < 4) {
      throw new FramingException("record: bad record framing: truncated " + what);
    }
    int n = (d[0] & 0xFF) << 8 | (d[1] & 0xFF);
    if ((d[0] & 0x80) != 0 || d[2] != 0 || d[3] != 0) {
      throw new FramingException(
          "record: bad record framing: " + what + " "
              + String.format("%02X%02X%02X%02X", d[0], d[1], d[2], d[3])
              + " is spanned or extended, which is not supported");
    }
    if (n < 4) {
      throw new FramingException(
          "record: bad record framing: " + what + " length " + n + " is under 4");
    }
    return n;
  }

  @Override
  public byte[] next() throws IOException {
    if (done) {
      return null;
    }
    if (!opt.isBlocked()) {
      int n = readDescriptor("RDW");
      if (n < 0) {
        done = true;
        return null;
      }
      return readRecord(n - 4);
    }
    while (pos >= block.length) {
      int n = readDescriptor("BDW");
      if (n < 0) {
        done = true;
        return null;
      }
      block = new byte[n - 4];
      pos = 0;
      if (in.readNBytes(block, 0, n - 4) < n - 4) {
        throw new FramingException(
            "record: bad record framing: block of " + n + " bytes is cut short");
      }
    }
    int left = block.length - pos;
    if (left < 4) {
      throw new FramingException(
          "record: bad record framing: " + left + " bytes left in a block, too few for an RDW");
    }
    int n = (block[pos] & 0xFF) << 8 | (block[pos + 1] & 0xFF);
    if ((block[pos] & 0x80) != 0 || block[pos + 2] != 0 || block[pos + 3] != 0) {
      throw new FramingException("record: bad record framing: spanned or extended RDW in a block");
    }
    if (n < 4 || n > left) {
      throw new FramingException(
          "record: bad record framing: RDW length " + n + " with " + left
              + " bytes left in the block");
    }
    byte[] rec = Arrays.copyOfRange(block, pos + 4, pos + n);
    pos += n;
    return rec;
  }

  private byte[] readRecord(int n) throws IOException {
    byte[] rec = new byte[n];
    if (in.readNBytes(rec, 0, n) < n) {
      throw new FramingException(
          "record: bad record framing: record of " + n + " bytes is cut short");
    }
    return rec;
  }
}
