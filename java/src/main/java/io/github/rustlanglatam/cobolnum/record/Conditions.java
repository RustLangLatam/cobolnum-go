package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.copybook.Condition;
import io.github.rustlanglatam.cobolnum.copybook.LitKind;
import io.github.rustlanglatam.cobolnum.copybook.Literal;
import io.github.rustlanglatam.cobolnum.copybook.ValueRange;
import java.util.Arrays;

/** Evaluation of level 88 conditions. */
final class Conditions {
  private Conditions() {}

  static boolean matches(Field f, Condition c) {
    if (Moves.numericKind(f.item().kind())) {
      Num n = f.num();
      for (ValueRange v : c.values()) {
        Num lo = literalNum(v.from());
        if (v.thru() == null) {
          if (n.compareTo(lo) == 0) {
            return true;
          }
          continue;
        }
        Num hi = literalNum(v.thru());
        if (n.compareTo(lo) >= 0 && n.compareTo(hi) <= 0) {
          return true;
        }
      }
      return false;
    }
    byte[] b = f.bytes();
    for (ValueRange v : c.values()) {
      byte[] lo = operand(f, v.from());
      if (v.thru() == null) {
        if (Arrays.equals(b, lo)) {
          return true;
        }
        continue;
      }
      byte[] hi = operand(f, v.thru());
      if (Arrays.compareUnsigned(b, lo) >= 0 && Arrays.compareUnsigned(b, hi) <= 0) {
        return true;
      }
    }
    return false;
  }

  private static Num literalNum(Literal l) {
    if (l.kind() == LitKind.NUMBER) {
      return l.number();
    }
    if (l.kind() == LitKind.FIGURATIVE && l.text().equals("ZERO")) {
      return Num.of(0);
    }
    throw new ItemCategoryException(
        "record: operation does not apply to this item: a numeric item is compared with a"
            + " non-numeric literal");
  }

  /** Returns a literal as bytes of the field's length. */
  private static byte[] operand(Field f, Literal l) {
    if (l.kind() == LitKind.NUMBER) {
      throw new ItemCategoryException(
          "record: operation does not apply to this item: a numeric literal compared with "
              + f.item().kind());
    }
    byte[] unit = Moves.literalBytes(f, l);
    byte[] out = new byte[f.length()];
    if (l.kind() == LitKind.FIGURATIVE || l.all()) {
      Bytes.fill(out, 0, out.length, unit);
      return out;
    }
    byte[] fitted = Bytes.fit(unit, f.length(), false, new byte[] {f.record().schema().space});
    System.arraycopy(fitted, 0, out, 0, out.length);
    return out;
  }
}
