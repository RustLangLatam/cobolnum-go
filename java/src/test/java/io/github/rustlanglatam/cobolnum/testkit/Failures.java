package io.github.rustlanglatam.cobolnum.testkit;

import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.ArrayList;
import java.util.List;

/** Collects mismatches of a replay so that one run reports the first few of them. */
public final class Failures {
  private final List<String> list = new ArrayList<>();

  /** Records a failure message. */
  public void add(String message) {
    list.add(message);
  }

  /** Records a failure when the two values differ. */
  public void check(String what, Object got, Object want) {
    if (!want.equals(got)) {
      list.add(what + "\n  got  " + got + "\n  want " + want);
    }
  }

  /** Fails when anything was recorded. */
  public void assertNone() {
    assertTrue(
        list.isEmpty(),
        list.size() + " mismatches, first:\n" + String.join("\n", list.subList(0, Math.min(8, list.size()))));
  }
}
