package io.github.rustlanglatam.cobolnum.copybook;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;

import org.junit.jupiter.api.Test;

class LayoutImmutabilityTest {
  private static Layout parse() {
    return Copybooks.parse(
        "01 R.\n 05 A PIC 9.\n    88 ONE VALUE 1.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n66 AL RENAMES A.\n",
        CopybookOptions.DEFAULT.withFormat(Format.FREE));
  }

  @Test
  void listsAreUnmodifiableAndReturnedWithoutCopying() {
    Item r = parse().roots().get(0);
    assertSame(r.children(), r.children());
    assertSame(r.odos(), r.odos());
    assertSame(r.renamings(), r.renamings());
    assertSame(r.children().get(0).conditions(), r.children().get(0).conditions());
    assertThrows(UnsupportedOperationException.class, () -> r.children().clear());
    assertThrows(UnsupportedOperationException.class, () -> r.odos().clear());
    assertThrows(UnsupportedOperationException.class, () -> r.renamings().clear());
    assertThrows(UnsupportedOperationException.class, () -> r.children().get(0).conditions().clear());
    assertThrows(UnsupportedOperationException.class, () -> parse().roots().clear());
  }

  @Test
  void conditionCopiesItsValues() {
    Item a = parse().roots().get(0).children().get(0);
    java.util.List<ValueRange> values = new java.util.ArrayList<>(a.conditions().get(0).values());
    Condition c = new Condition("X", values, a, 1, 1);
    values.clear();
    assertEquals(1, c.values().size());
  }
}
