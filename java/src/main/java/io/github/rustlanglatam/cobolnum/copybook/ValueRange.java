package io.github.rustlanglatam.cobolnum.copybook;

import java.util.Optional;

/**
 * One value, or a THRU range, of a condition name.
 *
 * @param from the value, or the low end of a THRU range
 * @param thru the high end of a THRU range, null for a single value
 */
public record ValueRange(Literal from, Literal thru) {
  /**
   * Returns the high end of a THRU range.
   *
   * @return the high end, empty for a single value
   */
  public Optional<Literal> thruValue() {
    return Optional.ofNullable(thru);
  }
}
