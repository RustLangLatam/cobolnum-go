package io.github.rustlanglatam.cobolnum;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.math.BigDecimal;
import org.junit.jupiter.api.Test;

/** Resource guards on public entry points. */
class HardeningTest {
  @Test
  void numOfBigDecimalRejectsHugeScales() {
    assertThrows(FormatException.class, () -> Num.of(new BigDecimal("1E-2000000000")));
    assertThrows(FormatException.class, () -> Num.of(new BigDecimal("1E+2000000000")));
    assertThrows(FormatException.class, () -> Num.of(new BigDecimal("1E-4097")));
    assertEquals(0, Num.of(new BigDecimal("1E-4096")).compareTo(Num.of(new BigDecimal("1E-4096"))));
  }

  @Test
  void numOfBigDecimalRejectsHugePrecision() {
    BigDecimal wide = new BigDecimal(java.math.BigInteger.TEN.pow(5000));
    assertThrows(FormatException.class, () -> Num.of(wide));
  }

  @Test
  void numOfBigDecimalKeepsOrdinaryValues() {
    assertEquals("-12.30", Num.of(new BigDecimal("-12.30")).toString());
    assertTrue(Num.of(new BigDecimal("1E+30")).compareTo(Num.parse("1000000000000000000000000000000")) == 0);
  }

  @Test
  void ctxOfCapsTheDigitLimit() {
    assertThrows(IllegalArgumentException.class, () -> Ctx.of(1 << 30, Dialect.EXACT));
    assertThrows(IllegalArgumentException.class, () -> Ctx.of(64, Dialect.IBM_ILE));
    assertEquals(63, Ctx.of(63, Dialect.IBM_ILE).digits());
    assertTrue(Ctx.of(0, Dialect.EXACT).add(Num.of(1), Num.of(1)).isInvalid());
  }

  @Test
  void encodersThrowForAnInvalidValueInsteadOfReturningNull() {
    assertThrows(FormatException.class, () -> Dec.INVALID.packed());
    assertThrows(FormatException.class, () -> Dec.INVALID.zoned(ZonedCharset.EBCDIC));
    assertThrows(FormatException.class, () -> Dec.INVALID.zoned(ZonedFormat.of(ZonedCharset.ASCII)));
    assertThrows(FormatException.class, () -> Dec.INVALID.binary(BinaryFormat.DEFAULT.withSize(4)));
  }

  @Test
  void decodersNeverReturnNull() {
    Pic pic = new Pic(3, 0, true);
    assertThrows(FormatException.class, () -> pic.unpackPacked(new byte[] {0x12}));
    assertThrows(FormatException.class, () -> pic.unpackZoned(new byte[] {0x31}, ZonedCharset.ASCII));
    assertThrows(FormatException.class, () -> pic.unpackBinary(new byte[] {1}, BinaryFormat.DEFAULT));
  }

  @Test
  void numCompareToIgnoresFlagsWhileEqualsDoesNot() {
    Num over = Ctx.GNU_EXTEND.pow(Num.of(10), Num.of(40));
    Num same = Num.parse("1" + "0".repeat(40));
    assertTrue(over.isSizeError());
    assertEquals(0, over.compareTo(same));
    assertTrue(!over.equals(same));
    assertEquals(Num.parse("2.0"), Num.parse("2.00"));
  }
}
