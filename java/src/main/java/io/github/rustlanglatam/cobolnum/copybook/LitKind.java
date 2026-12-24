package io.github.rustlanglatam.cobolnum.copybook;

/** The kind of a {@link Literal}. */
public enum LitKind {
  /** A numeric literal. */
  NUMBER,
  /** A quoted string literal. */
  STRING,
  /** A hexadecimal literal, {@code X"C1C2"}: the text holds the decoded bytes, untranslated. */
  HEX,
  /** ZERO, SPACE, HIGH-VALUE, LOW-VALUE, QUOTE or NULL. */
  FIGURATIVE
}
