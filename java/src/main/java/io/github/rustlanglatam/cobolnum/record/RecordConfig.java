package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.SignPolicy;
import io.github.rustlanglatam.cobolnum.TruncMode;
import io.github.rustlanglatam.cobolnum.ebcdic.CodePage;
import java.util.Optional;

/**
 * States how the platform stores each USAGE: ASCII or EBCDIC text, byte order, floating
 * point format, the TRUNC option and the invalid-sign policy. Instances are immutable; the
 * {@code with} methods return modified copies.
 *
 * <p>{@link #DEFAULT} is GnuCOBOL on x86-64 minus its little-endian COMP-5: ASCII text,
 * big-endian COMP, TRUNC(STD), little-endian IEEE floats. Use {@link #GNU_COBOL} or
 * {@link #ibm(int)} for the usual platforms.
 *
 * <pre>{@code
 * RecordConfig z = RecordConfig.ibm(1140);   // z/OS, euro EBCDIC
 * RecordConfig g = RecordConfig.GNU_COBOL;   // GnuCOBOL 3.1.2 on x86-64
 * }</pre>
 */
public final class RecordConfig {
  /** All defaults: ASCII, big-endian COMP and COMP-5, TRUNC(STD), little-endian IEEE floats. */
  public static final RecordConfig DEFAULT =
      new RecordConfig(false, null, TruncMode.STD, false, false, FloatKind.IEEE, SignPolicy.LENIENT);

  /**
   * GnuCOBOL 3.1.2 on x86-64 with default options: ASCII, big-endian COMP, little-endian
   * COMP-5 and IEEE floats.
   */
  public static final RecordConfig GNU_COBOL = DEFAULT.withNativeLittle(true);

  private final boolean ebcdic;
  private final CodePage codePage;
  private final TruncMode trunc;
  private final boolean binaryLittle;
  private final boolean nativeLittle;
  private final FloatKind floatKind;
  private final SignPolicy policy;

  private RecordConfig(
      boolean ebcdic,
      CodePage codePage,
      TruncMode trunc,
      boolean binaryLittle,
      boolean nativeLittle,
      FloatKind floatKind,
      SignPolicy policy) {
    this.ebcdic = ebcdic;
    this.codePage = codePage;
    this.trunc = trunc;
    this.binaryLittle = binaryLittle;
    this.nativeLittle = nativeLittle;
    this.floatKind = floatKind;
    this.policy = policy;
  }

  /**
   * Returns the configuration of IBM Enterprise COBOL on z/OS with the given EBCDIC CCSID:
   * EBCDIC text and DISPLAY digits, big-endian binary items, hexadecimal floating point and
   * TRUNC(STD). To use a page you already hold, call {@link #withCodePage}.
   *
   * @param ccsid the CCSID of the text, for example 37 or 1140
   * @return the configuration
   * @throws IllegalArgumentException when the {@code ebcdic} package has no page for the CCSID
   */
  public static RecordConfig ibm(int ccsid) {
    CodePage cp =
        CodePage.lookup(ccsid)
            .orElseThrow(() -> new IllegalArgumentException("record: unknown EBCDIC CCSID " + ccsid));
    return DEFAULT.withEbcdic(true).withCodePage(cp).withFloat(FloatKind.HFP);
  }

  /**
   * Reports EBCDIC for USAGE DISPLAY digits and PIC X text.
   *
   * @return true for EBCDIC
   */
  public boolean isEbcdic() {
    return ebcdic;
  }

  /**
   * Returns the code page of text, used when {@link #isEbcdic()} is true.
   *
   * @return the page, or empty for CCSID 37
   */
  public Optional<CodePage> codePage() {
    return Optional.ofNullable(codePage);
  }

  /**
   * Returns the compiler's TRUNC option for COMP and BINARY items.
   *
   * @return the option
   */
  public TruncMode trunc() {
    return trunc;
  }

  /**
   * Reports whether COMP, COMP-4 and BINARY are little-endian.
   *
   * @return true for little-endian
   */
  public boolean isBinaryLittle() {
    return binaryLittle;
  }

  /**
   * Reports whether COMP-5 is little-endian.
   *
   * @return true for little-endian
   */
  public boolean isNativeLittle() {
    return nativeLittle;
  }

  /**
   * Returns the COMP-1 and COMP-2 format.
   *
   * @return the format
   */
  public FloatKind floatKind() {
    return floatKind;
  }

  /**
   * Returns the invalid-sign policy of decoding, validation and class tests.
   *
   * @return the policy
   */
  public SignPolicy policy() {
    return policy;
  }

  /**
   * Returns a copy with EBCDIC text on or off.
   *
   * @param value true for EBCDIC
   * @return the new configuration
   */
  public RecordConfig withEbcdic(boolean value) {
    return new RecordConfig(value, codePage, trunc, binaryLittle, nativeLittle, floatKind, policy);
  }

  /**
   * Returns a copy with another text code page.
   *
   * @param value the page, null for CCSID 37
   * @return the new configuration
   */
  public RecordConfig withCodePage(CodePage value) {
    return new RecordConfig(ebcdic, value, trunc, binaryLittle, nativeLittle, floatKind, policy);
  }

  /**
   * Returns a copy with another TRUNC option.
   *
   * @param value the option
   * @return the new configuration
   */
  public RecordConfig withTrunc(TruncMode value) {
    return new RecordConfig(ebcdic, codePage, value, binaryLittle, nativeLittle, floatKind, policy);
  }

  /**
   * Returns a copy with COMP byte order set.
   *
   * @param value true for little-endian COMP, COMP-4 and BINARY
   * @return the new configuration
   */
  public RecordConfig withBinaryLittle(boolean value) {
    return new RecordConfig(ebcdic, codePage, trunc, value, nativeLittle, floatKind, policy);
  }

  /**
   * Returns a copy with COMP-5 byte order set.
   *
   * @param value true for little-endian COMP-5
   * @return the new configuration
   */
  public RecordConfig withNativeLittle(boolean value) {
    return new RecordConfig(ebcdic, codePage, trunc, binaryLittle, value, floatKind, policy);
  }

  /**
   * Returns a copy with another floating point format.
   *
   * @param value the format
   * @return the new configuration
   */
  public RecordConfig withFloat(FloatKind value) {
    return new RecordConfig(ebcdic, codePage, trunc, binaryLittle, nativeLittle, value, policy);
  }

  /**
   * Returns a copy with another invalid-sign policy.
   *
   * @param value the policy
   * @return the new configuration
   */
  public RecordConfig withPolicy(SignPolicy value) {
    return new RecordConfig(ebcdic, codePage, trunc, binaryLittle, nativeLittle, floatKind, value);
  }
}
