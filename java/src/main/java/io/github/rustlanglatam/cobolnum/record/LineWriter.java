package io.github.rustlanglatam.cobolnum.record;

import java.io.IOException;
import java.io.OutputStream;

/** Writes line sequential records as text lines. */
public final class LineWriter implements RecordWriter {
  private final OutputStream out;
  private final LineOptions opt;
  private final byte space;

  /**
   * Writes records as text lines.
   *
   * @param out the stream
   * @param opt the line options
   */
  public LineWriter(OutputStream out, LineOptions opt) {
    this.out = out;
    this.opt = opt;
    this.space = opt.space() == 0 ? (byte) ' ' : opt.space();
  }

  @Override
  public void write(byte[] rec) throws IOException {
    for (byte b : rec) {
      if (b == '\n') {
        throw new FramingException("record: bad record framing: a record holds a line feed");
      }
    }
    int len = rec.length;
    if (!opt.isKeepTrailingSpaces()) {
      while (len > 0 && rec[len - 1] == space) {
        len--;
      }
    }
    out.write(rec, 0, len);
    if (opt.isCrlf()) {
      out.write('\r');
    }
    out.write('\n');
  }
}
