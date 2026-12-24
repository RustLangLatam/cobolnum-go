package io.github.rustlanglatam.cobolnum.copybook;

/** The storage format of an elementary item. {@link #toString()} gives the COBOL name. */
public enum Usage {
  /** USAGE DISPLAY, the default: one character per digit. */
  DISPLAY("DISPLAY"),
  /** COMP, COMP-4 and BINARY. */
  BINARY("COMP"),
  /** COMP-5: native binary, never truncated to the picture. */
  COMP5("COMP-5"),
  /** COMP-3 and PACKED-DECIMAL. */
  PACKED("COMP-3"),
  /** COMP-1: single-precision floating point. */
  COMP1("COMP-1"),
  /** COMP-2: double-precision floating point. */
  COMP2("COMP-2"),
  /** POINTER and the procedure and function pointers (size only). */
  POINTER("POINTER"),
  /** INDEX (4 bytes, size only). */
  INDEX("INDEX"),
  /** NATIONAL and DISPLAY-1. */
  NATIONAL("NATIONAL");

  private final String label;

  Usage(String label) {
    this.label = label;
  }

  @Override
  public String toString() {
    return label;
  }
}
