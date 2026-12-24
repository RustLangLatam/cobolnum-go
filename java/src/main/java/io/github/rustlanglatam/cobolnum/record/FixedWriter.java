package io.github.rustlanglatam.cobolnum.record;

import java.io.IOException;
import java.io.OutputStream;

/** Writes RECFM F and FB records of one length with no framing. */
public final class FixedWriter implements RecordWriter {
  private final OutputStream out;
  private final int lrecl;

  /**
   * Writes records of {@code lrecl} bytes.
   *
   * @param out the stream
   * @param lrecl the record length
   */
  public FixedWriter(OutputStream out, int lrecl) {
    this.out = out;
    this.lrecl = lrecl;
  }

  @Override
  public void write(byte[] rec) throws IOException {
    if (rec.length != lrecl) {
      throw new RecordLengthException(
          "record: wrong record length: record is " + rec.length + " bytes, file is " + lrecl);
    }
    out.write(rec);
  }
}
