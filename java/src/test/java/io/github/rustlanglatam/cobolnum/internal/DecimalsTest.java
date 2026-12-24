package io.github.rustlanglatam.cobolnum.internal;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.math.BigInteger;
import org.junit.jupiter.api.Test;

class DecimalsTest {
  @Test
  void numDigitsIsExactAtPowersOfTen() {
    for (int e : new int[] {0, 1, 95, 96, 97, 11369, 15373, 30000}) {
      BigInteger p = BigInteger.TEN.pow(e);
      assertEquals(e + 1, Decimals.numDigits(p), "10^" + e);
      assertEquals(Math.max(1, e), Decimals.numDigits(p.subtract(BigInteger.ONE)), "10^" + e + "-1");
      assertEquals(e + 1, Decimals.numDigits(p.negate()), "-10^" + e);
    }
  }

  @Test
  void numDigitsMatchesFormattingForEveryBitLength() {
    for (int b = 1; b < 20000; b += (b > 13200 && b < 13400) ? 1 : 97) {
      BigInteger p = BigInteger.ONE.shiftLeft(b);
      assertEquals(p.toString().length(), Decimals.numDigits(p), "2^" + b);
      assertEquals(p.subtract(BigInteger.ONE).toString().length(), Decimals.numDigits(p.subtract(BigInteger.ONE)), "2^" + b + "-1");
    }
    assertEquals(1, Decimals.numDigits(BigInteger.ZERO));
  }
}
