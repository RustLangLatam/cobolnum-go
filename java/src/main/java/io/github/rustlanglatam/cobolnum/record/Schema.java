package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.FloatFormat;
import io.github.rustlanglatam.cobolnum.ZonedCharset;
import io.github.rustlanglatam.cobolnum.copybook.AmbiguousException;
import io.github.rustlanglatam.cobolnum.copybook.CountException;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import io.github.rustlanglatam.cobolnum.copybook.Layout;
import io.github.rustlanglatam.cobolnum.copybook.NotFoundException;
import io.github.rustlanglatam.cobolnum.ebcdic.CodePage;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;

/**
 * Binds one record of a layout to a {@link RecordConfig}. It is immutable and safe for
 * concurrent use.
 *
 * <pre>{@code
 * Schema schema = Schema.of(layout.roots().get(0), RecordConfig.GNU_COBOL);
 * CobolRecord rec = schema.wrap(raw);
 * Field amount = rec.field("AMOUNT OF LINE (3)");
 * }</pre>
 */
public final class Schema {
  private final RecordConfig cfg;
  private final Item root;
  private final CodePage cp;
  final byte space;
  final ZonedCharset charset;
  final FloatFormat f1;
  final FloatFormat f2;
  final Set<Item> odoObjects = new HashSet<>();
  private final Map<Item, Item> origOf = new HashMap<>();
  private final Map<Item, List<Item>> members = new HashMap<>();

  private Schema(RecordConfig cfg, Item root) {
    this.cfg = cfg;
    this.root = root;
    if (cfg.isEbcdic()) {
      space = 0x40;
      charset = ZonedCharset.EBCDIC;
      cp = cfg.codePage().orElseGet(() -> CodePage.lookup(37).orElseThrow());
    } else {
      space = ' ';
      charset = ZonedCharset.ASCII;
      cp = null;
    }
    switch (cfg.floatKind()) {
      case IEEE -> {
        f1 = FloatFormat.IEEE32_LE;
        f2 = FloatFormat.IEEE64_LE;
      }
      case IEEE_BIG -> {
        f1 = FloatFormat.IEEE32_BE;
        f2 = FloatFormat.IEEE64_BE;
      }
      default -> {
        f1 = FloatFormat.HFP_SHORT;
        f2 = FloatFormat.HFP_LONG;
      }
    }
    for (Item t : root.odos()) {
      odoObjects.add(t.occurs().orElseThrow().object());
    }
    root.walk(
        it -> {
          if (it.redefines().isEmpty() || it.parent().isEmpty()) {
            return true;
          }
          Item o = it;
          while (o.redefines().isPresent()) {
            o = o.redefines().get();
          }
          List<Item> m = members.computeIfAbsent(o, k -> new ArrayList<>(List.of(k)));
          origOf.put(o, o);
          m.add(it);
          origOf.put(it, o);
          return true;
        });
  }

  /**
   * Makes a schema for a record of a layout.
   *
   * @param root the level 01 or 77 item
   * @param cfg the platform configuration
   * @return the schema
   * @throws IllegalArgumentException when {@code root} is not a level 01 or 77 item
   */
  public static Schema of(Item root, RecordConfig cfg) {
    if (root == null || root.root() != root) {
      throw new IllegalArgumentException("record: Schema.of needs a level 01 or 77 item");
    }
    return new Schema(cfg, root);
  }

  /**
   * Makes a schema for the record with the given name in a layout.
   *
   * @param l the layout
   * @param name the record name, or the empty string for the first record
   * @param cfg the platform configuration
   * @return the schema
   * @throws ReferenceException when the layout has no record of that name
   */
  public static Schema forLayout(Layout l, String name, RecordConfig cfg) {
    Item r =
        l.root(name)
            .orElseThrow(() -> new ReferenceException("record: no record named \"" + name + "\""));
    return of(r, cfg);
  }

  /**
   * Returns the record item.
   *
   * @return the root
   */
  public Item root() {
    return root;
  }

  /**
   * Returns the record length at the maximum count of every variable table.
   *
   * @return the size in bytes
   */
  public int size() {
    return root.size();
  }

  /**
   * Returns the record length with every variable table at its minimum.
   *
   * @return the size in bytes
   */
  public int minSize() {
    return root.minSize();
  }

  /**
   * Reports whether the record has OCCURS DEPENDING ON.
   *
   * @return true for a variable-length record
   */
  public boolean isVariable() {
    return !root.odos().isEmpty();
  }

  /**
   * Returns the configuration.
   *
   * @return the configuration
   */
  public RecordConfig config() {
    return cfg;
  }

  /**
   * Parses a reference such as {@code AMOUNT OF LINE (3)} or {@code LINE (2, 1) IN ORDER}.
   * Names are case-insensitive. Qualifiers run from the innermost to the outermost group
   * and need not be adjacent. Subscripts are positive integers; they may stand anywhere
   * after a name, and are matched to the tables that hold the item from the outermost
   * inward. An item that is not in a table takes none.
   *
   * @param ref the reference text
   * @return the resolved reference
   * @throws ReferenceException when the text cannot be parsed, names no item, is ambiguous,
   *     or has the wrong number of subscripts
   */
  public Ref resolve(String ref) {
    RefParser.Parts p = RefParser.split(ref);
    Item it = lookup(root, p.names());
    Ref r = new Ref(it, p.subs());
    checkSubs(it, p.subs());
    return r;
  }

  static Item lookup(Item root, List<String> names) {
    try {
      return root.lookup(names.toArray(new String[0]));
    } catch (NotFoundException | AmbiguousException e) {
      throw new ReferenceException("record: bad reference: " + e.getMessage(), e);
    }
  }

  static List<Item> tables(Item it) {
    List<Item> out = new ArrayList<>();
    for (Item a = it; a != null; a = a.parent().orElse(null)) {
      if (a.occurs().isPresent()) {
        out.add(0, a);
      }
    }
    return out;
  }

  static void checkSubs(Item it, List<Integer> subs) {
    int n = tables(it).size();
    if (n != subs.size()) {
      throw new ReferenceException(
          "record: bad reference: " + it.path() + " needs " + n + " subscripts, got " + subs.size());
    }
  }

  String decodeText(byte[] b) {
    return cp != null ? cp.decode(b) : new String(b, StandardCharsets.ISO_8859_1);
  }

  byte[] encodeText(String t) {
    if (cp != null) {
      return cp.encode(t);
    }
    byte[] out = new byte[t.length()];
    for (int i = 0; i < out.length; i++) {
      char c = t.charAt(i);
      if (c > 0xFF) {
        throw new InvalidDataException(
            "record: invalid data in field: U+" + String.format("%04X", (int) c)
                + " does not fit one byte (ASCII configurations store ISO 8859-1)");
      }
      out[i] = (byte) c;
    }
    return out;
  }

  /** Turns member names into the set of selected items. */
  Set<Item> activeSet(List<String> views) {
    Set<Item> sel = new HashSet<>();
    for (String v : views) {
      RefParser.Parts p = RefParser.split(v);
      Item it;
      try {
        it = root.lookup(p.names().toArray(new String[0]));
      } catch (NotFoundException | AmbiguousException e) {
        throw new ReferenceException(
            "record: bad reference: view \"" + v + "\": " + e.getMessage(), e);
      }
      if (origOf.get(it) == null) {
        throw new ReferenceException(
            "record: bad reference: view \"" + v + "\" is not part of a REDEFINES set");
      }
      sel.add(it);
    }
    return sel;
  }

  /** Reports whether the item belongs to the chosen view of its REDEFINES set. */
  boolean isActive(Item it, Set<Item> sel) {
    Item o = origOf.get(it);
    if (o == null) {
      return true;
    }
    for (Item m : members.get(o)) {
      if (sel.contains(m)) {
        return sel.contains(it);
      }
    }
    return it == o;
  }

  /**
   * Makes a record over {@code b} without copying it. A fixed-length record needs exactly
   * {@link #size()} bytes. For a record with OCCURS DEPENDING ON the counts are read from the
   * bytes and {@code b} must have exactly the length they give.
   *
   * @param b the record bytes; the record aliases them
   * @return the record
   * @throws RecordLengthException when the length does not match
   * @throws CountException when a count is not a number or is outside its table's bounds
   */
  public CobolRecord wrap(byte[] b) {
    CobolRecord r = new CobolRecord(this, b, true);
    if (!isVariable()) {
      if (b.length != root.size()) {
        throw new RecordLengthException(
            "record: wrong record length: " + b.length + " bytes, layout is " + root.size());
      }
      return r;
    }
    for (Item t : root.odos()) {
      Item obj = t.occurs().orElseThrow().object();
      if (r.hasCount(obj)) {
        continue;
      }
      int off = obj.actualOffset(r::odoValue);
      if (off + obj.size() > b.length) {
        throw new RecordLengthException(
            "record: wrong record length: " + b.length + " bytes, the count " + obj.name()
                + " ends at " + (off + obj.size()));
      }
      int n;
      try {
        n = new Field(r, obj, off, obj.size(), List.of()).intValue();
      } catch (InvalidDataException e) {
        throw new CountException("copybook: OCCURS DEPENDING ON count out of range: " + obj.name() + ": " + e.getMessage(), e);
      }
      r.putCount(obj, n);
      t.actualTotal(r::odoValue);
    }
    int size = root.recordSize(r::odoValue);
    if (b.length != size) {
      throw new RecordLengthException(
          "record: wrong record length: " + b.length + " bytes, the counts give " + size);
    }
    return r;
  }

  /**
   * Tells how long a record is from its first bytes. Frames records in files that have no
   * length field.
   *
   * @param prefix the bytes read so far
   * @return the total length when the bytes hold every count, otherwise the number of bytes
   *     needed to read the next count
   * @throws CountException when a count is outside its table's bounds
   * @throws InvalidDataException when a count is not a number
   */
  public Prefix lengthFromPrefix(byte[] prefix) {
    if (!isVariable()) {
      return new Prefix(root.size(), true);
    }
    CobolRecord r = new CobolRecord(this, prefix, false);
    for (Item t : root.odos()) {
      Item obj = t.occurs().orElseThrow().object();
      if (r.hasCount(obj)) {
        continue;
      }
      int off = obj.actualOffset(r::odoValue);
      if (off + obj.size() > prefix.length) {
        return new Prefix(off + obj.size(), false);
      }
      try {
        r.putCount(obj, new Field(r, obj, off, obj.size(), List.of()).intValue());
      } catch (InvalidDataException e) {
        throw new CountException(
            "copybook: OCCURS DEPENDING ON count out of range: " + obj.name() + ": " + e.getMessage(), e);
      }
    }
    return new Prefix(root.recordSize(r::odoValue), true);
  }

  /**
   * Makes a record initialized like INITIALIZE (numeric items zero, the rest spaces) with
   * every VALUE clause applied, FILLER included, and FILLER without a VALUE given its
   * default by category. The length of the record follows the counts, and the counts are
   * fixed for the life of the record: a later write that changes one throws
   * {@link CountChangeException}.
   *
   * @param counts the value of each OCCURS DEPENDING ON object by name; a missing one means
   *     the table minimum
   * @return the new record
   * @throws ReferenceException for a name that is not an item
   */
  public CobolRecord newRecord(Map<String, Integer> counts) {
    CobolRecord r = new CobolRecord(this, null, false);
    if (isVariable()) {
      for (Map.Entry<String, Integer> e : counts.entrySet()) {
        r.putCount(resolve(e.getKey()).item(), e.getValue());
      }
      for (Item t : root.odos()) {
        Item obj = t.occurs().orElseThrow().object();
        if (!r.hasCount(obj)) {
          r.putCount(obj, t.occurs().orElseThrow().min());
        }
      }
    }
    int size = isVariable() ? root.recordSize(r::odoValue) : root.size();
    r.setBytes(new byte[size]);
    r.init(Ref.of(root), InitOptions.DEFAULT.withToValue(true).asFresh());
    for (Item obj : r.countObjects()) {
      r.get(Ref.of(obj)).writeCount(r.odoValue(obj));
    }
    r.enableVerify();
    return r;
  }

  /**
   * Makes a record with every count at its table minimum.
   *
   * @return the new record
   */
  public CobolRecord newRecord() {
    return newRecord(Map.of());
  }

  static String upper(String s) {
    return s.toUpperCase(Locale.ROOT);
  }

  /** The unit padding of a national item: UTF-16 space. */
  static final byte[] NATIONAL_SPACE = {0, ' '};
}
