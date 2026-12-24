package io.github.rustlanglatam.cobolnum.copybook;

/**
 * The hard limits of the parser. Every one stops with a {@link CopybookSyntaxException};
 * none can be raised by the input. They bound memory and time for hostile text.
 */
public final class Limits {
  /** The largest source accepted, in characters (8 MiB). */
  public static final int MAX_SOURCE = 8 << 20;

  /**
   * The largest number of tokens in one source or REPLACING operation. It bounds memory:
   * a hostile 8 MiB source of one-character words costs about 100 MB, not 1 GB.
   */
  public static final int MAX_TOKENS = 1 << 20;

  /** The longest token (a word or a literal), in characters. */
  public static final int MAX_TOKEN_LEN = 4096;

  /** The largest number of entries (data items, 66 and 88 entries together) in one copybook. */
  public static final int MAX_ITEMS = 50000;

  /**
   * The deepest group nesting. Level numbers stop at 49, so only a hostile copybook
   * reaches it.
   */
  public static final int MAX_DEPTH = 49;

  /** The largest OCCURS count of one entry. */
  public static final int MAX_OCCURS = 1 << 20;

  /** The largest product of the maximum counts of an entry and all the tables that contain it. */
  public static final int MAX_OCCURS_PRODUCT = 1 << 20;

  /** The largest size, in bytes, of a record at its maximum length (16 MiB). */
  public static final int MAX_RECORD_SIZE = 16 << 20;

  /** The largest number of values or ranges in one VALUE clause. */
  public static final int MAX_VALUES = 4096;

  /** The largest number of pairs {@link Copybooks#applyReplacing} takes. */
  public static final int MAX_REPLACEMENTS = 1024;

  private Limits() {}
}
