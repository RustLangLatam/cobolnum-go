package io.github.rustlanglatam.cobolnum.copybook;

/** The target of a level 66 entry: {@code from} through {@code thru}. */
public final class Renamed {
  Item from;
  Item thru;

  Renamed() {}

  /**
   * Returns the first item renamed.
   *
   * @return the first item
   */
  public Item from() {
    return from;
  }

  /**
   * Returns the last item renamed.
   *
   * @return the last item, or null for a single item
   */
  public Item thru() {
    return thru;
  }
}
