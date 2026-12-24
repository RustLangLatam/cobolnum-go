package io.github.rustlanglatam.cobolnum.examples;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.copybook.CopybookOptions;
import io.github.rustlanglatam.cobolnum.copybook.CopybookSyntaxException;
import io.github.rustlanglatam.cobolnum.copybook.Copybooks;
import io.github.rustlanglatam.cobolnum.copybook.Format;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import io.github.rustlanglatam.cobolnum.copybook.Kind;
import io.github.rustlanglatam.cobolnum.copybook.Layout;
import io.github.rustlanglatam.cobolnum.copybook.Replacement;
import io.github.rustlanglatam.cobolnum.record.CobolRecord;
import io.github.rustlanglatam.cobolnum.record.Field;
import io.github.rustlanglatam.cobolnum.record.FieldError;
import io.github.rustlanglatam.cobolnum.record.InitOptions;
import io.github.rustlanglatam.cobolnum.record.LineOptions;
import io.github.rustlanglatam.cobolnum.record.LineReader;
import io.github.rustlanglatam.cobolnum.record.RecordConfig;
import io.github.rustlanglatam.cobolnum.record.ReferenceException;
import io.github.rustlanglatam.cobolnum.record.Schema;
import io.github.rustlanglatam.cobolnum.record.SchemaReader;
import io.github.rustlanglatam.cobolnum.record.Tree;
import io.github.rustlanglatam.cobolnum.record.VBOptions;
import io.github.rustlanglatam.cobolnum.record.VBReader;
import io.github.rustlanglatam.cobolnum.record.VBWriter;
import io.github.rustlanglatam.cobolnum.record.Value;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HexFormat;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

/** Snippets for the copybook and record packages, with their output asserted. */
class CopybookRecordExamplesTest {
  private static final CopybookOptions FREE = CopybookOptions.DEFAULT.withFormat(Format.FREE);
  private static final HexFormat HEX = HexFormat.ofDelimiter(" ");

  private static final String CUSTOMER =
      """
      01 CUSTOMER.
         05 CUST-ID    PIC 9(6).
         05 CUST-NAME  PIC X(10).
         05 BALANCE    PIC S9(7)V99 COMP-3.
         05 STATUS-CD  PIC X.
            88 ACTIVE  VALUE "A".
            88 CLOSED  VALUE "C" "X".
         05 PHONE-COUNT PIC 9.
         05 PHONE OCCURS 0 TO 3 TIMES DEPENDING ON PHONE-COUNT PIC X(8).
      """;

  private static Schema schema(String copybook, RecordConfig cfg) {
    return Schema.of(Copybooks.parse(copybook, FREE).roots().get(0), cfg);
  }

  private static byte[] bytes(String s) {
    return s.getBytes(StandardCharsets.ISO_8859_1);
  }

  @Test
  void layoutOffsets() {
    // snippet: layout
    Layout layout =
        Copybooks.parse(
            """
            01 ORDER.
               05 ID        PIC 9(6).
               05 NAME      PIC X(20).
               05 TOTAL     PIC S9(7)V99 COMP-3.
               05 NOTE      PIC X(30).
            """,
            FREE);
    List<String> lines = new ArrayList<>();
    layout.roots().get(0).walk(it -> lines.add(String.format("%-12s offset %2d size %2d", it.path(), it.offset(), it.size())));
    // snippet-end
    assertEquals(
        List.of(
            "ORDER        offset  0 size 61",
            "ORDER.ID     offset  0 size  6",
            "ORDER.NAME   offset  6 size 20",
            "ORDER.TOTAL  offset 26 size  5",
            "ORDER.NOTE   offset 31 size 30"),
        lines);
  }

  @Test
  void lookupAndVariableSize() {
    Layout l =
        Copybooks.parse(
            """
            01 ORDER.
               05 ITEM-COUNT PIC 99.
               05 LINE-ITEM OCCURS 1 TO 5 TIMES DEPENDING ON ITEM-COUNT.
                  10 SKU PIC X(8).
                  10 QTY PIC S9(5) COMP-3.
            """,
            FREE);
    Item order = l.roots().get(0);
    Item qty = order.lookup("QTY", "LINE-ITEM");
    assertEquals("ORDER.LINE-ITEM.QTY 10 3 COMP-3", qty.path() + " " + qty.offset() + " " + qty.size() + " " + qty.usage());
    assertEquals(13, order.minSize());
    assertEquals(57, order.size());
    assertEquals(24, order.recordSize(item -> 2));
  }

  @Test
  void replacing() {
    String library = "       01 :TAG:-REC.\n          05 :TAG:-ID  PIC 9(:N:).\n";
    List<Replacement> pairs = Copybooks.parseReplacing("==:TAG:== BY ==ORD== ==:N:== BY ==6==");
    String text = Copybooks.applyReplacing(library, Format.FIXED, pairs);
    assertEquals("01 ORD-REC.\n05 ORD-ID PIC 9(6).\n", text);
    Layout l = Copybooks.parse(text, FREE);
    assertEquals("ORD-REC 6", l.roots().get(0).name() + " " + l.roots().get(0).size());
  }

  @Test
  void syntaxErrorHasLineAndColumn() {
    CopybookSyntaxException e =
        assertThrows(
            CopybookSyntaxException.class,
            () -> Copybooks.parse("01 R.\n   05 A PIC X(3)\n   05 B PIC 9.\n", FREE));
    assertEquals("copybook: line 3, column 4: unexpected \"05\" in a data description entry", e.getMessage());
    assertEquals(3, e.line());
    assertEquals(4, e.col());
  }

  @Test
  void variableBlockedFile() throws IOException {
    Schema schema = schema(CUSTOMER, RecordConfig.ibm(37));
    ByteArrayOutputStream file = new ByteArrayOutputStream();
    // snippet: vb
    try (VBWriter w = new VBWriter(file, VBOptions.DEFAULT.withBlocked(true).withBlockSize(200))) {
      String[][] customers = {{"ANNA", "555-0100"}, {"BOB", "555-0101", "555-0102"}};
      for (String[] c : customers) {
        CobolRecord rec = schema.newRecord(Map.of("PHONE-COUNT", c.length - 1));
        rec.field("CUST-NAME").setText(c[0]);
        rec.field("BALANCE").setString("1234.50");
        for (int i = 1; i < c.length; i++) {
          rec.field("PHONE (" + i + ")").setText(c[i]);
        }
        w.write(rec.bytes());
      }
    }
    // snippet-end
    byte[] image = file.toByteArray();
    assertEquals(82, image.length);
    assertEquals("00 52 00 00", HEX.formatHex(image, 0, 4));
    VBReader r = new VBReader(new ByteArrayInputStream(image), VBOptions.DEFAULT.withBlocked(true));
    List<String> seen = new ArrayList<>();
    for (byte[] raw = r.next(); raw != null; raw = r.next()) {
      CobolRecord rec = schema.wrap(raw);
      seen.add(raw.length + " " + rec.field("CUST-NAME").text().trim() + " " + rec.field("BALANCE").dec().plain());
    }
    assertEquals(List.of("31 ANNA 1234.50", "39 BOB 1234.50"), seen);
  }

  @Test
  void subscriptedReference() {
    Schema s =
        schema(
            "01 ORDER.\n   05 LN OCCURS 3 TIMES.\n      10 CODE   PIC X(2).\n      10 AMOUNT PIC S9(3)V99.\n",
            RecordConfig.GNU_COBOL);
    CobolRecord rec = s.newRecord();
    Field f = rec.field("AMOUNT OF LN (2)");
    f.setString("-12.5");
    assertEquals("ORDER.LN(2).AMOUNT 9 0125p", f.path() + " " + f.offset() + " " + new String(f.bytes(), StandardCharsets.ISO_8859_1));
    assertEquals("-12.50", f.dec().plain());
    ReferenceException e = assertThrows(ReferenceException.class, () -> rec.field("AMOUNT OF LN (4)"));
    assertEquals("record: bad reference: subscript 4 of LN is beyond its 3 occurrences", e.getMessage());
  }

  @Test
  void conditionNames() {
    CobolRecord rec = schema(CUSTOMER, RecordConfig.GNU_COBOL).newRecord();
    rec.field("STATUS-CD").setText("X");
    assertFalse(rec.cond("ACTIVE"));
    assertTrue(rec.cond("CLOSED"));
  }

  @Test
  void redefinesViews() {
    Schema s =
        schema(
            """
            01 MSG.
               05 KIND  PIC X.
               05 BODY  PIC X(6).
               05 AS-NUMBERS REDEFINES BODY.
                  10 LOW-PART  PIC 9(3).
                  10 HIGH-PART PIC 9(3).
            """,
            RecordConfig.GNU_COBOL);
    CobolRecord rec = s.wrap(bytes("N001002"));
    assertEquals("KIND=\"N\" BODY=\"001002\"", leaves(rec.tree()));
    assertEquals("KIND=\"N\" LOW-PART=\"001\" HIGH-PART=\"002\"", leaves(rec.tree("AS-NUMBERS")));
  }

  private static String leaves(Tree tree) {
    List<String> parts = new ArrayList<>();
    tree.walk(
        n -> {
          if (n.children().isEmpty()) {
            parts.add(n.name() + "=\"" + n.text() + "\"");
          }
          return true;
        });
    return String.join(" ", parts);
  }

  @Test
  void validateReportsOneErrorPerField() {
    Schema s = schema("01 R.\n 05 QTY PIC S9(3) COMP-3.\n 05 PRICE PIC 9(3).\n", RecordConfig.GNU_COBOL);
    CobolRecord rec = s.wrap(new byte[] {0x01, 0x2C, '1', 'X', '3'});
    List<FieldError> bad = rec.validate();
    assertEquals(List.of("R.PRICE"), bad.stream().map(FieldError::path).toList());
    assertEquals("12", rec.field("QTY").dec().plain());
  }

  @Test
  void moveBetweenFields() {
    Schema s =
        schema(
            "01 R.\n   05 AMT   PIC S9(5)V99.\n   05 SHOWN PIC $$,$$9.99.\n   05 CODE  PIC X(4).\n",
            RecordConfig.GNU_COBOL);
    CobolRecord rec = s.newRecord();
    Field amt = rec.field("AMT");
    amt.setString("1234.567");
    Field shown = rec.field("SHOWN");
    shown.move(amt);
    assertEquals("$1,234.56", shown.text());
    assertThrows(RuntimeException.class, () -> rec.field("CODE").move(amt));
    CobolRecord other = s.newRecord();
    other.field("R").move(rec.field("R"));
    assertArrayEquals(rec.bytes(), other.bytes());
  }

  @Test
  void initializeWithAndWithoutReplacing() {
    Schema s =
        schema("01 R.\n   05 N  PIC 9(3).\n   05 X  PIC X(3).\n   05 P  PIC S9(3) COMP-3.\n", RecordConfig.GNU_COBOL);
    byte[] zs = new byte[8];
    Arrays.fill(zs, (byte) 'z');
    CobolRecord rec = s.wrap(zs);
    rec.initialize("", InitOptions.DEFAULT);
    assertEquals("000   \u0000\f", new String(rec.bytes(), StandardCharsets.ISO_8859_1));
    rec.initialize(
        "",
        InitOptions.DEFAULT.withReplacing(
            Map.of(Kind.NUMERIC, Value.number(Num.parse("7")), Kind.ALPHANUMERIC, Value.text("ab"))));
    assertEquals("007ab \u0000|", new String(rec.bytes(), StandardCharsets.ISO_8859_1));
  }

  @Test
  void lineSequentialAndSchemaFramed() throws IOException {
    Schema s = schema("01 R.\n 05 ID PIC 9(3).\n 05 NAME PIC X(6).\n", RecordConfig.GNU_COBOL);
    LineReader lr =
        new LineReader(new ByteArrayInputStream(bytes("001ANNA\n002BOB\n")), LineOptions.DEFAULT.withSize(s.size()));
    List<String> names = new ArrayList<>();
    for (byte[] raw = lr.next(); raw != null; raw = lr.next()) {
      names.add("\"" + s.wrap(raw).field("NAME").text() + "\"");
    }
    assertEquals(List.of("\"ANNA  \"", "\"BOB   \""), names);

    Schema odo = schema("01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC XX.\n", RecordConfig.GNU_COBOL);
    SchemaReader sr = new SchemaReader(new ByteArrayInputStream(bytes("1aa" + "3aabbcc" + "2xxyy")), odo);
    List<String> got = new ArrayList<>();
    for (byte[] raw = sr.next(); raw != null; raw = sr.next()) {
      got.add(HEX.formatHex(raw, 0, 1) + " " + raw.length);
    }
    assertEquals(List.of("31 3", "33 7", "32 5"), got);
    assertNull(sr.next());
  }
}
