package io.github.rustlanglatam.cobolnum.copybook;

/** The class of an item. {@link #toString()} gives the lower-case name ("numeric-edited"). */
public enum Kind {
  /** Has subordinate items. It is handled as alphanumeric. */
  GROUP("group"),
  /** PIC A(n). */
  ALPHABETIC("alphabetic"),
  /** PIC X(n) and mixed X, A and 9 pictures. */
  ALPHANUMERIC("alphanumeric"),
  /** Alphanumeric with B, 0 or / insertion. */
  ALPHANUMERIC_EDITED("alphanumeric-edited"),
  /** PIC [S]9..V9 in any numeric usage. */
  NUMERIC("numeric"),
  /** A numeric picture with editing symbols. */
  NUMERIC_EDITED("numeric-edited"),
  /** PIC N: two bytes per character, UTF-16 big-endian. */
  NATIONAL("national"),
  /** COMP-1 or COMP-2. */
  FLOAT("float"),
  /** USAGE POINTER (size only). */
  POINTER("pointer"),
  /** USAGE INDEX (size only). */
  INDEX("index"),
  /** A level 66 item that spans several items. */
  RENAMES("renames");

  private final String label;

  Kind(String label) {
    this.label = label;
  }

  @Override
  public String toString() {
    return label;
  }
}
