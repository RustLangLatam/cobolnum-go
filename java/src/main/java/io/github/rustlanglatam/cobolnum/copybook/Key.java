package io.github.rustlanglatam.cobolnum.copybook;

/**
 * An ASCENDING or DESCENDING KEY name of an OCCURS clause.
 *
 * @param name the data name, in upper case
 * @param descending true for DESCENDING KEY
 */
public record Key(String name, boolean descending) {}
