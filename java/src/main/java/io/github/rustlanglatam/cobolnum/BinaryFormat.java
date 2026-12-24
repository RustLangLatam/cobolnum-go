package io.github.rustlanglatam.cobolnum;

/**
 * Describes a COMP, COMP-4, BINARY or COMP-5 item.
 *
 * <pre>
 * COMP, COMP-4, BINARY, IBM TRUNC(STD):   BinaryFormat.DEFAULT
 * COMP, IBM TRUNC(BIN) or TRUNC(OPT):     BinaryFormat.DEFAULT.withTrunc(TruncMode.BIN)
 * COMP-5 (native binary, big-endian):     BinaryFormat.DEFAULT.withTrunc(TruncMode.BIN)
 * COMP-5 on a little-endian machine:      BinaryFormat.DEFAULT.withTrunc(TruncMode.BIN).withLittle(true)
 * </pre>
 *
 * <p>COMP-5 never truncates to the picture, so it is always {@link TruncMode#BIN}.
 * TRUNC(OPT) is modeled as {@code BIN}, a choice of this library. The default byte
 * order is big-endian, which is what COMP and BINARY use on IBM systems and under the
 * GnuCOBOL default {@code binary-byteorder}.
 *
 * <p>Instances are immutable; the {@code with} methods return modified copies.
 */
public final class BinaryFormat {
  /** Width from the picture under {@link BinarySize#SIZE_1_2_4_8}, TRUNC(STD), big-endian. */
  public static final BinaryFormat DEFAULT =
      new BinaryFormat(0, BinarySize.SIZE_1_2_4_8, TruncMode.STD, false);

  private final int size;
  private final BinarySize rule;
  private final TruncMode trunc;
  private final boolean little;

  private BinaryFormat(int size, BinarySize rule, TruncMode trunc, boolean little) {
    this.size = size;
    this.rule = rule;
    this.trunc = trunc;
    this.little = little;
  }

  /**
   * Returns the byte width, 1 to 8, or 0 when it derives from the picture.
   *
   * @return the width
   */
  public int size() {
    return size;
  }

  /**
   * Returns the rule that sizes the item from its digit count when {@link #size()} is 0.
   *
   * @return the rule
   */
  public BinarySize rule() {
    return rule;
  }

  /**
   * Returns the compiler's truncation of binary items (TRUNC, binary-truncate).
   *
   * @return the mode
   */
  public TruncMode trunc() {
    return trunc;
  }

  /**
   * Reports little-endian byte order.
   *
   * @return true for little-endian
   */
  public boolean isLittle() {
    return little;
  }

  /**
   * Returns a copy with an explicit byte width.
   *
   * @param value the width, 1 to 8; 0 derives it from the picture
   * @return the new format
   */
  public BinaryFormat withSize(int value) {
    return new BinaryFormat(value, rule, trunc, little);
  }

  /**
   * Returns a copy with another sizing rule.
   *
   * @param value the rule
   * @return the new format
   */
  public BinaryFormat withRule(BinarySize value) {
    return new BinaryFormat(size, value, trunc, little);
  }

  /**
   * Returns a copy with another truncation mode.
   *
   * @param value the mode
   * @return the new format
   */
  public BinaryFormat withTrunc(TruncMode value) {
    return new BinaryFormat(size, rule, value, little);
  }

  /**
   * Returns a copy with another byte order.
   *
   * @param value true for little-endian
   * @return the new format
   */
  public BinaryFormat withLittle(boolean value) {
    return new BinaryFormat(size, rule, trunc, value);
  }
}
