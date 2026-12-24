package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.copybook.Limits;
import java.io.EOFException;
import java.io.IOException;
import java.io.InputStream;
import java.util.Arrays;

/**
 * Reads RECFM F and FB records: a plain run of records of one length. It also reads IBM i
 * flat files, which are the same bytes with no RDW or BDW.
 *
 * <pre>{@code
 * RecordReader in = new FixedReader(stream, 80);
 * for (byte[] rec = in.next(); rec != null; rec = in.next()) { ... }
 * }</pre>
 */
public final class FixedReader implements RecordReader {
  private final InputStream in;
  private final int lrecl;
  private final boolean badLength;
  private boolean padLast;
  private byte padByte;
  private boolean done;

  /**
   * Reads records of {@code lrecl} bytes. A final partial record throws
   * {@link EOFException}; see {@link #padLast}. An {@code lrecl} below 1 or above
   * {@link Limits#MAX_RECORD_SIZE} makes every call of {@link #next()} throw
   * {@link RecordLengthException}.
   *
   * @param in the stream
   * @param lrecl the record length
   */
  public FixedReader(InputStream in, int lrecl) {
    this.in = in;
    this.lrecl = lrecl;
    this.badLength = lrecl < 1 || lrecl > Limits.MAX_RECORD_SIZE;
  }

  /**
   * Makes a short final record acceptable: it is padded to the record length with {@code b}
   * (usually a space). Some transfers trim the last record.
   *
   * @param b the pad byte
   * @return this reader
   */
  public FixedReader padLast(byte b) {
    padLast = true;
    padByte = b;
    return this;
  }

  @Override
  public byte[] next() throws IOException {
    if (badLength) {
      throw new RecordLengthException(
          "record: wrong record length: record length " + lrecl + " outside 1 to "
              + Limits.MAX_RECORD_SIZE);
    }
    if (done) {
      return null;
    }
    byte[] buf = new byte[lrecl];
    int n = in.readNBytes(buf, 0, lrecl);
    if (n == lrecl) {
      return buf;
    }
    done = true;
    if (n == 0) {
      return null;
    }
    if (padLast) {
      Arrays.fill(buf, n, lrecl, padByte);
      return buf;
    }
    throw new EOFException("record: " + n + " bytes left, record is " + lrecl);
  }
}
