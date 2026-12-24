package io.github.rustlanglatam.cobolnum.record;

/**
 * Describes a RECFM V or VB stream.
 *
 * <pre>{@code
 * VBOptions o = VBOptions.DEFAULT.withBlocked(true).withBlockSize(27998);
 * }</pre>
 */
public final class VBOptions {
  /** The defaults. */
  public static final VBOptions DEFAULT = new VBOptions(false, 0, 0);

  private final boolean blocked;
  private final int blockSize;
  private final int recordsPerBlock;

  private VBOptions(boolean blocked, int blockSize, int recordsPerBlock) {
    this.blocked = blocked;
    this.blockSize = blockSize;
    this.recordsPerBlock = recordsPerBlock;
  }

  /**
   * Returns whether each block starts with a BDW (RECFM VB). Without it the stream is RDW records only (RECFM V as most transfers deliver it).
   *
   * @return the value
   */
  public boolean isBlocked() {
    return blocked;
  }

  /**
   * Returns the largest block the writer makes, BDW included. Zero means {@link VBWriter#DEFAULT_BLOCK_SIZE} and the largest is {@link VBWriter#MAX_BLOCK_SIZE}. A reader accepts any block up to {@link VBWriter#MAX_BLOCK_SIZE}.
   *
   * @return the value
   */
  public int blockSize() {
    return blockSize;
  }

  /**
   * Returns the number of records after which a blocked writer closes a block. 1 writes RECFM V as the Programming Guide lays it out: a BDW and an RDW in front of every record. Zero means as many as fit.
   *
   * @return the value
   */
  public int recordsPerBlock() {
    return recordsPerBlock;
  }

  /**
   * Returns a copy with the blocked flag set.
   *
   * @param value the new value
   * @return the new options
   */
  public VBOptions withBlocked(boolean value) {
    return new VBOptions(value, blockSize, recordsPerBlock);
  }

  /**
   * Returns a copy with another block size.
   *
   * @param value the new value
   * @return the new options
   */
  public VBOptions withBlockSize(int value) {
    return new VBOptions(blocked, value, recordsPerBlock);
  }

  /**
   * Returns a copy with another records-per-block limit.
   *
   * @param value the new value
   * @return the new options
   */
  public VBOptions withRecordsPerBlock(int value) {
    return new VBOptions(blocked, blockSize, value);
  }
}
