package io.github.rustlanglatam.cobolnum.copybook;

import java.util.ArrayList;
import java.util.List;

/**
 * An OCCURS clause. A fixed table has {@code min() == max()} and no DEPENDING ON.
 * Immutable after parsing.
 */
public final class Occurs {
  int min;
  int max;
  List<String> dependingOn;
  Item object;
  final List<Key> keys = new ArrayList<>();
  final List<String> indexes = new ArrayList<>();

  Occurs() {}

  /**
   * Returns the smallest number of occurrences.
   *
   * @return the minimum
   */
  public int min() {
    return min;
  }

  /**
   * Returns the largest number of occurrences.
   *
   * @return the maximum
   */
  public int max() {
    return max;
  }

  /**
   * Returns the reference of the ODO object, innermost name first ({@code COUNT OF REC} is
   * {@code ["COUNT", "REC"]}).
   *
   * @return the names, empty for a fixed table
   */
  public List<String> dependingOn() {
    return dependingOn == null ? List.of() : List.copyOf(dependingOn);
  }

  /**
   * Returns the resolved ODO object.
   *
   * @return the object, null for a fixed table
   */
  public Item object() {
    return object;
  }

  /**
   * Returns the ASCENDING and DESCENDING KEY names, in order.
   *
   * @return the keys
   */
  public List<Key> keys() {
    return List.copyOf(keys);
  }

  /**
   * Returns the INDEXED BY names, in order.
   *
   * @return the index names
   */
  public List<String> indexes() {
    return List.copyOf(indexes);
  }

  /**
   * Reports whether the table has OCCURS ... DEPENDING ON.
   *
   * @return true for a variable-length table
   */
  public boolean isVariable() {
    return dependingOn != null;
  }
}
