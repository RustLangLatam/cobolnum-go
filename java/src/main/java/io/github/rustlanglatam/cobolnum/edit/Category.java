package io.github.rustlanglatam.cobolnum.edit;

/** The class of a PICTURE. {@link #toString()} gives the lower-case name ("numeric-edited"). */
public enum Category {
  /** PIC A(n). */
  ALPHABETIC("alphabetic"),
  /** A picture of X, A and 9 that is neither all A nor all 9. */
  ALPHANUMERIC("alphanumeric"),
  /** An alphanumeric picture with B, 0 or / insertion. */
  ALPHANUMERIC_EDITED("alphanumeric-edited"),
  /** PIC [S]9(n)[V9(m)] with optional P scaling. */
  NUMERIC("numeric"),
  /**
   * A picture with at least one editing symbol (Z * + - CR DB, a currency symbol, a
   * point, B 0 / or a comma).
   */
  NUMERIC_EDITED("numeric-edited");

  private final String label;

  Category(String label) {
    this.label = label;
  }

  @Override
  public String toString() {
    return label;
  }
}
