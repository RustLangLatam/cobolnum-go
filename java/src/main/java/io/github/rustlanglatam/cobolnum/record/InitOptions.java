package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.copybook.Kind;
import java.util.Map;

/**
 * The phrases of INITIALIZE. {@link #DEFAULT} has none. Instances are immutable.
 *
 * <pre>{@code
 * InitOptions o = InitOptions.DEFAULT.withToValue(true)
 *     .withReplacing(Map.of(Kind.NUMERIC, Value.number(Num.of(7))));
 * }</pre>
 */
public final class InitOptions {
  /** No phrases: numeric items zero, text items spaces. */
  public static final InitOptions DEFAULT = new InitOptions(Map.of(), false, false);

  private final Map<Kind, Value> replacing;
  private final boolean toValue;
  private final boolean fresh;

  private InitOptions(Map<Kind, Value> replacing, boolean toValue, boolean fresh) {
    this.replacing = replacing;
    this.toValue = toValue;
    this.fresh = fresh;
  }

  /**
   * Returns the REPLACING phrase: for a category of item ({@link Kind#ALPHABETIC},
   * {@link Kind#ALPHANUMERIC}, {@link Kind#ALPHANUMERIC_EDITED}, {@link Kind#NUMERIC},
   * {@link Kind#NUMERIC_EDITED}, {@link Kind#NATIONAL}), the value that replaces the
   * default. A number applies to numeric, numeric-edited and floating items; text applies
   * to the others and, as a MOVE would, to numeric items as an unsigned integer.
   *
   * @return the categories and values
   */
  public Map<Kind, Value> replacing() {
    return replacing;
  }

  /**
   * Reports the TO VALUE phrase: every item that has a VALUE clause gets that value.
   *
   * @return true when the phrase is present
   */
  public boolean isToValue() {
    return toValue;
  }

  /** Reports a new record: FILLER items are initialized too. */
  boolean isFresh() {
    return fresh;
  }

  /**
   * Returns a copy with a REPLACING phrase.
   *
   * @param value the categories and their values
   * @return the new options
   */
  public InitOptions withReplacing(Map<Kind, Value> value) {
    return new InitOptions(Map.copyOf(value), toValue, fresh);
  }

  /**
   * Returns a copy with the TO VALUE phrase set or cleared.
   *
   * @param value true for the phrase
   * @return the new options
   */
  public InitOptions withToValue(boolean value) {
    return new InitOptions(replacing, value, fresh);
  }

  InitOptions asFresh() {
    return new InitOptions(replacing, toValue, true);
  }
}
