package io.github.rustlanglatam.cobolnum;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.util.Objects;

/**
 * A value of a {@link Pic}: the contents of a COBOL numeric item.
 *
 * <p>Invariant: {@code |unscaled| < 10^digits}, and the value is non-negative when
 * the picture is unsigned. The sentinel {@link #INVALID} is not a value of any
 * picture; it is what a refused store returns. A COMP item stored under TRUNC(BIN)
 * carries the widened picture of its binary capacity, so the invariant holds there
 * too; {@link #pic()} then returns the widened picture.
 *
 * <p>A {@code Dec} is immutable. Use {@link Pic#store} or {@link #set} to produce new
 * values.
 *
 * <pre>{@code
 * Dec amount = Pic.parse("S9(5)V99").parseDec("-123.45", Rounding.TRUNCATION).value();
 * byte[] comp3 = amount.packed();      // 00 12 34 5D
 * amount.plain();                      // "-123.45"
 * }</pre>
 */
public final class Dec implements Comparable<Dec> {
  /** The invalid value: no picture, no digits. */
  public static final Dec INVALID = new Dec(new Pic(0, 0, false), null, 0, 0);

  private final Pic pic;
  private final BigInteger u;
  private final int bin;
  private final int declared;

  private Dec(Pic pic, BigInteger u, int bin, int declared) {
    this.pic = pic;
    this.u = u;
    this.bin = bin;
    this.declared = declared;
  }

  /**
   * Builds a value inside the package.
   *
   * @param pic the picture
   * @param u the unscaled value
   * @param bin the byte width of the binary item that produced it, or 0
   * @param declared the declared digit count when TRUNC(BIN) widened the picture, or 0
   */
  static Dec of(Pic pic, BigInteger u, int bin, int declared) {
    return new Dec(pic, u, bin, declared);
  }

  BigInteger unscaled() {
    return u == null ? BigInteger.ZERO : u;
  }

  int bin() {
    return bin;
  }

  int declared() {
    return declared;
  }

  /**
   * Reports whether the value was produced for a valid picture.
   *
   * @return false for {@link #INVALID}
   */
  public boolean isValid() {
    return u != null;
  }

  /**
   * Returns the picture, widened under TRUNC(BIN) for a binary item.
   *
   * @return the picture
   */
  public Pic pic() {
    return pic;
  }

  /**
   * Returns the value as an exact intermediate. An invalid {@code Dec} has no value:
   * its {@code Num} is invalid, never a clean zero, so the failure travels into
   * whatever expression uses it.
   *
   * @return the exact value
   */
  public Num num() {
    if (u == null) {
      return Num.failed(true, true, true);
    }
    return Num.placed(u, pic.scale(), Math.max(0, pic.digits() - pic.scale()));
  }

  /**
   * Compares by numeric value. An invalid {@code Dec} is less than every valid one and
   * two invalid ones are equal, so the order is total and sorting a list that holds
   * invalid values is well defined. This order is not consistent with {@link #equals}.
   *
   * @param o the other value
   * @return -1, 0 or 1
   */
  @Override
  public int compareTo(Dec o) {
    if (!isValid() && !o.isValid()) {
      return 0;
    }
    if (!isValid()) {
      return -1;
    }
    if (!o.isValid()) {
      return 1;
    }
    return num().compareTo(o.num());
  }

  /**
   * Assigns a number to this item's picture (COMPUTE or MOVE with the ON SIZE ERROR
   * phrase present or absent). A zero-divisor result never stores: the receiver is
   * returned unchanged and the size-error condition is reported either way. Other size
   * errors follow COBOL: with {@code onSizeError} (the phrase is present) the receiver
   * is unchanged; without it the truncated value is stored.
   *
   * @param n the value to assign
   * @param mode the ROUNDED mode
   * @param onSizeError whether the statement has an ON SIZE ERROR phrase
   * @return the new value of the receiver and the size-error condition
   */
  public StoreResult set(Num n, Rounding mode, boolean onSizeError) {
    if (n.divZeroFlag()) {
      return new StoreResult(this, true);
    }
    StoreResult r = pic.store(n, mode);
    if (r.sizeError() && onSizeError) {
      return new StoreResult(this, true);
    }
    return r;
  }

  /**
   * Like {@link #set} for a binary item. It stores into the receiver's declared
   * picture and keeps the width the receiver was stored with (unless the format gives
   * one), so under TRUNC(STD) a receiver that TRUNC(BIN) widened is still truncated to
   * its declared digits.
   *
   * @param n the value to assign
   * @param mode the ROUNDED mode
   * @param format the binary format
   * @param onSizeError whether the statement has an ON SIZE ERROR phrase
   * @return the new value of the receiver and the size-error condition
   */
  public StoreResult setBinary(Num n, Rounding mode, BinaryFormat format, boolean onSizeError) {
    if (n.divZeroFlag()) {
      return new StoreResult(this, true);
    }
    BinaryFormat f = format;
    if (f.size() == 0 && bin != 0) {
      f = f.withSize(bin);
    }
    Pic p = pic;
    if (declared != 0) {
      p = new Pic(declared, pic.scale(), pic.signed());
    }
    StoreResult r = p.storeBinary(n, mode, f);
    if (r.sizeError() && onSizeError) {
      return new StoreResult(this, true);
    }
    return r;
  }

  /**
   * Renders the value as plain decimal text with exactly {@code scale} fraction digits,
   * the stable wire form of a value ("-12.30"). Trailing P positions are written as
   * zeros.
   *
   * @return the text; "0" for an invalid value
   */
  public String plain() {
    String s = unscaled().abs().toString();
    int scale = pic.scale();
    if (scale > 0) {
      if (s.length() <= scale) {
        s = "0".repeat(scale - s.length() + 1) + s;
      }
      s = s.substring(0, s.length() - scale) + "." + s.substring(s.length() - scale);
    } else if (scale < 0 && unscaled().signum() != 0) {
      s = s + "0".repeat(-scale);
    }
    return unscaled().signum() < 0 ? "-" + s : s;
  }

  /**
   * Converts to a {@link BigDecimal} of the same value.
   *
   * @return the value; zero for an invalid {@code Dec}
   */
  public BigDecimal toBigDecimal() {
    return new BigDecimal(unscaled(), pic.scale());
  }

  /** Returns |value| left-padded with zeros to the picture's digits, or "" when invalid. */
  String digitString() {
    if (u == null || pic.digits() < 1) {
      return "";
    }
    String s = u.abs().toString();
    return s.length() > pic.digits() ? s : "0".repeat(pic.digits() - s.length()) + s;
  }

  boolean isNegative() {
    return pic.signed() && unscaled().signum() < 0;
  }

  /**
   * Classifies the value for the class tests.
   *
   * @return ZERO, POSITIVE or NEGATIVE
   */
  public NumericClass numericClass() {
    return switch (unscaled().signum()) {
      case 1 -> NumericClass.POSITIVE;
      case -1 -> NumericClass.NEGATIVE;
      default -> NumericClass.ZERO;
    };
  }

  /**
   * Encodes the value as COMP-3: {@code digits / 2 + 1} bytes, two digits per byte,
   * the last nibble is the sign (C plus, D minus, F unsigned); an even digit count gets
   * a leading zero nibble.
   *
   * @return the packed image
   * @throws FormatException for an invalid value
   */
  public byte[] packed() {
    return PackedCodec.pack(this);
  }

  /**
   * Encodes the value as USAGE DISPLAY with the default format: sign trailing,
   * overpunched.
   *
   * @param charset the character set
   * @return the image
   * @throws FormatException for an invalid value
   */
  public byte[] zoned(ZonedCharset charset) {
    return ZonedCodec.pack(this, ZonedFormat.of(charset));
  }

  /**
   * Encodes the value as USAGE DISPLAY under a format: one byte per digit, plus one
   * sign byte when the format has a separate sign and the picture is signed.
   *
   * @param format the format
   * @return the image
   * @throws FormatException for an invalid value
   */
  public byte[] zoned(ZonedFormat format) {
    return ZonedCodec.pack(this, format);
  }

  /**
   * Encodes the value as a binary item: two's complement for a signed picture,
   * unsigned otherwise, big-endian unless the format says otherwise. The width is the
   * format's size, or the width the value was stored with, or the width the picture
   * gives under the format's rule.
   *
   * @param format the binary format
   * @return the bytes
   * @throws FormatException for an invalid value or when no width can be derived
   * @throws SizeException when the value does not fit the width
   */
  public byte[] binary(BinaryFormat format) {
    return BinaryCodec.pack(this, format);
  }

  /**
   * Compares picture and value.
   *
   * @param o the other object
   * @return true for a {@code Dec} with the same picture and the same value
   */
  @Override
  public boolean equals(Object o) {
    if (this == o) {
      return true;
    }
    return o instanceof Dec d
        && pic.equals(d.pic)
        && Objects.equals(u, d.u)
        && bin == d.bin
        && declared == d.declared;
  }

  @Override
  public int hashCode() {
    return Objects.hash(pic, u, bin, declared);
  }

  /**
   * Renders the plain text of the value, or "invalid".
   *
   * @return the text
   */
  @Override
  public String toString() {
    return isValid() ? plain() : "invalid";
  }
}
