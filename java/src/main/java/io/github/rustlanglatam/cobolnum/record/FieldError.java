package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.copybook.Item;
import java.util.List;

/**
 * One invalid field found by {@link CobolRecord#validate}.
 *
 * @param path the dotted path with subscripts, for example {@code ORDER.LINE(3).AMOUNT}
 * @param item the layout item
 * @param subs the subscripts of the tables that hold the occurrence
 * @param cause the reason, usually an {@link InvalidDataException}; its message already
 *     names the field
 */
public record FieldError(String path, Item item, List<Integer> subs, RuntimeException cause) {
  /**
   * Copies the subscripts so the error cannot change afterwards.
   *
   * @param path the dotted path with subscripts, for example {@code ORDER.LINE(3).AMOUNT}
   * @param item the layout item
   * @param subs the subscripts of the tables that hold the occurrence
   * @param cause the reason, usually an {@link InvalidDataException}; its message already
   */
  public FieldError {
    subs = List.copyOf(subs);
  }

  /**
   * Returns the message of the cause.
   *
   * @return the message
   */
  public String message() {
    return cause.getMessage();
  }
}
