package io.github.rustlanglatam.cobolnum.copybook;

/**
 * One pair of a COPY ... REPLACING phrase.
 *
 * @param from the text between the pseudo-text delimiters (or a single word or literal), as
 *     free-format text
 * @param to the replacement text; empty deletes the matched text
 * @param match how {@code from} is compared with the source
 */
public record Replacement(String from, String to, Match match) {
  /**
   * Creates a pair that replaces whole text-words.
   *
   * @param from the text to find
   * @param to the replacement
   * @return the pair
   */
  public static Replacement whole(String from, String to) {
    return new Replacement(from, to, Match.WHOLE);
  }
}
