package io.github.rustlanglatam.cobolnum;

/** Where the sign of a zoned item lives (SIGN IS LEADING or TRAILING). */
public enum SignPlace {
  /** The sign is on the last digit or byte. This is the default. */
  TRAILING,
  /** The sign is on the first digit or byte. */
  LEADING
}
