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
}
