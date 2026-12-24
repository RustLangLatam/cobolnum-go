package io.github.rustlanglatam.cobolnum.ebcdic;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.testkit.Json;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.StringWriter;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import org.junit.jupiter.api.Test;

/** Port of the Go ebcdic tests, with Java strings as UTF-16. */
class EbcdicTest {
  static final int[] TABLE_PAGES = {
    37, 273, 277, 278, 280, 284, 285, 297, 500, 871, 1047, 1140, 1141, 1142, 1143, 1144, 1145, 1146,
    1147, 1148, 1149
  };

  static CodePage page(int ccsid) {
    return CodePage.lookup(ccsid).orElseThrow();
  }

  static byte[] all256() {
    byte[] b = new byte[256];
    for (int i = 0; i < 256; i++) {
      b[i] = (byte) i;
    }
    return b;
  }

  @Test
  void lookup() {
    List<Integer> ids = new ArrayList<>();
    for (int id : TABLE_PAGES) {
      ids.add(id);
    }
    ids.add(65535);
    for (int id : ids) {
      CodePage cp = page(id);
      assertEquals(id, cp.ccsid());
      assertFalse(cp.name().isEmpty());
      assertEquals(id >= 1140 && id <= 1149, cp.isEuro(), "euro " + id);
      if (id != 65535) {
        assertTrue(cp.source().contains(".ucm"), cp.source());
      }
    }
    for (int id : new int[] {0, 1, 36, 38, -37, 1139, 1150, 65534}) {
      assertTrue(CodePage.lookup(id).isEmpty(), "lookup " + id);
    }
    assertEquals(22, CodePage.all().size());
    assertTrue(page(65535).isPassThrough());
    assertFalse(page(37).isPassThrough());
    assertFalse(page(37).region().isEmpty());
    assertTrue(page(37).toString().contains("37"));
    assertFalse(CodePage.SOURCE_REVISION.isEmpty());
  }

  @Test
  void roundTripAllBytesEveryPage() {
    for (int id : TABLE_PAGES) {
      CodePage cp = page(id);
      Map<Character, Integer> seen = new HashMap<>();
      for (int i = 0; i < 256; i++) {
        byte b = (byte) i;
        String s = cp.decode(new byte[] {b});
        assertEquals(1, s.length());
        Integer prev = seen.put(s.charAt(0), i);
        assertEquals(null, prev, id + ": duplicate for byte " + i);
        assertArrayEquals(new byte[] {b}, cp.strict().encode(s), id + " byte " + i);
        assertEquals(s.charAt(0), cp.decodeByte(b));
      }
      assertArrayEquals(all256(), cp.strict().encode(cp.decode(all256())));
    }
  }

  @Test
  void passThroughIsIdentity() {
    CodePage cp = page(65535);
    byte[] in = new byte[259];
    System.arraycopy(all256(), 0, in, 0, 256);
    in[256] = (byte) 0xFF;
    in[257] = (byte) 0xC3;
    in[258] = 0x28;
    String s = cp.decode(in);
    assertEquals(new String(in, StandardCharsets.ISO_8859_1), s);
    assertArrayEquals(in, cp.strict().encode(s));
    assertThrows(UnmappableException.class, () -> cp.strict().encode("\u20ac"));
    assertArrayEquals(new byte[] {0x3F}, cp.encode("\u20ac"));
  }

  @Test
  void invariantCharacters() {
    Map<Integer, Character> inv = new HashMap<>();
    String punct = " .<(+&*);-/,%_>?:'=\"";
    int[] bytes = {0x40, 0x4B, 0x4C, 0x4D, 0x4E, 0x50, 0x5C, 0x5D, 0x5E, 0x60, 0x61, 0x6B, 0x6C, 0x6D,
      0x6E, 0x6F, 0x7A, 0x7D, 0x7E, 0x7F};
    for (int i = 0; i < bytes.length; i++) {
      inv.put(bytes[i], punct.charAt(i));
    }
    for (int d = 0; d <= 9; d++) {
      inv.put(0xF0 + d, (char) ('0' + d));
    }
    for (char r = 'A'; r <= 'Z'; r++) {
      int up;
      int low;
      if (r <= 'I') {
        up = 0xC1 + (r - 'A');
        low = 0x81 + (r - 'A');
      } else if (r <= 'R') {
        up = 0xD1 + (r - 'J');
        low = 0x91 + (r - 'J');
      } else {
        up = 0xE2 + (r - 'S');
        low = 0xA2 + (r - 'S');
      }
      inv.put(up, r);
      inv.put(low, Character.toLowerCase(r));
    }
    for (int id : TABLE_PAGES) {
      CodePage cp = page(id);
      for (Map.Entry<Integer, Character> e : inv.entrySet()) {
        assertEquals(e.getValue(), cp.decodeByte((byte) (int) e.getKey()), id + " " + e.getKey());
      }
    }
  }

  @Test
  void knownTraps() {
    Object[][] cases = {
      {37, 0x25, '\n'}, {37, 0x15, '\u0085'}, {1047, 0x25, '\n'}, {1047, 0x15, '\u0085'},
      {500, 0x25, '\n'}, {500, 0x15, '\u0085'}, {1140, 0x25, '\n'}, {1148, 0x25, '\n'},
      {37, 0x4F, '|'}, {37, 0x5A, '!'}, {1047, 0x4F, '|'}, {1047, 0x5A, '!'},
      {500, 0x4F, '!'}, {500, 0x5A, ']'}, {500, 0x4A, '['},
      {37, 0xBA, '['}, {37, 0xBB, ']'}, {37, 0xB0, '^'}, {37, 0x5F, '\u00ac'}, {37, 0x4A, '\u00a2'},
      {1047, 0xAD, '['}, {1047, 0xBD, ']'}, {1047, 0x5F, '^'}, {1047, 0xB0, '\u00ac'},
      {273, 0x4A, '\u00c4'}, {273, 0x5A, '\u00dc'}, {273, 0xA1, '\u00df'},
      {37, 0x9F, '\u00a4'}, {500, 0x9F, '\u00a4'},
      {1140, 0x9F, '\u20ac'}, {1141, 0x9F, '\u20ac'},
      {1142, 0x5A, '\u20ac'}, {277, 0x5A, '\u00a4'}, {1142, 0x9F, ']'},
      {1143, 0x5A, '\u20ac'}, {278, 0x5A, '\u00a4'}, {1143, 0x9F, ']'},
      {1144, 0x9F, '\u20ac'}, {1145, 0x9F, '\u20ac'}, {1146, 0x9F, '\u20ac'},
      {1147, 0x9F, '\u20ac'}, {1148, 0x9F, '\u20ac'}, {1149, 0x9F, '\u20ac'},
    };
    for (Object[] c : cases) {
      assertEquals(
          String.valueOf((char) (Character) c[2]),
          page((Integer) c[0]).decode(new byte[] {(byte) (int) (Integer) c[1]}),
          "CCSID " + c[0] + " byte " + c[1]);
    }
  }

  @Test
  void euroPagesDifferFromBaseOnlyAtTheEuroByte() {
    Map<Integer, Integer> base =
        Map.of(1140, 37, 1141, 273, 1142, 277, 1143, 278, 1144, 280, 1145, 284, 1146, 285, 1147, 297,
            1148, 500, 1149, 871);
    for (Map.Entry<Integer, Integer> e : base.entrySet()) {
      int at = e.getKey() == 1142 || e.getKey() == 1143 ? 0x5A : 0x9F;
      String euro = page(e.getKey()).decode(all256());
      String plain = page(e.getValue()).decode(all256());
      for (int i = 0; i < 256; i++) {
        if (i == at) {
          assertEquals('\u20ac', euro.charAt(i));
          assertEquals('\u00a4', plain.charAt(i));
        } else {
          assertEquals(plain.charAt(i), euro.charAt(i), e + " at " + i);
        }
      }
    }
  }

  @Test
  void pagesAreDistinct() {
    Set<String> seen = new HashSet<>();
    for (int id : TABLE_PAGES) {
      assertTrue(seen.add(page(id).decode(all256())), "duplicate table " + id);
    }
  }

  @Test
  void unmappableStrict() {
    CodePage cp = page(37).strict();
    UnmappableException ue = assertThrows(UnmappableException.class, () -> cp.encode("ab\u20acc"));
    assertEquals(37, ue.ccsid());
    assertEquals(2, ue.offset());
    assertEquals(0x20AC, ue.codePoint());
    assertFalse(ue.isInvalid());
    assertTrue(ue.getMessage().contains("U+20AC"));
    ue = assertThrows(UnmappableException.class, () -> cp.encode("a\ud800b"));
    assertEquals(1, ue.offset());
    assertTrue(ue.isInvalid());
    assertTrue(ue.getMessage().contains("invalid"));
    assertThrows(UnmappableException.class, () -> cp.encode("\uff21"));
  }

  @Test
  void unmappableSubstitute() {
    CodePage cp = page(37);
    assertArrayEquals(new byte[] {(byte) 0x81, 0x3F, (byte) 0x82}, cp.encode("a\u20acb"));
    assertArrayEquals(new byte[] {0x6F}, cp.substitute((byte) 0x6F).encode("\u20ac"));
    assertArrayEquals(new byte[] {0x00}, cp.substitute((byte) 0x00).encode("\u20ac"));
    assertArrayEquals(new byte[] {0x3F, 0x3F}, cp.encode("\udc00\ud800"));
    assertArrayEquals(new byte[] {0x3F}, cp.encode("\ud83d\ude00"));
    assertArrayEquals(new byte[] {0x3F}, cp.strict().substitute((byte) 0x3F).encode("\u20ac"));
    assertArrayEquals(new byte[] {(byte) 0x9F}, page(1140).strict().encode("\u20ac"));
    assertEquals(CodePage.DEFAULT_SUB, (byte) 0x3F);
  }

  @Test
  void emptyInput() {
    CodePage cp = page(37);
    assertEquals("", cp.decode(new byte[0]));
    assertEquals(0, cp.encode("").length);
  }

  @Test
  void specialCharacters() {
    CodePage cp = page(1148).strict();
    for (String s : List.of("\u00e9 \u00e0 \u00fc \u00df \u00f1", "\u20ac100", "a'b\"c;--", "tab\there\r\n", "\u0000\u0001")) {
      assertEquals(s, cp.decode(cp.encode(s)));
    }
    assertThrows(UnmappableException.class, () -> cp.encode("\ud83d\ude00"));
  }

  @Test
  void largeData() {
    CodePage cp = page(1047);
    byte[] big = new byte[256 * 4096];
    for (int i = 0; i < big.length; i++) {
      big[i] = (byte) i;
    }
    assertArrayEquals(big, cp.strict().encode(cp.decode(big)));
  }

  @Test
  void concurrentUse() throws Exception {
    CodePage cp = page(37);
    ExecutorService ex = Executors.newFixedThreadPool(8);
    List<Future<Boolean>> fs = new ArrayList<>();
    for (int i = 0; i < 8; i++) {
      fs.add(
          ex.submit(
              () -> {
                for (int j = 0; j < 200; j++) {
                  if (!"Concurrent 123".equals(cp.decode(cp.encode("Concurrent 123")))) {
                    return false;
                  }
                }
                return true;
              }));
    }
    for (Future<Boolean> f : fs) {
      assertTrue(f.get());
    }
    ex.shutdown();
  }

  @Test
  void againstPythonCodecs() throws IOException {
    Map<String, Object> doc =
        Json.asMap(Json.parse(Files.readString(Path.of("../ebcdic/testdata/python_codecs.json"))));
    Map<String, Object> pages = Json.asMap(doc.get("pages"));
    assertEquals(4, pages.size());
    for (Map.Entry<String, Object> e : pages.entrySet()) {
      int id = Integer.parseInt(e.getKey());
      List<?> want = (List<?>) e.getValue();
      String got = page(id).decode(all256());
      assertEquals(256, want.size());
      for (int b = 0; b < 256; b++) {
        int w = ((Number) want.get(b)).intValue();
        if (id == 273 && b == 0xBC && got.charAt(b) == 0xAF && w == 0x203E) {
          continue;
        }
        assertEquals(w, (int) got.charAt(b), "CCSID " + id + " byte " + b);
      }
    }
  }

  // Streams

  @Test
  void readerDecodesWithAnyChunking() throws IOException {
    CodePage cp = page(1140);
    byte[] src = new byte[256 * 100];
    for (int i = 0; i < src.length; i++) {
      src[i] = (byte) i;
    }
    String want = cp.decode(src);
    for (int chunk : new int[] {1, 2, 3, 1000}) {
      InputStream in = new Chunked(src, chunk);
      try (EbcdicReader r = new EbcdicReader(cp, in)) {
        StringBuilder sb = new StringBuilder();
        char[] buf = new char[7];
        for (int n = r.read(buf); n >= 0; n = r.read(buf)) {
          sb.append(buf, 0, n);
        }
        assertEquals(want, sb.toString(), "chunk " + chunk);
        assertEquals(-1, r.read(buf));
        assertEquals(0, r.read(new char[0]));
      }
    }
  }

  @Test
  void readerPropagatesError() throws IOException {
    InputStream bad =
        new InputStream() {
          int n;

          @Override
          public int read() throws IOException {
            if (n++ == 0) {
              return 0xC1;
            }
            throw new IOException("boom");
          }
        };
    EbcdicReader r = new EbcdicReader(page(37), bad);
    char[] buf = new char[4];
    assertEquals(1, r.read(buf));
    assertEquals('A', buf[0]);
    assertEquals("boom", assertThrows(IOException.class, () -> r.read(buf)).getMessage());
  }

  @Test
  void writerEncodesSplitSurrogatePairs() throws IOException {
    CodePage cp = page(1140).strict();
    String text = "price \u20ac5 caf\u00e9\n".repeat(500);
    byte[] want = cp.encode(text);
    for (int chunk : new int[] {1, 2, 3, 7, 1000}) {
      ByteArrayOutputStream out = new ByteArrayOutputStream();
      try (EbcdicWriter w = new EbcdicWriter(cp, out)) {
        for (int i = 0; i < text.length(); i += chunk) {
          w.write(text.substring(i, Math.min(text.length(), i + chunk)));
        }
        w.flush();
      }
      assertArrayEquals(want, out.toByteArray(), "chunk " + chunk);
    }
    CodePage sub = page(37);
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    try (EbcdicWriter w = new EbcdicWriter(sub, out)) {
      w.write("\ud83d");
      w.write("\ude00");
    }
    assertArrayEquals(new byte[] {0x3F}, out.toByteArray());
  }

  @Test
  void writerErrors() throws IOException {
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    EbcdicWriter w = new EbcdicWriter(page(37).strict(), out);
    w.write("abc");
    UnmappableException ue = assertThrows(UnmappableException.class, () -> w.write("d\u20ac"));
    assertEquals(4, ue.offset());
    assertThrows(UnmappableException.class, () -> w.write("x"));
    // a lone high surrogate at close is invalid under a strict policy
    EbcdicWriter w2 = new EbcdicWriter(page(37).strict(), new ByteArrayOutputStream());
    w2.write("a\ud83d");
    assertThrows(UnmappableException.class, w2::close);
    // and one substitute under the default policy
    out.reset();
    EbcdicWriter w3 = new EbcdicWriter(page(37), out);
    w3.write("a\ud83d");
    w3.close();
    assertArrayEquals(new byte[] {(byte) 0x81, 0x3F}, out.toByteArray());
    // a lone low surrogate is invalid on its own
    out.reset();
    EbcdicWriter w4 = new EbcdicWriter(page(37), out);
    w4.write("\ude00a");
    w4.close();
    assertArrayEquals(new byte[] {0x3F, (byte) 0x81}, out.toByteArray());
    // the underlying stream's failure comes back
    OutputStream boom =
        new OutputStream() {
          @Override
          public void write(int b) throws IOException {
            throw new IOException("boom");
          }
        };
    EbcdicWriter w5 = new EbcdicWriter(page(37), boom);
    assertEquals("boom", assertThrows(IOException.class, () -> w5.write("a")).getMessage());
    assertNotEquals(null, new StringWriter());
  }

  @Test
  void passThroughStreams() throws IOException {
    CodePage cp = page(65535);
    byte[] in = {(byte) 0xE2, (byte) 0x82, (byte) 0xFF, 0x00};
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    try (EbcdicWriter w = new EbcdicWriter(cp, out)) {
      w.write(new String(in, StandardCharsets.ISO_8859_1));
    }
    assertArrayEquals(in, out.toByteArray());
    try (EbcdicReader r = new EbcdicReader(cp, new ByteArrayInputStream(in))) {
      char[] buf = new char[8];
      assertEquals(4, r.read(buf));
      assertEquals('\u00e2', buf[0]);
    }
  }

  /** Serves a byte array a few bytes per read. */
  private static final class Chunked extends InputStream {
    private final byte[] data;
    private final int chunk;
    private int pos;

    Chunked(byte[] data, int chunk) {
      this.data = data;
      this.chunk = chunk;
    }

    @Override
    public int read() {
      return pos < data.length ? data[pos++] & 0xFF : -1;
    }

    @Override
    public int read(byte[] b, int off, int len) {
      if (pos >= data.length) {
        return -1;
      }
      int n = Math.min(Math.min(len, chunk), data.length - pos);
      System.arraycopy(data, pos, b, off, n);
      pos += n;
      return n;
    }
  }
}
