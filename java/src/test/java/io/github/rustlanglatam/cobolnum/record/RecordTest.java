package io.github.rustlanglatam.cobolnum.record;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.CobolNumException;
import io.github.rustlanglatam.cobolnum.Ctx;
import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.FormatException;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.NumericClass;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.SignPolicy;
import io.github.rustlanglatam.cobolnum.SizeException;
import io.github.rustlanglatam.cobolnum.copybook.AmbiguousException;
import io.github.rustlanglatam.cobolnum.copybook.CopybookOptions;
import io.github.rustlanglatam.cobolnum.copybook.Copybooks;
import io.github.rustlanglatam.cobolnum.copybook.CountException;
import io.github.rustlanglatam.cobolnum.copybook.Dialect;
import io.github.rustlanglatam.cobolnum.copybook.Format;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import io.github.rustlanglatam.cobolnum.copybook.Kind;
import io.github.rustlanglatam.cobolnum.copybook.Layout;
import io.github.rustlanglatam.cobolnum.copybook.NotFoundException;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.EOFException;
import java.io.IOException;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HexFormat;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

/** Port of the hand-written tests of the Go record package. */
class RecordTest {
  static final CopybookOptions FREE = CopybookOptions.DEFAULT.withFormat(Format.FREE);
  static final HexFormat HEX = HexFormat.of();

  static Schema schemaOf(String src, CopybookOptions opt, RecordConfig cfg) {
    Layout l = Copybooks.parse(src, opt.withFormat(Format.FREE));
    return Schema.of(l.roots().get(0), cfg);
  }

  static Schema schemaOf(String src) {
    return schemaOf(src, CopybookOptions.DEFAULT, RecordConfig.GNU_COBOL);
  }

  static byte[] b(String s) {
    return s.getBytes(StandardCharsets.ISO_8859_1);
  }

  static String s(byte[] b) {
    return new String(b, StandardCharsets.ISO_8859_1);
  }

  static final String ORDER =
      """
      01 ORDER.
         05 HDR.
            10 ID     PIC 9(4).
            10 NAME   PIC X(6).
         05 LN OCCURS 3 TIMES.
            10 CODE   PIC X(2).
            10 AMOUNT PIC S9(3)V99.
            10 CELL OCCURS 2 PIC 9.
         05 TOTAL PIC S9(5)V99 COMP-3.
      """;

  @Test
  void referencesQualificationAndSubscripts() {
    CobolRecord r = schemaOf(ORDER).newRecord();
    r.field("ID OF HDR").setString("42");
    r.field("name in order").setString("ANNA");
    r.field("AMOUNT OF LN (3)").setString("-12.5");
    r.field("amount of ln (1)").setString("7");
    r.field("CELL OF LN (2, 1)").setString("5");
    r.field("CELL (3 2) OF LN").setString("9");
    r.field("CODE IN LN(2)").setString("ab");
    assertEquals("0042ANNA  ", s(Arrays.copyOf(r.bytes(), 10)));
    Field f = r.field("AMOUNT OF LN (3)");
    assertEquals(10 + 2 * (2 + 5 + 2) + 2, f.offset());
    assertEquals("ORDER.LN(3).AMOUNT", f.path());
    assertEquals("-12.50", f.dec().plain());
    assertEquals("9", r.field("CELL OF LN (3, 2)").text());
    for (String bad :
        List.of("", "AMOUNT OF LN", "AMOUNT OF LN (4)", "AMOUNT OF LN (0)", "AMOUNT OF LN (1",
            "AMOUNT OF", "OF LN", "NOPE", "AMOUNT LN (1)", "ID OF HDR (1)", "AMOUNT OF LN (1, 1)",
            "AMOUNT OF LN (x)", "AMOUNT OF LN ()", "ID )", "(1)", "ID ( (1))", "AMOUNT OF LN (-1)",
            "AMOUNT OF LN (99999999999)")) {
      assertThrows(ReferenceException.class, () -> r.field(bad), bad);
    }
    assertThrows(ReferenceException.class, () -> r.field("CELL OF LN (1, 3)"));
    assertEquals(3, r.occurrences(r.field("AMOUNT OF LN (1)").item().parent().orElseThrow()));
    assertEquals(1, r.occurrences(r.field("ID OF HDR").item()));
    assertEquals(10, r.length() - r.field("TOTAL").length() - 27);
  }

  @Test
  void setNumRulesPerUsage() {
    CobolRecord r =
        schemaOf(
                """
                01 R.
                 05 D PIC S9(3)V9 .
                 05 U PIC 9(3).
                 05 P PIC S9(3) COMP-3.
                 05 B PIC S9(4) COMP.
                 05 B5 PIC S9(4) COMP-5.
                 05 L PIC S9(3) SIGN LEADING SEPARATE.
                """,
                CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL),
                RecordConfig.GNU_COBOL)
            .newRecord();
    Object[][] cases = {
      {"D", "12.34", false, "f1f2f3"}, {"U", "-5", false, "303035"}, {"U", "1234", true, "323334"},
      {"P", "-12", false, "012d"}, {"B", "300", false, "012c"}, {"B", "12345", true, "0929"},
      {"B5", "-2", false, "feff"}, {"L", "-7", false, "2d303037"},
    };
    for (Object[] c : cases) {
      Field f = r.field((String) c[0]);
      boolean se = f.setNum(Num.parse((String) c[1]), Rounding.TRUNCATION);
      assertEquals(c[2], se, c[0] + " " + c[1]);
      if (c[0].equals("D")) {
        assertEquals("12.3", f.dec().plain());
        continue;
      }
      assertEquals(c[3], HEX.formatHex(f.bytes()), c[0] + " " + c[1]);
    }
    Num bad = Ctx.GNU_EXTEND.div(Num.of(1), Num.of(0));
    assertThrows(SizeException.class, () -> r.field("U").setNum(bad, Rounding.TRUNCATION));
    assertThrows(SizeException.class, () -> r.field("B").setNum(bad, Rounding.TRUNCATION));
    assertThrows(RecordLengthException.class, () -> r.field("B").setBytes(new byte[] {1}));
  }

  @Test
  void ebcdicConfigAndText() {
    RecordConfig cfg = RecordConfig.ibm(37);
    CobolRecord r =
        schemaOf(
                "01 R.\n 05 T PIC X(5).\n 05 N PIC S9(3).\n 05 P PIC S9(3) COMP-3.\n 05 F COMP-1.\n"
                    + " 05 Z PIC S9(2) SIGN LEADING SEPARATE.\n",
                CopybookOptions.DEFAULT,
                cfg)
            .newRecord();
    for (Map.Entry<String, String> e :
        Map.of("T", "Hi", "N", "-12", "P", "123", "F", "1.5", "Z", "5").entrySet()) {
      r.field(e.getKey()).setString(e.getValue());
    }
    assertEquals("c889404040" + "f0f1d2" + "123c" + "41180000" + "4ef0f5", HEX.formatHex(r.bytes()));
    assertEquals("Hi   ", r.field("T").text());
    assertThrows(IllegalArgumentException.class, () -> RecordConfig.ibm(36));
    assertTrue(cfg.isEbcdic());
    assertEquals(37, cfg.codePage().orElseThrow().ccsid());
    assertTrue(RecordConfig.DEFAULT.codePage().isEmpty());
    // the default code page of an EBCDIC config without one is CCSID 37
    Schema s37 =
        schemaOf("01 R.\n 05 T PIC X(2).\n", CopybookOptions.DEFAULT, RecordConfig.DEFAULT.withEbcdic(true));
    CobolRecord r37 = s37.newRecord();
    r37.field("T").setText("A");
    assertEquals("c140", HEX.formatHex(r37.bytes()));
    assertFalse(RecordConfig.DEFAULT.isBinaryLittle());
    assertTrue(RecordConfig.GNU_COBOL.isNativeLittle());
    assertEquals(SignPolicy.LENIENT, RecordConfig.DEFAULT.policy());
  }

  @Test
  void justifiedAndTruncation() {
    CobolRecord r =
        schemaOf("01 REC.\n 05 LEFT1 PIC X(4).\n 05 RIGHT1 PIC X(4) JUSTIFIED RIGHT.\n").newRecord();
    r.field("LEFT1").setText("abcdef");
    r.field("RIGHT1").setText("abcdef");
    assertEquals("abcdcdef", s(r.bytes()));
    r.field("LEFT1").setText("ab");
    r.field("RIGHT1").setText("ab");
    assertEquals("ab    ab", s(r.bytes()));
  }

  @Test
  void groupMove() {
    CobolRecord r =
        schemaOf(
                "01 R.\n 05 A.\n  10 A1 PIC X(3).\n  10 A2 PIC 9(2).\n 05 B.\n  10 B1 PIC X(8).\n 05 C PIC X(2).\n")
            .newRecord();
    r.field("A1").setString("xyz");
    r.field("A2").setString("42");
    Field a = r.field("A");
    Field bf = r.field("B");
    bf.move(a);
    assertEquals("xyz42   ", bf.text());
    Field c = r.field("C");
    c.move(a);
    assertEquals("xy", c.text());
    a.move(bf);
    assertEquals("xyz42", a.text());
  }

  @Test
  void elementaryMoveCategories() {
    CobolRecord r =
        schemaOf(
                """
                01 R.
                 05 N5 PIC S9(5)V99.
                 05 N3 PIC 9(3).
                 05 ED PIC $$,$$9.99.
                 05 AX PIC X(6).
                 05 AX2 PIC X(2).
                 05 AL PIC A(3).
                 05 PK PIC S9(4) COMP-3.
                 05 FL COMP-2.
                 05 AE PIC XXBXX.
                """)
            .newRecord();
    r.field("N5").setString("-12345.67");
    r.field("N3").move(r.field("N5"));
    assertEquals("345", r.field("N3").dec().plain());
    r.field("ED").move(r.field("N5"));
    String ed = r.field("ED").text();
    assertTrue(ed.equals("$2,345.67") || ed.equals("$12,345.67"), ed);
    assertFalse(r.field("ED").dec().plain().isEmpty());
    r.field("PK").move(r.field("ED"));
    r.field("N3").setString("7");
    r.field("AX").move(r.field("N3"));
    assertEquals("007   ", r.field("AX").text());
    r.field("AX2").move(r.field("AX"));
    assertEquals("00", r.field("AX2").text());
    r.field("AX").setText("123");
    assertThrows(CobolNumException.class, () -> r.field("N3").move(r.field("AX")));
    r.field("AX").setText("123456");
    r.field("N3").move(r.field("AX"));
    assertEquals("456", r.field("N3").dec().plain());
    assertThrows(CobolNumException.class, () -> r.field("AL").move(r.field("N3")));
    byte[] before = r.bytes().clone();
    assertThrows(CobolNumException.class, () -> r.field("AX").move(r.field("N5")));
    assertArrayEquals(before, r.bytes());
    r.field("AX").setText("abcd");
    r.field("AE").move(r.field("AX"));
    assertEquals("ab cd", r.field("AE").text());
    r.field("FL").setString("2.5");
    r.field("N5").move(r.field("FL"));
    assertEquals("2.50", r.field("N5").dec().plain().replaceFirst("^0+(?=\\d\\.)", ""));
    assertThrows(ItemCategoryException.class, () -> r.field("AL").move(r.field("FL")));
    assertThrows(CobolNumException.class, () -> r.field("N3").move(r.field("AL")));
  }

  @Test
  void initialize() {
    CobolRecord r =
        schemaOf(
                """
                01 R.
                 05 N PIC 9(3) VALUE 7.
                 05 X PIC X(3) VALUE "ab".
                 05 G.
                    10 GN PIC S9(3)V9 COMP-3.
                    10 GA PIC A(2).
                    10 FILLER PIC X(2).
                    10 GE PIC ZZ9.99.
                 05 T OCCURS 2.
                    10 TN PIC 9(2).
                    10 TX PIC X(2).
                 05 K PIC X(2).
                 05 K2 REDEFINES K PIC 9(2).
                """)
            .newRecord();
    assertEquals("007ab ", s(Arrays.copyOf(r.bytes(), 6)));
    Arrays.fill(r.bytes(), (byte) 'Z');
    r.initialize("", InitOptions.DEFAULT);
    assertEquals("0.0", r.field("GN").dec().plain());
    String all = s(r.bytes());
    assertEquals("000", all.substring(0, 3));
    assertEquals("   ", all.substring(3, 6));
    assertEquals("  0.00", r.field("GE").text());
    assertTrue(all.contains("ZZ"));
    assertEquals("  ", r.field("K").text());
    r.initialize(
        "G",
        InitOptions.DEFAULT.withReplacing(
            Map.of(
                Kind.NUMERIC, Value.number(Num.parse("5")),
                Kind.ALPHABETIC, Value.text("QQ"),
                Kind.NUMERIC_EDITED, Value.number(Num.parse("1.5")))));
    assertEquals("5.0", r.field("GN").dec().plain());
    assertEquals("QQ", r.field("GA").text());
    assertEquals("  1.50", r.field("GE").text());
    r.initialize("", InitOptions.DEFAULT.withToValue(true));
    assertEquals("007ab ", s(Arrays.copyOf(r.bytes(), 6)));
    byte[] snapshot = r.bytes().clone();
    assertThrows(
        ItemCategoryException.class,
        () ->
            r.initialize(
                "",
                InitOptions.DEFAULT.withReplacing(
                    Map.of(
                        Kind.ALPHANUMERIC, Value.number(Num.parse("1")),
                        Kind.NUMERIC, Value.number(Num.parse("9"))))));
    assertThrows(
        ItemCategoryException.class,
        () -> r.initialize("", InitOptions.DEFAULT.withReplacing(Map.of(Kind.GROUP, Value.text("x")))));
    assertArrayEquals(snapshot, r.bytes());
    r.initialize("T (2)", InitOptions.DEFAULT.withReplacing(Map.of(Kind.ALPHANUMERIC, Value.text("-"))));
    assertEquals("- ", r.field("TX (2)").text());
    assertFalse(r.field("TX (1)").text().equals("- "));
    assertThrows(ReferenceException.class, () -> r.initialize("A (0)", InitOptions.DEFAULT));
    assertFalse(InitOptions.DEFAULT.isToValue());
    assertTrue(InitOptions.DEFAULT.replacing().isEmpty());
    assertTrue(Value.number(Num.of(1)).isNumber());
  }

  @Test
  void conditions() {
    CobolRecord r =
        schemaOf(
                """
                01 R.
                 05 S PIC X(3).
                    88 OK VALUE "A" "BC".
                    88 BLANKS VALUE SPACES.
                    88 ALLX VALUE ALL "X".
                    88 HI VALUE HIGH-VALUES.
                 05 N PIC S99.
                    88 SMALL VALUE -5 THRU 5.
                    88 ZER VALUE ZERO.
                 05 T OCCURS 2 PIC 9.
                    88 ISON VALUE 1.
                """)
            .newRecord();
    assertTrue(r.cond("BLANKS"));
    assertFalse(r.cond("OK"));
    r.field("S").setString("A");
    assertTrue(r.cond("OK"));
    assertFalse(r.cond("BLANKS"));
    r.field("S").setString("BC");
    assertTrue(r.cond("OK"));
    r.field("S").setString("XXX");
    assertTrue(r.cond("ALLX"));
    r.field("S").setString("XX");
    assertFalse(r.cond("ALLX"));
    Arrays.fill(r.bytes(), 0, 3, (byte) 0xFF);
    assertTrue(r.cond("HI"));
    r.field("N").setString("-5");
    assertTrue(r.cond("SMALL"));
    assertFalse(r.cond("ZER"));
    r.field("N").setString("6");
    assertFalse(r.cond("SMALL"));
    r.field("N").setString("0");
    assertTrue(r.cond("ZER"));
    r.field("T (2)").setString("1");
    assertTrue(r.cond("ISON (2)"));
    assertFalse(r.cond("ISON (1)"));
    assertTrue(r.cond("ISON OF T (2)"));
    assertThrows(ReferenceException.class, () -> r.cond("ISON"));
    assertThrows(ReferenceException.class, () -> r.cond("NOPE"));
    System.arraycopy(b("ZZ"), 0, r.bytes(), 3, 2);
    assertThrows(InvalidDataException.class, () -> r.cond("SMALL"));
  }

  @Test
  void conditionKindMismatches() {
    CobolRecord r =
        schemaOf(
                """
                01 R.
                 05 S PIC X(2).
                    88 NUMLIT VALUE 5.
                 05 N PIC 99.
                    88 TXT VALUE "AB".
                    88 HEXC VALUE X"3132".
                 05 Q PIC X(2).
                    88 NUL VALUE NULL.
                    88 QUO VALUE QUOTE.
                    88 RNG VALUE "AA" THRU "ZZ".
                """)
            .newRecord();
    assertThrows(ItemCategoryException.class, () -> r.cond("NUMLIT"));
    assertThrows(ItemCategoryException.class, () -> r.cond("TXT"));
    assertFalse(r.cond("NUL"));
    assertFalse(r.cond("QUO"));
    r.field("Q").setText("MM");
    assertTrue(r.cond("RNG"));
    r.field("Q").setText("mm");
    assertFalse(r.cond("RNG"));
  }

  @Test
  void validationPerFieldAndPolicy() {
    String src =
        "01 R.\n 05 A PIC S9(3) COMP-3.\n 05 B PIC S9(3).\n 05 C PIC 9(3).\n 05 D PIC S9(4) COMP.\n"
            + " 05 X PIC X(2).\n 05 E PIC ZZ9.\n";
    CobolRecord r = schemaOf(src).newRecord();
    r.field("A").setString("5");
    r.field("B").setString("-7");
    r.field("C").setString("9");
    r.field("D").setString("1");
    r.field("A").setBytes(new byte[] {0x00, 0x5E});
    r.field("C").setBytes(b("9 9"));
    r.field("D").setBytes(new byte[] {0x27, 0x10});
    r.field("E").setBytes(b("A12"));
    List<FieldError> bad = r.validate();
    assertEquals(List.of("R.C", "R.D", "R.E"), bad.stream().map(FieldError::path).toList());
    for (FieldError e : bad) {
      assertTrue(e.cause() instanceof InvalidDataException, e.path());
      assertFalse(e.message().isEmpty());
    }
    Schema strict = schemaOf(src, CopybookOptions.DEFAULT, RecordConfig.GNU_COBOL.withPolicy(SignPolicy.STRICT));
    CobolRecord sr = strict.wrap(r.bytes().clone());
    assertEquals(
        List.of("R.A", "R.C", "R.D", "R.E"),
        sr.validate().stream().map(FieldError::path).toList());
    assertFalse(r.field("C").numericClass().isNumeric());
    assertTrue(r.field("B").numericClass().isNegative());
    assertEquals("-7", r.field("B").dec().plain());
    int errs = 0;
    for (Node n : r.tree().nodes()) {
      if (n.error().isPresent()) {
        errs++;
      }
    }
    assertEquals(3, errs);
    assertEquals(NumericClass.NOT_NUMERIC, r.field("X").numericClass());
  }

  @Test
  void redefinesViews() {
    Schema s =
        schemaOf(
            """
            01 R.
             05 K PIC X.
             05 BODY PIC X(6).
             05 NUM REDEFINES BODY.
                10 N1 PIC 9(3).
                10 N2 PIC 9(3).
             05 TXT REDEFINES BODY.
                10 T1 PIC X(2).
                10 T2 PIC X(4).
            """);
    CobolRecord r = s.wrap(b("A123456"));
    assertEquals("R K BODY", names(r.tree()));
    assertEquals("R K NUM N1 N2", names(r.tree("NUM")));
    assertEquals("R K TXT T1 T2", names(r.tree("TXT")));
    assertThrows(ReferenceException.class, () -> r.tree("K"));
    assertThrows(ReferenceException.class, () -> r.tree("NOPE"));
    assertEquals("456", r.field("N2").text());
    assertEquals("12", r.field("T1").text());
    assertEquals("123456", r.field("BODY").text());
    CobolRecord r2 = s.wrap(b("AABCDEF"));
    assertEquals(0, r2.validate().size());
    assertEquals(2, r2.validate("NUM").size());
  }

  private static String names(Tree t) {
    List<String> out = new ArrayList<>();
    t.walk(n -> out.add(n.name()));
    return String.join(" ", out);
  }

  @Test
  void variableLengthRecord() {
    Schema s =
        schemaOf(
            "01 R.\n 05 N PIC 9(2).\n 05 T OCCURS 1 TO 4 DEPENDING ON N.\n  10 V PIC X(2).\n 05 AFTER PIC X(3).\n");
    assertTrue(s.isVariable());
    assertEquals(2 + 8 + 3, s.size());
    assertEquals(2 + 2 + 3, s.minSize());
    CobolRecord r = s.wrap(b("03aabbccXYZ"));
    Field a = r.field("AFTER");
    assertEquals("XYZ", a.text());
    assertEquals(8, a.offset());
    assertThrows(ReferenceException.class, () -> r.field("V (4)"));
    assertThrows(RecordLengthException.class, () -> s.wrap(b("03aabbccXY")));
    assertThrows(CountException.class, () -> s.wrap(b("05aabbccXYZ")));
    assertThrows(CobolNumException.class, () -> s.wrap(b("0Xaabbcc")));
    assertThrows(RecordLengthException.class, () -> s.wrap(b("0")));
    Field n = r.field("N");
    assertThrows(CountChangeException.class, () -> n.setString("2"));
    assertEquals("03", s(Arrays.copyOf(r.bytes(), 2)));
    n.setString("3");
    r.initialize("", InitOptions.DEFAULT);
    assertEquals("03", s(Arrays.copyOf(r.bytes(), 2)));
    CobolRecord nr = s.newRecord(Map.of("N", 2));
    assertEquals(2 + 4 + 3, nr.length());
    assertEquals("02", s(Arrays.copyOf(nr.bytes(), 2)));
    Prefix p1 = s.lengthFromPrefix(b("0"));
    assertFalse(p1.known());
    assertEquals(2, p1.length());
    Prefix p2 = s.lengthFromPrefix(b("04"));
    assertTrue(p2.known());
    assertEquals(13, p2.length());
    assertThrows(ReferenceException.class, () -> s.newRecord(Map.of("NOPE", 2)));
    assertEquals(s.minSize(), s.newRecord().length());
    assertThrows(CountException.class, () -> s.newRecord(Map.of("N", 9)));
    CobolRecord copy = r.copy();
    assertArrayEquals(r.bytes(), copy.bytes());
    assertThrows(CountChangeException.class, () -> copy.field("N").setString("1"));
  }

  @Test
  void twoVariableTablesInOneRecord() {
    Schema s =
        schemaOf(
            "01 R.\n 05 N PIC 9.\n 05 T1 OCCURS 1 TO 3 DEPENDING ON N PIC X.\n 05 M PIC 9.\n"
                + " 05 T2 OCCURS 1 TO 3 DEPENDING ON M PIC XX.\n");
    CobolRecord r = s.wrap(b("2ab3xxyyzz"));
    assertEquals(3, r.field("M").offset());
    assertEquals(8, r.field("T2 (3)").offset());
    assertFalse(s.lengthFromPrefix(b("2ab")).known());
  }

  @Test
  void nationalAndRawKinds() {
    CobolRecord r =
        schemaOf(
                "01 R.\n 05 N PIC N(3).\n 05 P USAGE POINTER.\n 05 I USAGE INDEX.\n",
                CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL),
                RecordConfig.GNU_COBOL)
            .newRecord();
    Field n = r.field("N");
    n.setText("H\u00e9");
    assertEquals("H\u00e9 ", n.text());
    assertEquals("004800e90020", HEX.formatHex(n.bytes()));
    Field p = r.field("P");
    assertThrows(ItemCategoryException.class, p::text);
    assertThrows(ItemCategoryException.class, p::dec);
    assertThrows(ItemCategoryException.class, () -> p.setNum(Num.of(1), Rounding.TRUNCATION));
    assertEquals(8, p.length());
    assertEquals(NumericClass.NOT_NUMERIC, p.numericClass());
    assertEquals(0, new java.math.BigInteger(1, r.field("I").bytes()).intValue());
  }

  @Test
  void floatFormats() {
    Object[][] cases = {
      {FloatKind.IEEE, "0000c03f"}, {FloatKind.IEEE_BIG, "3fc00000"}, {FloatKind.HFP, "41180000"}
    };
    for (Object[] c : cases) {
      Schema s =
          schemaOf(
              "01 R.\n 05 F COMP-1.\n 05 G COMP-2.\n",
              CopybookOptions.DEFAULT,
              RecordConfig.GNU_COBOL.withFloat((FloatKind) c[0]));
      CobolRecord r = s.newRecord();
      Field f = r.field("F");
      f.setString("1.5");
      assertEquals(c[1], HEX.formatHex(f.bytes()));
      assertEquals(0, f.num().compareTo(Num.parse("1.5")));
      Field g = r.field("G");
      g.setString("0.1");
      assertThrows(SizeException.class, g::num);
      assertEquals(0, g.floatRounded(4, Rounding.ROUNDED).compareTo(Num.parse("0.1000")));
    }
  }

  @Test
  void valueClausesApplyAtNew() {
    String src =
        """
        01 R.
         05 A PIC X(3) VALUE "ab".
         05 B PIC X(3) VALUE ALL "xy".
         05 C PIC X(2) VALUE HIGH-VALUES.
         05 D PIC X(2) VALUE LOW-VALUE.
         05 E PIC X(2) VALUE QUOTES.
         05 F PIC X(2) VALUE X"4142".
         05 G PIC 9(2) VALUE ZERO.
         05 H PIC S9(3)V9 VALUE -1.5.
         05 I PIC X(2) VALUE ZEROS.
         05 J PIC X(2) VALUE SPACES.
         05 K PIC S9(3) COMP-3 VALUE 12.
         05 L COMP-2 VALUE 2.5.
         05 M PIC ZZ9 VALUE 7.
         05 GRP VALUE "QRST".
            10 G1 PIC X(2).
            10 G2 PIC X(2).
        """;
    CobolRecord r = schemaOf(src).newRecord();
    assertTrue(s(r.bytes()).startsWith("ab xyx\u00ff\u00ff\u0000\u0000\"\"AB00"));
    for (Map.Entry<String, String> e : Map.of("H", "-1.5", "K", "12", "L", "2.5", "M", "7").entrySet()) {
      assertEquals(0, r.field(e.getKey()).num().compareTo(Num.parse(e.getValue())), e.getKey());
    }
    assertEquals("00", r.field("I").text());
    assertEquals("  ", r.field("J").text());
    assertEquals("ST", r.field("G2").text());
    Schema bad = schemaOf("01 R.\n 05 A PIC X(2) VALUE 5.\n");
    assertThrows(ItemCategoryException.class, bad::newRecord);
    Schema bad2 = schemaOf("01 R.\n 05 A PIC 9(2) VALUE 'ab'.\n");
    assertThrows(CobolNumException.class, bad2::newRecord);
  }

  @Test
  void setTextAndNumCategories() {
    CobolRecord r =
        schemaOf(
                "01 R.\n 05 F COMP-1.\n 05 N PIC 9(3).\n 05 E PIC ZZ9.\n 05 X PIC X.\n 05 P USAGE POINTER.\n")
            .newRecord();
    assertThrows(ItemCategoryException.class, () -> r.field("F").setText("1"));
    assertThrows(ItemCategoryException.class, () -> r.field("P").setText("1"));
    r.field("N").setText("45");
    assertThrows(CobolNumException.class, () -> r.field("N").setText("4x"));
    r.field("E").setText("12");
    assertEquals(" 12", r.field("E").text());
    assertThrows(ItemCategoryException.class, () -> r.field("X").setNum(Num.parse("1"), Rounding.TRUNCATION));
    assertThrows(ItemCategoryException.class, () -> r.field("X").dec());
    assertThrows(ItemCategoryException.class, () -> r.field("N").floatRounded(2, Rounding.ROUNDED));
    assertFalse(r.field("X").numericClass().isNumeric());
    assertTrue(r.field("E").numericClass().isPositive());
    assertThrows(ItemCategoryException.class, () -> r.field("P").move(r.field("N")));
    assertThrows(ItemCategoryException.class, () -> r.field("F").text());
  }

  @Test
  void asciiTextOutsideLatin1IsRejected() {
    CobolRecord r = schemaOf("01 R.\n 05 X PIC X(4).\n").newRecord();
    assertThrows(InvalidDataException.class, () -> r.field("X").setText("\u20ac"));
  }

  @Test
  void schemaForAndWrapErrors() {
    Layout l = Copybooks.parse("01 A.\n 05 X PIC X.\n01 B.\n 05 Y PIC XX.\n", FREE);
    assertEquals(2, Schema.forLayout(l, "b", RecordConfig.GNU_COBOL).size());
    assertThrows(ReferenceException.class, () -> Schema.forLayout(l, "Q", RecordConfig.GNU_COBOL));
    assertThrows(
        IllegalArgumentException.class,
        () -> Schema.of(l.roots().get(0).children().get(0), RecordConfig.GNU_COBOL));
    Schema s = Schema.forLayout(l, "A", RecordConfig.GNU_COBOL);
    assertThrows(RecordLengthException.class, () -> s.wrap(b("ab")));
    CobolRecord r = s.wrap(b("a"));
    Ref rf = Schema.forLayout(l, "B", RecordConfig.GNU_COBOL).resolve("Y");
    assertThrows(ReferenceException.class, () -> r.get(rf));
    assertThrows(ReferenceException.class, () -> r.get(new Ref(null, List.of())));
    assertEquals(l.roots().get(0), s.root());
    assertEquals(RecordConfig.GNU_COBOL, s.config());
    assertEquals(1, s.minSize());
    assertEquals(s, r.schema());
    assertEquals("Field[A.X, offset 0, length 1]", r.field("X").toString());
  }

  @Test
  void streamsOfGoldenFiles() throws IOException {
    List<byte[]> flat = new ArrayList<>();
    List<byte[]> lines = new ArrayList<>();
    for (Map<String, Object> g :
        io.github.rustlanglatam.cobolnum.testkit.Json.lines("../record/testdata/golden_record.jsonl")) {
      String name = (String) g.get("case");
      if (name.equals("flat")) {
        flat.add(HEX.parseHex((String) g.get("hex")));
      } else if (name.equals("lines")) {
        lines.add(HEX.parseHex((String) g.get("hex")));
      }
    }
    byte[] img = Files.readAllBytes(Path.of("../record/testdata/golden_flat.dat"));
    Schema fs = schemaFromFile("flat");
    FixedReader fr = new FixedReader(new ByteArrayInputStream(img), fs.size());
    int i = 0;
    for (byte[] rec = fr.next(); rec != null; rec = fr.next()) {
      assertArrayEquals(flat.get(i++), rec);
    }
    assertEquals(flat.size(), i);
    assertNull(fr.next());
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    FixedWriter fw = new FixedWriter(out, fs.size());
    for (byte[] rec : flat) {
      fw.write(rec);
    }
    assertArrayEquals(img, out.toByteArray());
    byte[] txt = Files.readAllBytes(Path.of("../record/testdata/golden_lines.txt"));
    Schema ls = schemaFromFile("lines");
    LineReader lr = new LineReader(new ByteArrayInputStream(txt), LineOptions.DEFAULT.withSize(ls.size()));
    out.reset();
    LineWriter lw = new LineWriter(out, LineOptions.DEFAULT);
    i = 0;
    for (byte[] rec = lr.next(); rec != null; rec = lr.next()) {
      assertArrayEquals(lines.get(i++), rec);
      lw.write(rec);
    }
    assertEquals(lines.size(), i);
    assertArrayEquals(txt, out.toByteArray());
  }

  private static Schema schemaFromFile(String name) throws IOException {
    byte[] src = Files.readAllBytes(Path.of("../record/testdata/" + name + ".cpy"));
    Layout l = Copybooks.parse(src, CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL));
    return Schema.of(l.roots().get(0), RecordConfig.GNU_COBOL);
  }

  @Test
  void variableAndBlockedStreams() throws IOException {
    byte[][] recs = {b("AB"), new byte[0], b("0123456789"), "x".repeat(100).getBytes(StandardCharsets.ISO_8859_1)};
    for (boolean blocked : new boolean[] {false, true}) {
      ByteArrayOutputStream buf = new ByteArrayOutputStream();
      VBOptions opt = VBOptions.DEFAULT.withBlocked(blocked).withBlockSize(40);
      VBWriter w = new VBWriter(buf, opt);
      for (int k = 0; k < 3; k++) {
        w.write(recs[k]);
      }
      int want = 3;
      if (blocked) {
        assertThrows(RecordLengthException.class, () -> w.write(recs[3]));
      } else {
        w.write(recs[3]);
        want = 4;
      }
      w.close();
      byte[] img = buf.toByteArray();
      if (!blocked) {
        assertTrue(HEX.formatHex(img).startsWith("00060000414200040000000e000030313233343536373839"));
      } else {
        assertEquals("001c0000", HEX.formatHex(img, 0, 4));
      }
      VBReader r = new VBReader(new ByteArrayInputStream(img), VBOptions.DEFAULT.withBlocked(blocked));
      for (int k = 0; k < want; k++) {
        assertArrayEquals(recs[k], r.next(), "blocked=" + blocked + " record " + k);
      }
      assertNull(r.next());
      assertNull(r.next());
    }
    Map<String, String> bad =
        Map.of(
            "rdw under 4", "00030000", "spanned rdw", "000a010000000000", "cut record", "000a0000ff",
            "cut rdw", "00", "reserved nonzero", "00060001ab");
    for (Map.Entry<String, String> e : bad.entrySet()) {
      VBReader r = new VBReader(new ByteArrayInputStream(HEX.parseHex(e.getValue())), VBOptions.DEFAULT);
      assertThrows(FramingException.class, r::next, e.getKey());
    }
    Map<String, String> badBlocked =
        Map.of(
            "block cut", "001000000006", "rdw past block", "000a000000200000ab",
            "bdw spanned", "800a000000000000", "stray bytes", "000900000004000000");
    for (Map.Entry<String, String> e : badBlocked.entrySet()) {
      VBReader r =
          new VBReader(
              new ByteArrayInputStream(HEX.parseHex(e.getValue())), VBOptions.DEFAULT.withBlocked(true));
      assertThrows(
          FramingException.class,
          () -> {
            r.next();
            r.next();
          },
          e.getKey());
    }
    VBWriter w = new VBWriter(new ByteArrayOutputStream(), VBOptions.DEFAULT);
    assertThrows(RecordLengthException.class, () -> w.write(new byte[VBWriter.MAX_RECORD + 1]));
    w.write(new byte[VBWriter.MAX_RECORD]);
  }

  @Test
  void recordsPerBlockWritesFormatV() throws IOException {
    ByteArrayOutputStream buf = new ByteArrayOutputStream();
    VBWriter w = new VBWriter(buf, VBOptions.DEFAULT.withBlocked(true).withRecordsPerBlock(1));
    w.write(b("AB"));
    w.write(b("C"));
    w.close();
    assertEquals("000a0000" + "00060000" + "4142" + "00090000" + "00050000" + "43", HEX.formatHex(buf.toByteArray()));
    VBReader r = new VBReader(new ByteArrayInputStream(buf.toByteArray()), VBOptions.DEFAULT.withBlocked(true));
    assertEquals("AB", s(r.next()));
    assertEquals("C", s(r.next()));
  }

  @Test
  void blockSizeBounds() throws IOException {
    for (int bs : new int[] {32768, 40000, 65535}) {
      VBWriter w =
          new VBWriter(new ByteArrayOutputStream(), VBOptions.DEFAULT.withBlocked(true).withBlockSize(bs));
      assertThrows(RecordLengthException.class, () -> w.write(b("ab")));
    }
    for (int bs : new int[] {VBWriter.DEFAULT_BLOCK_SIZE, 32767}) {
      ByteArrayOutputStream buf = new ByteArrayOutputStream();
      VBWriter w = new VBWriter(buf, VBOptions.DEFAULT.withBlocked(true).withBlockSize(bs));
      for (int i = 0; i < 5; i++) {
        w.write(new byte[10000]);
      }
      w.close();
      VBReader rd = new VBReader(new ByteArrayInputStream(buf.toByteArray()), VBOptions.DEFAULT.withBlocked(true));
      for (int i = 0; i < 5; i++) {
        assertEquals(10000, rd.next().length);
      }
      assertNull(rd.next());
    }
    VBReader rd =
        new VBReader(new ByteArrayInputStream(new byte[] {(byte) 0x80, 0x10, 0, 0}), VBOptions.DEFAULT.withBlocked(true));
    assertThrows(FramingException.class, rd::next);
  }

  @Test
  void fixedReaderEdges() throws IOException {
    FixedReader r = new FixedReader(new ByteArrayInputStream(b("abcdefg")), 3);
    assertEquals("abc", s(r.next()));
    r.next();
    assertThrows(EOFException.class, r::next);
    assertNull(r.next());
    FixedReader p = new FixedReader(new ByteArrayInputStream(b("abcdefg")), 3).padLast((byte) ' ');
    p.next();
    p.next();
    assertEquals("g  ", s(p.next()));
    assertNull(p.next());
    assertThrows(RecordLengthException.class, () -> new FixedWriter(new ByteArrayOutputStream(), 3).write(b("ab")));
    for (int bad : new int[] {Integer.MAX_VALUE, 0, -1}) {
      FixedReader br = new FixedReader(new ByteArrayInputStream(b("abc")), bad);
      assertThrows(RecordLengthException.class, br::next);
      assertThrows(RecordLengthException.class, br::next);
    }
    assertNull(new FixedReader(new ByteArrayInputStream(new byte[0]), 3).next());
  }

  @Test
  void lineStreamEdges() throws IOException {
    LineReader r = new LineReader(new ByteArrayInputStream(b("ab\r\n\ncd")), LineOptions.DEFAULT);
    List<String> got = new ArrayList<>();
    for (byte[] x = r.next(); x != null; x = r.next()) {
      got.add(s(x));
    }
    assertEquals("ab||cd", String.join("|", got));
    LineReader sized = new LineReader(new ByteArrayInputStream(b("abcdef\nx\n")), LineOptions.DEFAULT.withSize(4));
    assertEquals("abcd", s(sized.next()));
    assertEquals("x   ", s(sized.next()));
    LineReader tooLong =
        new LineReader(new ByteArrayInputStream(b("x".repeat(100) + "\n")), LineOptions.DEFAULT.withMaxLine(10));
    assertThrows(LineTooLongException.class, tooLong::next);
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    LineWriter w = new LineWriter(out, LineOptions.DEFAULT.withCrlf(true));
    w.write(b("ab  "));
    assertEquals("ab\r\n", s(out.toByteArray()));
    assertThrows(FramingException.class, () -> w.write(b("a\nb")));
    out.reset();
    new LineWriter(out, LineOptions.DEFAULT.withKeepTrailingSpaces(true).withSpace((byte) '.')).write(b("ab.."));
    assertEquals("ab..\n", s(out.toByteArray()));
    assertNull(new LineReader(new ByteArrayInputStream(new byte[0]), LineOptions.DEFAULT).next());
    LineReader hugeSize =
        new LineReader(new ByteArrayInputStream(b("abc\n")), LineOptions.DEFAULT.withSize(Integer.MAX_VALUE));
    assertThrows(RecordLengthException.class, hugeSize::next);
    LineReader exact =
        new LineReader(new ByteArrayInputStream(b("x".repeat(12) + "\n")), LineOptions.DEFAULT.withMaxLine(10));
    assertThrows(LineTooLongException.class, exact::next);
    assertEquals(0, LineOptions.DEFAULT.size());
    assertFalse(LineOptions.DEFAULT.isCrlf());
    assertEquals(0, VBOptions.DEFAULT.recordsPerBlock());
    assertEquals(0, VBOptions.DEFAULT.blockSize());
  }

  @Test
  void schemaReaderFramesOdoWithoutRdw() throws IOException {
    Schema s =
        schemaOf("01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC XX.\n 05 Z PIC X.\n");
    SchemaReader r = new SchemaReader(new ByteArrayInputStream(b("1aaZ" + "3aabbccZ" + "2aabbZ")), s);
    List<String> got = new ArrayList<>();
    for (byte[] x = r.next(); x != null; x = r.next()) {
      s.wrap(x);
      got.add(s(x));
    }
    assertEquals("1aaZ|3aabbccZ|2aabbZ", String.join("|", got));
    assertThrows(EOFException.class, () -> new SchemaReader(new ByteArrayInputStream(b("3aabb")), s).next());
    FramingException e =
        assertThrows(FramingException.class, () -> new SchemaReader(new ByteArrayInputStream(b("9aabb")), s).next());
    assertTrue(e.isCausedBy(CountException.class));
    FramingException e2 =
        assertThrows(FramingException.class, () -> new SchemaReader(new ByteArrayInputStream(b("Xaaa")), s).next());
    assertTrue(e2.isCausedBy(CountException.class));
    assertTrue(e2.isCausedBy(InvalidDataException.class));
    Schema fixed = schemaOf("01 R.\n 05 A PIC X(3).\n");
    assertEquals("abc", s(new SchemaReader(new ByteArrayInputStream(b("abcdef")), fixed).next()));
    assertNull(new SchemaReader(new ByteArrayInputStream(new byte[0]), fixed).next());
  }

  @Test
  void floatBeyond31DigitsIsNotInvalidData() {
    Schema s = schemaOf("01 R.\n 05 F COMP-2.\n 05 G COMP-1.\n");
    ByteBuffer bb = ByteBuffer.allocate(12).order(ByteOrder.LITTLE_ENDIAN);
    bb.putDouble(1e-20).putFloat(1e-10f);
    CobolRecord r = s.wrap(bb.array());
    assertTrue(r.validate().isEmpty());
    for (Node n : r.tree().root().children()) {
      assertTrue(n.error().isEmpty(), n.name());
      assertTrue(n.isSizeError(), n.name());
      assertEquals(1, n.num().orElseThrow().signum());
    }
    SizeException e = assertThrows(SizeException.class, () -> r.field("F").num());
    assertFalse(e.isCausedBy(InvalidDataException.class));
    assertEquals(1, e.value().signum());
    assertEquals(1, r.field("F").floatRounded(21, Rounding.ROUNDED).signum());
    ByteBuffer nan = ByteBuffer.allocate(12).order(ByteOrder.LITTLE_ENDIAN);
    nan.putDouble(Double.NaN);
    List<FieldError> bad = s.wrap(nan.array()).validate();
    assertEquals(1, bad.size());
    assertTrue(bad.get(0).cause() instanceof InvalidDataException);
  }

  @Test
  void subscriptBelowOne() {
    Schema s = schemaOf("01 R.\n 05 P PIC X(2).\n 05 T OCCURS 3.\n  10 A PIC X(2).\n");
    CobolRecord r = s.wrap(b("ppaabbcc"));
    Ref a = s.resolve("A (2)");
    for (int sub : new int[] {0, -1, -5}) {
      assertThrows(ReferenceException.class, () -> r.get(new Ref(a.item(), List.of(sub))), "sub " + sub);
    }
    assertEquals("ppaabbcc", s(r.bytes()));
    assertEquals(1, r.tree().root().children().get(1).subs().get(0));
    assertThrows(ReferenceException.class, () -> r.initialize("A (0)", InitOptions.DEFAULT));
  }

  @Test
  void newAppliesFillerValues() {
    CobolRecord r =
        schemaOf(
                """
                01 R.
                 05 A PIC X(2).
                 05 FILLER PIC X(3).
                 05 FILLER PIC 9(2).
                 05 FILLER PIC X(2) VALUE "ZZ".
                 05 B PIC 9(2) COMP-3.
                 05 G.
                    10 FILLER PIC S9(3) COMP-3.
                """)
            .newRecord();
    assertEquals("     00ZZ\u0000\u000f\u0000\u000c", s(r.bytes()));
    assertTrue(r.validate().isEmpty());
    Arrays.fill(r.bytes(), (byte) 'Q');
    r.initialize("", InitOptions.DEFAULT);
    assertTrue(s(r.bytes()).contains("QQQ"));
  }

  @Test
  void newThenValidateIsCleanForEveryCopybook() throws IOException {
    int n = 0;
    try (var ds = Files.newDirectoryStream(Path.of("../record/testdata"), "*.cpy")) {
      for (Path p : ds) {
        n++;
        Layout l =
            Copybooks.parse(Files.readAllBytes(p), CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL));
        for (RecordConfig cfg :
            List.of(RecordConfig.GNU_COBOL, RecordConfig.DEFAULT.withEbcdic(true).withFloat(FloatKind.HFP))) {
          Schema s = Schema.of(l.roots().get(0), cfg);
          CobolRecord r = s.newRecord();
          assertTrue(r.validate().isEmpty(), p.toString());
          s.wrap(r.bytes());
        }
      }
    }
    assertTrue(n >= 11, n + " copybooks");
  }

  @Test
  void sentinelsSurvive() {
    Schema s =
        schemaOf(
            """
            01 R.
             05 X PIC 9.
             05 A.
                10 X PIC 9.
                88 C1 VALUE 1.
             05 B.
                10 X PIC 9.
                88 C1 VALUE 2.
             05 P PIC 9(2) COMP-3.
            """);
    CobolRecord r = s.newRecord();
    ReferenceException e = assertThrows(ReferenceException.class, () -> r.field("X"));
    assertTrue(e.isCausedBy(AmbiguousException.class));
    e = assertThrows(ReferenceException.class, () -> r.field("NOPE"));
    assertTrue(e.isCausedBy(NotFoundException.class));
    e = assertThrows(ReferenceException.class, () -> s.resolve("NOPE"));
    assertTrue(e.isCausedBy(NotFoundException.class));
    e = assertThrows(ReferenceException.class, () -> r.cond("C1"));
    assertTrue(e.isCausedBy(AmbiguousException.class));
    e = assertThrows(ReferenceException.class, () -> r.cond("NOPE"));
    assertTrue(e.isCausedBy(NotFoundException.class));
    Field p = r.field("P");
    p.setBytes(new byte[] {(byte) 0xAB, (byte) 0xCD});
    InvalidDataException id = assertThrows(InvalidDataException.class, p::dec);
    assertTrue(id.isCausedBy(FormatException.class));
    Schema o = schemaOf("01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n");
    for (String raw : List.of("9aaa", "Xaaa")) {
      assertThrows(CountException.class, () -> o.wrap(b(raw)), raw);
    }
    CountException ce = assertThrows(CountException.class, () -> o.wrap(b("Xaaa")));
    assertTrue(ce.isCausedBy(InvalidDataException.class));
    CobolRecord r2 = o.wrap(b("2ab"));
    assertThrows(CountChangeException.class, () -> r2.field("N").setString("1"));
    CobolRecord r3 = schemaOf("01 R.\n 05 QTY PIC S9(3) COMP-3.\n").wrap(new byte[] {(byte) 0xAB, (byte) 0xCD});
    List<FieldError> bad = r3.validate();
    assertEquals(1, bad.size());
    assertEquals(1, bad.get(0).message().split("R\\.QTY", -1).length - 1);
  }

  @Test
  void zeroCountRecord() {
    String src = "01 R.\n 05 N PIC 9.\n 05 T OCCURS 3 DEPENDING ON N PIC X.\n";
    assertThrows(CountException.class, () -> schemaOf(src).wrap(b("0")));
    Schema lenient = schemaOf(src, FREE.withOmittedMinZero(true), RecordConfig.GNU_COBOL);
    CobolRecord r = lenient.wrap(b("0"));
    assertThrows(ReferenceException.class, () -> r.field("T (1)"));
    assertEquals(1, lenient.minSize());
  }

  @Test
  void zeroCountRecords() throws IOException {
    for (CopybookOptions opt : List.of(FREE, FREE.withOmittedMinZero(true))) {
      for (String src :
          List.of(
              "01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 A PIC X(4).\n 05 TAIL PIC X.\n",
              "01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n   15 B PIC 99.\n 05 TAIL PIC X.\n")) {
        Schema s = schemaOf(src, opt, RecordConfig.GNU_COBOL);
        assertEquals(2, s.minSize());
        CobolRecord r = s.wrap(b("0Z"));
        assertEquals(1, r.field("TAIL").offset());
        Tree tr = r.tree();
        assertEquals(2, tr.root().children().size());
        assertArrayEquals(b("0Z"), tr.bytes());
        assertTrue(r.validate().isEmpty());
        CobolRecord nr = s.newRecord(Map.of("N", 0));
        assertEquals(2, nr.length());
        assertEquals("0", s(Arrays.copyOf(nr.bytes(), 1)));
        assertThrows(RecordLengthException.class, () -> s.wrap(b("0Z0Z")));
        SchemaReader sr = new SchemaReader(new ByteArrayInputStream(b("0Z0Z")), s);
        assertEquals("0Z", s(sr.next()));
        assertEquals("0Z", s(sr.next()));
        assertNull(sr.next());
      }
    }
  }

  @Test
  void treeCanonicalAndRefresh() {
    CobolRecord r = schemaOf("01 R.\n 05 P PIC S9(3) COMP-3.\n 05 X PIC X(2).\n").newRecord();
    r.field("P").setBytes(new byte[] {0x12, 0x3F});
    Tree t = r.tree();
    assertEquals(0x3F, t.bytes()[1]);
    assertEquals(0x3C, t.canonical()[1]);
    t.record().field("X").setText("hi");
    t.refresh();
    assertEquals("hi", t.root().children().get(1).text());
    assertEquals("P", t.root().children().get(0).name());
    assertNotNull(t.root().children().get(0).field());
    assertEquals("123", t.root().children().get(0).dec().orElseThrow().plain());
    assertEquals(2, t.root().children().get(0).raw().length);
    assertTrue(t.root().children().get(1).dec().isEmpty());
    assertTrue(t.root().item().isGroup());
    int[] count = {0};
    t.walk(n -> ++count[0] < 2);
    assertEquals(2, count[0]);
  }
}
