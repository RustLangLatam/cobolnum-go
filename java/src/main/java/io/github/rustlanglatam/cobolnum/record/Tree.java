package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.CobolNumException;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.SizeException;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import io.github.rustlanglatam.cobolnum.copybook.Kind;
import io.github.rustlanglatam.cobolnum.copybook.Usage;
import java.util.ArrayList;
import java.util.List;
import java.util.Set;
import java.util.function.Predicate;

/**
 * A typed value tree over a private copy of the record bytes.
 *
 * <p>The tree makes one {@link Node} for every occurrence of every item, so its memory is
 * proportional to the number of occurrences. The Go module measured about 375 bytes per
 * node (187 MB allocated and 175 MB retained for a table of 500000 one-byte items); the Java
 * figure is not measured. For a layout at {@code Limits.MAX_OCCURS_PRODUCT} that is hundreds
 * of megabytes, and more when the table holds groups. For large tables use
 * {@link CobolRecord#validate}, which streams, or read fields by reference.
 *
 * <p><b>Thread safety.</b> A tree is not thread-safe: {@link #refresh} replaces its nodes.
 * Share a tree between threads only when none calls {@code refresh} and the tree was
 * published safely.
 */
public final class Tree {
  private final CobolRecord rec;
  private final List<String> views;
  private Node root;

  private Tree(CobolRecord rec, List<String> views) {
    this.rec = rec;
    this.views = views;
  }

  static Tree build(CobolRecord source, List<String> views) {
    Tree t = new Tree(source.copy(), List.copyOf(views));
    t.refresh();
    return t;
  }

  /**
   * Returns the record the tree reads and writes. Changes made through it show in the nodes
   * after {@link #refresh()}.
   *
   * @return the private copy of the record
   */
  public CobolRecord record() {
    return rec;
  }

  /**
   * Returns the root node.
   *
   * @return the node of the level 01 or 77 item
   */
  public Node root() {
    return root;
  }

  /** Decodes the nodes again from the bytes of the record. */
  public void refresh() {
    Set<Item> act = rec.schema().activeSet(views);
    root = buildNode(rec.schema().root(), List.of(), act);
  }

  /**
   * Returns the bytes of the tree. A record that was decoded and not changed returns
   * identical bytes, including any non-canonical sign nibbles and invalid fields, because
   * only a field that was set is rewritten.
   *
   * @return a copy of the bytes
   */
  public byte[] bytes() {
    return rec.bytes().clone();
  }

  /**
   * Returns the bytes with every valid numeric field (DISPLAY, COMP, COMP-5, COMP-3)
   * written again in the canonical form this module encodes: preferred sign nibbles, zero
   * padding. Invalid fields and all other items keep their bytes.
   *
   * @return the canonical bytes
   */
  public byte[] canonical() {
    CobolRecord out = rec.copy();
    walk(
        n -> {
          if (n.error != null || n.item().kind() != Kind.NUMERIC || !n.children.isEmpty()) {
            return true;
          }
          out.get(new Ref(n.item(), n.subs())).setNum(n.dec.num(), Rounding.TRUNCATION);
          return true;
        });
    return out.bytes();
  }

  /**
   * Visits every node in storage order until the visitor returns false.
   *
   * @param visitor called for each node
   */
  public void walk(Predicate<Node> visitor) {
    if (root != null) {
      root.walk(visitor);
    }
  }

  /** Makes the node of an item with all its subscripts. */
  private Node buildNode(Item it, List<Integer> subs, Set<Item> sel) {
    Field f = rec.get(new Ref(it, subs));
    Node n = new Node(it, subs, f);
    if (it.kind() == Kind.GROUP) {
      for (Item c : it.children()) {
        if (rec.schema().isActive(c, sel)) {
          rec.occurrences(
              c, subs, cs -> n.children.add(buildNode(c, List.copyOf(cs), sel)));
        }
      }
      return n;
    }
    switch (it.kind()) {
      case NUMERIC, NUMERIC_EDITED -> {
        try {
          n.dec = f.dec();
          n.num = n.dec.num();
        } catch (InvalidDataException | io.github.rustlanglatam.cobolnum.copybook.CountException e) {
          n.error = e;
        } catch (CobolNumException e) {
          n.error = e;
        }
      }
      case FLOAT -> {
        try {
          n.num = f.num();
        } catch (SizeException e) {
          n.sizeError = true;
          n.num = e.value();
        } catch (InvalidDataException e) {
          n.error = e;
        }
      }
      default -> { }
    }
    if (it.kind() != Kind.FLOAT
        && it.kind() != Kind.POINTER
        && it.kind() != Kind.INDEX
        && (it.kind() != Kind.NUMERIC || it.usage() == Usage.DISPLAY)) {
      try {
        n.text = f.text();
      } catch (RuntimeException e) {
        n.text = "";
      }
    }
    return n;
  }

  List<Node> nodes() {
    List<Node> out = new ArrayList<>();
    walk(out::add);
    return out;
  }
}
