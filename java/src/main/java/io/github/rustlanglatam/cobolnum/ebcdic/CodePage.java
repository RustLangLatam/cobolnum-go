package io.github.rustlanglatam.cobolnum.ebcdic;

import java.io.ByteArrayOutputStream;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * An EBCDIC code page plus the policy for characters it cannot encode. Get one with
 * {@link #lookup(int)}. Values are immutable and safe for concurrent use.
 *
 * <p>Characters are Java {@code char} values (UTF-16). Every byte of a table page
 * decodes to one BMP character. The pass-through page 65535 maps each byte to the
 * character with the same value (ISO 8859-1) and encodes only characters up to U+00FF.
 */
public final class CodePage {
  /** The EBCDIC SUB control byte, the default substitute for an unmappable character. */
  public static final byte DEFAULT_SUB = 0x3F;

  /** The IBM i job CCSID that means "no conversion". */
  public static final int PASS_THROUGH_CCSID = 65535;

  /** Names the upstream repository and commit of every table. */
  public static final String SOURCE_REVISION = PageTables.SOURCE_REVISION;

  private static final List<Page> PAGES = new ArrayList<>();
  private static final Page PASS_THROUGH = new Page(PASS_THROUGH_CCSID, "IBM65535",
      "No conversion (IBM i)", false, "", null);

  static {
    for (PageTables.Row r : PageTables.ROWS) {
      char[] dec = new char[256];
      for (int i = 0; i < 256; i++) {
        dec[i] = (char) Integer.parseInt(r.hex().substring(4 * i, 4 * i + 4), 16);
      }
      PAGES.add(new Page(r.ccsid(), r.name(), r.region(), r.euro(), r.source(), dec));
    }
  }

  /** Shared table data of one page. */
  private static final class Page {
    final int ccsid;
    final String name;
    final String region;
    final boolean euro;
    final String source;
    final char[] dec;
    private volatile Map<Character, Byte> enc;

    Page(int ccsid, String name, String region, boolean euro, String source, char[] dec) {
      this.ccsid = ccsid;
      this.name = name;
      this.region = region;
      this.euro = euro;
      this.source = source;
      this.dec = dec;
    }

    boolean raw() {
      return dec == null;
    }

    Map<Character, Byte> encodeTable() {
      Map<Character, Byte> m = enc;
      if (m == null) {
        m = new HashMap<>(512);
        for (int i = 0; i < 256; i++) {
          m.put(dec[i], (byte) i);
        }
        enc = m;
      }
      return m;
    }
  }

  private final Page page;
  private final boolean strict;
  private final byte sub;

  private CodePage(Page page, boolean strict, byte sub) {
    this.page = page;
    this.strict = strict;
    this.sub = sub;
  }

  /**
   * Returns the page for a CCSID, with the default policy (substitute
   * {@link #DEFAULT_SUB}).
   *
   * @param ccsid the coded character set ID, for example 37 or 1148
   * @return the page, or empty when the CCSID is not supported
   */
  public static Optional<CodePage> lookup(int ccsid) {
    if (ccsid == PASS_THROUGH_CCSID) {
      return Optional.of(new CodePage(PASS_THROUGH, false, DEFAULT_SUB));
    }
    for (Page p : PAGES) {
      if (p.ccsid == ccsid) {
        return Optional.of(new CodePage(p, false, DEFAULT_SUB));
      }
    }
    return Optional.empty();
  }

  /**
   * Returns every supported page in CCSID order, pass-through last.
   *
   * @return 22 pages
   */
  public static List<CodePage> all() {
    List<CodePage> out = new ArrayList<>();
    for (Page p : PAGES) {
      out.add(new CodePage(p, false, DEFAULT_SUB));
    }
    out.add(new CodePage(PASS_THROUGH, false, DEFAULT_SUB));
    return out;
  }

  /**
   * Returns the coded character set ID.
   *
   * @return the CCSID
   */
  public int ccsid() {
    return page.ccsid;
  }

  /**
   * Returns the IBM name.
   *
   * @return a name such as "IBM037"
   */
  public String name() {
    return page.name;
  }

  /**
   * Returns the countries or use the page serves.
   *
   * @return a description such as "US, Canada"
   */
  public String region() {
    return page.region;
  }

  /**
   * Reports whether the page carries the euro sign (CCSIDs 1140 to 1149).
   *
   * @return true for a euro page
   */
  public boolean isEuro() {
    return page.euro;
  }

  /**
   * Reports the pass-through page 65535, which does no conversion.
   *
   * @return true for CCSID 65535
   */
  public boolean isPassThrough() {
    return page.raw();
  }

  /**
   * Names the upstream file and git blob the table came from, relative to
   * {@link #SOURCE_REVISION}.
   *
   * @return the source, empty for the pass-through page
   */
  public String source() {
    return page.source;
  }

  /**
   * Returns the page with a policy that makes {@link #encode} throw on an unmappable
   * character.
   *
   * @return the strict page
   */
  public CodePage strict() {
    return new CodePage(page, true, sub);
  }

  /**
   * Returns the page with a policy that writes {@code b} for each unmappable character
   * (any byte, including 0x00).
   *
   * @param b the substitute byte
   * @return the substituting page
   */
  public CodePage substitute(byte b) {
    return new CodePage(page, false, b);
  }

  /**
   * Converts EBCDIC bytes to a string. Every byte maps to a character, so decoding
   * never fails.
   *
   * @param b the EBCDIC bytes
   * @return the text
   */
  public String decode(byte[] b) {
    char[] out = new char[b.length];
    for (int i = 0; i < b.length; i++) {
      out[i] = decodeByte(b[i]);
    }
    return new String(out);
  }

  /**
   * Converts one EBCDIC byte to its character.
   *
   * @param b the byte
   * @return the character
   */
  public char decodeByte(byte b) {
    int x = b & 0xFF;
    return page.raw() ? (char) x : page.dec[x];
  }

  /**
   * Converts a string to EBCDIC bytes under the page's policy.
   *
   * @param s the text
   * @return one byte per character
   * @throws UnmappableException under a strict policy, for a character the page does
   *     not hold, or for an unpaired surrogate
   */
  public byte[] encode(String s) {
    ByteArrayOutputStream out = new ByteArrayOutputStream(s.length());
    for (int i = 0; i < s.length(); ) {
      int cp = s.codePointAt(i);
      int size = Character.charCount(cp);
      boolean invalid = size == 1 && Character.isSurrogate((char) cp);
      out.write(put(cp, invalid, i));
      i += size;
    }
    return out.toByteArray();
  }

  /** Returns the byte for a code point, or applies the policy when it has no mapping. */
  int put(int cp, boolean invalid, int offset) {
    if (!invalid && cp <= 0xFFFF) {
      if (page.raw()) {
        if (cp <= 0xFF) {
          return cp;
        }
      } else {
        Byte b = page.encodeTable().get((char) cp);
        if (b != null) {
          return b & 0xFF;
        }
      }
    }
    if (strict) {
      throw new UnmappableException(
          page.ccsid, offset, invalid ? 0xFFFD : cp, invalid);
    }
    return sub & 0xFF;
  }

  @Override
  public String toString() {
    return page.name + (strict ? " (strict)" : "");
  }
}
