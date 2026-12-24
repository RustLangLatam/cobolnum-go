package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.copybook.Item;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.function.Consumer;

/**
 * The bytes of one record seen through a {@link Schema}. It aliases the array it was made
 * from: setting a field writes into that array.
 *
 * <p><b>Thread safety.</b> A record is not thread-safe and has no internal locking. Reads
 * from several threads are safe only while no thread writes, and the writer must publish
 * its writes (for example through a lock or a {@code volatile} handoff) before readers use
 * them. A schema is immutable and may be shared; give each thread its own record.
 *
 * <p>Fields are views: a field is found by a reference such as {@code AMOUNT OF LINE (3)}
 * and decoded on request, so a bad field never stops the others from being read. The Go
 * module calls this type {@code Record}.
 *
 * <pre>{@code
 * CobolRecord rec = schema.wrap(raw);
 * Dec amount = rec.field("AMOUNT OF LINE (3)").dec();
 * rec.field("NAME").setText("ADA");
 * }</pre>
 */
public final class CobolRecord {
  private final Schema s;
  private byte[] b;
  private final Map<Item, Integer> odo = new HashMap<>();
  /** Turns on the check that a write keeps the ODO counts. */
  private boolean verify;

  CobolRecord(Schema s, byte[] b, boolean verify) {
    this.s = s;
    this.b = b;
    this.verify = verify;
  }

  /**
   * Returns the schema of the record.
   *
   * @return the schema
   */
  public Schema schema() {
    return s;
  }

  /**
   * Returns the record bytes: the array the record aliases, not a copy.
   *
   * @return the bytes
   */
  public byte[] bytes() {
    return b;
  }

  /**
   * Returns the length of the record.
   *
   * @return the length in bytes
   */
  public int length() {
    return b.length;
  }

  /**
   * Returns a record over a copy of the bytes.
   *
   * @return the copy
   */
  public CobolRecord copy() {
    CobolRecord c = new CobolRecord(s, b.clone(), verify);
    c.odo.putAll(odo);
    return c;
  }

  void setBytes(byte[] value) {
    b = value;
  }

  boolean verifies() {
    return verify;
  }

  boolean hasOdo() {
    return !odo.isEmpty();
  }

  boolean hasCount(Item obj) {
    return odo.containsKey(obj);
  }

  void putCount(Item obj, int value) {
    odo.put(obj, value);
  }

  Set<Item> countObjects() {
    return odo.keySet();
  }

  /** The {@link io.github.rustlanglatam.cobolnum.copybook.Counts} of the record. */
  int odoValue(Item obj) {
    Integer n = odo.get(obj);
    if (n == null) {
      throw new ReferenceException("record: no count for " + obj.name());
    }
    return n;
  }

  /**
   * Resolves a reference (see {@link Schema#resolve}) and returns the field.
   *
   * @param ref the reference text
   * @return the field
   * @throws ReferenceException for a bad reference or a subscript beyond the count
   */
  public Field field(String ref) {
    return get(s.resolve(ref));
  }

  /**
   * Returns the number of occurrences a table item currently has.
   *
   * @param t the item with an OCCURS clause, or any item (which has one occurrence)
   * @return the count
   */
  public int occurrences(Item t) {
    if (t.occurs().isEmpty()) {
      return 1;
    }
    if (!t.occurs().get().isVariable()) {
      return t.occurs().get().max();
    }
    return odoValue(t.occurs().get().object());
  }

  /**
   * Returns the field of a resolved reference.
   *
   * @param ref the reference
   * @return the field
   * @throws ReferenceException when the item is not in this record or a subscript is beyond
   *     the current count of its table
   * @throws RecordLengthException when the field lies beyond the record
   */
  public Field get(Ref ref) {
    Item it = ref.item();
    if (it == null || it.root() != s.root()) {
      throw new ReferenceException("record: bad reference: item is not in this record");
    }
    Schema.checkSubs(it, ref.subs());
    int off = it.actualOffset(this::odoValue);
    int size = it.actualSize(this::odoValue);
    List<Item> tables = Schema.tables(it);
    for (int k = 0; k < tables.size(); k++) {
      Item t = tables.get(k);
      int n = occurrences(t);
      int sub = ref.subs().get(k);
      if (sub < 1) {
        throw new ReferenceException(
            "record: bad reference: subscript " + sub + " of " + t.name() + " is below 1");
      }
      if (sub > n) {
        throw new ReferenceException(
            "record: bad reference: subscript " + sub + " of " + t.name() + " is beyond its "
                + n + " occurrences");
      }
      off += (sub - 1) * t.actualSize(this::odoValue);
    }
    if (off < 0 || off + size > b.length) {
      throw new RecordLengthException(
          "record: wrong record length: " + it.path() + " lies beyond the record");
    }
    return new Field(this, it, off, size, List.copyOf(ref.subs()));
  }

  void verifyCounts() {
    for (Map.Entry<Item, Integer> e : odo.entrySet()) {
      Item obj = e.getKey();
      int off = obj.actualOffset(this::odoValue);
      int v;
      try {
        v = new Field(this, obj, off, obj.size(), List.of()).intValue();
      } catch (InvalidDataException x) {
        throw new CountChangeException(
            "record: the write would change an OCCURS DEPENDING ON count: " + obj.name()
                + " must stay " + e.getValue(), x);
      }
      if (v != e.getValue()) {
        throw new CountChangeException(
            "record: the write would change an OCCURS DEPENDING ON count: " + obj.name()
                + " must stay " + e.getValue());
      }
    }
  }

  void enableVerify() {
    verify = true;
    verifyCounts();
  }

  /**
   * Runs INITIALIZE on a reference. Without phrases, numeric items (and COMP-1, COMP-2,
   * pointers and indexes) become zero, numeric-edited items become edited zero, and
   * alphanumeric, alphabetic, alphanumeric-edited and national items become spaces. FILLER
   * items and items that redefine another are left alone, and so are the OCCURS DEPENDING
   * ON objects of a variable-length record, since the length of the record depends on them.
   * Every current occurrence of a table is initialized. A REPLACING value of the wrong kind
   * throws before any byte changes.
   *
   * @param ref the reference, or the empty string for the whole record
   * @param options the phrases
   * @throws ReferenceException for a bad reference
   * @throws ItemCategoryException for a REPLACING value of the wrong kind
   */
  public void initialize(String ref, InitOptions options) {
    Ref rf = ref.isEmpty() ? Ref.of(s.root()) : s.resolve(ref);
    init(rf, options);
  }

  void init(Ref rf, InitOptions o) {
    Moves.initialize(this, rf, o);
  }

  /**
   * Evaluates a level 88 condition name, given as a reference ({@code ACTIVE} or
   * {@code ACTIVE OF STATUS (2)}). It is true when the value of the item that owns the
   * condition equals one of its values or lies in one of its THRU ranges.
   *
   * <p>A numeric item is compared by value with numeric literals and ZERO; an item of
   * another kind is compared as bytes, in the collating sequence of the platform (ASCII or
   * the EBCDIC byte order), the shorter operand being padded with spaces. ALL and
   * figurative constants fill the whole item.
   *
   * @param ref the condition reference
   * @return whether the condition holds
   * @throws ReferenceException for a bad or ambiguous name
   * @throws InvalidDataException when the bytes of a numeric item are invalid
   */
  public boolean cond(String ref) {
    RefParser.Parts p = RefParser.split(ref);
    io.github.rustlanglatam.cobolnum.copybook.Condition c;
    try {
      c = s.root().lookupCondition(p.names().toArray(new String[0]));
    } catch (io.github.rustlanglatam.cobolnum.copybook.NotFoundException
        | io.github.rustlanglatam.cobolnum.copybook.AmbiguousException e) {
      throw new ReferenceException("record: bad reference: " + e.getMessage(), e);
    }
    return get(new Ref(c.parent(), p.subs())).matches(c);
  }

  /**
   * Decodes every item of the record into a {@link Tree}, over a private copy of the bytes.
   * It makes one node, with its decoded values, for every occurrence of every item, so its
   * memory is proportional to the number of occurrences (see {@link Tree}). For large tables
   * use {@link #validate}, which streams, or read fields by reference. Where a group is
   * redefined, the tree holds the original item unless {@code views} names another member of
   * the set. A field whose bytes are invalid does not fail the tree: its node has an error.
   *
   * @param views the REDEFINES members to show instead of the original
   * @return the tree
   */
  public Tree tree(String... views) {
    return Tree.build(this, List.of(views));
  }

  /**
   * Decodes every field and returns one {@link FieldError} for each invalid one, instead of
   * failing the record: an invalid packed or zoned sign or digit, binary data outside the
   * picture under TRUNC(STD), a malformed floating value, an edited field that does not
   * de-edit. The sign policy of the configuration decides which signs are valid. Items of
   * REDEFINES members that {@code views} does not choose are not checked, because their bytes
   * belong to another layout.
   *
   * @param views the REDEFINES members to check, as in {@link #tree}
   * @return the invalid fields, in storage order
   */
  public List<FieldError> validate(String... views) {
    Set<Item> act = s.activeSet(List.of(views));
    List<FieldError> out = new ArrayList<>();
    validate(s.root(), List.of(), act, out);
    return out;
  }

  /** Calls fn for each current occurrence of a table item, or once for an item that is not a table. */
  void occurrences(Item it, List<Integer> subs, Consumer<List<Integer>> fn) {
    if (it.occurs().isEmpty()) {
      fn.accept(subs);
      return;
    }
    int count = occurrences(it);
    for (int k = 1; k <= count; k++) {
      List<Integer> next = new ArrayList<>(subs);
      next.add(k);
      fn.accept(next);
    }
  }

  /** Walks the items of a view without building nodes, so memory does not grow with occurrences. */
  private void validate(Item it, List<Integer> subs, Set<Item> sel, List<FieldError> out) {
    if (it.kind() == io.github.rustlanglatam.cobolnum.copybook.Kind.GROUP) {
      for (Item c : it.children()) {
        if (s.isActive(c, sel)) {
          occurrences(c, subs, cs -> validate(c, cs, sel, out));
        }
      }
      return;
    }
    Field f = get(new Ref(it, subs));
    RuntimeException err = f.check();
    if (err != null) {
      out.add(new FieldError(f.path(), it, List.copyOf(subs), err));
    }
  }
}
