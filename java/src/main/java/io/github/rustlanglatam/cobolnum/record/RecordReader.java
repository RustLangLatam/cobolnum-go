package io.github.rustlanglatam.cobolnum.record;

import java.io.IOException;

/**
 * Reads records from a stream.
 *
 * <p>{@link #next()} returns the next record, or null at a clean end, and keeps returning
 * null after it. Each call returns a new array. After any other exception the reader is
 * unusable: its position in the stream is undefined, and the caller must stop.
 */
public interface RecordReader {
  /**
   * Returns the next record.
   *
   * @return the record bytes, or null at the end of the stream
   * @throws IOException when the stream cannot be read
   * @throws FramingException when the stream is not laid out as asked
   * @throws LineTooLongException when a line is over the limit
   */
  byte[] next() throws IOException;
}
