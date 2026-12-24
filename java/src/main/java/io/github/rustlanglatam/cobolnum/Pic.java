package io.github.rustlanglatam.cobolnum;

import io.github.rustlanglatam.cobolnum.internal.Decimals;
import java.math.BigInteger;

/**
 * The numeric picture of a COBOL item: {@code PIC [S]9(digits)} with {@code scale}
 * implied decimal digits (the V position).
 *
 * <p>{@code scale} may be negative (trailing P positions: {@code PIC 9(3)PP} has
 * digits 3 and scale -2) or larger than {@code digits} (leading P positions:
 * {@code PIC VPP999} has digits 3 and scale 5). A picture is valid when
 * {@code digits} is 1 to 31 and {@code scale} is -62 to 62. An invalid picture never
 * throws from {@link #store}, {@link #zero} or {@link #parseDec}: they return an
 * invalid {@link Dec} and a size error.
 *
 * <pre>{@code
 * Pic p = Pic.parse("S9(5)V99");     // digits 7, scale 2, signed
 * StoreResult r = p.store(Num.parse("123456.789"), Rounding.TRUNCATION);
 * r.value().plain();                 // "23456.78"  (high-order digit dropped)
 * r.sizeError();                     // true
 * }</pre>
 *
 * @param digits the number of stored digit positions (P positions are not stored)
 * @param scale the number of implied decimal digits; negative for trailing P
 * @param signed whether the picture has an S
 */
public record Pic(int digits, int scale, boolean signed) {
  /** The largest PIC digit count (IBM ARITH(EXTEND)). */
  public static final int MAX_DIGITS = 31;

  private static final int MAX_PIC_SCALE = 62;
  private static final int MAX_PIC_REPEAT = 1000;

  /**
   * Checks that the runtime can honor the picture.
   *
   * @throws InvalidPictureException when digits are outside 1 to 31 or the scale is
   *     outside -62 to 62
   */
  public void validate() {
    if (digits < 1 || digits > MAX_DIGITS) {
      throw new InvalidPictureException("PIC digits " + digits + " outside 1.." + MAX_DIGITS);
    }
    if (scale < -MAX_PIC_SCALE || scale > MAX_PIC_SCALE) {
      throw new InvalidPictureException(
          "PIC scale " + scale + " outside " + -MAX_PIC_SCALE + ".." + MAX_PIC_SCALE);
    }
  }

  /**
   * Reports whether {@link #validate()} would pass.
   *
   * @return true for a picture the runtime can honor
   */
  public boolean isValid() {
    return digits >= 1
        && digits <= MAX_DIGITS
        && scale >= -MAX_PIC_SCALE
        && scale <= MAX_PIC_SCALE;
  }

  /**
   * Returns the zero value of the picture (COBOL INITIALIZE of a numeric item).
   *
   * @return zero, or {@link Dec#INVALID} when the picture is invalid
   */
  public Dec zero() {
    return isValid() ? Dec.of(this, BigInteger.ZERO, 0, 0) : Dec.INVALID;
  }

  /**
   * The COBOL store rule: round (default: truncate) to the picture's scale, then drop
   * the high-order digits that do not fit. The size-error flag is true when a
   * high-order digit was lost, when the operand carried a size error, or when
   * {@link Rounding#PROHIBITED} would have dropped digits. The returned value is what
   * COBOL stores when ON SIZE ERROR is absent (the truncated value); with ON SIZE
   * ERROR the caller keeps the old value, which {@link Dec#set} does. An unsigned
   * picture stores the absolute value.
   *
   * <p>A number that is the result of a division by zero has no value: the result is
   * the invalid {@code Dec} with the size error set.
   *
   * @param n the value to store
   * @param mode the ROUNDED mode
   * @return the stored value and the size-error condition
   */
  public StoreResult store(Num n, Rounding mode) {
    if (!isValid() || n.divZeroFlag()) {
      return new StoreResult(Dec.INVALID, true);
    }
    Decimals.Scaled s = Decimals.roundScale(n.unscaled(), n.scale(), scale, mode);
    boolean sizeErr = n.isSizeError() || (mode == Rounding.PROHIBITED && s.dropped());
    BigInteger limit = Decimals.pow10(digits);
    BigInteger scaled = s.value();
    if (scaled.abs().compareTo(limit) >= 0) {
      sizeErr = true;
      scaled = scaled.remainder(limit);
    }
    if (!signed && scaled.signum() < 0) {
      scaled = scaled.negate();
    }
    return new StoreResult(Dec.of(this, scaled, 0, 0), sizeErr);
  }

  /**
   * DIVIDE ... GIVING quotient REMAINDER r, with this picture as the quotient. The
   * quotient is truncated to the scale of this picture (never rounded, as GnuCOBOL
   * does) and {@code remainder = dividend - quotient * divisor} is computed exactly
   * with unbounded integers (no 31-digit limit).
   *
   * @param dividend the number to divide
   * @param divisor the divisor
   * @return the quotient, the remainder and the size-error condition; on a zero divisor
   *     or a quotient overflow the remainder is zero
   */
  public DivideResult divide(Num dividend, Num divisor) {
    DivideResult failed = new DivideResult(Dec.INVALID, Num.ZERO, true);
    if (!isValid()
        || divisor.signum() == 0
        || dividend.isSizeError()
        || divisor.isSizeError()) {
      return failed;
    }
    int e = scale - dividend.scale() + divisor.scale();
    if (Math.abs(e) > 2 * Decimals.MAX_SCALE_ABS) {
      return failed;
    }
    BigInteger num = dividend.unscaled();
    BigInteger den = divisor.unscaled();
    if (e >= 0) {
      num = num.multiply(Decimals.pow10(e));
    } else {
      den = den.multiply(Decimals.pow10(-e));
    }
    BigInteger qu = num.divide(den);
    StoreResult qs = store(Num.raw(qu, scale), Rounding.TRUNCATION);
    if (qs.sizeError()) {
      return new DivideResult(qs.value(), Num.ZERO, true);
    }
    // The remainder uses the signed quotient, before an unsigned receiver drops the sign.
    Num prod = Num.raw(qu.multiply(divisor.unscaled()), scale + divisor.scale());
    BigInteger[] xy = Num.align(dividend, prod);
    Num rem = Num.raw(xy[0].subtract(xy[1]), Num.maxScale(dividend, prod));
    return new DivideResult(qs.value(), rem, false);
  }

  /**
   * Parses plain text into this picture with the COBOL store rule.
   *
   * @param s plain decimal text, for example "-12.5"
   * @param mode the ROUNDED mode
   * @return the stored value and whether digits were lost
   * @throws InvalidPictureException when this picture is invalid
   * @throws FormatException when the text is not a plain decimal
   */
  public StoreResult parseDec(String s, Rounding mode) {
    validate();
    return store(Num.parse(s), mode);
  }

  /**
   * Reads a numeric picture string: an optional S, then 9, V and P characters, each
   * with an optional repeat count in parentheses ({@code S9(5)V99}, {@code 9(3)PP},
   * {@code PPP999}, {@code SVPP9}).
   *
   * <p>P positions are scaling positions and are not stored. The result holds only the
   * stored digits in {@code digits} and carries the P positions in {@code scale}:
   * {@code 9(3)PP} is digits 3 and scale -2, {@code PPP999} is digits 3 and scale 6.
   * Packed, zoned and binary images of the item contain the non-P digits only. P must
   * be a single run, either leading or trailing, and V may appear once.
   *
   * @param s the picture text, for example "S9(5)V99"
   * @return the picture
   * @throws InvalidPictureException for any other text or an unusable picture
   */
  public static Pic parse(String s) {
    String body = s;
    boolean signed = false;
    if (body.startsWith("S")) {
      signed = true;
      body = body.substring(1);
    }
    Pic p;
    try {
      p = fromChars(expand(body), signed);
    } catch (InvalidPictureException e) {
      throw new InvalidPictureException("picture \"" + s + "\": " + e.getMessage());
    }
    p.validate();
    return p;
  }

  private static String expand(String body) {
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < body.length(); i++) {
      char c = body.charAt(i);
      if (c != '9' && c != 'P' && c != 'V') {
        throw new InvalidPictureException("unsupported character '" + c + "'");
      }
      int n = 1;
      if (i + 1 < body.length() && body.charAt(i + 1) == '(') {
        int end = body.indexOf(')', i);
        if (end < 0) {
          throw new InvalidPictureException("unclosed repeat count");
        }
        String digits = body.substring(i + 2, end);
        if (digits.isEmpty()) {
          throw new InvalidPictureException("empty repeat count");
        }
        n = 0;
        for (int k = 0; k < digits.length(); k++) {
          char d = digits.charAt(k);
          if (d < '0' || d > '9') {
            throw new InvalidPictureException("bad repeat count \"" + digits + "\"");
          }
          n = n * 10 + (d - '0');
          if (n > MAX_PIC_REPEAT) {
            throw new InvalidPictureException("repeat count over " + MAX_PIC_REPEAT);
          }
        }
        i = end;
      }
      if (out.length() + n > 4 * MAX_PIC_REPEAT) {
        throw new InvalidPictureException("picture too long");
      }
      out.append(String.valueOf(c).repeat(n));
    }
    return out.toString();
  }

  private static Pic fromChars(String chars, boolean signed) {
    int nines = 0;
    int afterV = 0;
    int ps = 0;
    int vs = 0;
    int first9 = -1;
    int last9 = -1;
    int firstP = -1;
    int lastP = -1;
    int vIdx = -1;
    boolean seenV = false;
    for (int i = 0; i < chars.length(); i++) {
      switch (chars.charAt(i)) {
        case '9' -> {
          nines++;
          if (first9 < 0) {
            first9 = i;
          }
          last9 = i;
          if (seenV) {
            afterV++;
          }
        }
        case 'P' -> {
          ps++;
          if (firstP < 0) {
            firstP = i;
          }
          lastP = i;
        }
        default -> {
          vs++;
          vIdx = i;
          seenV = true;
        }
      }
    }
    if (nines == 0) {
      throw new InvalidPictureException("no 9 position");
    }
    if (vs > 1) {
      throw new InvalidPictureException("more than one V");
    }
    if (ps == 0) {
      return new Pic(nines, afterV, signed);
    }
    if (lastP < first9 && lastP - firstP + 1 == ps) {
      if (vIdx > lastP) {
        throw new InvalidPictureException("decimal point after a leading P");
      }
      return new Pic(nines, ps + nines, signed);
    }
    if (firstP > last9 && lastP - firstP + 1 == ps) {
      if (vIdx >= 0) {
        throw new InvalidPictureException("decimal point before a trailing P (GnuCOBOL rejects it)");
      }
      return new Pic(nines, -ps, signed);
    }
    throw new InvalidPictureException("the P positions must be one leading or one trailing run");
  }

  /**
   * Renders the picture in COBOL notation with the P positions of a negative scale
   * (trailing) or of a scale above the digit count (leading): {@code S9(5)V9(2)},
   * {@code 9(3)P(2)}, {@code VP(2)9(3)}. It is the inverse of {@link #parse} for valid
   * pictures.
   *
   * @return the picture text, or the empty string for an invalid picture
   */
  public String picture() {
    if (!isValid()) {
      return "";
    }
    StringBuilder b = new StringBuilder();
    if (signed) {
      b.append('S');
    }
    if (scale < 0) {
      rep(b, '9', digits);
      rep(b, 'P', -scale);
    } else if (scale > digits) {
      b.append('V');
      rep(b, 'P', scale - digits);
      rep(b, '9', digits);
    } else {
      rep(b, '9', digits - scale);
      if (scale > 0) {
        b.append('V');
        rep(b, '9', scale);
      }
    }
    return b.toString();
  }

  private static void rep(StringBuilder b, char c, int n) {
    if (n == 1) {
      b.append(c);
    } else if (n > 1) {
      b.append(c).append('(').append(n).append(')');
    }
  }

  /**
   * Returns the byte width of a binary item of this picture under a sizing rule.
   *
   * @param rule the compiler's rule
   * @return the width in bytes, or 0 when the picture is invalid or has more than 18 digits
   */
  public int binaryBytes(BinarySize rule) {
    return BinaryCodec.bytes(this, rule);
  }

  /**
   * Decodes a COMP-3 image with the lenient sign policy.
   *
   * @param b the packed bytes
   * @return the value
   * @throws FormatException when a nibble or the length is invalid
   */
  public Dec unpackPacked(byte[] b) {
    return PackedCodec.unpack(this, b, SignPolicy.LENIENT);
  }

  /**
   * Decodes a COMP-3 image under an explicit invalid-sign policy. Every digit nibble
   * must be 0 to 9. A signed picture accepts the IBM sign nibbles A, C, E, F (plus)
   * and B, D (minus) under {@link SignPolicy#LENIENT}; an unsigned picture accepts
   * only F and C.
   *
   * @param b the packed bytes, {@code digits / 2 + 1} of them
   * @param policy the sign policy
   * @return the value
   * @throws FormatException when a nibble or the length is invalid
   */
  public Dec unpackPacked(byte[] b, SignPolicy policy) {
    return PackedCodec.unpack(this, b, policy);
  }

  /**
   * Decodes a USAGE DISPLAY image with the default format: sign trailing,
   * overpunched, strict.
   *
   * @param b the bytes
   * @param charset the character set of the digits
   * @return the value
   * @throws FormatException when a byte is not valid
   */
  public Dec unpackZoned(byte[] b, ZonedCharset charset) {
    return ZonedCodec.unpack(this, b, ZonedFormat.of(charset));
  }

  /**
   * Decodes a USAGE DISPLAY image under a format.
   *
   * @param b the bytes
   * @param format the zoned format
   * @return the value
   * @throws FormatException when a byte or the length is not valid
   */
  public Dec unpackZoned(byte[] b, ZonedFormat format) {
    return ZonedCodec.unpack(this, b, format);
  }

  /**
   * Stores a number into a binary item (COMP, COMP-4, BINARY, COMP-5).
   *
   * <p>Under TRUNC(STD) the value is truncated to the picture's digits like a DISPLAY
   * item. Under TRUNC(BIN) there is no truncation to the picture; the value is limited
   * by the binary capacity only, and an out-of-range value sets the size error and
   * wraps to the width in two's complement, which is what GnuCOBOL stores without ON
   * SIZE ERROR. The result carries a widened picture. An unsigned item stores the
   * absolute value.
   *
   * @param n the value
   * @param mode the ROUNDED mode
   * @param format the binary format
   * @return the value and the size-error condition; invalid with a size error for an
   *     invalid picture, a width outside 1 to 8, more than 18 digits or a zero divisor
   */
  public StoreResult storeBinary(Num n, Rounding mode, BinaryFormat format) {
    return BinaryCodec.store(this, n, mode, format);
  }

  /**
   * Decodes a binary item. The length of {@code b} must equal the width. Under
   * TRUNC(BIN) the whole binary range is accepted and the value carries the widened
   * picture of {@link #storeBinary}. Under TRUNC(STD) a value with more digits than the
   * picture is an error (a choice of this library: GnuCOBOL reads such a field as the
   * full binary value in a MOVE and as the truncated value in DISPLAY).
   *
   * @param b the bytes
   * @param format the binary format
   * @return the value
   * @throws FormatException for a wrong length, no width, or a TRUNC(STD) overflow
   */
  public Dec unpackBinary(byte[] b, BinaryFormat format) {
    return BinaryCodec.unpack(this, b, format);
  }

  /**
   * Runs the class tests on a COMP-3 image.
   *
   * @param b the packed bytes
   * @param policy the sign policy
   * @return the class; {@link NumericClass#NOT_NUMERIC} for invalid bytes
   */
  public NumericClass classifyPacked(byte[] b, SignPolicy policy) {
    try {
      return unpackPacked(b, policy).numericClass();
    } catch (CobolNumException e) {
      return NumericClass.NOT_NUMERIC;
    }
  }

  /**
   * Runs the class tests on a USAGE DISPLAY image, including the format's policy.
   *
   * @param b the bytes
   * @param format the zoned format
   * @return the class; {@link NumericClass#NOT_NUMERIC} for invalid bytes
   */
  public NumericClass classifyZoned(byte[] b, ZonedFormat format) {
    try {
      return unpackZoned(b, format).numericClass();
    } catch (CobolNumException e) {
      return NumericClass.NOT_NUMERIC;
    }
  }
}
