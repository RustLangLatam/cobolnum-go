package io.github.rustlanglatam.cobolnum;

import static io.github.rustlanglatam.cobolnum.GoldenArithmeticTest.MODES;
import static io.github.rustlanglatam.cobolnum.GoldenArithmeticTest.gnuDisplay;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.bytesDecimal;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.flag;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.hex;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.num;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.str;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.strs;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.trimRight;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import io.github.rustlanglatam.cobolnum.testkit.Failures;
import io.github.rustlanglatam.cobolnum.testkit.Json;
import java.io.IOException;
import java.math.BigInteger;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

/** Replays the GnuCOBOL 3.1.2 golden files of the numeric families, shared with the Go module. */
class GoldenNumericTest {
  private static final Pic WIDE = new Pic(31, 16, true);

  private static List<Map<String, Object>> load(String family, int expected) throws IOException {
    List<Map<String, Object>> cases = Json.lines("../testdata/golden_" + family + ".jsonl");
    assertEquals(expected, cases.size(), family);
    return cases;
  }

  private static String wideDisplay(Num n) {
    return gnuDisplay(WIDE.store(n, Rounding.TRUNCATION).value());
  }

  private static BinaryFormat binaryFormatFor(Map<String, Object> c) {
    BinaryFormat f = BinaryFormat.DEFAULT;
    switch (str(c, "flags")) {
      case "-fnotrunc" -> f = f.withTrunc(TruncMode.BIN);
      case "-std=rm" -> f = f.withRule(BinarySize.SIZE_2_4_8);
      case "-std=ibm" -> f = f.withRule(BinarySize.SIZE_2_4_8).withTrunc(TruncMode.BIN);
      case "-std=mf" -> f = f.withRule(BinarySize.SIZE_1_TO_8).withTrunc(TruncMode.BIN);
      default -> { }
    }
    if (str(c, "usage").equals("COMP-5")) {
      // Native binary: never truncated, little-endian host; sized 1-2-4-8 whatever binary-size says.
      f = f.withTrunc(TruncMode.BIN).withLittle(true);
      if (f.rule() == BinarySize.SIZE_2_4_8) {
        f = f.withRule(BinarySize.SIZE_1_2_4_8);
      }
    }
    return f;
  }

  /** "+0001.5000" becomes "000015000+": the digits without the point and the sign last. */
  private static String noPointDisplay(String s) {
    return s.substring(1).replaceFirst("\\.", "") + s.charAt(0);
  }

  @Test
  void pscale() throws IOException {
    Failures f = new Failures();
    for (Map<String, Object> c : load("pscale", 160)) {
      Pic p = Pic.parse(str(c, "pic"));
      Dec d = p.store(Num.parse(strs(c, "args").get(0)), MODES.get(str(c, "mode"))).value();
      byte[] img =
          switch (str(c, "usage")) {
            case "" -> d.zoned(ZonedCharset.ASCII);
            case "COMP-3" -> d.packed();
            case "COMP" -> d.binary(BinaryFormat.DEFAULT);
            default -> throw new AssertionError(str(c, "usage"));
          };
      String got = bytesDecimal(img) + " |" + wideDisplay(d.num());
      if (!got.equals(trimRight(str(c, "want"))) && !got.equals(str(c, "want"))) {
        f.check("case " + num(c, "id") + " " + c, got, str(c, "want"));
      }
    }
    f.assertNone();
  }

  @Test
  void binaryStore() throws IOException {
    Failures f = new Failures();
    for (Map<String, Object> c : load("binary", 350)) {
      Pic p = Pic.parse(str(c, "pic"));
      BinaryFormat fmt = binaryFormatFor(c);
      StoreResult old = p.storeBinary(Num.parse(str(c, "init")), Rounding.TRUNCATION, fmt);
      assertTrue(!old.sizeError(), "initial value does not fit in case " + num(c, "id"));
      StoreResult nd =
          old.value()
              .setBinary(
                  Num.parse(strs(c, "args").get(0)), MODES.get(str(c, "mode")), fmt, flag(c, "se"));
      byte[] img = nd.value().binary(fmt);
      String got = bytesDecimal(img) + " |" + (nd.sizeError() && flag(c, "se") ? 1 : 0);
      f.check("case " + num(c, "id") + " " + c, got, str(c, "want"));
    }
    f.assertNone();
  }

  @Test
  void binaryDecode() throws IOException {
    Failures f = new Failures();
    for (Map<String, Object> c : load("binary_decode", 200)) {
      Pic p = Pic.parse(str(c, "pic"));
      Dec d = p.unpackBinary(hex(strs(c, "args").get(0)), binaryFormatFor(c));
      String got = wideDisplay(d.num());
      String flags = str(c, "flags");
      if (flags.equals("-fnotrunc") || flags.equals("-std=ibm") || flags.equals("-std=rm")) {
        got = noPointDisplay(got); // these options also switch DISPLAY to digits plus a trailing sign
      }
      f.check("case " + num(c, "id") + " " + c, got, str(c, "want"));
    }
    f.assertNone();
  }

  @Test
  void pow() throws IOException {
    Pic recv = new Pic(30, 10, true);
    int exact = 0;
    int approx = 0;
    int zz = 0;
    Failures f = new Failures();
    for (Map<String, Object> c : load("pow", 164)) {
      Num base = Num.parse(strs(c, "args").get(0));
      Num exp = Num.parse(strs(c, "args").get(1));
      Num r = Ctx.GNU_EXTEND.pow(base, exp);
      Dec old = recv.store(Num.parse("99"), Rounding.TRUNCATION).value();
      StoreResult nd = old.set(r, Rounding.TRUNCATION, true);
      String got = gnuDisplay(nd.value()) + "|" + (nd.sizeError() ? 1 : 0);
      if (base.signum() == 0 && exp.signum() == 0) {
        // GnuCOBOL raises the size error but still stores 1; set keeps the receiver.
        zz++;
        Dec one = recv.store(Num.parse("1"), Rounding.TRUNCATION).value();
        f.check("0**0", got + " / " + str(c, "want"), gnuDisplay(old) + "|1 / " + gnuDisplay(one) + "|1");
      } else if (r.isInvalid()) {
        // Irrational result: GnuCOBOL approximates, this library reports it as invalid.
        approx++;
        if (exp.scale() == 0 || base.signum() <= 0 || !nd.sizeError()) {
          f.add("case " + num(c, "id") + ": invalid but GnuCOBOL says " + str(c, "want"));
        }
      } else {
        exact++;
        f.check("case " + num(c, "id") + " " + c, got, str(c, "want"));
      }
    }
    f.assertNone();
    assertTrue(exact >= 100 && approx >= 10 && zz == 1, exact + " " + approx + " " + zz);
  }

  private static Num fn(Ctx ctx, String fn, Num[] a) {
    Num[] rest = java.util.Arrays.copyOfRange(a, 1, a.length);
    return switch (fn) {
      case "ABS" -> Intrinsics.abs(a[0]);
      case "SIGN" -> Intrinsics.sign(a[0]);
      case "INTEGER" -> Intrinsics.integer(a[0]);
      case "INTEGER-PART" -> Intrinsics.integerPart(a[0]);
      case "MOD" -> Intrinsics.mod(a[0], a[1]);
      case "REM" -> Intrinsics.rem(a[0], a[1]);
      case "MAX" -> Intrinsics.max(a[0], rest);
      case "MIN" -> Intrinsics.min(a[0], rest);
      case "SUM" -> ctx.sum(a);
      case "RANGE" -> ctx.range(a);
      case "MEDIAN" -> ctx.median(a);
      case "MEAN" -> ctx.mean(a);
      case "ORD-MAX" -> Intrinsics.ordMax(a);
      case "ORD-MIN" -> Intrinsics.ordMin(a);
      default -> throw new AssertionError(fn);
    };
  }

  @Test
  void intrinsic() throws IOException {
    Map<String, Integer> perFn = new HashMap<>();
    Failures f = new Failures();
    for (Map<String, Object> c : load("intrinsic", 392)) {
      List<String> args = strs(c, "args");
      Num[] a = args.stream().map(Num::parse).toArray(Num[]::new);
      Num r = fn(Ctx.GNU_EXTEND, str(c, "fn"), a);
      String got =
          str(c, "fn").startsWith("ORD")
              ? String.format("%03d", r.unscaled().longValue())
              : wideDisplay(r);
      f.check("case " + num(c, "id") + " " + str(c, "fn") + args, got, str(c, "want"));
      perFn.merge(str(c, "fn"), 1, Integer::sum);
    }
    f.assertNone();
    assertEquals(14, perFn.size(), perFn.toString());
  }

  /** Renders a value as GnuCOBOL DISPLAYs PIC S9(20)V9(18): 38 digits, more than a Dec holds. */
  private static String numvalRecv(Num n) {
    BigInteger u = Decimals.roundScale(n.unscaled(), n.scale(), 18, Rounding.TRUNCATION).value();
    boolean neg = u.signum() < 0;
    u = u.abs().remainder(Decimals.pow10(38));
    String s = "0".repeat(38 - u.toString().length()) + u;
    return (neg && u.signum() != 0 ? "-" : "+") + s.substring(0, 20) + "." + s.substring(20);
  }

  private static boolean signInsideNumber(String s) {
    for (int k = 1; k + 1 < s.length(); k++) {
      char ch = s.charAt(k);
      if ((ch == '+' || ch == '-') && isNum(s.charAt(k - 1), true) && isNum(s.charAt(k + 1), false)) {
        return true;
      }
    }
    return false;
  }

  private static boolean isNum(char b, boolean comma) {
    return (b >= '0' && b <= '9') || b == '.' || (comma && b == ',');
  }

  private static Num attempt(java.util.function.Supplier<Num> s) {
    try {
      return s.get();
    } catch (FormatException e) {
      return Num.ZERO;
    }
  }

  @Test
  void numval() throws IOException {
    int valid = 0;
    int invalid = 0;
    int validC = 0;
    Failures f = new Failures();
    for (Map<String, Object> c : load("numval", 434)) {
      String s = strs(c, "args").get(0);
      Num n1 = attempt(() -> Numval.numval(s));
      Num n2 = attempt(() -> Numval.numvalC(s, ""));
      int t1 = Numval.test(s);
      int t2 = Numval.testC(s, "");
      String got = numvalRecv(n1) + "|" + String.format("%09d", t1) + "|" + numvalRecv(n2) + "|"
          + String.format("%09d", t2);
      boolean ok1 = true;
      boolean ok2 = true;
      try {
        Numval.numval(s);
      } catch (FormatException e) {
        ok1 = false;
      }
      try {
        Numval.numvalC(s, "");
      } catch (FormatException e) {
        ok2 = false;
      }
      if (ok1 != (t1 == 0) || ok2 != (t2 == 0)) {
        f.add("case " + num(c, "id") + " \"" + s + "\": value and test disagree");
      }
      if (signInsideNumber(s)) {
        // GnuCOBOL takes a sign between digits ("5.-1" is -5.1); the standard syntax does not.
        if (t1 == 0 || t2 == 0) {
          f.add("case " + num(c, "id") + " \"" + s + "\": a sign inside the number must be invalid");
        }
        continue;
      }
      f.check("case " + num(c, "id") + " \"" + s + "\"", got, str(c, "want"));
      if (t1 == 0) {
        valid++;
      } else {
        invalid++;
      }
      if (t2 == 0) {
        validC++;
      }
    }
    f.assertNone();
    assertTrue(valid >= 100 && invalid >= 100 && validC >= 100, valid + " " + invalid + " " + validC);
  }

  private static String classFlags(NumericClass c) {
    return switch (c) {
      case POSITIVE -> "NP";
      case NEGATIVE -> "NM";
      case ZERO -> "NZ";
      default -> "x";
    };
  }

  @Test
  void classTests() throws IOException {
    int packed = 0;
    int zoned = 0;
    int numeric = 0;
    Failures f = new Failures();
    for (Map<String, Object> c : load("class", 249)) {
      Pic p = Pic.parse(str(c, "pic"));
      ZonedFormat zf = ZonedFormat.of(ZonedCharset.ASCII).withPolicy(SignPolicy.STRICT);
      switch (str(c, "usage")) {
        case "SIGN IS LEADING" -> zf = zf.withSign(SignPlace.LEADING);
        case "SIGN IS TRAILING SEPARATE" -> zf = zf.withSeparate(true);
        case "SIGN IS LEADING SEPARATE" -> zf = zf.withSign(SignPlace.LEADING).withSeparate(true);
        default -> { }
      }
      byte[] raw = hex(strs(c, "args").get(0));
      NumericClass got;
      if (str(c, "usage").equals("COMP-3")) {
        packed++;
        got = p.classifyPacked(raw, SignPolicy.STRICT);
      } else {
        zoned++;
        got = p.classifyZoned(raw, zf);
      }
      String want = trimRight(str(c, "want"));
      if (want.charAt(0) == 'x') {
        want = "x"; // GnuCOBOL evaluates POSITIVE and the others on garbage; not copied
      } else {
        numeric++;
      }
      f.check("case " + num(c, "id") + " " + c, classFlags(got), want);
    }
    f.assertNone();
    assertTrue(packed >= 100 && zoned >= 90 && numeric >= 30, packed + " " + zoned + " " + numeric);
  }

  @Test
  void floatEncode() throws IOException {
    Failures f = new Failures();
    for (Map<String, Object> c : load("float", 208)) {
      Num n = Num.parse(strs(c, "args").get(0));
      byte[] got = FloatFormat.IEEE64_LE.encode(n, Rounding.TRUNCATION);
      if (str(c, "usage").equals("COMP-1")) {
        Num exact;
        try {
          exact = FloatFormat.IEEE64_LE.decode(got);
        } catch (SizeException e) {
          exact = e.value().clearedFlags(); // more than 31 digits is fine here
        }
        got = FloatFormat.IEEE32_LE.encode(exact, Rounding.NEAREST_EVEN);
      }
      f.check("case " + num(c, "id") + " " + c, bytesDecimal(got), trimRight(str(c, "want")));
    }
    f.assertNone();
  }

  @Test
  void floatDecode() throws IOException {
    Failures f = new Failures();
    for (Map<String, Object> c : load("float_decode", 200)) {
      FloatFormat ff = str(c, "usage").equals("COMP-1") ? FloatFormat.IEEE32_LE : FloatFormat.IEEE64_LE;
      Num n = ff.decodeRounded(hex(strs(c, "args").get(0)), 16, Rounding.TRUNCATION);
      f.check("case " + num(c, "id") + " " + c, wideDisplay(n), str(c, "want"));
    }
    f.assertNone();
  }
}
