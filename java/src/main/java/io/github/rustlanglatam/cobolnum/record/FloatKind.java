package io.github.rustlanglatam.cobolnum.record;

/** Selects the COMP-1 and COMP-2 byte format. */
public enum FloatKind {
  /** Little-endian IEEE 754, what GnuCOBOL writes on x86. */
  IEEE,
  /** Big-endian IEEE 754. */
  IEEE_BIG,
  /** IBM hexadecimal floating point (z/OS, IBM i). */
  HFP
}
