package io.github.rustlanglatam.cobolnum.copybook;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;
import org.junit.jupiter.api.Test;

/** Port of the REPLACING tests of the Go copybook package. */
class ReplacingTest {
  private static String apply(String src, Replacement... reps) {
    return Copybooks.applyReplacing(src, Format.FREE, List.of(reps));
  }

  private static Replacement r(String from, String to) {
    return Replacement.whole(from, to);
  }

  @Test
  void tokensNotSubstrings() {
    assertEquals(
        "05 Z PIC X.\n05 AB PIC X.\n05 BA PIC X.\n",
        apply("05 A PIC X.\n05 AB PIC X.\n05 BA PIC X.\n", r("A", "Z")));
  }

  @Test
  void caseInsensitiveWordsExactLiterals() {
    assertEquals(
        "05 Q PIC X VALUE 'y'.\n05 B VALUE 'y'.\n05 C VALUE 'X'.\n",
        apply(
            "05 a PIC X VALUE 'x'.\n05 B VALUE \"x\".\n05 C VALUE 'X'.\n",
            r("A", "Q"), r("'x'", "'y'")));
  }

  @Test
  void pseudoTextSpansLines() {
    assertEquals(
        "05 A PIC 9(2) COMP\n.\n", apply("05 A PIC\n   X(4).\n", r("PIC X(4)", "PIC 9(2) COMP")));
  }

  @Test
  void declaredOrderFirstWins() {
    assertEquals("1 B\n", apply("A B\n", r("A", "1"), r("A B", "2")));
    assertEquals("2\n", apply("A B\n", r("A B", "2"), r("A", "1")));
  }

  @Test
  void singlePass() {
    assertEquals("B C\n", apply("A B\n", r("A", "B"), r("B", "C")));
  }

  @Test
  void deleteAndLeadingTrailing() {
    assertEquals(
        "05 WS-ID PIC X.\n05 NAME-OUT PIC X.\n05 :T: PIC X.\n",
        apply(
            "05 :T:-ID PIC X.\n05 NAME-:T: PIC X.\n05 :T: PIC X.\n",
            new Replacement(":T:-", "WS-", Match.LEADING),
            new Replacement("-:T:", "-OUT", Match.TRAILING)));
    assertEquals(
        "05 ID PIC X.\n",
        apply("05 :T:-ID PIC X.\n", new Replacement(":T:-", "", Match.LEADING)));
    String got = apply("05 A PIC X.\n", r("PIC X", ""));
    assertTrue(got.equals("05 A .\n") || got.equals("05 A.\n"), got);
  }

  @Test
  void fixedFormatInputAndLines() {
    String src = "000100 01 REC.\n000200* comment\n000300     05 :P:-A PIC X.\n";
    String out =
        Copybooks.applyReplacing(
            src, Format.FIXED, List.of(new Replacement(":P:-", "WS-", Match.LEADING)));
    assertEquals("01 REC.\n\n05 WS-A PIC X.\n", out);
    Copybooks.parse(out, CopybookOptions.DEFAULT.withFormat(Format.FREE));
    String bad = Copybooks.applyReplacing("01 REC.\n* c\n 05 A PIC Q.\n", Format.FREE, List.of());
    CopybookSyntaxException e =
        assertThrows(
            CopybookSyntaxException.class,
            () -> Copybooks.parse(bad, CopybookOptions.DEFAULT.withFormat(Format.FREE)));
    assertEquals(3, e.line());
  }

  @Test
  void deterministicAndBounded() {
    Replacement[] reps = {r("A", "B"), r("B", "A"), r("C", "A B")};
    String first = apply("A B C A\n", reps);
    for (int i = 0; i < 20; i++) {
      assertEquals(first, apply("A B C A\n", reps));
    }
    assertEquals("B A A B B\n", first);
    List<Replacement> many = java.util.Collections.nCopies(Limits.MAX_REPLACEMENTS + 1, r("A", "B"));
    assertThrows(
        CopybookSyntaxException.class, () -> Copybooks.applyReplacing("A", Format.FREE, many));
    assertThrows(CopybookSyntaxException.class, () -> apply("A", r("", "B")));
    assertThrows(
        CopybookSyntaxException.class,
        () -> apply("A", new Replacement("A B", "C", Match.LEADING)));
    assertThrows(
        CopybookSyntaxException.class,
        () -> apply("A", new Replacement("A", "B C", Match.TRAILING)));
    assertThrows(
        CopybookSyntaxException.class,
        () -> apply("A", new Replacement("A", "'q'", Match.LEADING)));
  }

  @Test
  void parseReplacing() {
    assertThrows(CopybookSyntaxException.class, () -> Copybooks.parseReplacing("==== BY ==X=="));
    List<Replacement> reps =
        Copybooks.parseReplacing(
            "==:TAG:== BY ==WS== LEADING ==X-== BY ==Y-== TRAILING ==-A== BY ==-B== OLD BY 'new' P BY ====");
    assertEquals(5, reps.size());
    assertEquals(":TAG:", reps.get(0).from());
    assertEquals("WS", reps.get(0).to());
    assertEquals(Match.LEADING, reps.get(1).match());
    assertEquals(Match.TRAILING, reps.get(2).match());
    assertEquals("OLD", reps.get(3).from());
    assertEquals("'new'", reps.get(3).to());
    assertEquals("", reps.get(4).to());
    for (String bad : List.of("", "==A BY ==B==", "A", "A BY", "A BY 'x", "LEADING")) {
      assertThrows(CopybookSyntaxException.class, () -> Copybooks.parseReplacing(bad), bad);
    }
    CopybookSyntaxException e =
        assertThrows(
            CopybookSyntaxException.class,
            () -> Copybooks.parseReplacing("A BY ==B==\n  C BY\n "));
    assertEquals(3, e.line());
    assertEquals(
        1, Copybooks.parseReplacing("REPLACING ==A== BY ==B==.").size());
    assertEquals(
        "it's", Copybooks.parseReplacing("X BY \"it's\"").get(0).to().replace("\"", ""));
  }

  @Test
  void replacingThenParse() {
    String lib = "       01 :P:-REC.\n          05 :P:-ID PIC 9(:N:).\n";
    List<Replacement> reps = Copybooks.parseReplacing("==:P:== BY ==ORD== ==:N:== BY ==6==");
    String out = Copybooks.applyReplacing(lib, Format.FREE, reps);
    assertTrue(out.contains("PIC 9(6)") && out.contains("ORD-REC"), out);
    Layout l = Copybooks.parse(out, CopybookOptions.DEFAULT.withFormat(Format.FREE));
    assertEquals("ORD-REC", l.roots().get(0).name());
    assertEquals(6, l.roots().get(0).lookup("ORD-ID").size());
  }

  // Measured with cobc 3.1.2: ==ID== BY ==QQ== changes the word ID only.
  @Test
  void agreesWithGnuCobolOnWordBoundaries() {
    String got =
        apply(
            "01 REC-:T:.\n 05 ID-X PIC 9(3).\n 05 MYID PIC X.\n 05 ID PIC 9.\n 05 X1 PIC X(:N:).\n",
            r("ID", "QQ"), r(":N:", "5"), r(":T:", "ORD"));
    assertEquals("01 REC-ORD.\n05 ID-X PIC 9(3).\n05 MYID PIC X.\n05 QQ PIC 9.\n05 X1 PIC X(5).\n", got);
  }

  // Replacement text that would be read as a comment or a directive is an error.
  @Test
  void replacementTextThatLexesAsComment() {
    for (String to : List.of("*ABC", "*> note", "A *> note", ">>SOURCE FORMAT FIXED", "x\n*y", "  >>D")) {
      assertThrows(
          CopybookSyntaxException.class, () -> apply("05 ID PIC X.\n", r("ID", to)), to);
    }
    for (String from : List.of("*> x", ">>x")) {
      assertThrows(CopybookSyntaxException.class, () -> apply("A\n", r(from, "B")), from);
    }
    String out = apply("05 ID VALUE 'x'.\n", r("'x'", "'*> not a comment'"));
    assertTrue(out.contains("'*> not a comment'"), out);
  }
}
