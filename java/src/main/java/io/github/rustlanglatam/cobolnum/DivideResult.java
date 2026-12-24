package io.github.rustlanglatam.cobolnum;

/**
 * The outcome of {@code DIVIDE ... GIVING quotient REMAINDER r}.
 *
 * @param quotient the quotient truncated to the receiver's scale; invalid on a size error
 * @param remainder the exact remainder, or zero on a size error
 * @param sizeError true for a zero divisor or a quotient overflow
 */
public record DivideResult(Dec quotient, Num remainder, boolean sizeError) {}
