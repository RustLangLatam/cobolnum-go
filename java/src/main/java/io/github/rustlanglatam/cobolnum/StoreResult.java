package io.github.rustlanglatam.cobolnum;

/**
 * The outcome of a COBOL store: the value that was stored and the size-error
 * condition.
 *
 * @param value the stored value; an invalid {@link Dec} when nothing could be stored
 * @param sizeError true when a high-order digit was lost, the operand carried a size
 *     error, or {@link Rounding#PROHIBITED} would have dropped digits
 */
public record StoreResult(Dec value, boolean sizeError) {}
