package io.github.rustlanglatam.cobolnum.record;

import java.io.BufferedInputStream;
import java.io.EOFException;
import java.io.IOException;
import java.io.InputStream;
import java.util.Arrays;

/**
 * Reads a file of records of a {@link Schema} that have no length field: an IBM i flat file,
 * or any run of records, where a record with OCCURS DEPENDING ON gets its length from the
 * counts inside it. The reader reads the bytes it needs for the first count, works out the
 * length, then reads the rest.
 */
public final class SchemaReader implements RecordReader {
  private final InputStream in;
  private final Schema s;

  /**
   * Frames records with the layout of a schema.
   *
   * @param in the stream
   * @param s the schema
   */
  public SchemaReader(InputStream in, Schema s) {
    this.in = new BufferedInputStream(in);
    this.s = s;
  }

  @Override
  public byte[] next() throws IOException {
    int need = s.isVariable() ? s.minSize() : s.size();
    byte[] buf = new byte[0];
    while (true) {
      buf = fill(buf, need);
      if (buf == null) {
        return null;
      }
      Prefix p;
      try {
        p = s.lengthFromPrefix(buf);
      } catch (RuntimeException e) {
        throw new FramingException("record: bad record framing: " + e.getMessage(), e);
      }
      if (p.known() && p.length() == buf.length) {
        return buf;
      }
      if (p.known() && p.length() < buf.length) {
        throw new FramingException(
            "record: bad record framing: counts give " + p.length() + " bytes, " + buf.length
                + " already read");
      }
      need = p.length();
    }
  }

  /** Returns buf extended to n bytes, or null at a clean end of file before the first byte. */
  private byte[] fill(byte[] buf, int n) throws IOException {
    int old = buf.length;
    if (old >= n) {
      return buf;
    }
    byte[] out = Arrays.copyOf(buf, n);
    int m = in.readNBytes(out, old, n - old);
    if (old + m < n) {
      if (old == 0 && m == 0) {
        return null;
      }
      throw new EOFException(
          "record: file ends inside a record (" + (old + m) + " of " + n + " bytes)");
    }
    return out;
  }
}
