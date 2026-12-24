package io.github.rustlanglatam.cobolnum.edit;

/** The role of one character position of a picture. */
enum Kind {
  NINE,
  Z,
  STAR,
  /** First symbol of a floating string: never holds a digit. */
  FLOAT_LEAD,
  /** Other symbols of a floating string: digit positions. */
  FLOAT,
  /** Simple insertion: B 0 / and the grouping separator. */
  INS,
  /** The decimal point character. */
  POINT,
  /** A fixed currency string. */
  CUR,
  /** A fixed leading + or -. */
  SIGN_LEAD,
  /** A fixed trailing + or -. */
  SIGN_TRAIL,
  CR,
  DB,
  /** X, A or 9 of an alphanumeric picture. */
  TEXT
}
