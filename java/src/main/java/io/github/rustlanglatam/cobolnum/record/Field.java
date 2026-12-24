package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.BinaryFormat;
import io.github.rustlanglatam.cobolnum.CobolNumException;
import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.NumericClass;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.SignPlace;
import io.github.rustlanglatam.cobolnum.SizeException;
import io.github.rustlanglatam.cobolnum.StoreResult;
import io.github.rustlanglatam.cobolnum.TruncMode;
import io.github.rustlanglatam.cobolnum.ZonedFormat;
import io.github.rustlanglatam.cobolnum.copybook.Condition;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import io.github.rustlanglatam.cobolnum.copybook.Kind;
import io.github.rustlanglatam.cobolnum.copybook.Usage;
import io.github.rustlanglatam.cobolnum.edit.Picture;
import java.nio.charset.StandardCharsets;
import java.util.Arrays;
import java.util.List;

/**
 * One occurrence of an item inside a {@link CobolRecord}. A field is a small view with no
 * state of its own that aliases the record bytes: its setters write into the record.
 *
 * <p><b>Thread safety.</b> A field has the thread-safety of the record it belongs to: it is
 * not thread-safe, and concurrent use of two fields of one record is safe only when no
 * thread writes.
 *
 * <pre>{@code
 * Field f = rec.field("AMOUNT OF LINE (3)");
 * Dec d = f.dec();                 // exact decimal, never a double
 * f.setNum(Num.parse("12.5"), Rounding.NEAREST_AWAY_FROM_ZERO);
 * }</pre>
 */
public final class Field {
  private final CobolRecord r;
  private final Item item;
  private final int off;
  private final int size;
  private final List<Integer> subs;

  Field(CobolRecord r, Item item, int off, int size, List<Integer> subs) {
    this.r = r;
    this.item = item;
    this.off = off;
    this.size = size;
    this.subs = subs;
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
   * Returns the byte offset of the field in the record.
   *
   * @return the offset
   */
  public int offset() {
    return off;
  }

  /**
   * Returns the length of the field in bytes.
   *
   * @return the length
   */
  public int length() {
    return size;
  }

  /**
   * Returns a copy of the bytes of the field.
   *
   * @return the bytes
   */
  public byte[] bytes() {
    return Arrays.copyOfRange(r.bytes(), off, off + size);
  }

  /**
   * Returns the dotted path of the field with its subscripts, for messages:
   * {@code ORDER.LINE(3).AMOUNT}.
   *
   * @return the path
   */
  public String path() {
    StringBuilder sb = new StringBuilder();
    int k = 0;
    List<Item> chain = new java.util.ArrayList<>();
    for (Item a = item; a != null; a = a.parent().orElse(null)) {
      chain.add(0, a);
    }
    for (Item a : chain) {
      if (sb.length() > 0) {
        sb.append('.');
      }
      sb.append(a.name().isEmpty() ? "FILLER" : a.name());
      if (a.occurs().isPresent() && k < subs.size()) {
        sb.append('(').append(subs.get(k++)).append(')');
      }
    }
    return sb.toString();
  }

  private InvalidDataException fail(Throwable cause) {
    return new InvalidDataException(
        "record: invalid data in field: " + path() + ": " + cause.getMessage(), cause);
  }

  /** Keeps a size error as a size error and makes any other decode error invalid data. */
  private RuntimeException floatError(CobolNumException e) {
    if (e instanceof SizeException se) {
      return new SizeException(path() + ": " + se.getMessage(), se.value());
    }
    return fail(e);
  }

  private ZonedFormat zonedFormat() {
    return ZonedFormat.of(r.schema().charset)
        .withSign(item.isSignLeading() ? SignPlace.LEADING : SignPlace.TRAILING)
        .withSeparate(item.isSignSeparate())
        .withPolicy(r.schema().config().policy());
  }

  private BinaryFormat binaryFormat() {
    RecordConfig c = r.schema().config();
    if (item.usage() == Usage.COMP5) {
      return BinaryFormat.DEFAULT
          .withSize(item.size())
          .withTrunc(TruncMode.BIN)
          .withLittle(c.isNativeLittle());
    }
    return BinaryFormat.DEFAULT
        .withSize(item.size())
        .withTrunc(c.trunc())
        .withLittle(c.isBinaryLittle());
  }

  private io.github.rustlanglatam.cobolnum.FloatFormat floatFormat() {
    return item.usage() == Usage.COMP1 ? r.schema().f1 : r.schema().f2;
  }

  /**
   * Decodes a numeric item (DISPLAY, COMP, COMP-5, COMP-3, or numeric-edited, which is
   * de-edited).
   *
   * @return the value
   * @throws InvalidDataException when the bytes are not a valid number of the item (the
   *     cause says why)
   * @throws ItemCategoryException when the item is not numeric
   */
  public Dec dec() {
    switch (item.kind()) {
      case NUMERIC -> {
        try {
          return switch (item.usage()) {
            case PACKED -> item.pic().orElseThrow().unpackPacked(bytes(), r.schema().config().policy());
            case BINARY, COMP5 -> item.pic().orElseThrow().unpackBinary(bytes(), binaryFormat());
            default -> item.pic().orElseThrow().unpackZoned(bytes(), zonedFormat());
          };
        } catch (CobolNumException e) {
          throw fail(e);
        }
      }
      case NUMERIC_EDITED -> {
        String text = text();
        try {
          return item.edit().orElseThrow().deedit(text);
        } catch (CobolNumException e) {
          throw fail(e);
        }
      }
      default ->
          throw new ItemCategoryException(
              "record: operation does not apply to this item: " + path() + " is " + item.kind()
                  + ", not numeric");
    }
  }

  /**
   * Decodes a numeric item, including COMP-1 and COMP-2, as an exact intermediate. A float
   * that needs more than 31 digits is a valid value, not invalid data: this method throws a
   * {@link SizeException} whose {@link SizeException#value()} holds the exact value, and
   * never an {@link InvalidDataException}. Use {@link #floatRounded} to choose the digits.
   *
   * @return the value
   * @throws SizeException for a valid float of more than 31 digits
   * @throws InvalidDataException when the bytes are not a valid value
   */
  public Num num() {
    if (item.kind() == Kind.FLOAT) {
      try {
        return floatFormat().decode(bytes());
      } catch (CobolNumException e) {
        throw floatError(e);
      }
    }
    return dec().num();
  }

  /**
   * Decodes a COMP-1 or COMP-2 item rounded to {@code scale} decimals.
   *
   * @param scale the number of decimals to keep
   * @param mode the rounding mode
   * @return the value
   * @throws ItemCategoryException when the item is not COMP-1 or COMP-2
   * @throws InvalidDataException when the bytes are not a valid value
   */
  public Num floatRounded(int scale, Rounding mode) {
    if (item.kind() != Kind.FLOAT) {
      throw new ItemCategoryException(
          "record: operation does not apply to this item: " + path() + " is not COMP-1 or COMP-2");
    }
    try {
      return floatFormat().decodeRounded(bytes(), scale, mode);
    } catch (CobolNumException e) {
      throw floatError(e);
    }
  }

  /** Reads a non-negative integer item (an ODO object). */
  int intValue() {
    Dec d = dec();
    try {
      int n = Integer.parseInt(d.plain());
      if (n >= 0) {
        return n;
      }
    } catch (NumberFormatException e) {
      // falls through to the error below
    }
    throw fail(new NumberFormatException("value " + d.plain() + " is not a count"));
  }

  /**
   * Decodes the field as characters: through the EBCDIC code page of the configuration, or
   * as ISO 8859-1 for ASCII. National items decode as UTF-16 big-endian. It applies to
   * groups and to items with USAGE DISPLAY or NATIONAL.
   *
   * @return the text
   * @throws ItemCategoryException for a float, pointer, index or binary or packed item
   */
  public String text() {
    switch (item.kind()) {
      case NATIONAL -> {
        return new String(bytes(), StandardCharsets.UTF_16BE);
      }
      case FLOAT, POINTER, INDEX -> throw noText();
      case NUMERIC -> {
        if (item.usage() != Usage.DISPLAY) {
          throw noText();
        }
      }
      default -> { }
    }
    return r.schema().decodeText(bytes());
  }

  private ItemCategoryException noText() {
    return new ItemCategoryException(
        "record: operation does not apply to this item: " + path() + " has no text");
  }

  /**
   * Runs the class tests (IS NUMERIC, POSITIVE, NEGATIVE, ZERO) on a numeric item under the
   * sign policy of the configuration. Other items are {@link NumericClass#NOT_NUMERIC}.
   *
   * @return the class
   */
  public NumericClass numericClass() {
    RecordConfig cfg = r.schema().config();
    if (item.kind() != Kind.NUMERIC) {
      if (item.kind() == Kind.FLOAT || item.kind() == Kind.NUMERIC_EDITED) {
        try {
          return classOf(num());
        } catch (CobolNumException e) {
          return NumericClass.NOT_NUMERIC;
        }
      }
      return NumericClass.NOT_NUMERIC;
    }
    if (item.usage() == Usage.PACKED) {
      return item.pic().orElseThrow().classifyPacked(bytes(), cfg.policy());
    }
    if (item.usage() == Usage.DISPLAY) {
      return item.pic().orElseThrow().classifyZoned(bytes(), zonedFormat());
    }
    try {
      return classOf(dec().num());
    } catch (CobolNumException e) {
      return NumericClass.NOT_NUMERIC;
    }
  }

  private static NumericClass classOf(Num n) {
    return switch (n.signum()) {
      case 1 -> NumericClass.POSITIVE;
      case -1 -> NumericClass.NEGATIVE;
      default -> NumericClass.ZERO;
    };
  }

  /**
   * Decodes a numeric, edited or floating field and returns its invalid data error, or null.
   * A float that only needs more than 31 digits is valid.
   */
  RuntimeException check() {
    try {
      switch (item.kind()) {
        case NUMERIC, NUMERIC_EDITED -> dec();
        case FLOAT -> num();
        default -> { }
      }
    } catch (SizeException e) {
      return null;
    } catch (InvalidDataException e) {
      return e;
    }
    return null;
  }

  /**
   * Stores bytes in the field. A record with OCCURS DEPENDING ON refuses a write that
   * changes a count, because the length of the record depends on it.
   */
  void write(byte[] b) {
    if (b.length != size) {
      throw new RecordLengthException(
          "record: wrong record length: " + path() + " is " + size + " bytes, got " + b.length);
    }
    byte[] rec = r.bytes();
    if (!r.hasOdo() || !r.verifies()) {
      System.arraycopy(b, 0, rec, off, size);
      return;
    }
    byte[] old = Arrays.copyOfRange(rec, off, off + size);
    System.arraycopy(b, 0, rec, off, size);
    try {
      r.verifyCounts();
    } catch (RuntimeException e) {
      System.arraycopy(old, 0, rec, off, size);
      throw e;
    }
  }

  void writeCount(int v) {
    setNum(Num.of(v), Rounding.TRUNCATION);
  }

  /**
   * Stores a number into a numeric item with the COBOL store rule: decimals are rounded or
   * truncated to the picture, and high-order digits that do not fit are dropped, which the
   * return value reports. The value is stored either way, as a statement without ON SIZE
   * ERROR does. Numeric-edited items get the edited text.
   *
   * @param n the value
   * @param mode the ROUNDED mode
   * @return true when high-order digits were dropped (a size error)
   * @throws SizeException when the value has no stored form (for example a zero divisor)
   * @throws ItemCategoryException when the item is not numeric
   */
  public boolean setNum(Num n, Rounding mode) {
    boolean sizeErr = false;
    byte[] b;
    switch (item.kind()) {
      case NUMERIC -> {
        if (item.usage() == Usage.BINARY || item.usage() == Usage.COMP5) {
          StoreResult sr = item.pic().orElseThrow().storeBinary(n, mode, binaryFormat());
          sizeErr = sr.sizeError();
          if (!sr.value().isValid()) {
            throw new SizeException(
                "size error: " + path() + ": the value has no binary form");
          }
          b = sr.value().binary(binaryFormat());
        } else {
          StoreResult sr = item.pic().orElseThrow().store(n, mode);
          sizeErr = sr.sizeError();
          Dec d = sr.value();
          if (!d.isValid()) {
            throw new SizeException("size error: " + path() + ": the value has no result");
          }
          b = item.usage() == Usage.PACKED ? d.packed() : d.zoned(zonedFormat());
        }
      }
      case FLOAT -> {
        try {
          b = floatFormat().encode(n, mode);
        } catch (CobolNumException e) {
          throw new SizeException("size error: " + path() + ": " + e.getMessage());
        }
      }
      case NUMERIC_EDITED -> b = r.schema().encodeText(item.edit().orElseThrow().moveNum(n));
      default ->
          throw new ItemCategoryException(
              "record: operation does not apply to this item: " + path() + " is " + item.kind()
                  + ", not numeric");
    }
    write(b);
    return sizeErr;
  }

  /** The rounding of a MOVE or a text store: truncation for decimal items, nearest-even for floats. */
  Rounding moveMode() {
    return item.kind() == Kind.FLOAT ? Rounding.NEAREST_EVEN : Rounding.TRUNCATION;
  }

  /**
   * Stores plain decimal text ({@code -12.5}) into a numeric item with truncation, or text
   * into any other item like {@link #setText}.
   *
   * @param s the text
   * @throws io.github.rustlanglatam.cobolnum.FormatException for text that is not a number
   */
  public void setString(String s) {
    switch (item.kind()) {
      case NUMERIC, NUMERIC_EDITED, FLOAT -> setNum(Num.parse(s), moveMode());
      default -> setText(s);
    }
  }

  /**
   * Stores raw bytes.
   *
   * @param b the bytes, exactly {@link #length()} of them
   * @throws RecordLengthException when the length differs
   */
  public void setBytes(byte[] b) {
    write(b);
  }

  /**
   * MOVE of an alphanumeric value to the item.
   *
   * <ul>
   *   <li>Alphanumeric, alphabetic, group: encoded, left-justified and padded with spaces or
   *       truncated on the right (JUSTIFIED RIGHT: right-justified).
   *   <li>Alphanumeric-edited and numeric-edited: {@link Picture#moveText}.
   *   <li>Numeric: {@link Picture#toNumeric} (the text is an unsigned integer).
   *   <li>National: UTF-16 big-endian, padded with spaces.
   * </ul>
   *
   * @param s the text
   * @throws ItemCategoryException for a float, pointer or index
   */
  public void setText(String s) {
    switch (item.kind()) {
      case ALPHANUMERIC_EDITED, NUMERIC_EDITED -> {
        write(r.schema().encodeText(item.edit().orElseThrow().moveText(s)));
        return;
      }
      case NUMERIC -> {
        Dec d = Picture.toNumeric(s, item.pic().orElseThrow());
        setNum(d.num(), Rounding.TRUNCATION);
        return;
      }
      case FLOAT, POINTER, INDEX ->
          throw new ItemCategoryException(
              "record: operation does not apply to this item: " + path() + " cannot take text");
      case NATIONAL -> {
        write(Bytes.fit(s.getBytes(StandardCharsets.UTF_16BE), size, false, Schema.NATIONAL_SPACE));
        return;
      }
      default -> { }
    }
    write(
        Bytes.fit(
            r.schema().encodeText(s), size, item.isJustifiedRight(), new byte[] {r.schema().space}));
  }

  /**
   * MOVE from another field, with the rules of the categories. If either item is a group,
   * the bytes are copied left-justified, padded with spaces or truncated on the right, and
   * nothing is converted. Otherwise numeric to numeric stores with truncation (no rounding,
   * no size error), numeric to numeric-edited is edited by the {@code edit} package, an
   * integer to an alphanumeric item moves its digits, alphanumeric to numeric reads an
   * unsigned integer, and alphanumeric to alphanumeric moves the bytes (JUSTIFIED RIGHT
   * honored).
   *
   * @param src the source field
   * @throws ItemCategoryException for a move the standard forbids; nothing changes
   */
  public void move(Field src) {
    Moves.move(this, src);
  }

  /**
   * Evaluates a condition against the field that owns it.
   *
   * @param c the level 88 condition
   * @return whether the field equals one of its values or lies in one of its ranges
   * @throws ItemCategoryException when a literal does not suit the kind of the item
   * @throws InvalidDataException when the bytes of a numeric item are invalid
   */
  public boolean matches(Condition c) {
    return Conditions.matches(this, c);
  }

  CobolRecord record() {
    return r;
  }

  @Override
  public String toString() {
    return "Field[" + path() + ", offset " + off + ", length " + size + "]";
  }
}
