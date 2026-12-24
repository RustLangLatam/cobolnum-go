package io.github.rustlanglatam.cobolnum.edit;

import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.Pic;
import io.github.rustlanglatam.cobolnum.Rounding;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

/**
 * A parsed PICTURE string with the clauses that affect it. Build one with
 * {@link #parse}; its methods are the MOVE statements. A {@code Picture} is immutable
 * and safe for concurrent use.
 *
 * <pre>{@code
 * Picture pic = Picture.parse("ZZ,ZZ9.99-", EditOptions.DEFAULT);
 * pic.moveNum(Num.parse("-5.5"));        // "     5.50-"
 * pic.deedit("     5.50-");              // a Dec with the value -5.50
 * }</pre>
 */
public final class Picture {
  // The fields are written once by PictureParser, before parse() returns the picture.
  Category cat;
  EditOptions opt;
  final List<Position> pos = new ArrayList<>();
  int ip;
  int dp;
  int pscl;
  boolean sign;
  boolean star;
  String fsym = "";
  boolean fsign;
  boolean fplus;
  int fstart;
  int fend;
  boolean hasV;
  boolean floatPast;
  boolean trailSign;
  String cur;
  char point;
  Pic pic;

  Picture() {}

  /**
   * Reads a PICTURE string. Symbols are case-insensitive and may carry repetition counts
   * ({@code Z(5)}).
   *
   * @param pic the picture text
   * @param options the clauses that change how the picture reads
   * @return the parsed picture
   * @throws PictureException for an invalid picture or option set
   */
  public static Picture parse(String pic, EditOptions options) {
    return PictureParser.parse(pic, options);
  }

  /**
   * Returns the category of the picture.
   *
   * @return the category
   */
  public Category category() {
    return cat;
  }

  /**
   * Returns the number of characters of the receiver as stored: V and P take no space,
   * CR and DB take two, a currency string takes its length.
   *
   * @return the size
   */
  public int size() {
    return cat == Category.NUMERIC ? pic.digits() : pos.size();
  }

  /**
   * Returns the numeric picture that holds the value of a numeric or numeric-edited
   * picture: its digit positions, scale and whether it carries a sign.
   *
   * @return the picture, or empty for the other categories
   */
  public Optional<Pic> numericPic() {
    if (cat != Category.NUMERIC && cat != Category.NUMERIC_EDITED) {
      return Optional.empty();
    }
    return Optional.of(pic);
  }

  /**
   * MOVE of a numeric item to this receiver.
   *
   * <ul>
   *   <li>Numeric-edited: as {@link #moveNum}.
   *   <li>Alphanumeric and alphanumeric-edited: the source must be an integer item
   *       (picture scale 0). It moves as its unsigned digit string, one character per
   *       digit of its picture (PIC S9(5) holding -42 sends "00042"), left-justified,
   *       padded with spaces or truncated on the right (on the left with JUSTIFIED RIGHT).
   *   <li>Alphabetic and numeric: not allowed. A numeric receiver is filled with
   *       {@link Pic#store}.
   * </ul>
   *
   * @param d the source value
   * @return the receiver text
   * @throws InvalidSourceException when the source is invalid or scaled for an
   *     alphanumeric receiver
   * @throws ReceiverCategoryException for an alphabetic or numeric receiver
   */
  public String moveDec(Dec d) {
    if (!d.isValid()) {
      throw new InvalidSourceException("edit: invalid source value: the number carries no value");
    }
    switch (cat) {
      case NUMERIC_EDITED:
        return moveNum(d.num());
      case ALPHANUMERIC, ALPHANUMERIC_EDITED:
        if (d.pic().scale() != 0) {
          throw new InvalidSourceException(
              "edit: invalid source value: a scaled numeric item cannot be moved to an"
                  + " alphanumeric one");
        }
        return moveChars(PictureRenderer.digitsOf(d).digits());
      default:
        throw new ReceiverCategoryException(
            "edit: receiver category does not accept this source: " + cat + " receiver");
    }
  }

  /**
   * MOVE of a numeric value to a numeric-edited receiver. The value is first stored into
   * the receiver's digit positions with the MOVE rule: the decimals that do not fit are
   * truncated, never rounded, and high-order digits that do not fit are dropped without a
   * size error. A negative value whose stored digits are all zero is edited as zero.
   *
   * @param n the value
   * @return the edited text
   * @throws ReceiverCategoryException when this is not a numeric-edited picture
   * @throws InvalidSourceException for a zero-divisor or invalid number
   */
  public String moveNum(Num n) {
    if (cat != Category.NUMERIC_EDITED) {
      throw new ReceiverCategoryException(
          "edit: receiver category does not accept this source: " + cat
              + " receiver, use moveDec or moveText");
    }
    if (n.isDivideByZero() || n.isInvalid()) {
      throw new InvalidSourceException("edit: invalid source value: the number carries no value");
    }
    Dec d = pic.store(n, Rounding.TRUNCATION).value();
    if (!d.isValid()) {
      throw new InvalidSourceException("edit: invalid source value: the number carries no value");
    }
    PictureRenderer.Digits digits = PictureRenderer.digitsOf(d);
    return PictureRenderer.render(this, digits.digits(), digits.negative());
  }

  /**
   * MOVE of an alphanumeric (or alphabetic) value to this receiver.
   *
   * <ul>
   *   <li>Alphabetic and alphanumeric: left-justified, padded with spaces on the right or
   *       truncated on the right; with JUSTIFIED RIGHT, right-justified, padded or
   *       truncated on the left.
   *   <li>Alphanumeric-edited: the characters fill the X, A and 9 positions in order; B
   *       inserts a space, 0 and / insert themselves.
   *   <li>Numeric-edited: the standard treats the source as an unsigned integer, so the
   *       text must be digits only; they are then edited as {@link #moveNum}.
   *   <li>Numeric: not allowed; use {@link #toNumeric}.
   * </ul>
   *
   * @param src the source text
   * @return the receiver text
   * @throws InvalidSourceException for text that is not digits when the receiver is
   *     numeric-edited
   * @throws ReceiverCategoryException for a numeric receiver
   */
  public String moveText(String src) {
    switch (cat) {
      case ALPHABETIC, ALPHANUMERIC, ALPHANUMERIC_EDITED:
        return moveChars(src);
      case NUMERIC_EDITED:
        return moveNum(integerText(src));
      default:
        throw new ReceiverCategoryException(
            "edit: receiver category does not accept this source: " + cat
                + " receiver, use toNumeric");
    }
  }

  private String moveChars(String src) {
    if (cat != Category.ALPHANUMERIC_EDITED) {
      return fit(src, pos.size(), opt.isJustifiedRight());
    }
    char[] out = new char[pos.size()];
    int j = 0;
    for (int i = 0; i < out.length; i++) {
      Position p = pos.get(i);
      if (p.kind() == Kind.INS) {
        out[i] = p.ch();
      } else if (j < src.length()) {
        out[i] = src.charAt(j++);
      } else {
        out[i] = ' ';
      }
    }
    return new String(out);
  }

  private static String fit(String src, int size, boolean right) {
    if (src.length() >= size) {
      return right ? src.substring(src.length() - size) : src.substring(0, size);
    }
    String pad = " ".repeat(size - src.length());
    return right ? pad + src : src + pad;
  }

  /** The most digits read from an alphanumeric source; more cannot change the low-order digits kept. */
  private static final int MAX_DIGIT_TEXT = 80;

  private static Num integerText(String src) {
    if (src.isEmpty()) {
      throw new InvalidSourceException("edit: invalid source value: empty text");
    }
    for (int i = 0; i < src.length(); i++) {
      if (src.charAt(i) < '0' || src.charAt(i) > '9') {
        throw new InvalidSourceException(
            "edit: invalid source value: \"" + src + "\" is not an unsigned integer");
      }
    }
    String s = src.length() > MAX_DIGIT_TEXT ? src.substring(src.length() - MAX_DIGIT_TEXT) : src;
    return Num.parse(s);
  }

  /**
   * MOVE of an alphanumeric value to a numeric item: the text is an unsigned integer
   * whose last digit sits at the units position, so a receiver keeps the low-order
   * digits and a scaled receiver gets the integer in its integer part ("12345" into
   * {@code PIC 9(3)V99} stores 345.00). GnuCOBOL also accepts a sign, a decimal point,
   * spaces and separators here; this method does not.
   *
   * @param src digits only
   * @param pic the receiving picture
   * @return the stored value
   * @throws InvalidSourceException when the text is not digits only
   * @throws io.github.rustlanglatam.cobolnum.InvalidPictureException for an invalid picture
   */
  public static Dec toNumeric(String src, Pic pic) {
    pic.validate();
    return pic.store(integerText(src), Rounding.TRUNCATION).value();
  }

  /**
   * MOVE of a numeric-edited value to a numeric item: reads the text laid out by this
   * picture and returns the value it holds. The result's picture has the edited picture's
   * digit positions and scale, and is signed when the picture has a sign symbol; store it
   * into the real receiver with {@link Pic#store} (a MOVE truncates, it does not round).
   *
   * <p>Insertion characters, currency and the decimal point are not inspected. A digit
   * position must hold a digit, a space, an asterisk or the floating symbol; a sign
   * position must hold what the picture can produce.
   *
   * @param s the edited text, exactly {@link #size()} characters
   * @return the value
   * @throws ReceiverCategoryException when this is not a numeric-edited picture
   * @throws InvalidSourceException for any other text
   */
  public Dec deedit(String s) {
    return PictureRenderer.deedit(this, s);
  }

  @Override
  public String toString() {
    return "Picture[" + cat + ", size " + size() + "]";
  }
}
