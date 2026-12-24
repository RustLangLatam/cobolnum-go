package io.github.rustlanglatam.cobolnum.record;

import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import io.github.rustlanglatam.cobolnum.copybook.Kind;
import io.github.rustlanglatam.cobolnum.copybook.LitKind;
import io.github.rustlanglatam.cobolnum.copybook.Literal;
import io.github.rustlanglatam.cobolnum.edit.Picture;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/** The MOVE and INITIALIZE statements, and VALUE clause storage. */
final class Moves {
  private static final byte[] ONE_ZERO = {0};

  private Moves() {}

  static boolean groupLike(Item it) {
    return it.kind() == Kind.GROUP || it.kind() == Kind.RENAMES;
  }

  static boolean numericKind(Kind k) {
    return k == Kind.NUMERIC || k == Kind.NUMERIC_EDITED || k == Kind.FLOAT;
  }

  private static boolean textKind(Kind k) {
    return k == Kind.ALPHANUMERIC || k == Kind.ALPHABETIC || k == Kind.ALPHANUMERIC_EDITED;
  }

  private static byte[] pad(Field f) {
    return new byte[] {f.record().schema().space};
  }

  static void move(Field f, Field src) {
    if (groupLike(f.item()) || groupLike(src.item())) {
      f.write(Bytes.fit(src.bytes(), f.length(), false, pad(f)));
      return;
    }
    Kind sk = src.item().kind();
    Kind dk = f.item().kind();
    if (numericKind(sk)) {
      fromNumeric(f, src);
    } else if (textKind(sk)) {
      fromText(f, src);
    } else if (sk == dk || textKind(dk)) {
      if (sk != dk && dk != Kind.ALPHANUMERIC) {
        throw noMove(f, src);
      }
      f.write(Bytes.fit(src.bytes(), f.length(), f.item().isJustifiedRight(), pad(f)));
    } else {
      throw noMove(f, src);
    }
  }

  private static ItemCategoryException noMove(Field f, Field src) {
    return new ItemCategoryException(
        "record: operation does not apply to this item: MOVE of " + src.item().kind() + " "
            + src.path() + " to " + f.item().kind() + " " + f.path());
  }

  private static void fromNumeric(Field f, Field src) {
    switch (f.item().kind()) {
      case NUMERIC, NUMERIC_EDITED, FLOAT -> f.setNum(src.num(), f.moveMode());
      case ALPHANUMERIC, ALPHANUMERIC_EDITED -> {
        Dec d = src.dec();
        String s = f.item().edit().orElseThrow().moveDec(d);
        f.write(f.record().schema().encodeText(s));
      }
      default -> throw noMove(f, src);
    }
  }

  private static void fromText(Field f, Field src) {
    switch (f.item().kind()) {
      case NUMERIC -> {
        Dec d = Picture.toNumeric(src.text(), f.item().pic().orElseThrow());
        f.setNum(d.num(), Rounding.TRUNCATION);
      }
      case NUMERIC_EDITED, ALPHANUMERIC_EDITED -> f.setText(src.text());
      case ALPHANUMERIC, ALPHABETIC, NATIONAL ->
          f.write(Bytes.fit(src.bytes(), f.length(), f.item().isJustifiedRight(), pad(f)));
      default -> throw noMove(f, src);
    }
  }

  static void initialize(CobolRecord r, Ref rf, InitOptions o) {
    for (Map.Entry<Kind, Value> e : o.replacing().entrySet()) {
      Kind k = e.getKey();
      if (e.getValue().isNumber() && !numericKind(k)) {
        throw new ItemCategoryException(
            "record: operation does not apply to this item: a number cannot replace " + k
                + " items");
      }
      switch (k) {
        case ALPHABETIC, ALPHANUMERIC, ALPHANUMERIC_EDITED, NATIONAL, NUMERIC, NUMERIC_EDITED -> { }
        default ->
            throw new ItemCategoryException(
                "record: operation does not apply to this item: INITIALIZE REPLACING has no " + k
                    + " category");
      }
    }
    initItem(r, rf.item(), rf.subs(), o, true);
  }

  private static void initItem(
      CobolRecord r, Item it, List<Integer> subs, InitOptions o, boolean top) {
    if (!top && (it.redefines().isPresent() || (it.name().isEmpty() && !o.isFresh()))) {
      return;
    }
    if (it.occurs().isPresent() && (!top || subs.size() < Schema.tables(it).size())) {
      int n = r.occurrences(it);
      for (int k = 1; k <= n; k++) {
        List<Integer> next = new ArrayList<>(subs);
        next.add(k);
        initBody(r, it, next, o);
      }
      return;
    }
    initBody(r, it, subs, o);
  }

  private static void initBody(CobolRecord r, Item it, List<Integer> subs, InitOptions o) {
    if (it.kind() == Kind.GROUP) {
      if (o.isToValue() && it.value().isPresent()) {
        // a group VALUE describes the whole area: the items below keep it
        applyLiteral(r.get(new Ref(it, subs)), it.value().get());
        return;
      }
      for (Item c : it.children()) {
        initItem(r, c, subs, o, false);
      }
      return;
    }
    if (r.schema().odoObjects.contains(it)) {
      return;
    }
    Field f = r.get(new Ref(it, subs));
    if (o.isToValue() && it.value().isPresent()) {
      applyLiteral(f, it.value().get());
      return;
    }
    Value v = o.replacing().get(it.kind());
    if (v != null) {
      if (v.isNumber()) {
        f.setNum(v.number(), Rounding.TRUNCATION);
      } else {
        f.setText(v.text());
      }
      return;
    }
    initDefault(f);
  }

  private static void initDefault(Field f) {
    switch (f.item().kind()) {
      case NUMERIC, FLOAT, NUMERIC_EDITED -> f.setNum(Num.of(0), Rounding.TRUNCATION);
      case POINTER, INDEX -> f.write(new byte[f.length()]);
      case NATIONAL -> {
        byte[] b = new byte[f.length()];
        Bytes.fill(b, 0, b.length, Schema.NATIONAL_SPACE);
        f.write(b);
      }
      default -> {
        byte[] b = new byte[f.length()];
        Bytes.fill(b, 0, b.length, pad(f));
        f.write(b);
      }
    }
  }

  /** Stores a VALUE clause literal. */
  private static void applyLiteral(Field f, Literal l) {
    boolean numeric = numericKind(f.item().kind());
    if (l.kind() == LitKind.NUMBER) {
      if (!numeric) {
        throw new ItemCategoryException(
            "record: operation does not apply to this item: numeric VALUE on " + f.item().kind()
                + " " + f.path());
      }
      f.setNum(l.number(), Rounding.TRUNCATION);
      return;
    }
    if (l.kind() == LitKind.FIGURATIVE && l.text().equals("ZERO") && numeric) {
      f.setNum(Num.of(0), Rounding.TRUNCATION);
      return;
    }
    byte[] unit = literalBytes(f, l);
    if (l.kind() == LitKind.STRING && !l.all() && f.item().kind() != Kind.GROUP) {
      f.setText(l.text());
      return;
    }
    byte[] b = new byte[f.length()];
    if (l.kind() == LitKind.FIGURATIVE || l.all()) {
      Bytes.fill(b, 0, b.length, unit);
    } else {
      byte[] fitted = Bytes.fit(unit, f.length(), false, pad(f));
      System.arraycopy(fitted, 0, b, 0, b.length);
    }
    f.write(b);
  }

  /**
   * Returns the storage form of a literal: text encoded for the platform, hexadecimal bytes
   * as written, figurative constants as one character.
   */
  static byte[] literalBytes(Field f, Literal l) {
    Schema s = f.record().schema();
    switch (l.kind()) {
      case HEX -> {
        return l.text().getBytes(StandardCharsets.ISO_8859_1);
      }
      case STRING -> {
        return l.text().isEmpty() ? new byte[] {s.space} : s.encodeText(l.text());
      }
      case FIGURATIVE -> {
        switch (l.text()) {
          case "SPACE" -> {
            return new byte[] {s.space};
          }
          case "ZERO" -> {
            return s.encodeText("0");
          }
          case "QUOTE" -> {
            return s.encodeText("\"");
          }
          case "HIGH-VALUE" -> {
            return new byte[] {(byte) 0xFF};
          }
          default -> {
            return ONE_ZERO;
          }
        }
      }
      default ->
          throw new ItemCategoryException(
              "record: operation does not apply to this item: literal has no bytes");
    }
  }
}
