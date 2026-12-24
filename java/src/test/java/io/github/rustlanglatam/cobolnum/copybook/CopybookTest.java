package io.github.rustlanglatam.cobolnum.copybook;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import org.junit.jupiter.api.Test;

/** Port of the hand-written tests of the Go copybook package. */
class CopybookTest {
  static final CopybookOptions FREE = CopybookOptions.DEFAULT.withFormat(Format.FREE);

  static Layout pf(String src, CopybookOptions opt) {
    return Copybooks.parse(src, opt.format() == Format.FIXED ? opt.withFormat(Format.FREE) : opt);
  }

  static Layout pf(String src) {
    return pf(src, CopybookOptions.DEFAULT);
  }

  static Item find(Layout l, String... names) {
    return l.roots().get(0).lookup(names);
  }

  static Counts fixed(int n) {
    return o -> n;
  }

  @Test
  void offsetsAndSizes() {
    Layout l =
        pf(
            """
            01 REC.
               05 ID        PIC 9(5).
               05 NAME      PIC X(10).
               05 AMT       PIC S9(7)V99 COMP-3.
               05 CNT       PIC S9(4) COMP.
               05 BIG       PIC S9(9) COMP.
               05 HUGE      PIC S9(18) COMP.
               05 F1        COMP-1.
               05 F2        COMP-2.
               05 SGN       PIC S9(3) SIGN LEADING SEPARATE.
               05 TRL       PIC S9(3).
               05 ED        PIC ZZ,ZZ9.99-.
               05 FILLER    PIC X(3).
               05 NAT       PIC N(4).
               05 PTR       USAGE POINTER.
               05 IDX       USAGE INDEX.
            """);
    Object[][] want = {
      {"ID", 0, 5}, {"NAME", 5, 10}, {"AMT", 15, 5}, {"CNT", 20, 2}, {"BIG", 22, 4},
      {"HUGE", 26, 8}, {"F1", 34, 4}, {"F2", 38, 8}, {"SGN", 46, 4}, {"TRL", 50, 3},
      {"ED", 53, 10}, {"NAT", 66, 8}, {"PTR", 74, 4}, {"IDX", 78, 4},
    };
    for (Object[] w : want) {
      Item it = find(l, (String) w[0]);
      assertEquals(w[1], it.offset(), (String) w[0]);
      assertEquals(w[2], it.size(), (String) w[0]);
    }
    assertEquals(82, l.roots().get(0).size());
    assertTrue(l.roots().get(0).children().get(11).isFiller());
    assertEquals(Kind.FLOAT, find(l, "F1").kind());
    assertEquals(Usage.COMP2, find(l, "F2").usage());
    assertEquals("COMP-2", Usage.COMP2.toString());
    assertEquals("numeric-edited", Kind.NUMERIC_EDITED.toString());
  }

  @Test
  void gnuCobolSizes() {
    Layout l =
        pf(
            "01 R.\n 05 A PIC S9(2) COMP.\n 05 B PIC S9(4) COMP.\n 05 P USAGE POINTER.\n",
            CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL));
    assertEquals(1, find(l, "A").size());
    assertEquals(2, find(l, "B").size());
    assertEquals(8, find(l, "P").size());
    Layout p =
        pf("01 R.\n 05 P USAGE POINTER.\n", CopybookOptions.DEFAULT.withPointerSize(6));
    assertEquals(6, find(p, "P").size());
  }

  @Test
  void repeatedPictureAndEdited() {
    Layout l =
        pf(
            "01 R.\n 05 A PIC X(3)X(2).\n 05 B PIC 9(2)V9(3).\n 05 C PIC $$$,$$9.99CR.\n"
                + " 05 D PIC 99/99/99.\n");
    for (Map.Entry<String, Integer> e : Map.of("A", 5, "B", 5, "C", 12, "D", 8).entrySet()) {
      assertEquals(e.getValue(), find(l, e.getKey()).size(), e.getKey());
    }
    assertEquals(Kind.NUMERIC_EDITED, find(l, "C").kind());
    assertEquals(Kind.NUMERIC_EDITED, find(l, "D").kind());
    assertEquals(Kind.ALPHANUMERIC, find(l, "A").kind());
  }

  @Test
  void redefinesOverlay() {
    Layout l =
        pf(
            """
             01 REC.
                05 KIND PIC X.
                05 BODY PIC X(20).
                05 AS-NUM REDEFINES BODY.
                   10 N1 PIC 9(5).
                   10 N2 PIC 9(5).
                05 AS-TXT REDEFINES BODY PIC X(10).
                05 TAIL PIC X(4).
            """);
    assertEquals(1, find(l, "AS-NUM").offset());
    assertEquals(1, find(l, "AS-TXT").offset());
    assertEquals(6, find(l, "N2").offset());
    assertEquals(21, find(l, "TAIL").offset());
    assertEquals(25, l.roots().get(0).size());
    assertSame(find(l, "BODY"), find(l, "AS-TXT").redefines().orElseThrow());
  }

  @Test
  void redefinesErrors() {
    for (String src :
        List.of(
            "01 R.\n 05 N PIC 9.\n 05 A PIC X(4).\n 05 B REDEFINES A.\n  10 C OCCURS 1 TO 2 DEPENDING ON N PIC X.\n",
            "01 R.\n 05 A OCCURS 2 PIC X.\n 05 B REDEFINES A PIC XX.\n",
            "01 R.\n 05 A PIC X.\n 05 C PIC X.\n 05 B REDEFINES A PIC X.\n",
            "01 R.\n 05 B REDEFINES Z PIC X.\n")) {
      assertThrows(CopybookSyntaxException.class, () -> pf(src), src);
    }
    String src = "01 R.\n 05 A PIC X(2).\n 05 B REDEFINES A PIC X(3).\n 05 C PIC X.\n";
    Layout l = pf(src);
    assertEquals(3, find(l, "B").size());
    assertEquals(2, find(l, "C").offset());
    assertEquals(3, l.roots().get(0).size());
    assertThrows(
        CopybookSyntaxException.class,
        () -> pf(src, CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL)));
    pf(
        "01 R.\n 05 A PIC X OCCURS 2.\n 05 B REDEFINES A PIC XX.\n",
        CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL));
    Layout two = pf("01 A PIC X(2).\n01 B REDEFINES A PIC X(9).\n");
    assertSame(two.roots().get(0), two.roots().get(1).redefines().orElseThrow());
    assertEquals(9, two.roots().get(1).size());
    assertThrows(CopybookSyntaxException.class, () -> pf("01 B REDEFINES Q PIC X.\n"));
  }

  @Test
  void occursNested() {
    Layout l =
        pf(
            """
             01 ORD.
                05 LINE OCCURS 3 TIMES.
                   10 QTY PIC 9(3).
                   10 CELL OCCURS 2 PIC X(2).
            """);
    Item line = find(l, "LINE");
    assertEquals(7, line.size());
    assertEquals(21, line.total());
    assertEquals(3, find(l, "CELL").offset());
    assertEquals(4, find(l, "CELL").total());
  }

  @Test
  void variableOccurs() {
    Layout l =
        pf(
            """
             01 REC.
                05 N PIC 9(2).
                05 ITEMS OCCURS 1 TO 5 TIMES DEPENDING ON N.
                   10 V PIC X(3).
                05 AFTER PIC X(2).
            """);
    Item r = l.roots().get(0);
    assertEquals(2 + 15 + 2, r.size());
    assertEquals(2 + 3 + 2, r.minSize());
    assertEquals(1, r.odos().size());
    assertEquals(2 + 6, find(l, "AFTER").actualOffset(fixed(2)));
    assertEquals(2 + 6 + 2, r.recordSize(fixed(2)));
    assertEquals(2, find(l, "V").actualOffset(fixed(2)));
    assertThrows(CountException.class, () -> r.recordSize(fixed(9)));
    Item items = find(l, "ITEMS");
    assertTrue(items.occurs().orElseThrow().isVariable());
    assertEquals(List.of("N"), items.occurs().orElseThrow().dependingOn());
    assertSame(find(l, "N"), items.occurs().orElseThrow().object());
  }

  @Test
  void variableOccursErrors() {
    for (String src :
        List.of(
            "01 R.\n 05 N PIC 9.\n 05 T OCCURS 2.\n  10 U OCCURS 1 TO 3 DEPENDING ON N PIC X.\n",
            "01 R.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n 05 N PIC 9.\n",
            "01 R.\n 05 N PIC X.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n",
            "01 R.\n 05 T OCCURS 1 TO 3 DEPENDING ON Q PIC X.\n",
            "01 R.\n 05 T OCCURS 1 TO 3 PIC X.\n",
            "01 R.\n 05 T OCCURS 0 PIC X.\n",
            "01 R.\n 05 N PIC 9V9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n",
            "01 R.\n 05 T OCCURS 1 TO 3 DEPENDING ON N.\n  10 N PIC 9.\n  10 U PIC X.\n",
            "01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N.\n  10 U OCCURS 1 TO 2 DEPENDING ON N PIC X.\n")) {
      assertThrows(CopybookSyntaxException.class, () -> pf(src), src);
    }
  }

  @Test
  void conditionsAndRenames() {
    Layout l =
        pf(
            """
             01 REC.
                05 ST PIC X.
                   88 ACTIVE VALUE 'A' 'B'.
                   88 DONE VALUES ARE 'X' THRU 'Z'.
                05 CODE PIC 99.
                   88 LOW VALUE 1 THRU 9, 20.
                   88 ZEROED VALUE ZERO.
                   88 HEX VALUE X'FF'.
                05 B PIC X(2).
                05 C PIC X(3).
             66 BC RENAMES B THRU C.
             66 STAT RENAMES ST.
            """);
    Item r = l.roots().get(0);
    Condition c = r.lookupCondition("ACTIVE");
    assertEquals(2, c.values().size());
    assertEquals("ST", c.parent().name());
    c = r.lookupCondition("DONE");
    assertEquals("Z", c.values().get(0).thruValue().orElseThrow().text());
    c = r.lookupCondition("LOW");
    assertEquals(2, c.values().size());
    assertTrue(c.values().get(0).thru() != null);
    assertEquals(1, c.values().get(1).from().number().signum());
    Literal hex = r.lookupCondition("HEX").values().get(0).from();
    assertEquals(LitKind.HEX, hex.kind());
    assertEquals("\u00ff", hex.text());
    assertEquals(LitKind.FIGURATIVE, r.lookupCondition("ZEROED").values().get(0).from().kind());
    Item bc = r.renamings().get(0);
    assertEquals(3, bc.offset());
    assertEquals(5, bc.size());
    assertNotNull(bc.renames().orElseThrow().thru());
    assertEquals("B", bc.renames().orElseThrow().from().name());
    Item st = r.renamings().get(1);
    assertEquals(Kind.ALPHANUMERIC, st.kind());
    assertEquals(1, st.size());
    assertNull(st.renames().orElseThrow().thru());
    assertEquals("BC", r.lookup("BC").name());
    assertThrows(NotFoundException.class, () -> r.lookupCondition("NOPE"));
    assertThrows(NotFoundException.class, () -> r.lookupCondition());
  }

  @Test
  void lookupQualification() {
    Layout l =
        pf(
            """
             01 REC.
                05 A.
                   10 X PIC 9.
                05 B.
                   10 X PIC 9.
                05 C.
                   10 D.
                      15 Y PIC 9.
            """);
    Item r = l.roots().get(0);
    assertThrows(AmbiguousException.class, () -> r.lookup("X"));
    assertEquals("B", r.lookup("x", "b").parent().orElseThrow().name());
    assertThrows(NotFoundException.class, () -> r.lookup("Y", "REC", "C"));
    assertEquals("Y", r.lookup("Y", "C", "REC").name());
    assertThrows(NotFoundException.class, () -> r.lookup("NOPE"));
    assertThrows(NotFoundException.class, () -> r.lookup());
  }

  @Test
  void usageInheritance() {
    Layout l =
        pf(
            """
             01 REC USAGE COMP-3.
                05 A PIC 9(5).
                05 B PIC S9(3).
             01 SG SIGN IS LEADING SEPARATE.
                05 C PIC S9(3).
                05 D PIC S9(3) SIGN TRAILING.
            """);
    Item a = l.roots().get(0).children().get(0);
    assertEquals(Usage.PACKED, a.usage());
    assertEquals(3, a.size());
    Item c = l.roots().get(1).children().get(0);
    assertTrue(c.isSignLeading() && c.isSignSeparate());
    assertEquals(4, c.size());
    Item d = l.roots().get(1).children().get(1);
    assertFalse(d.isSignLeading() || d.isSignSeparate());
    assertEquals(3, d.size());
    for (String src :
        List.of(
            "01 R USAGE COMP-3.\n 05 A PIC 9 COMP.\n",
            "01 R USAGE COMP.\n 05 A PIC X.\n",
            "01 R USAGE COMP.\n 05 G USAGE COMP-3.\n  10 A PIC 9.\n")) {
      assertThrows(CopybookSyntaxException.class, () -> pf(src), src);
    }
  }

  @Test
  void synchronizedUnderIbm() {
    Layout l =
        pf(
            """
             01 W.
                05 CODE1 PIC X.
                05 TBL OCCURS 10 TIMES.
                   10 TYPE1 PIC X.
                   10 PAY PIC S9(4)V99 COMP SYNC.
                   10 HRS PIC S9(3) COMP SYNC.
                   10 NM PIC X(5).
            """);
    Item pay = find(l, "PAY");
    Item hrs = find(l, "HRS");
    assertEquals(2, pay.slack());
    assertEquals(4, pay.offset());
    assertEquals(4, pay.size());
    assertEquals(8, hrs.offset());
    assertEquals(0, hrs.slack());
    assertEquals(2, hrs.size());
    assertEquals(16, find(l, "TBL").size());
    assertEquals(1 + 160, l.roots().get(0).size());
    Layout w =
        pf("01 R.\n 05 A PIC X.\n 05 B PIC S9(18) COMP SYNC.\n 05 C PIC X.\n 05 D COMP-2 SYNC.\n");
    assertEquals(4, find(w, "B").offset());
    assertEquals(16, find(w, "D").offset());
    Layout g = pf("01 R SYNC.\n 05 A PIC X.\n 05 B PIC S9(4) COMP.\n");
    assertEquals(2, find(g, "B").offset());
    Layout gnu =
        pf(
            "01 R SYNC.\n 05 A PIC X.\n 05 B PIC S9(4) COMP.\n",
            CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL));
    assertEquals(1, find(gnu, "B").offset());
    Layout ptr = pf("01 R.\n 05 A PIC X.\n 05 P POINTER SYNC.\n 05 Q PIC 9(4) COMP-5 SYNC.\n");
    assertEquals(4, find(ptr, "P").offset());
    assertEquals(8, find(ptr, "Q").offset());
    Layout none = pf("01 R.\n 05 A PIC X.\n 05 B PIC 9(5) SYNC.\n");
    assertEquals(1, find(none, "B").offset());
    assertThrows(
        CopybookSyntaxException.class,
        () -> pf("01 R.\n 05 A PIC X.\n 05 B PIC S9(4) COMP.\n 05 C REDEFINES B PIC S9(4) COMP SYNC.\n"));
  }

  @Test
  void formats() {
    String fixed =
        "000100 01 REC.                                                           SEQ00001\n"
            + "000200* a comment line\n"
            + "000300     05 A   PIC X(4).                                                 \n"
            + "000400     05 B   PIC X(2)  VALUE 'AB\n"
            + "000500-    'CD'.                                                           \n"
            + "000600     05 C   PIC 9(9)\n"
            + "000700-     COMP.\n";
    Layout l = Copybooks.parse(fixed, CopybookOptions.DEFAULT);
    assertTrue(find(l, "B").value().orElseThrow().text().startsWith("AB"));
    assertEquals(Usage.BINARY, find(l, "C").usage());
    String free =
        ">>SOURCE FORMAT IS FREE\n01 REC. *> trailing comment\n  05 A PIC X(4).\n* star line\n"
            + "  05 B PIC 9(3) COMP-3.\n";
    assertEquals(4 + 2, Copybooks.parse(free, CopybookOptions.DEFAULT).roots().get(0).size());
    assertEquals(1, pf("01 R.\n 05 A PIC X. *> c\n", FREE).roots().get(0).size());
    assertEquals(
        1,
        Copybooks.parse(">>SOURCE FORMAT IS FIXED\n       01 R.\n       05 A PIC X.\n", FREE)
            .roots().get(0).size());
    assertEquals(
        1,
        Copybooks.parse("01 R.\n 05 A PIC X.\n".getBytes(java.nio.charset.StandardCharsets.ISO_8859_1), FREE)
            .roots().get(0).size());
  }

  @Test
  void fixedLiteralKeepsTrailingBlanksToColumn72() {
    String line1 = "       01 R. 05 X PIC X(80) VALUE '";
    String pad = " ".repeat(72 - line1.length());
    Layout l = Copybooks.parse(line1 + pad + "\n      -    'END'.\n", CopybookOptions.DEFAULT);
    String v = find(l, "X").value().orElseThrow().text();
    assertEquals(pad.length() + 3, v.length());
    assertTrue(v.endsWith("END"));
  }

  @Test
  void skippedEntries() {
    Layout l =
        pf(
            "DATA DIVISION.\nFILE SECTION.\nFD F1 RECORD CONTAINS 10 CHARACTERS.\nEJECT\n01 R.\n 05 A PIC X.\nSKIP1\n",
            FREE);
    assertEquals(1, l.roots().size());
    assertEquals(1, l.roots().get(0).size());
  }

  @Test
  void implicitRoot() {
    Layout l = pf(" 05 A PIC X(2).\n 05 B PIC X(3).\n");
    assertTrue(l.roots().get(0).isImplicit());
    assertEquals(5, l.roots().get(0).size());
  }

  private static void position(String src, int line, int col) {
    CopybookSyntaxException e =
        assertThrows(CopybookSyntaxException.class, () -> Copybooks.parse(src, FREE), src);
    assertEquals(line, e.line(), src + " " + e.getMessage());
    assertEquals(col, e.col(), src + " " + e.getMessage());
  }

  @Test
  void errorsCarryPosition() {
    position("01 R.\n 05 A PIC Q(3).\n", 2, 11);
    position("01 R.\n 05 A PIC X(3)\n", 2, 11);
    position("01 R.\n 05 A PIC X\n    PIC X.\n", 3, 5);
    position("01 R.\n   COPY FOO.\n", 2, 4);
    position("01 R.\n 05 A FROB.\n", 2, 7);
    position("01 R.\n 05 A PIC X VALUE 'abc.\n", 2, 19);
    position("01 R.\n 05 A OCCURS X.\n", 2, 14);
    position("01 R.\n 05 A PIC X.\n 88 B VALUE.\n", 3, 7);
    position("01 R.\n 05 A PIC X.\n   03 B PIC X.\n", 3, 4);
  }

  @Test
  void entryErrors() {
    for (String src :
        List.of(
            "EXEC SQL.\n",
            "FOO BAR.\n",
            ".\n",
            "01 R PIC X(3\n",
            "01 R.\n 05 A PIC X.\n 88 B.\n",
            "01 R.\n 05 A PIC X.\n 88 B VALUE 'A' PIC X.\n",
            "88 B VALUE 1.\n",
            "66 X RENAMES Y.\n",
            "01 R.\n 66 RENAMES A.\n",
            "01 R.\n 05 A PIC X.\n 66 B A.\n",
            "01 R.\n 05 A PIC X.\n 66 B RENAMES A PIC X.\n",
            "01 R.\n 05 A PIC X.\n 66 B RENAMES Q.\n",
            "01 R.\n 05 A PIC X.\n 05 B PIC X.\n 66 C RENAMES B THRU A.\n",
            "01 R.\n 05 A PIC X.\n 66 B RENAMES R.\n",
            "01 R.\n 05 A OCCURS 2 PIC X.\n 66 B RENAMES A.\n",
            "55 A PIC X.\n",
            "01 R PIC X PIC X.\n",
            "01 R PIC X VALUE 'A' VALUE 'B'.\n",
            "01 R PIC X VALUE 'A' 'B'.\n",
            "01 R PIC X VALUE X'ZZ'.\n",
            "01 R PIC X VALUE X'ABC'.\n",
            "01 R PIC X VALUE B'1'.\n",
            "01 R PIC 9 VALUE ALL 5.\n",
            "01 R PIC 9 VALUE 1..2.\n",
            "01 R PIC 9 USAGE FROB.\n",
            "01 R PIC 9 SIGN SIDEWAYS.\n",
            "01 R PIC 9 SIGN IS LEADING SIGN TRAILING.\n",
            "01 R PIC 9 BLANK WHEN SPACE.\n",
            "01 R PIC 9 REDEFINES.\n",
            "01 R PIC.\n",
            "01 R.\n 05 A OCCURS 2 TO 1 DEPENDING ON N.\n",
            "01 R.\n 05 A OCCURS 3 TO.\n",
            "01 R.\n 05 A OCCURS 1 TO 3 DEPENDING ON.\n",
            "01 R.\n 05 A OCCURS 2 ASCENDING KEY.\n",
            "01 R.\n 05 A OCCURS 2 INDEXED BY.\n",
            "01 R.\n 05 A OCCURS 2 PIC X OCCURS 3.\n",
            "01 R.\n 05 A(1) PIC X.\n",
            "01 R.\n 05 A PIC X COMP.\n",
            "01 R.\n 05 A PIC 9 COMP-1.\n",
            "01 R.\n 05 A COMP-1 PIC 9.\n",
            "01 R.\n 05 A.\n",
            "01 R.\n 05 A PIC X.\n  10 B PIC X.\n",
            "01 R PIC X.\n 05 A PIC X.\n",
            "01 R JUST RIGHT.\n 05 A PIC X.\n",
            "01 R.\n 05 A PIC N(2) COMP-3.\n",
            "01 R.\n 05 A PIC 9(2) NATIONAL.\n",
            "01 R.\n 05 A PIC 9(19) COMP.\n",
            "01 R.\n 05 A PIC X SIGN LEADING.\n",
            "01 R.\n 05 A PIC X(4) COMP-3.\n",
            "01 R.\n 05 A OCCURS 3 TO 4.\n",
            "01 R OCCURS 2.\n 05 A PIC X.\n",
            "01 R.\n 05 A PIC 9(99).\n",
            "01 R.\n 05 A PIC X(0).\n",
            "01 R.\n 05 A PIC N(99999999).\n")) {
      assertThrows(CopybookSyntaxException.class, () -> pf(src), src);
    }
  }

  @Test
  void limits() {
    pf("01 R.\n 05 A OCCURS 1000 PIC X(1000).\n 05 B OCCURS 1000 PIC X(1000).\n");
    for (String src :
        List.of(
            "01 R.\n 05 A OCCURS 1000000 PIC X(100).\n",
            "01 R.\n 05 A OCCURS 5000.\n 10 B OCCURS 5000 PIC X.\n",
            "01 R.\n 05 A OCCURS 2000000 PIC X.\n",
            "01 R.\n 05 A PIC X(99999999).\n",
            "01 R.\n 05 A OCCURS 5000.\n  10 B OCCURS 5000 PIC X.\n")) {
      assertThrows(CopybookSyntaxException.class, () -> pf(src), src);
    }
    StringBuilder sb = new StringBuilder("01 R.\n");
    for (int i = 0; i < Limits.MAX_ITEMS + 10; i++) {
      sb.append(" 05 A PIC X.\n");
    }
    assertThrows(CopybookSyntaxException.class, () -> pf(sb.toString()));
    StringBuilder deep = new StringBuilder();
    for (int i = 1; i <= 49; i++) {
      deep.append(" ".repeat(i)).append(String.format("%02d", i)).append(" G").append(i).append(".\n");
    }
    deep.append(" 49 A PIC X.\n");
    assertThrows(CopybookSyntaxException.class, () -> pf(deep.toString()));
    assertThrows(
        CopybookSyntaxException.class, () -> Copybooks.parse("x".repeat(Limits.MAX_SOURCE + 1), FREE));
    assertThrows(
        CopybookSyntaxException.class,
        () -> pf("01 R PIC X(" + "9".repeat(5000) + ").\n"));
  }

  @Test
  void pathAndWalk() {
    Layout l = pf("01 R.\n 05 G.\n  10 A PIC X.\n  10 PIC X.\n");
    List<String> paths = new ArrayList<>();
    l.roots().get(0).walk(i -> paths.add(i.path()));
    assertEquals("R,R.G,R.G.A,R.G.FILLER", String.join(",", paths));
    int[] n = {0};
    assertFalse(l.roots().get(0).walk(i -> ++n[0] < 2));
    assertTrue(l.root("").isPresent());
    assertTrue(l.root("r").isPresent());
    assertTrue(l.root("zz").isEmpty());
    assertTrue(l.options().format() == Format.FREE || l.options().format() == Format.FIXED);
  }

  @Test
  void occursKeysAndIndexes() {
    Layout l =
        pf(
            "01 R.\n 05 T OCCURS 5 TIMES ASCENDING KEY IS K1 K2 DESCENDING K3 INDEXED BY I1 I2.\n"
                + "  10 K1 PIC X.\n  10 K2 PIC X.\n  10 K3 PIC X.\n");
    Occurs o = find(l, "T").occurs().orElseThrow();
    assertEquals(3, o.keys().size());
    assertEquals("K3", o.keys().get(2).name());
    assertTrue(o.keys().get(2).descending());
    assertFalse(o.keys().get(0).descending());
    assertEquals(2, o.indexes().size());
    assertEquals(5, o.min());
    assertEquals(5, o.max());
    assertFalse(o.isVariable());
    assertTrue(o.dependingOn().isEmpty());
    assertNull(o.object());
  }

  @Test
  void justifiedBlankAndValue() {
    Layout l =
        pf(
            "01 R.\n 05 A PIC X(4) JUST RIGHT.\n 05 B PIC ZZ9 BLANK WHEN ZERO.\n 05 C PIC 9(3) VALUE IS 12.\n"
                + " 05 D PIC X(3) VALUE ALL 'AB'.\n 05 E PIC X(2) VALUE SPACES.\n 05 F PIC X VALUE Z'A'.\n"
                + " 05 G PIC X VALUE N'A'.\n");
    assertTrue(find(l, "A").isJustifiedRight());
    assertTrue(find(l, "B").isBlankWhenZero());
    assertEquals(1, find(l, "C").value().orElseThrow().number().signum());
    assertTrue(find(l, "D").value().orElseThrow().all());
    assertEquals("SPACE", find(l, "E").value().orElseThrow().text());
    assertEquals("A\0", find(l, "F").value().orElseThrow().text());
    assertEquals(LitKind.STRING, find(l, "G").value().orElseThrow().kind());
    assertTrue(find(l, "A").edit().isPresent());
    assertTrue(find(l, "C").pic().isPresent());
    assertEquals("9(3)", find(l, "C").picture());
    assertEquals(Kind.GROUP, l.roots().get(0).kind());
    assertTrue(l.roots().get(0).isGroup());
    assertEquals(l.roots().get(0), find(l, "C").root());
    assertEquals(1, find(l, "C").level() - 4);
    assertEquals("R", find(l, "C").parent().orElseThrow().name());
    assertEquals(0, find(l, "C").conditions().size());
  }

  // OCCURS is not allowed on level 01 and 77.
  @Test
  void occursOnRootLevelsIsRefused() {
    for (String src :
        List.of(
            "01 R OCCURS 2 PIC 9.\n",
            "01 R OCCURS 2.\n 05 A PIC X.\n",
            "77 R PIC 9 OCCURS 3.\n",
            "1 0 OCCURS 2 PIC 9.")) {
      CopybookSyntaxException e = assertThrows(CopybookSyntaxException.class, () -> pf(src), src);
      assertTrue(e.line() != 0, src);
    }
  }

  @Test
  void tokenBudget() {
    String src = "a ".repeat(4 << 20);
    CopybookSyntaxException e = assertThrows(CopybookSyntaxException.class, () -> Copybooks.parse(src, FREE));
    assertTrue(e.getMessage().contains("too many tokens"), e.getMessage());
    e =
        assertThrows(
            CopybookSyntaxException.class,
            () -> Copybooks.applyReplacing(src, Format.FREE, List.of(Replacement.whole("a", "b"))));
    assertTrue(e.getMessage().contains("too many tokens"), e.getMessage());
    StringBuilder b = new StringBuilder("01 R.\n");
    for (int i = 0; i < Limits.MAX_ITEMS - 1; i++) {
      b.append(" 05 A-NAME PIC X(10) VALUE \"abc\".\n");
    }
    // 49,999 entries of 7 tokens fit the budget of one million tokens
    assertEquals(499990, pf(b.toString(), FREE).roots().get(0).size());
  }

  @Test
  void omittedMinimumZero() {
    String src = "01 R.\n 05 N PIC 9.\n 05 T OCCURS 3 DEPENDING ON N PIC X.\n";
    Item r = pf(src).roots().get(0);
    assertEquals(2, r.minSize());
    assertEquals(1, r.children().get(1).occurs().orElseThrow().min());
    assertThrows(CountException.class, () -> r.recordSize(fixed(0)));
    Item z = pf(src, FREE.withOmittedMinZero(true)).roots().get(0);
    assertEquals(1, z.recordSize(fixed(0)));
    assertEquals(1, z.minSize());
    assertEquals(0, z.children().get(1).occurs().orElseThrow().min());
    Item to =
        pf(
                "01 R.\n 05 N PIC 9.\n 05 T OCCURS 2 TO 3 DEPENDING ON N PIC X.\n",
                FREE.withOmittedMinZero(true))
            .roots().get(0);
    assertEquals(2, to.children().get(1).occurs().orElseThrow().min());
  }

  @Test
  void concurrentReads() throws Exception {
    Layout l = pf("01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N.\n  10 A PIC X(2).\n");
    ExecutorService pool = Executors.newFixedThreadPool(8);
    List<Future<Integer>> fs = new ArrayList<>();
    for (int g = 0; g < 8; g++) {
      fs.add(
          pool.submit(
              () -> {
                int sum = 0;
                for (int i = 0; i < 200; i++) {
                  Item a = l.roots().get(0).lookup("A", "T");
                  sum += a.actualOffset(fixed(2));
                  l.roots().get(0).walk(x -> true);
                }
                return sum;
              }));
    }
    for (Future<Integer> f : fs) {
      assertEquals(200, f.get());
    }
    pool.shutdown();
  }

  // The children of a table whose count is 0 do not exist.
  @Test
  void zeroCountTableChildren() {
    Object[][] cases = {
      {"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 A PIC X(4).\n 05 TAIL PIC X.\n", 2, 14, 2},
      {"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N PIC XX.\n 05 TAIL PIC X(9).\n", 10, 16, 10},
      {"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n   15 B PIC 99.\n 05 TAIL PIC X.\n", 2, 20, 2},
      {"01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n   15 B PIC S9(3) COMP-3.\n", 1, 19, 1},
    };
    for (CopybookOptions opt : List.of(FREE, FREE.withOmittedMinZero(true))) {
      for (Object[] c : cases) {
        Item r = pf((String) c[0], opt).roots().get(0);
        assertEquals(c[3], r.recordSize(fixed(0)), (String) c[0]);
        assertEquals(c[1], r.minSize(), (String) c[0]);
        assertEquals(c[2], r.size(), (String) c[0]);
        r.walk(
            x -> {
              if (x.parent().isPresent() && x.parent().get().occurs().isPresent()) {
                assertEquals(0, x.actualTotal(fixed(0)), x.path());
              }
              return true;
            });
      }
    }
    Layout l =
        pf(
            "01 R.\n 05 N PIC 9.\n 05 T OCCURS 0 TO 3 DEPENDING ON N.\n  10 G.\n   15 A PIC X(4).\n 05 TAIL PIC X.\n");
    Item g = l.roots().get(0).lookup("G");
    assertEquals(0, g.actualTotal(fixed(0)));
    assertEquals(4, g.parent().orElseThrow().actualSize(fixed(0)));
  }
}
