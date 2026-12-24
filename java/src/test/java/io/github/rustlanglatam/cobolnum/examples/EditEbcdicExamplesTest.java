package io.github.rustlanglatam.cobolnum.examples;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.Pic;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.ebcdic.CodePage;
import io.github.rustlanglatam.cobolnum.ebcdic.EbcdicReader;
import io.github.rustlanglatam.cobolnum.ebcdic.EbcdicWriter;
import io.github.rustlanglatam.cobolnum.ebcdic.UnmappableException;
import io.github.rustlanglatam.cobolnum.edit.EditOptions;
import io.github.rustlanglatam.cobolnum.edit.InvalidSourceException;
import io.github.rustlanglatam.cobolnum.edit.PictureException;
import io.github.rustlanglatam.cobolnum.edit.Picture;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.util.HexFormat;
import org.junit.jupiter.api.Test;

/** Snippets for the edit and ebcdic packages, with their output asserted. */
class EditEbcdicExamplesTest {
  private static final HexFormat HEX = HexFormat.ofDelimiter(" ").withUpperCase();

  private static String edit(String picture, EditOptions options, String value) {
    return Picture.parse(picture, options).moveNum(Num.parse(value));
  }

  @Test
  void numericEditedMove() {
    // snippet: edit
    Picture pic = Picture.parse("ZZ,ZZ9.99CR", EditOptions.DEFAULT);
    String a = pic.moveNum(Num.parse("1234.5"));
    String b = pic.moveNum(Num.parse("-42"));
    // snippet-end
    assertEquals(" 1,234.50  ", a);
    assertEquals("    42.00CR", b);
    assertEquals("     0.00  ", pic.moveNum(Num.parse("0")));
  }

  @Test
  void floatingAndCheckProtection() {
    assertEquals(" $1,234.50", edit("$$$,$$9.99", EditOptions.DEFAULT, "1234.5"));
    assertEquals("    $12.50", edit("$$$,$$9.99", EditOptions.DEFAULT, "12.5"));
    assertEquals("     $0.00", edit("$$$,$$9.99", EditOptions.DEFAULT, "0"));
    assertEquals("**1,234.50", edit("***,**9.99", EditOptions.DEFAULT, "1234.5"));
    assertEquals("******0.00", edit("***,**9.99", EditOptions.DEFAULT, "0"));
    assertEquals("34.5", edit("99.9", EditOptions.DEFAULT, "1234.56"));
  }

  @Test
  void optionsAndBlankWhenZero() {
    EditOptions comma = EditOptions.DEFAULT.withDecimalPointIsComma(true);
    assertEquals("$12.345,67", edit("$$$.$$9,99", comma, "12345.67"));
    EditOptions hash = EditOptions.DEFAULT.withCurrency("#");
    assertEquals("#12,345.67", edit("###,##9.99", hash, "12345.67"));
    EditOptions blank = EditOptions.DEFAULT.withBlankWhenZero(true);
    assertEquals("      ", edit("ZZ9.99", blank, "0"));
  }

  @Test
  void deeditAndAlphanumericMoves() {
    Picture pic = Picture.parse("ZZ,ZZ9.99-", EditOptions.DEFAULT);
    Dec d = pic.deedit(" 1,234.50-");
    assertEquals("-1234.50", d.plain());
    Dec stored = new Pic(5, 1, true).store(d.num(), Rounding.TRUNCATION).value();
    assertEquals("-1234.5", stored.plain());

    Dec qty = new Pic(5, 0, true).parseDec("-42", Rounding.TRUNCATION).value();
    assertEquals("00042   ", Picture.parse("X(8)", EditOptions.DEFAULT).moveDec(qty));
    assertEquals(
        "   00042",
        Picture.parse("X(8)", EditOptions.DEFAULT.withJustifiedRight(true)).moveDec(qty));

    assertEquals("ABCDE", Picture.parse("X(5)", EditOptions.DEFAULT).moveText("ABCDEFG"));
    assertEquals(
        "CDEFG",
        Picture.parse("X(5)", EditOptions.DEFAULT.withJustifiedRight(true)).moveText("ABCDEFG"));
    assertEquals("31/12/2026", Picture.parse("XX/XX/XXXX", EditOptions.DEFAULT).moveText("31122026"));
  }

  @Test
  void toNumericAndCategories() {
    assertEquals("345", Picture.toNumeric("12345", new Pic(3, 0, false)).plain());
    assertThrows(InvalidSourceException.class, () -> Picture.toNumeric("-12", new Pic(3, 0, false)));
    String[][] cases = {
      {"S9(5)V99", "numeric", "7"}, {"ZZ9.99", "numeric-edited", "6"},
      {"X(10)", "alphanumeric", "10"}, {"XXBXX", "alphanumeric-edited", "5"}
    };
    for (String[] c : cases) {
      Picture p = Picture.parse(c[0], EditOptions.DEFAULT);
      assertEquals(c[1], p.category().toString());
      assertEquals(Integer.parseInt(c[2]), p.size());
    }
    assertThrows(PictureException.class, () -> Picture.parse("ZZ9.ZZ9", EditOptions.DEFAULT));
  }

  @Test
  void codePageLookupDecodeEncode() {
    CodePage euro = CodePage.lookup(1140).orElseThrow();
    assertEquals("IBM1140", euro.name());
    assertTrue(euro.isEuro());
    assertTrue(CodePage.lookup(9999).isEmpty());

    // snippet: ebcdic
    CodePage cp = CodePage.lookup(37).orElseThrow();
    String hello = cp.decode(new byte[] {(byte) 0xC8, (byte) 0x85, (byte) 0x93, (byte) 0x93, (byte) 0x96});
    byte[] cobol = cp.encode("COBOL 85");
    // snippet-end
    assertEquals("Hello", hello);
    assertEquals("C3 D6 C2 D6 D3 40 F8 F5", HEX.formatHex(cobol));
  }

  @Test
  void unmappableCharacters() {
    CodePage cp = CodePage.lookup(37).orElseThrow();
    assertEquals("F5 3F", HEX.formatHex(cp.encode("5\u20ac")));
    UnmappableException e = assertThrows(UnmappableException.class, () -> cp.strict().encode("5\u20ac"));
    assertEquals("ebcdic: U+20AC at index 1 has no mapping in CCSID 37", e.getMessage());
    assertEquals("F5 6F", HEX.formatHex(cp.substitute((byte) 0x6F).encode("5\u20ac")));
  }

  @Test
  void sameByteDifferentCharacter() {
    String[] want = {"37 |!", "500 !]", "1047 |!"};
    int i = 0;
    for (int id : new int[] {37, 500, 1047}) {
      String s = CodePage.lookup(id).orElseThrow().decode(new byte[] {0x4F, 0x5A});
      assertEquals(want[i++], id + " " + s);
    }
  }

  @Test
  void readerAndWriter() throws IOException {
    CodePage cp = CodePage.lookup(37).orElseThrow();
    try (EbcdicReader r =
        new EbcdicReader(cp, new ByteArrayInputStream(new byte[] {(byte) 0xC1, (byte) 0xC2, (byte) 0xC3}))) {
      char[] buf = new char[8];
      int n = r.read(buf);
      assertEquals("ABC", new String(buf, 0, n));
    }
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    try (EbcdicWriter w = new EbcdicWriter(cp, out)) {
      w.write("A");
    }
    assertEquals("C1", HEX.formatHex(out.toByteArray()));
  }
}
