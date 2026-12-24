package io.github.rustlanglatam.cobolnum.ebcdic;

import java.io.IOException;
import java.io.OutputStream;
import java.io.Writer;

/**
 * A {@link Writer} that encodes text as EBCDIC on an {@link OutputStream}. A surrogate
 * pair split across two {@code write} calls is held until it is complete. After an
 * encoding error the writer is unusable and throws the same error again.
 *
 * <p>{@link #close()} encodes a held lone high surrogate under the page's policy and
 * closes the stream. The reported offset counts the characters of the whole stream.
 */
public final class EbcdicWriter extends Writer {
  private final CodePage page;
  private final OutputStream out;
  private char pending;
  private boolean hasPending;
  private long offset;
  private RuntimeException failure;

  /**
   * Creates a writer.
   *
   * @param page the code page, with its policy for unmappable characters
   * @param out the EBCDIC byte stream
   */
  public EbcdicWriter(CodePage page, OutputStream out) {
    this.page = page;
    this.out = out;
  }

  @Override
  public void write(char[] cbuf, int off, int len) throws IOException {
    if (failure != null) {
      throw failure;
    }
    try {
      byte[] buf = new byte[len + 1];
      int n = 0;
      for (int i = off; i < off + len; i++) {
        char c = cbuf[i];
        if (hasPending) {
          hasPending = false;
          if (Character.isLowSurrogate(c)) {
            buf[n++] = (byte) page.put(Character.toCodePoint(pending, c), false, (int) offset);
            offset += 2;
            continue;
          }
          buf[n++] = (byte) page.put(pending, true, (int) offset);
          offset++;
        }
        if (Character.isHighSurrogate(c)) {
          pending = c;
          hasPending = true;
        } else {
          buf[n++] = (byte) page.put(c, Character.isLowSurrogate(c), (int) offset);
          offset++;
        }
      }
      out.write(buf, 0, n);
    } catch (RuntimeException e) {
      failure = e;
      throw e;
    }
  }

  @Override
  public void flush() throws IOException {
    out.flush();
  }

  @Override
  public void close() throws IOException {
    if (failure == null && hasPending) {
      hasPending = false;
      try {
        out.write(page.put(pending, true, (int) offset));
      } catch (RuntimeException e) {
        failure = e;
        throw e;
      }
    }
    out.close();
  }
}
