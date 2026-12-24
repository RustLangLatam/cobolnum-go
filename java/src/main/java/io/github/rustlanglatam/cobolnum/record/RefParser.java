package io.github.rustlanglatam.cobolnum.record;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/** Splits a reference such as {@code AMOUNT OF LINE (3)} into names and subscripts. */
final class RefParser {
  private static final int MAX_TOKENS = 4096;
  private static final int MAX_SUBSCRIPT = 1 << 24;

  /** The names, innermost first, and the subscripts. */
  record Parts(List<String> names, List<Integer> subs) {}

  private RefParser() {}

  static ReferenceException bad(String message) {
    return new ReferenceException("record: bad reference: " + message);
  }

  static Parts split(String ref) {
    List<String> toks = new ArrayList<>();
    StringBuilder cur = new StringBuilder();
    for (int i = 0; i < ref.length(); i++) {
      char c = ref.charAt(i);
      if (c == ' ' || c == '\t' || c == '\n' || c == ',') {
        flush(toks, cur);
      } else if (c == '(' || c == ')') {
        flush(toks, cur);
        toks.add(String.valueOf(c));
      } else {
        cur.append(c);
      }
    }
    flush(toks, cur);
    if (toks.size() > MAX_TOKENS) {
      throw bad("too long");
    }
    List<String> names = new ArrayList<>();
    List<Integer> subs = new ArrayList<>();
    boolean inParen = false;
    boolean wantName = true;
    for (String t : toks) {
      if (t.equals("(")) {
        if (inParen || names.isEmpty()) {
          throw bad("unexpected ( in \"" + ref + "\"");
        }
        inParen = true;
      } else if (t.equals(")")) {
        if (!inParen) {
          throw bad("unexpected ) in \"" + ref + "\"");
        }
        inParen = false;
      } else if (inParen) {
        subs.add(subscript(t));
      } else if (t.toUpperCase(Locale.ROOT).equals("OF") || t.toUpperCase(Locale.ROOT).equals("IN")) {
        if (wantName || names.isEmpty()) {
          throw bad("unexpected " + t + " in \"" + ref + "\"");
        }
        wantName = true;
      } else {
        if (!wantName && !names.isEmpty()) {
          throw bad("\"" + ref + "\" needs OF or IN before \"" + t + "\"");
        }
        names.add(t);
        wantName = false;
      }
    }
    if (inParen || wantName) {
      throw bad("\"" + ref + "\" is incomplete");
    }
    return new Parts(names, subs);
  }

  private static int subscript(String t) {
    int n = 0;
    for (int i = 0; i < t.length(); i++) {
      char c = t.charAt(i);
      if (c < '0' || c > '9' || n > MAX_SUBSCRIPT) {
        throw bad("subscript \"" + t + "\" is not a positive integer");
      }
      n = n * 10 + (c - '0');
    }
    if (n < 1) {
      throw bad("subscript \"" + t + "\" is not a positive integer");
    }
    return n;
  }

  private static void flush(List<String> toks, StringBuilder cur) {
    if (cur.length() > 0) {
      toks.add(cur.toString());
      cur.setLength(0);
    }
  }
}
