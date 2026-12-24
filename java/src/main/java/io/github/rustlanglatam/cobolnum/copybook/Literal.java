package io.github.rustlanglatam.cobolnum.copybook;

import io.github.rustlanglatam.cobolnum.Num;

/**
 * A value of a VALUE clause.
 *
 * @param kind says which of the other components holds the value
 * @param text the content of a string literal (delimiters removed, doubled quotes folded),
 *     the decoded bytes of a hex literal (one char per byte, 0 to 255), the canonical
 *     figurative name (ZERO, SPACE, HIGH-VALUE, LOW-VALUE, QUOTE, NULL), or for a numeric
 *     literal the text as written
 * @param number the value of a numeric literal, {@link Num#ZERO} for the other kinds
 * @param all true for the ALL form: the literal repeated to fill the item
 * @param line the line of the literal in the source, 1-based
 * @param col the column of the literal in the source, 1-based
 */
public record Literal(LitKind kind, String text, Num number, boolean all, int line, int col) {}
