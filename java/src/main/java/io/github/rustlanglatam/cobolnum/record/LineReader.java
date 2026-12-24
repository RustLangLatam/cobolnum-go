package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.copybook.Limits;
import java.io.BufferedInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;

/**
 * Reads line sequential records: text lines ended by LF or CR LF. A last line with no end is
 * returned; an empty file has no records.
 */
public final class LineReader implements RecordReader {
  private static final int DEFAULT_MAX_LINE = 1 << 20;

  private final InputStream in;
  private final LineOptions opt;
  private final int maxLine;
  private final byte space;

  /**
   * Reads lines from a stream.
   *
   * @param in the stream
   * @param opt the line options
   */
  public LineReader(InputStream in, LineOptions opt) {
    this.in = new BufferedInputStream(in);
    this.opt = opt;
    this.maxLine = opt.maxLine() == 0 ? DEFAULT_MAX_LINE : opt.maxLine();
    this.space = opt.space() == 0 ? (byte) ' ' : opt.space();
  }

  @Override
  public byte[] next() throws IOException {
    if (opt.size() < 0 || opt.size() > Limits.MAX_RECORD_SIZE) {
      throw new RecordLengthException(
          "record: wrong record length: line size " + opt.size() + " outside 0 to "
              + Limits.MAX_RECORD_SIZE);
    }
    ByteArrayOutputStream buf = new ByteArrayOutputStream();
    int c;
    boolean sawNewline = false;
    while ((c = in.read()) >= 0) {
      if (c == '\n') {
        sawNewline = true;
        break;
      }
      buf.write(c);
      if (buf.size() > maxLine + 2) {
        throw new LineTooLongException("record: line too long");
      }
    }
    if (!sawNewline && buf.size() == 0) {
      return null;
    }
    byte[] line = buf.toByteArray();
    int len = line.length;
    if (len > 0 && line[len - 1] == '\r') {
      len--;
    }
    if (len > maxLine) {
      throw new LineTooLongException("record: line too long");
    }
    byte[] out = java.util.Arrays.copyOf(line, len);
    return opt.size() > 0 ? Bytes.fit(out, opt.size(), false, new byte[] {space}) : out;
  }
}
