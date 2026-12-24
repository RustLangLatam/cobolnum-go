package io.github.rustlanglatam.cobolnum.examples;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.BinaryFormat;
import io.github.rustlanglatam.cobolnum.Ctx;
import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.DivideResult;
import io.github.rustlanglatam.cobolnum.FloatFormat;
import io.github.rustlanglatam.cobolnum.FormatException;
import io.github.rustlanglatam.cobolnum.Intrinsics;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.NumericClass;
import io.github.rustlanglatam.cobolnum.Pic;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.SignPolicy;
import io.github.rustlanglatam.cobolnum.SizeException;
import io.github.rustlanglatam.cobolnum.StoreResult;
import io.github.rustlanglatam.cobolnum.TruncMode;
import io.github.rustlanglatam.cobolnum.ZonedCharset;
import io.github.rustlanglatam.cobolnum.ZonedFormat;
import java.nio.charset.StandardCharsets;
import java.util.HexFormat;
import java.util.List;
import org.junit.jupiter.api.Test;

/** Each test is one snippet of the README or of the guides, with its output asserted. */
class NumericExamplesTest {
  private static final HexFormat HEX = HexFormat.ofDelimiter(" ").withUpperCase();

  /** COMPUTE TOTAL ROUNDED = PRICE * QTY, with TOTAL PIC S9(7)V99. */
  @Test
  void computeRounded() {
    // snippet: compute
    Pic price = new Pic(7, 3, true);
    Pic qty = new Pic(5, 0, false);
    Dec total = new Pic(9, 2, true).zero();

    Dec p = price.parseDec("19.995", Rounding.TRUNCATION).value();
    Dec q = qty.parseDec("3", Rounding.TRUNCATION).value();

    // COMPUTE TOTAL ROUNDED = PRICE * QTY
    StoreResult r = total.set(Ctx.GNU_EXTEND.mul(p.num(), q.num()), Rounding.ROUNDED, false);
    // snippet-end
    assertEquals("59.99", r.value().plain());
    assertEquals(false, r.sizeError());
  }

  @Test
  void roundedModes() {
    Pic pic = new Pic(1, 0, true);
    String[] expected = {
      "TRUNCATION 2 -2", "NEAREST_AWAY_FROM_ZERO 3 -3", "NEAREST_EVEN 2 -2",
      "NEAREST_TOWARD_ZERO 2 -2", "AWAY_FROM_ZERO 3 -3", "TOWARD_GREATER 3 -2", "TOWARD_LESSER 2 -3"
    };
    Rounding[] modes = {
      Rounding.TRUNCATION, Rounding.NEAREST_AWAY_FROM_ZERO, Rounding.NEAREST_EVEN,
      Rounding.NEAREST_TOWARD_ZERO, Rounding.AWAY_FROM_ZERO, Rounding.TOWARD_GREATER,
      Rounding.TOWARD_LESSER
    };
    int i = 0;
    for (Rounding mode : modes) {
      String line =
          mode
              + " "
              + pic.store(Num.parse("2.5"), mode).value().plain()
              + " "
              + pic.store(Num.parse("-2.5"), mode).value().plain();
      assertEquals(expected[i++], line);
    }
    assertEquals(7, i);
    assertTrue(pic.store(Num.parse("2.5"), Rounding.PROHIBITED).sizeError());
  }

  @Test
  void sizeErrorWithAndWithoutPhrase() {
    // snippet: size-error
    Dec receiver = new Pic(3, 0, false).store(Num.of(7), Rounding.TRUNCATION).value();
    Num sum = Ctx.GNU_EXTEND.add(Num.of(995), Num.of(10));

    StoreResult without = receiver.set(sum, Rounding.TRUNCATION, false);
    StoreResult with = receiver.set(sum, Rounding.TRUNCATION, true);
    // snippet-end
    assertEquals("5", without.value().plain());
    assertTrue(without.sizeError());
    assertEquals("7", with.value().plain());
    assertTrue(with.sizeError());
  }

  @Test
  void zeroDivisorNeverStores() {
    Dec receiver = new Pic(5, 2, false).parseDec("12.50", Rounding.TRUNCATION).value();
    Num quotient = Ctx.GNU_EXTEND.div(Num.of(1), Num.of(0));
    Num expr = Ctx.GNU_EXTEND.add(quotient, Num.of(1));
    StoreResult r = receiver.set(expr, Rounding.TRUNCATION, false);
    assertEquals("12.50", r.value().plain());
    assertTrue(r.sizeError());
    assertTrue(expr.isDivideByZero());
  }

  @Test
  void ibmAndGnuDifferInTheLastCents() {
    // snippet: dialects
    Dec a = new Pic(4, 3, false).parseDec("0.040", Rounding.TRUNCATION).value();
    Dec b = new Pic(4, 1, true).parseDec("-27.6", Rounding.TRUNCATION).value();
    Dec c = new Pic(8, 4, true).parseDec("-918.2705", Rounding.TRUNCATION).value();
    Pic x = new Pic(9, 2, true);

    // dmax: receivers and every operand except the divisor b.
    int dmax = Ctx.dmax(List.of(x), true, a.num(), c.num());
    Ctx ibm = Ctx.IBM_EXTEND.stmt(dmax);
    Ctx gnu = Ctx.GNU_EXTEND;

    Dec ibmX = x.store(ibm.mul(ibm.div(a.num(), b.num()), c.num()), Rounding.ROUNDED).value();
    Dec gnuX = x.store(gnu.mul(gnu.div(a.num(), b.num()), c.num()), Rounding.ROUNDED).value();
    // snippet-end
    assertEquals(4, dmax);
    assertEquals("1.29", ibmX.plain());
    assertEquals("1.33", gnuX.plain());
  }

  @Test
  void ibmContextNeedsStmt() {
    Dec recv = new Pic(5, 2, false).zero();
    Num bad = Ctx.ILE.add(Num.of(1), Num.of(2));
    StoreResult withoutStmt = recv.set(bad, Rounding.TRUNCATION, false);
    assertTrue(bad.isInvalid());
    assertTrue(withoutStmt.sizeError());
    Num good = Ctx.ILE.stmt(2).add(Num.of(1), Num.of(2));
    StoreResult withStmt = recv.set(good, Rounding.TRUNCATION, false);
    assertEquals("3.00", withStmt.value().plain());
    assertEquals(false, withStmt.sizeError());
  }

  @Test
  void divideWithRemainder() {
    // snippet: divide
    Pic quotientPic = new Pic(2, 0, true);
    // DIVIDE 7 INTO -100 GIVING Q REMAINDER R
    DivideResult d = quotientPic.divide(Num.of(-100), Num.of(7));
    Dec r = quotientPic.store(d.remainder(), Rounding.TRUNCATION).value();
    // snippet-end
    assertEquals("-14", d.quotient().plain());
    assertEquals("-2", r.plain());
    assertEquals(false, d.sizeError());
  }

  @Test
  void packedImage() {
    // snippet: packed
    Pic pic = new Pic(7, 2, true);
    Dec d = pic.parseDec("-12345.67", Rounding.TRUNCATION).value();
    String image = HEX.formatHex(d.packed());
    Dec back = pic.unpackPacked(new byte[] {0x12, 0x34, 0x56, 0x7D});
    // snippet-end
    assertEquals("12 34 56 7D", image);
    assertEquals("-12345.67", back.plain());
  }

  @Test
  void zonedImages() {
    Dec d = new Pic(3, 0, true).parseDec("-123", Rounding.TRUNCATION).value();
    assertEquals("F1 F2 D3", HEX.formatHex(d.zoned(ZonedCharset.EBCDIC)));
    assertEquals("12s", new String(d.zoned(ZonedCharset.ASCII), StandardCharsets.ISO_8859_1));
    ZonedFormat separate =
        ZonedFormat.of(ZonedCharset.ASCII)
            .withSign(io.github.rustlanglatam.cobolnum.SignPlace.LEADING)
            .withSeparate(true);
    assertEquals("-123", new String(d.zoned(separate), StandardCharsets.ISO_8859_1));
  }

  @Test
  void lenientBlanks() {
    Pic pic = new Pic(4, 0, false);
    byte[] blanks = "  12".getBytes(StandardCharsets.ISO_8859_1);
    FormatException e =
        assertThrows(FormatException.class, () -> pic.unpackZoned(blanks, ZonedCharset.ASCII));
    assertEquals("malformed numeric: zoned byte 20", e.getMessage());
    Dec d = pic.unpackZoned(blanks, ZonedFormat.of(ZonedCharset.ASCII).withLenient(true));
    assertEquals("12", d.plain());
  }

  @Test
  void truncStdAndBin() {
    // snippet: trunc
    Pic pic = new Pic(4, 0, false);
    Num v = Num.parse("12345");

    StoreResult std = pic.storeBinary(v, Rounding.TRUNCATION, BinaryFormat.DEFAULT);
    StoreResult bin =
        pic.storeBinary(v, Rounding.TRUNCATION, BinaryFormat.DEFAULT.withTrunc(TruncMode.BIN));
    // snippet-end
    assertEquals("2345", std.value().plain());
    assertTrue(std.sizeError());
    assertEquals("12345", bin.value().plain());
    assertEquals(false, bin.sizeError());
    assertEquals(5, bin.value().pic().digits());
  }

  @Test
  void comp5Wraps() {
    BinaryFormat comp5 = BinaryFormat.DEFAULT.withTrunc(TruncMode.BIN).withLittle(true);
    StoreResult r = new Pic(4, 0, false).storeBinary(Num.parse("70000"), Rounding.TRUNCATION, comp5);
    assertEquals("4464", r.value().plain());
    assertTrue(r.sizeError());
    assertEquals("70 11", HEX.formatHex(r.value().binary(comp5)));
  }

  @Test
  void binaryRoundTrip() {
    Pic pic = new Pic(9, 2, true);
    Dec v = pic.parseDec("-1234.56", Rounding.TRUNCATION).value();
    byte[] be = v.binary(BinaryFormat.DEFAULT);
    assertEquals("FF FE 1D C0", HEX.formatHex(be));
    assertEquals("-1234.56", pic.unpackBinary(be, BinaryFormat.DEFAULT).plain());
  }

  @Test
  void parseNumAcceptsPlainDecimalOnly() {
    assertEquals("-12.340", Num.parse("-12.340").toString());
    assertThrows(FormatException.class, () -> Num.parse("1e5"));
    assertThrows(FormatException.class, () -> Num.parse("1,5"));
  }

  @Test
  void pScaling() {
    Pic pic = Pic.parse("9(3)PP");
    StoreResult r = pic.store(Num.parse("4567"), Rounding.TRUNCATION);
    assertEquals(3, pic.digits());
    assertEquals(-2, pic.scale());
    assertEquals("4500", r.value().plain());
    assertEquals(false, r.sizeError());
    assertEquals("045", new String(r.value().zoned(ZonedCharset.ASCII), StandardCharsets.ISO_8859_1));
  }

  @Test
  void power() {
    Ctx ctx = Ctx.GNU_EXTEND;
    assertEquals(0, ctx.pow(Num.parse("2"), Num.parse("-2")).compareTo(Num.parse("0.25")));
    assertEquals(0, ctx.pow(Num.parse("100"), Num.parse("1.5")).compareTo(Num.parse("1000")));
    assertTrue(ctx.pow(Num.parse("2"), Num.parse("0.5")).isInvalid());
    Num unit = ctx.pow(Num.parse("-1.00"), Num.parse("100001"));
    assertEquals(false, unit.isSizeError());
    assertEquals(0, unit.compareTo(Num.of(-1)));
  }

  @Test
  void modRemAndMedian() {
    Num a = Num.parse("-11");
    Num b = Num.parse("5");
    Pic pic = new Pic(3, 0, true);
    assertEquals("4", pic.store(Intrinsics.mod(a, b), Rounding.TRUNCATION).value().plain());
    assertEquals("-1", pic.store(Intrinsics.rem(a, b), Rounding.TRUNCATION).value().plain());
    Num m = Ctx.GNU_EXTEND.median(Num.of(1), Num.of(2), Num.of(3), Num.of(10));
    assertEquals("2.5", new Pic(3, 1, false).store(m, Rounding.TRUNCATION).value().plain());
  }

  @Test
  void selectionFunctionsKeepFailureFlags() {
    Num overflow = Ctx.GNU_EXTEND.pow(Num.of(10), Num.of(40));
    assertTrue(Intrinsics.max(Num.of(5), overflow, Num.of(9)).isSizeError());
    assertTrue(Intrinsics.ordMax(Num.of(5), overflow).isSizeError());
  }

  @Test
  void numval() {
    assertEquals(-1, numvalSign(" -12.50 "));
    assertEquals(-1, numvalSign("7 CR"));
    assertEquals(0, io.github.rustlanglatam.cobolnum.Numval.test(" -12.50 "));
    assertEquals(0, io.github.rustlanglatam.cobolnum.Numval.test("7 CR"));
    assertEquals(3, io.github.rustlanglatam.cobolnum.Numval.test("1 2"));
  }

  @Test
  void floatDecodeAndEncode() {
    Num n = FloatFormat.HFP_SHORT.decode(new byte[] {(byte) 0xC2, 0x76, (byte) 0xA0, 0x00});
    assertEquals("-118.625", new Pic(6, 3, true).store(n, Rounding.TRUNCATION).value().plain());
    byte[] raw = {0x37, 0x27, (byte) 0xC5, (byte) 0xAC};
    assertThrows(SizeException.class, () -> FloatFormat.IEEE32_BE.decode(raw));
    Num rounded = FloatFormat.IEEE32_BE.decodeRounded(raw, 10, Rounding.ROUNDED);
    assertEquals(0, rounded.compareTo(Num.parse("0.00001")));
    Num tenth = Num.parse("0.1");
    assertEquals("3D CC CC CD", HEX.formatHex(FloatFormat.IEEE32_BE.encode(tenth, Rounding.NEAREST_EVEN)));
    assertEquals("3D CC CC CC", HEX.formatHex(FloatFormat.IEEE32_BE.encode(tenth, Rounding.TRUNCATION)));
    assertThrows(SizeException.class, () -> FloatFormat.IEEE32_BE.encode(tenth, Rounding.PROHIBITED));
  }

  @Test
  void classTests() {
    Pic pic = new Pic(3, 0, true);
    byte[][] raws = {{0x12, 0x3C}, {0x12, 0x3D}, {0x12, 0x3F}, {0x00, 0x0D}};
    boolean[][] want = {
      {true, true, false, false}, {true, false, true, false},
      {false, false, false, false}, {true, false, false, true}
    };
    for (int i = 0; i < raws.length; i++) {
      NumericClass c = pic.classifyPacked(raws[i], SignPolicy.STRICT);
      assertEquals(want[i][0], c.isNumeric());
      assertEquals(want[i][1], c.isPositive());
      assertEquals(want[i][2], c.isNegative());
      assertEquals(want[i][3], c.isZero());
    }
  }

  @Test
  void zeroContextAndInvalidDec() {
    Num r = Ctx.of(0, io.github.rustlanglatam.cobolnum.Dialect.EXACT).add(Num.of(1), Num.of(2));
    assertTrue(r.isInvalid());
    assertTrue(r.isSizeError());
    assertEquals(false, r.isDivideByZero());
    Dec none = Dec.INVALID;
    Dec zero = new Pic(3, 0, false).zero();
    assertTrue(none.num().isInvalid());
    assertEquals(-1, Integer.signum(none.compareTo(zero)));
    assertEquals(1, Integer.signum(zero.compareTo(none)));
    assertEquals(0, none.compareTo(none));
  }

  private static int numvalSign(String s) {
    return io.github.rustlanglatam.cobolnum.Numval.numval(s).signum();
  }
}
