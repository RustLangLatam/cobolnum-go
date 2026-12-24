package io.github.rustlanglatam.cobolnum.record;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Test;

class OptionsHardeningTest {
  @Test
  void negativeMaxLineIsRefused() {
    assertThrows(IllegalArgumentException.class, () -> LineOptions.DEFAULT.withMaxLine(-1));
    assertEquals(0, LineOptions.DEFAULT.withMaxLine(0).maxLine());
    assertEquals(10, LineOptions.DEFAULT.withMaxLine(10).maxLine());
  }

  @Test
  void refCopiesItsSubscripts() {
    List<Integer> subs = new ArrayList<>(List.of(1, 2));
    Ref ref = new Ref(null, subs);
    subs.add(3);
    assertEquals(List.of(1, 2), ref.subs());
    assertThrows(UnsupportedOperationException.class, () -> ref.subs().add(4));
  }

  @Test
  void fieldErrorCopiesItsSubscripts() {
    List<Integer> subs = new ArrayList<>(List.of(1));
    FieldError e = new FieldError("R.A(1)", null, subs, new InvalidDataException("bad"));
    subs.clear();
    assertEquals(List.of(1), e.subs());
  }
}
