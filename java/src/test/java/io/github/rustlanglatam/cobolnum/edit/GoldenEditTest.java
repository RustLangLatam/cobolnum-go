package io.github.rustlanglatam.cobolnum.edit;

import static io.github.rustlanglatam.cobolnum.testkit.Golden.flag;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.num;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.str;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertInstanceOf;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.CobolNumException;
import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.Pic;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.testkit.Failures;
import io.github.rustlanglatam.cobolnum.testkit.Json;
import java.io.IOException;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

/** Replays the GnuCOBOL 3.1.2 edited-MOVE golden files shared with the Go module. */
class GoldenEditTest {
  private static EditOptions options(Map<String, Object> c) {
    return EditOptions.DEFAULT
        .withDecimalPointIsComma(flag(c, "dpc"))
        .withCurrency(str(c, "cur"))
        .withBlankWhenZero(flag(c, "blank"))
        .withJustifiedRight(flag(c, "just"));
  }

  /** How GnuCOBOL DISPLAYs a numeric DISPLAY item: a sign for signed pictures, a point at the V. */
  private static String displayNum(Dec d, char point) {
    PictureRenderer.Digits dg = PictureRenderer.digitsOf(d);
    String digits = dg.digits();
    Pic pic = d.pic();
    if (pic.scale() > 0) {
      int cut = digits.length() - pic.scale();
      digits = digits.substring(0, cut) + point + digits.substring(cut);
    }
    if (pic.signed()) {
      return (dg.negative() ? "-" : "+") + digits;
    }
    return digits;
  }

  private static char pointChar(boolean dpc) {
    return dpc ? ',' : '.';
  }

  private static Dec sourceDec(Map<String, Object> c) {
    Picture sp = Picture.parse(str(c, "src"), EditOptions.DEFAULT);
    Pic np = sp.numericPic().orElseThrow();
    return np.parseDec(str(c, "val"), Rounding.TRUNCATION).value();
  }

  /** Replays a case with this library and returns the text GnuCOBOL printed. */
  private static String run(Map<String, Object> c) {
    Picture rcv = Picture.parse(str(c, "pic"), options(c));
    boolean dpc = flag(c, "dpc");
    String text;
    switch (str(c, "op")) {
      case "EDIT", "DEEDIT", "N2A" -> text = rcv.moveDec(sourceDec(c));
      case "A2A", "A2E" -> text = rcv.moveText(str(c, "val"));
      case "A2N" -> {
        Dec d = Picture.toNumeric(str(c, "val"), rcv.numericPic().orElseThrow());
        return displayNum(d, pointChar(dpc));
      }
      default -> throw new AssertionError("unknown op " + str(c, "op"));
    }
    String out = "[" + text + "]";
    if (str(c, "op").equals("DEEDIT")) {
      Dec d = rcv.deedit(text);
      Pic np = Picture.parse(str(c, "to"), EditOptions.DEFAULT).numericPic().orElseThrow();
      Dec r = np.store(d.num(), Rounding.TRUNCATION).value();
      out += "[" + displayNum(r, pointChar(dpc)) + "]";
    }
    return out;
  }

  @Test
  void replaysEveryEditedMove() throws IOException {
    List<Map<String, Object>> cases = Json.lines("../edit/testdata/golden_edit.jsonl");
    assertEquals(4668, cases.size());
    Map<String, Integer> counts = new HashMap<>();
    Failures f = new Failures();
    for (Map<String, Object> c : cases) {
      counts.merge(str(c, "op"), 1, Integer::sum);
      try {
        f.check("case " + num(c, "id") + " " + c, run(c), str(c, "want"));
      } catch (CobolNumException e) {
        f.add("case " + num(c, "id") + " " + c + ": " + e);
      }
    }
    f.assertNone();
    assertTrue(counts.size() >= 5, counts.toString());
  }

  /** The one family of pictures this library accepts and GnuCOBOL 3.1.2 rejects. */
  private static boolean gnuRejects(Picture p) {
    return p.floatPast && (p.trailSign || p.ip == 0);
  }

  @Test
  void replaysEveryPictureVerdict() throws IOException {
    List<Map<String, Object>> cases = Json.lines("../edit/testdata/pictures.jsonl");
    assertEquals(1600, cases.size());
    int divergent = 0;
    Failures f = new Failures();
    for (Map<String, Object> c : cases) {
      EditOptions o =
          EditOptions.DEFAULT.withDecimalPointIsComma(flag(c, "dpc")).withCurrency(str(c, "cur"));
      Picture p = null;
      String err = null;
      try {
        p = Picture.parse(str(c, "pic"), o);
      } catch (PictureException e) {
        err = e.getMessage();
      }
      boolean gnu = flag(c, "gnu");
      if (p != null && !gnu && gnuRejects(p)) {
        divergent++;
      } else if ((p != null) != gnu) {
        f.add("PIC " + str(c, "pic") + ": GnuCOBOL accepts=" + gnu + ", parse error=" + err);
      }
    }
    f.assertNone();
    assertTrue(divergent > 0);
  }

  private static boolean hasKind(Picture p, Kind k) {
    return p.pos.stream().anyMatch(ps -> ps.kind() == k);
  }

  private static boolean highDropped(Dec src, Picture p) {
    return p.pic.store(src.num(), Rounding.TRUNCATION).sizeError();
  }

  private static boolean lowDropped(Dec src, Picture p) {
    String digits = PictureRenderer.digitsOf(src).digits();
    int cut = src.pic().scale() - p.pic.scale();
    return cut > 0
        && cut <= digits.length()
        && !digits.substring(digits.length() - cut).chars().allMatch(ch -> ch == '0');
  }

  private static boolean groupAfterPoint(Picture p) {
    boolean after = false;
    for (Position ps : p.pos) {
      after = after || ps.kind() == Kind.POINT;
      if (after && ps.kind() == Kind.INS && ps.ch() == '.') {
        return true;
      }
    }
    return false;
  }

  private static boolean hasDigitPosition(Picture p) {
    return hasKind(p, Kind.NINE) || hasKind(p, Kind.Z) || hasKind(p, Kind.STAR);
  }

  /** The documented GnuCOBOL behavior that explains a disagreement, or "" when there is none. */
  private static String divergenceClass(Map<String, Object> c) {
    Picture p;
    try {
      p = Picture.parse(str(c, "pic"), options(c));
    } catch (PictureException e) {
      return "";
    }
    String op = str(c, "op");
    String val = str(c, "val");
    if (op.equals("N2A") && flag(c, "just")) {
      return "justified-numeric-source";
    }
    if ((op.equals("A2N") || op.equals("A2E")) && !val.chars().allMatch(ch -> ch >= '0' && ch <= '9')) {
      return "nondigit-source";
    }
    if (!op.equals("EDIT") && !op.equals("DEEDIT") && !op.equals("A2E")) {
      return "";
    }
    Dec src;
    try {
      src =
          op.equals("A2E")
              ? new Pic(val.length(), 0, false).parseDec(val, Rounding.TRUNCATION).value()
              : sourceDec(c);
    } catch (CobolNumException e) {
      return "";
    }
    boolean hasCur = hasKind(p, Kind.CUR);
    boolean signLead = hasKind(p, Kind.SIGN_LEAD);
    boolean signTrail = hasKind(p, Kind.SIGN_TRAIL);
    if (signLead && (hasCur || (!p.fsym.isEmpty() && !p.fsign))) {
      return "sign-then-currency";
    }
    if (signLead && highDropped(src, p)) {
      return "leading-sign-overflow";
    }
    if (!p.fsym.isEmpty() && !hasDigitPosition(p) && signTrail) {
      return "trailing-sign-after-floating-only";
    }
    if (hasCur && p.fsign) {
      return "currency-then-floating-sign";
    }
    if ((!p.fsym.isEmpty() || hasCur) && highDropped(src, p)) {
      return "currency-digit-overflow";
    }
    Position first = p.pos.get(0);
    if (p.star && first.kind() == Kind.INS && first.ch() != '0' && first.ch() != '/') {
      return "leading-insertion-asterisk";
    }
    if (signTrail && lowDropped(src, p)) {
      return "trailing-sign-dropped-digit";
    }
    if (flag(c, "dpc") && groupAfterPoint(p)) {
      return "decimal-comma-grouping-after-point";
    }
    return "";
  }

  private static String deeditClass(Picture p) {
    boolean zeroIns = false;
    boolean db = false;
    boolean pointNoDecimals = false;
    for (Position ps : p.pos) {
      zeroIns = zeroIns || (ps.kind() == Kind.INS && ps.ch() == '0');
      db = db || ps.kind() == Kind.DB;
      pointNoDecimals = pointNoDecimals || (ps.kind() == Kind.POINT && p.dp == 0);
    }
    if (p.hasV) {
      return "deedit-v";
    }
    if (pointNoDecimals) {
      return "deedit-trailing-point";
    }
    if (zeroIns) {
      return "deedit-zero-insertion";
    }
    return db ? "deedit-db" : "";
  }

  @Test
  void replaysEveryDocumentedDivergence() throws IOException {
    List<Map<String, Object>> cases = Json.lines("../edit/testdata/divergence.jsonl");
    assertEquals(309, cases.size());
    Failures f = new Failures();
    for (Map<String, Object> d : cases) {
      String got = null;
      RuntimeException err = null;
      try {
        got = run(d);
      } catch (CobolNumException e) {
        err = e;
      }
      if (str(d, "class").equals("nondigit-source")) {
        if (!(err instanceof InvalidSourceException)) {
          f.add("case " + num(d, "id") + ": " + str(d, "val") + " should be rejected, got " + got);
        }
      } else if (err != null) {
        f.add("case " + num(d, "id") + ": " + err);
        continue;
      }
      if (err == null && got.equals(str(d, "want"))) {
        f.add("case " + num(d, "id") + ": now agrees with GnuCOBOL, class " + str(d, "class") + " is stale");
      }
      String want =
          str(d, "op").equals("DEEDIT")
              ? deeditClass(Picture.parse(str(d, "pic"), options(d)))
              : divergenceClass(d);
      f.check("case " + num(d, "id") + " class", want, str(d, "class"));
    }
    f.assertNone();
  }

  @Test
  void refusesWhatCobcRefuses() throws IOException {
    List<Map<String, Object>> cases = Json.lines("../edit/testdata/rejected.jsonl");
    assertEquals(38, cases.size());
    for (Map<String, Object> c : cases) {
      try {
        String got = run(c);
        assertTrue(false, c + " should be refused, got " + got);
      } catch (CobolNumException e) {
        assertInstanceOf(CobolNumException.class, e);
      }
    }
  }
}
