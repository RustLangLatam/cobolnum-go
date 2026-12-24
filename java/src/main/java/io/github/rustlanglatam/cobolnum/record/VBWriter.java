package io.github.rustlanglatam.cobolnum.record;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.OutputStream;

/**
 * Writes RECFM V and VB streams. {@link #close()} writes the pending block and does not close
 * the underlying stream.
 */
public final class VBWriter implements RecordWriter, AutoCloseable {
  /**
   * The largest record data length: the RDW holds 16 bits and counts its own 4 bytes
   * (32763).
   */
  public static final int MAX_RECORD = 32767 - 4;

  /**
   * The largest block, BDW included. The length of a BDW is 15 bits: a set top bit marks an
   * extended or spanned block, which is not supported, so the writer refuses a larger block
   * size and the reader refuses such a block.
   */
  public static final int MAX_BLOCK_SIZE = 32767;

  /** The block size used when none is given. */
  public static final int DEFAULT_BLOCK_SIZE = 32760;

  private final OutputStream out;
  private final VBOptions opt;
  private final int blockSize;
  private final ByteArrayOutputStream block = new ByteArrayOutputStream();
  private int count;

  /**
   * Writes records with an RDW, grouped into blocks with a BDW when {@code opt} is blocked.
   *
   * @param out the stream
   * @param opt the format
   */
  public VBWriter(OutputStream out, VBOptions opt) {
    this.out = out;
    this.opt = opt;
    this.blockSize = opt.blockSize() == 0 ? DEFAULT_BLOCK_SIZE : opt.blockSize();
  }

  @Override
  public void write(byte[] rec) throws IOException {
    if (rec.length > MAX_RECORD) {
      throw new RecordLengthException(
          "record: wrong record length: record of " + rec.length + " bytes, the RDW holds "
              + MAX_RECORD);
    }
    int n = rec.length + 4;
    byte[] rdw = {(byte) (n >> 8), (byte) n, 0, 0};
    if (!opt.isBlocked()) {
      out.write(rdw);
      out.write(rec);
      return;
    }
    if (n + 4 > blockSize || blockSize > MAX_BLOCK_SIZE) {
      throw new RecordLengthException(
          "record: wrong record length: record of " + rec.length + " bytes does not fit a block of "
              + blockSize);
    }
    if (block.size() + n + 4 > blockSize
        || (opt.recordsPerBlock() > 0 && count >= opt.recordsPerBlock())) {
      flush();
    }
    block.writeBytes(rdw);
    block.writeBytes(rec);
    count++;
  }

  private void flush() throws IOException {
    if (block.size() == 0) {
      return;
    }
    int n = block.size() + 4;
    out.write(new byte[] {(byte) (n >> 8), (byte) n, 0, 0});
    block.writeTo(out);
    block.reset();
    count = 0;
  }

  /**
   * Writes the pending block.
   *
   * @throws IOException when the stream cannot be written
   */
  @Override
  public void close() throws IOException {
    flush();
  }
}
