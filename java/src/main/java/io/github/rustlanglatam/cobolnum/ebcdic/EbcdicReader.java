package io.github.rustlanglatam.cobolnum.ebcdic;

import java.io.IOException;
import java.io.InputStream;
import java.io.Reader;

/**
 * A {@link Reader} that decodes an EBCDIC byte stream. Every byte becomes exactly one
 * character, so the reader never holds a partial character.
 *
 * <pre>{@code
 * try (Reader r = new EbcdicReader(CodePage.lookup(37).orElseThrow(), in)) { ... }
 * }</pre>
 */
public final class EbcdicReader extends Reader {
  private final CodePage page;
  private final InputStream in;

  /**
   * Creates a reader.
   *
   * @param page the code page
   * @param in the EBCDIC byte stream; closing the reader closes it
   */
  public EbcdicReader(CodePage page, InputStream in) {
    this.page = page;
    this.in = in;
  }

  @Override
  public int read(char[] cbuf, int off, int len) throws IOException {
    if (len == 0) {
      return 0;
    }
    byte[] buf = new byte[Math.min(len, 4096)];
    int n = in.read(buf, 0, buf.length);
    if (n < 0) {
      return -1;
    }
    for (int i = 0; i < n; i++) {
      cbuf[off + i] = page.decodeByte(buf[i]);
    }
    return n;
  }

  @Override
  public void close() throws IOException {
    in.close();
  }
}
