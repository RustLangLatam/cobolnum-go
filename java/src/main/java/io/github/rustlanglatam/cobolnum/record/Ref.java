package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.copybook.Item;
import java.util.List;

/**
 * A resolved reference: an item and one subscript for each table that holds it, outermost
 * first. Subscripts are 1-based, as in COBOL.
 *
 * @param item the layout item
 * @param subs the subscripts, empty for an item that is not in a table
 */
public record Ref(Item item, List<Integer> subs) {
  /**
   * Copies the subscripts so the reference cannot change afterwards.
   *
   * @param item the layout item
   * @param subs the subscripts, empty for an item that is not in a table
   */
  public Ref {
    subs = List.copyOf(subs);
  }

  /**
   * Creates a reference to an item that is not in a table.
   *
   * @param item the item
   * @return the reference
   */
  public static Ref of(Item item) {
    return new Ref(item, List.of());
  }
}
