package io.github.rustlanglatam.cobolnum.copybook;

import java.util.List;

/**
 * A level 88 entry: a condition name with its VALUE list. Immutable after parsing.
 *
 * @param name the condition name, in upper case
 * @param values the values and THRU ranges of the VALUE clause, in order
 * @param parent the item the condition belongs to
 * @param line the line of the level number, 1-based
 * @param col the column of the level number, 1-based
 */
public record Condition(String name, List<ValueRange> values, Item parent, int line, int col) {
  /**
   * Copies the value ranges so the condition cannot change afterwards.
   *
   * @param name the condition name, in upper case
   * @param values the values and THRU ranges of the VALUE clause, in order
   * @param parent the item the condition belongs to
   * @param line the line of the level number, 1-based
   * @param col the column of the level number, 1-based
   */
  public Condition {
    values = List.copyOf(values);
  }

  @Override
  public String toString() {
    return "Condition[" + name + " of " + parent.path() + "]";
  }
}
