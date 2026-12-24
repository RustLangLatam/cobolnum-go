package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;
import java.util.function.Predicate;

/**
 * One item occurrence of a {@link Tree}, with its decoded values.
 *
 * <p><b>Thread safety.</b> A node is a snapshot taken when the tree was built or refreshed.
 * Its fields do not change afterwards, but it is not safe to read while another thread calls
 * {@link Tree#refresh}, and {@link #field} returns a view of the live record.
 */
public final class Node {
  private final Item item;
  private final List<Integer> subs;
  private final Field field;
  final List<Node> children = new ArrayList<>();
  byte[] raw;
  Dec dec;
  Num num;
  boolean sizeError;
  String text = "";
  RuntimeException error;

  Node(Item item, List<Integer> subs, Field field) {
    this.item = item;
    this.subs = subs;
    this.field = field;
    this.raw = field.bytes();
  }

  /**
   * Returns the layout item.
   *
   * @return the item
   */
  public Item item() {
    return item;
  }

  /**
   * Returns the subscripts of the tables that hold the occurrence.
   *
   * @return the subscripts
   */
  public List<Integer> subs() {
    return subs;
  }

  /**
   * Returns the field over the record the tree was built from.
   *
   * @return the field
   */
  public Field field() {
    return field;
  }

  /**
   * Returns the subordinate nodes.
   *
   * @return the children, empty for an elementary item
   */
  public List<Node> children() {
    return List.copyOf(children);
  }

  /**
   * Returns a copy of the bytes of the node.
   *
   * @return the bytes
   */
  public byte[] raw() {
    return raw.clone();
  }

  /**
   * Returns the value of a numeric item.
   *
   * @return the value, empty when the item is not numeric or {@link #error()} is set
   */
  public Optional<Dec> dec() {
    return Optional.ofNullable(dec);
  }

  /**
   * Returns the value of a numeric or floating item.
   *
   * @return the value, empty when the item is not numeric or {@link #error()} is set
   */
  public Optional<Num> num() {
    return Optional.ofNullable(num);
  }

  /**
   * Reports a COMP-1 or COMP-2 value that needs more than 31 digits. It is a valid value, so
   * {@link #error()} is empty and {@link #num()} holds it exactly.
   *
   * @return true for such a value
   */
  public boolean isSizeError() {
    return sizeError;
  }

  /**
   * Returns the decoded text of an alphanumeric, alphabetic, edited or national item.
   *
   * @return the text, empty for other items
   */
  public String text() {
    return text;
  }

  /**
   * Returns the reason the bytes are not a valid value, per field.
   *
   * @return the error, empty for a valid field
   */
  public Optional<RuntimeException> error() {
    return Optional.ofNullable(error);
  }

  /**
   * Returns the item name with its subscript: {@code LINE(2)}.
   *
   * @return the name, FILLER for an unnamed item
   */
  public String name() {
    String name = item.name().isEmpty() ? "FILLER" : item.name();
    if (item.occurs().isPresent() && !subs.isEmpty()) {
      name = name + "(" + subs.get(subs.size() - 1) + ")";
    }
    return name;
  }

  boolean walk(Predicate<Node> visitor) {
    if (!visitor.test(this)) {
      return false;
    }
    for (Node c : children) {
      if (!c.walk(visitor)) {
        return false;
      }
    }
    return true;
  }
}
