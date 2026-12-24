package io.github.rustlanglatam.cobolnum.record;

/**
 * The outcome of {@link Schema#lengthFromPrefix}.
 *
 * @param length the total record length when {@code known}, otherwise the number of bytes
 *     needed to read the next count
 * @param known true when the bytes read so far hold every count
 */
public record Prefix(int length, boolean known) {}
