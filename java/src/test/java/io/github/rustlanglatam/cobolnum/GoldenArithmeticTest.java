package io.github.rustlanglatam.cobolnum;

import static io.github.rustlanglatam.cobolnum.testkit.Golden.bytesDecimal;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.flag;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.num;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.obj;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.objs;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.str;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.trimRight;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.testkit.Failures;
import io.github.rustlanglatam.cobolnum.testkit.Json;
import java.io.IOException;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.function.BiFunction;
import org.junit.jupiter.api.Test;

/**
 * Replays testdata/golden.jsonl (GnuCOBOL 3.1.2 output, shared with the Go module) and
 * testdata/golden_ibm.jsonl (the IBM rules derived by testdata/gen_golden_ibm.py).
 */
class GoldenArithmeticTest {
  static final Map<String, Rounding> MODES = new HashMap<>();

  static {
    MODES.put("", Rounding.TRUNCATION);
    MODES.put("ROUNDED", Rounding.NEAREST_AWAY_FROM_ZERO);
    MODES.put("ROUNDED MODE NEAREST-AWAY-FROM-ZERO", Rounding.NEAREST_AWAY_FROM_ZERO);
    MODES.put("ROUNDED MODE AWAY-FROM-ZERO", Rounding.AWAY_FROM_ZERO);
    MODES.put("ROUNDED MODE NEAREST-EVEN", Rounding.NEAREST_EVEN);
    MODES.put("ROUNDED MODE NEAREST-TOWARD-ZERO", Rounding.NEAREST_TOWARD_ZERO);
    MODES.put("ROUNDED MODE TOWARD-GREATER", Rounding.TOWARD_GREATER);
    MODES.put("ROUNDED MODE TOWARD-LESSER", Rounding.TOWARD_LESSER);
    MODES.put("ROUNDED MODE TRUNCATION", Rounding.TRUNCATION);
  }

  private record Expr(Set<Integer> divisors, BiFunction<Ctx, List<Num>, Num> eval) {}

  private static final Map<String, Expr> EXPRS = new HashMap<>();

  static {
    EXPRS.put("e1", new Expr(Set.of(), (c, v) -> c.add(c.mul(v.get(0), v.get(1)), v.get(2))));
    EXPRS.put("e2", new Expr(Set.of(1), (c, v) -> c.mul(c.div(v.get(0), v.get(1)), v.get(2))));
    EXPRS.put(
        "e3",
        new Expr(
            Set.of(), (c, v) -> c.sub(c.mul(c.add(v.get(0), v.get(1)), v.get(2)), v.get(3))));
    EXPRS.put("e4", new Expr(Set.of(2), (c, v) -> c.div(c.mul(v.get(0), v.get(1)), v.get(2))));
    EXPRS.put("e5", new Expr(Set.of(), (c, v) -> c.sub(v.get(0), c.mul(v.get(1), v.get(2)))));
    EXPRS.put(
        "e6",
        new Expr(Set.of(1, 3), (c, v) -> c.add(c.div(v.get(0), v.get(1)), c.div(v.get(2), v.get(3)))));
  }

  static Pic pic(Map<String, Object> m) {
    return new Pic(num(m, "Digits"), num(m, "Scale"), flag(m, "Signed"));
  }

  /** How GnuCOBOL DISPLAYs a numeric DISPLAY item: a sign for signed pictures, a point at the V. */
  static String gnuDisplay(Dec d) {
    String ds = d.digitString();
    if (d.pic().scale() > 0) {
      int cut = ds.length() - d.pic().scale();
      ds = ds.substring(0, cut) + "." + ds.substring(cut);
    }
    if (d.pic().signed()) {
      return (d.num().signum() < 0 ? "-" : "+") + ds;
    }
    return ds;
  }

  static Dec zeroOrInit(Pic p, String init) {
    return init.isEmpty() ? p.zero() : p.parseDec(init, Rounding.TRUNCATION).value();
  }

  private static Ctx ctx(Map<String, Object> c, List<Dec> ops, boolean rounded, boolean ibm) {
    if (!ibm) {
      return Ctx.GNU_EXTEND;
    }
    Set<Integer> divisor = new HashSet<>();
    switch (str(c, "op")) {
      case "DIV" -> divisor.add(0);
      case "DIVZ" -> divisor.add(1);
      case "COMP" -> divisor.addAll(EXPRS.get(str(c, "expr")).divisors());
      default -> { }
    }
    List<Num> nonDivisor = new ArrayList<>();
    for (int i = 0; i < ops.size(); i++) {
      if (!divisor.contains(i)) {
        nonDivisor.add(ops.get(i).num());
      }
    }
    return Ctx.IBM_EXTEND.stmt(
        Ctx.dmax(List.of(pic(obj(c, "t"))), rounded, nonDivisor.toArray(new Num[0])));
  }

  static String eval(Map<String, Object> c, boolean ibm) {
    List<Dec> ops = new ArrayList<>();
    for (Map<String, Object> o : objs(c, "ops")) {
      ops.add(pic(obj(o, "pic")).parseDec(str(o, "v"), Rounding.TRUNCATION).value());
    }
    Rounding mode = MODES.get(str(c, "mode"));
    assertTrue(mode != null, "unknown mode " + str(c, "mode"));
    Pic tp = pic(obj(c, "t"));
    Dec t = zeroOrInit(tp, str(c, "tinit"));
    boolean se = flag(c, "se");
    Ctx ctx = ctx(c, ops, mode != Rounding.TRUNCATION, ibm);
    Num res;
    String op = str(c, "op");
    switch (op) {
      case "ADD" -> res = ctx.add(t.num(), ops.get(0).num());
      case "SUB" -> res = ctx.sub(t.num(), ops.get(0).num());
      case "MUL" -> res = ctx.mul(ops.get(0).num(), ops.get(1).num());
      case "DIV" -> res = ctx.div(ops.get(1).num(), ops.get(0).num());
      case "DIVZ" -> res = ctx.div(ops.get(0).num(), ops.get(1).num());
      case "COMP" -> {
        List<Num> ns = new ArrayList<>();
        for (Dec d : ops) {
          ns.add(d.num());
        }
        res = EXPRS.get(str(c, "expr")).eval().apply(ctx, ns);
      }
      case "PACK", "ZONE", "BIN" -> res = ops.get(0).num();
      case "DIVR" -> {
        DivideResult r = tp.divide(ops.get(1).num(), ops.get(0).num());
        Pic rp = pic(obj(c, "r"));
        StoreResult rs = rp.store(r.remainder(), Rounding.TRUNCATION);
        if (r.sizeError()) {
          // IBM leaves quotient and remainder unchanged on a quotient size error; GnuCOBOL still
          // stores the remainder (a documented divergence), so that column is masked.
          return gnuDisplay(t) + "|*|1";
        }
        if (rs.sizeError()) {
          return gnuDisplay(r.quotient()) + "|" + gnuDisplay(rp.zero()) + "|1";
        }
        return gnuDisplay(r.quotient()) + "|" + gnuDisplay(rs.value()) + "|0";
      }
      default -> throw new AssertionError("unknown op " + op);
    }
    StoreResult v = t.set(res, mode, se);
    if (op.equals("PACK")) {
      return bytesDecimal(v.value().packed());
    }
    if (op.equals("ZONE")) {
      return bytesDecimal(v.value().zoned(ZonedCharset.ASCII));
    }
    return gnuDisplay(v.value()) + "|" + (v.sizeError() && se ? 1 : 0);
  }

  @Test
  void replaysEveryGnuCobolCase() throws IOException {
    List<Map<String, Object>> cases = Json.lines("../testdata/golden.jsonl");
    assertEquals(740, cases.size());
    Failures f = new Failures();
    Map<String, Integer> kinds = new HashMap<>();
    for (Map<String, Object> c : cases) {
      kinds.merge(str(c, "op"), 1, Integer::sum);
      String got = eval(c, false);
      String want = trimRight(str(c, "want"));
      if (got.contains("|*|")) {
        String[] parts = want.split("\\|", -1);
        parts[1] = "*";
        want = String.join("|", parts);
      }
      f.check("case " + num(c, "id") + " " + c, got, want);
    }
    f.assertNone();
    assertTrue(kinds.size() >= 8, kinds.toString());
  }

  @Test
  void replaysEveryCaseUnderTheIbmRules() throws IOException {
    Map<Integer, String> want = new HashMap<>();
    List<Map<String, Object>> ibm = Json.lines("../testdata/golden_ibm.jsonl");
    assertEquals(589, ibm.size());
    for (Map<String, Object> r : ibm) {
      want.put(num(r, "id"), str(r, "want"));
    }
    Set<String> arithmetic = Set.of("COMP", "ADD", "SUB", "MUL", "DIV", "DIVZ");
    Failures f = new Failures();
    int differs = 0;
    for (Map<String, Object> c : Json.lines("../testdata/golden.jsonl")) {
      String got = eval(c, true);
      String exp = trimRight(str(c, "want"));
      String w = want.get(num(c, "id"));
      if (w != null) {
        if (!w.equals(exp)) {
          differs++;
        }
        exp = w;
      } else if (arithmetic.contains(str(c, "op"))) {
        throw new AssertionError("case " + num(c, "id") + " missing from golden_ibm.jsonl");
      } else if (got.contains("|*|")) {
        String[] parts = exp.split("\\|", -1);
        parts[1] = "*";
        exp = String.join("|", parts);
      }
      f.check("IBM case " + num(c, "id"), got, exp);
    }
    f.assertNone();
    // The dialects must differ on multi-step COMPUTEs, or the mode is dead code.
    assertTrue(differs >= 5, "IBM and GnuCOBOL expectations differ on only " + differs + " cases");
  }
}
