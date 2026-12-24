package io.github.rustlanglatam.cobolnum.copybook;

import java.util.List;
import java.util.Locale;
import java.util.Optional;

/**
 * A parsed copybook: its records in source order. A layout and its items are immutable
 * after parsing and safe for concurrent reads.
 */
public final class Layout {
  private final List<Item> roots;
  private final CopybookOptions options;

  Layout(List<Item> roots, CopybookOptions options) {
    this.roots = List.copyOf(roots);
    for (Item r : this.roots) {
      r.freeze();
    }
    this.options = options;
  }

  /**
   * Returns the level 01 and 77 items in source order.
   *
   * @return the records
   */
  public List<Item> roots() {
    return roots;
  }

  /**
   * Returns the options the layout was parsed with.
   *
   * @return the options
   */
  public CopybookOptions options() {
    return options;
  }

  /**
   * Finds a record by name, case-insensitively. An empty name returns the first record.
   *
   * @param name the record name, or the empty string
   * @return the record, or empty when there is none with that name
   */
  public Optional<Item> root(String name) {
    if (name.isEmpty() && !roots.isEmpty()) {
      return Optional.of(roots.get(0));
    }
    String upper = name.toUpperCase(Locale.ROOT);
    for (Item r : roots) {
      if (r.name.equals(upper)) {
        return Optional.of(r);
      }
    }
    return Optional.empty();
  }
}
