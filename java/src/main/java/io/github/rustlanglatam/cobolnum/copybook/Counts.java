package io.github.rustlanglatam.cobolnum.copybook;

/**
 * Supplies the current value of an OCCURS DEPENDING ON object. Implementations that read
 * a record throw an unchecked exception when the value cannot be read.
 */
@FunctionalInterface
public interface Counts {
  /**
   * Returns the value of an ODO object.
   *
   * @param object the DEPENDING ON object item
   * @return its current value
   */
  int count(Item object);
}
