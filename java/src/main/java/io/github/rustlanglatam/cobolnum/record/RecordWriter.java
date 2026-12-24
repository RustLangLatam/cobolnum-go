package io.github.rustlanglatam.cobolnum.record;

import java.io.IOException;

/** Writes records to a stream. */
public interface RecordWriter {
  /**
   * Writes one record.
   *
   * @param rec the record bytes
   * @throws IOException when the stream cannot be written
   * @throws RecordLengthException when the record does not fit the format
   * @throws FramingException when the record cannot be written so it reads back
   */
  void write(byte[] rec) throws IOException;
}
