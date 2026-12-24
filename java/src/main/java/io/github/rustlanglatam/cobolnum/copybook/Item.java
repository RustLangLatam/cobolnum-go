package io.github.rustlanglatam.cobolnum.copybook;

import io.github.rustlanglatam.cobolnum.Pic;
import io.github.rustlanglatam.cobolnum.edit.Picture;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Optional;
import java.util.function.Predicate;

/**
 * One entry of the layout tree: a level 01 to 49 or 77 data item, or a level 66 RENAMES
 * entry. Level 88 entries are in {@link #conditions()}.
 *
 * <p>{@link #offset()}, {@link #size()} and {@link #total()} are in bytes and describe the
 * item at the maximum length of every OCCURS DEPENDING ON table. The offset is relative to
 * the start of the record (its level 01 or 77 item) and is that of the first occurrence.
 * The size is one occurrence; the total is the size times the maximum count. Use
 * {@link #actualOffset}, {@link #actualSize} and {@link #recordSize} for the values at the
 * counts a record holds.
 *
 * <p>An item, like the {@link Layout} that holds it, is immutable after parsing and safe
 * for concurrent reads. The parser fills the fields of an item and the {@code Layout}
 * constructor then freezes the lists. The layout reaches its items through a final field,
 * so every thread that holds the layout sees the finished items without further
 * synchronization; an item must be reached through its layout.
 */
public final class Item {
  int level;
  String name = "";
  boolean filler;
  boolean implicit;
  int line;
  int col;
  Kind kind;
  Usage usage = Usage.DISPLAY;
  String picture = "";
  Picture edit;
  Pic pic;
  boolean hasPic;
  boolean signLeading;
  boolean signSeparate;
  boolean sync;
  boolean justifiedRight;
  boolean blankWhenZero;
  Literal value;
  Item redefines;
  Occurs occurs;
  Renamed renames;
  Item parent;
  List<Item> children = new ArrayList<>();
  List<Condition> conditions = new ArrayList<>();
  List<Item> renamings = new ArrayList<>();
  Item root;
  int offset;
  int size;
  int total;
  int slack;
  List<Item> odos = new ArrayList<>();
  int minSize;

  Map<String, List<Item>> names;
  Map<String, List<Condition>> condNames;
  String redefName = "";
  boolean usageSet;
  boolean signSet;
  Token picTok;
  int natLen;

  Item() {}

  /**
   * Returns the level number: 1 to 49, 66 or 77.
   *
   * @return the value
   */
  public int level() {
    return level;
  }

  /**
   * Returns the data name in upper case; empty for FILLER and unnamed items.
   *
   * @return the value
   */
  public String name() {
    return name;
  }

  /**
   * Reports an item written as FILLER or with no name.
   *
   * @return the value
   */
  public boolean isFiller() {
    return filler;
  }

  /**
   * Reports the synthetic root that holds the items of a copybook with no level 01 entry.
   *
   * @return the value
   */
  public boolean isImplicit() {
    return implicit;
  }

  /**
   * Returns the line of the level number in the source, 1-based.
   *
   * @return the value
   */
  public int line() {
    return line;
  }

  /**
   * Returns the column of the level number in the source, 1-based.
   *
   * @return the value
   */
  public int col() {
    return col;
  }

  /**
   * Returns the class of the item; a group has {@link Kind#GROUP}.
   *
   * @return the value
   */
  public Kind kind() {
    return kind;
  }

  /**
   * Returns the storage format; a group has the usage it inherits for its children, if any.
   *
   * @return the value
   */
  public Usage usage() {
    return usage;
  }

  /**
   * Returns the PICTURE string as written, without PIC or IS; empty when there is none.
   *
   * @return the value
   */
  public String picture() {
    return picture;
  }

  /**
   * Reports SIGN IS LEADING (instead of TRAILING).
   *
   * @return the value
   */
  public boolean isSignLeading() {
    return signLeading;
  }

  /**
   * Reports SIGN IS SEPARATE CHARACTER.
   *
   * @return the value
   */
  public boolean isSignSeparate() {
    return signSeparate;
  }

  /**
   * Reports SYNCHRONIZED, after inheritance from a group.
   *
   * @return the value
   */
  public boolean isSync() {
    return sync;
  }

  /**
   * Reports JUSTIFIED RIGHT.
   *
   * @return the value
   */
  public boolean isJustifiedRight() {
    return justifiedRight;
  }

  /**
   * Reports BLANK WHEN ZERO.
   *
   * @return the value
   */
  public boolean isBlankWhenZero() {
    return blankWhenZero;
  }

  /**
   * Returns the byte offset of the first occurrence from the start of the record, at the maximum length of every ODO table.
   *
   * @return the value
   */
  public int offset() {
    return offset;
  }

  /**
   * Returns the size in bytes of one occurrence at maximum length.
   *
   * @return the value
   */
  public int size() {
    return size;
  }

  /**
   * Returns the size times the maximum count, in bytes.
   *
   * @return the value
   */
  public int total() {
    return total;
  }

  /**
   * Returns the number of slack bytes the SYNCHRONIZED rule put before the item.
   *
   * @return the value
   */
  public int slack() {
    return slack;
  }

  /**
   * Returns the record size of a root when every table is at its minimum.
   *
   * @return the value
   */
  public int minSize() {
    return minSize;
  }

  /**
   * Returns the PICTURE parsed by the {@code edit} package.
   *
   * @return the picture, empty for groups, COMP-1, COMP-2, pointers, indexes and national items
   */
  public Optional<Picture> edit() {
    return Optional.ofNullable(edit);
  }

  /**
   * Returns the numeric picture of a numeric item, or the digit positions of a
   * numeric-edited item.
   *
   * @return the picture, empty when the item has none
   */
  public Optional<Pic> pic() {
    return hasPic ? Optional.of(pic) : Optional.empty();
  }

  /**
   * Returns the VALUE clause of a data item.
   *
   * @return the literal, empty when there is none
   */
  public Optional<Literal> value() {
    return Optional.ofNullable(value);
  }

  /**
   * Returns the item this one redefines.
   *
   * @return the target, empty when none
   */
  public Optional<Item> redefines() {
    return Optional.ofNullable(redefines);
  }

  /**
   * Returns the OCCURS clause.
   *
   * @return the clause, empty when none
   */
  public Optional<Occurs> occurs() {
    return Optional.ofNullable(occurs);
  }

  /**
   * Returns the target of a level 66 entry.
   *
   * @return the target, empty for other levels
   */
  public Optional<Renamed> renames() {
    return Optional.ofNullable(renames);
  }

  /**
   * Returns the enclosing group.
   *
   * @return the parent, empty for a root
   */
  public Optional<Item> parent() {
    return Optional.ofNullable(parent);
  }

  /**
   * Returns the subordinate items in source order.
   *
   * @return the children, empty for an elementary item
   */
  public List<Item> children() {
    return children;
  }

  /**
   * Returns the level 88 entries of the item.
   *
   * @return the conditions
   */
  public List<Condition> conditions() {
    return conditions;
  }

  /**
   * Returns the level 66 entries of a root.
   *
   * @return the RENAMES items
   */
  public List<Item> renamings() {
    return renamings;
  }

  /**
   * Returns the level 01 or 77 item that holds this item (the item itself for a root).
   *
   * @return the root
   */
  public Item root() {
    return root;
  }

  /**
   * Returns the variable tables of a root in storage order.
   *
   * @return the OCCURS DEPENDING ON items
   */
  public List<Item> odos() {
    return odos;
  }

  /**
   * Reports whether the item has subordinate items.
   *
   * @return true for a group
   */
  public boolean isGroup() {
    return kind == Kind.GROUP;
  }

  boolean hasOdo() {
    return occurs != null && occurs.isVariable();
  }

  /**
   * Returns the dotted names from the root to the item, with FILLER for an unnamed item.
   *
   * @return the path, for example {@code ORDER.LINE.AMOUNT}
   */
  public String path() {
    List<String> parts = new ArrayList<>();
    for (Item x = this; x != null; x = x.parent) {
      parts.add(0, x.name.isEmpty() ? "FILLER" : x.name);
    }
    return String.join(".", parts);
  }

  /**
   * Visits the item and every item below it, in storage order, until the visitor returns
   * false.
   *
   * @param visitor called for each item
   * @return false when the visitor stopped the walk
   */
  public boolean walk(Predicate<Item> visitor) {
    if (!visitor.test(this)) {
      return false;
    }
    for (Item c : children) {
      if (!c.walk(visitor)) {
        return false;
      }
    }
    return true;
  }

  /**
   * Makes the lists unmodifiable, once, at the end of parsing. A {@link Layout} calls this
   * from its constructor, so the writes happen before the layout is published.
   */
  void freeze() {
    children = List.copyOf(children);
    conditions = List.copyOf(conditions);
    renamings = List.copyOf(renamings);
    odos = List.copyOf(odos);
    for (Item c : children) {
      c.freeze();
    }
    for (Item c : renamings) {
      c.freeze();
    }
  }

  void index() {
    names = new HashMap<>();
    condNames = new HashMap<>();
    walk(
        x -> {
          addToIndex(x);
          return true;
        });
    for (Item x : renamings) {
      addToIndex(x);
    }
  }

  private void addToIndex(Item x) {
    if (!x.name.isEmpty()) {
      names.computeIfAbsent(x.name, k -> new ArrayList<>()).add(x);
    }
    for (Condition c : x.conditions) {
      condNames.computeIfAbsent(c.name(), k -> new ArrayList<>()).add(c);
    }
  }

  /**
   * Finds the item that a reference names inside a record. The reference is given with the
   * innermost name first: {@code AMOUNT OF LINE OF ORDER} is
   * {@code lookup("AMOUNT", "LINE", "ORDER")}. Qualifiers need not be adjacent. Names are
   * case-insensitive.
   *
   * @param names the reference
   * @return the item
   * @throws NotFoundException when no item matches
   * @throws AmbiguousException when several items match
   */
  public Item lookup(String... names) {
    if (names.length == 0) {
      throw new NotFoundException("copybook: name not found");
    }
    List<Item> found = new ArrayList<>();
    for (Item c : root.names.getOrDefault(names[0].toUpperCase(Locale.ROOT), List.of())) {
      if (qualified(c.parent, names, 1)) {
        found.add(c);
      }
    }
    return pick(found, names);
  }

  /**
   * Finds a level 88 condition name, qualified like {@link #lookup} (the item that owns the
   * condition counts as the first qualifier).
   *
   * @param names the reference, innermost name first
   * @return the condition
   * @throws NotFoundException when no condition matches
   * @throws AmbiguousException when several conditions match
   */
  public Condition lookupCondition(String... names) {
    if (names.length == 0) {
      throw new NotFoundException("copybook: name not found");
    }
    List<Condition> found = new ArrayList<>();
    for (Condition c : root.condNames.getOrDefault(names[0].toUpperCase(Locale.ROOT), List.of())) {
      if (qualified(c.parent(), names, 1)) {
        found.add(c);
      }
    }
    return pick(found, names);
  }

  private static boolean qualified(Item start, String[] quals, int from) {
    Item a = start;
    for (int i = from; i < quals.length; i++) {
      String q = quals[i].toUpperCase(Locale.ROOT);
      while (a != null && !a.name.equals(q)) {
        a = a.parent;
      }
      if (a == null) {
        return false;
      }
      a = a.parent;
    }
    return true;
  }

  private static <T> T pick(List<T> found, String[] names) {
    String ref = String.join(" OF ", names);
    if (found.isEmpty()) {
      throw new NotFoundException("copybook: name not found: " + ref);
    }
    if (found.size() > 1) {
      throw new AmbiguousException("copybook: name is ambiguous: " + ref);
    }
    return found.get(0);
  }

  int count(Counts c) {
    if (occurs == null) {
      return 1;
    }
    if (!occurs.isVariable()) {
      return occurs.max;
    }
    int n = c.count(occurs.object);
    if (n < occurs.min || n > occurs.max) {
      throw new CountException(
          "copybook: OCCURS DEPENDING ON count out of range: "
              + occurs.object.name + " is " + n + ", table " + name + " takes "
              + occurs.min + " to " + occurs.max);
    }
    return n;
  }

  private boolean isInside(Item a) {
    for (Item p = parent; p != null; p = p.parent) {
      if (p == a) {
        return true;
      }
    }
    return false;
  }

  /**
   * Returns the offset of the first occurrence of the item when the variable tables hold
   * the counts {@code c} gives. An item that follows a variable table slides back by the
   * unused occurrences; an item inside a table does not move with its own table.
   *
   * @param c supplies the ODO counts
   * @return the offset in bytes
   * @throws CountException when a count is outside the bounds of its table
   */
  public int actualOffset(Counts c) {
    int off = offset;
    for (Item t : root.odos) {
      if (t == this || isInside(t) || t.offset + t.total > offset) {
        continue;
      }
      off -= (t.occurs.max - t.count(c)) * t.size;
    }
    return off;
  }

  /**
   * Returns the size of one occurrence of the item when the variable tables hold the counts
   * {@code c} gives.
   *
   * @param c supplies the ODO counts
   * @return the size in bytes
   * @throws CountException when a count is outside the bounds of its table
   */
  public int actualSize(Counts c) {
    int sz = size;
    for (Item d : root.odos) {
      if (d == this || !d.isInside(this)) {
        continue;
      }
      sz -= (d.occurs.max - d.count(c)) * d.size;
    }
    return sz;
  }

  /**
   * Reports whether a table that holds the item has a count of 0, so the item has no
   * occurrence at all.
   */
  boolean isAbsent(Counts c) {
    for (Item p = parent; p != null; p = p.parent) {
      if (p.occurs != null && p.count(c) == 0) {
        return true;
      }
    }
    return false;
  }

  /**
   * Returns the bytes the item takes: {@link #actualSize} times its own count. An item
   * inside a table that has a count of 0 takes none, because none of its occurrences exist.
   *
   * @param c supplies the ODO counts
   * @return the size in bytes
   * @throws CountException when a count is outside the bounds of its table
   */
  public int actualTotal(Counts c) {
    if (isAbsent(c)) {
      return 0;
    }
    return actualSize(c) * count(c);
  }

  /**
   * Returns the length of a record whose variable tables hold the counts {@code c} gives:
   * the end of the last byte any item uses. Items inside a table with a count of 0 do not
   * exist and use no bytes.
   *
   * @param c supplies the ODO counts
   * @return the record length in bytes
   * @throws CountException when a count is outside the bounds of its table
   */
  public int recordSize(Counts c) {
    int[] end = {0};
    root.walk(
        x -> {
          if (!x.isAbsent(c)) {
            end[0] = Math.max(end[0], x.actualOffset(c) + x.actualTotal(c));
          }
          return true;
        });
    return end[0];
  }

  @Override
  public String toString() {
    return "Item[" + path() + ", level " + level + ", offset " + offset + ", size " + size + "]";
  }
}
