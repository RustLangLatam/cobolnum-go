package io.github.rustlanglatam.cobolnum;

/** The compiler option TRUNC for COMP and BINARY items. */
public enum TruncMode {
  /** Truncates to the PIC digit count like a DISPLAY item (IBM TRUNC(STD)). */
  STD,
  /**
   * Lets the value use the full binary capacity of the storage size (IBM TRUNC(BIN)).
   * TRUNC(OPT) is undefined above the PIC, so it is modeled the same way.
   */
  BIN
}
