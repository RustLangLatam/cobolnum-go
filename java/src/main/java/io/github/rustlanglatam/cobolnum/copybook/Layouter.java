package io.github.rustlanglatam.cobolnum.copybook;

import static io.github.rustlanglatam.cobolnum.copybook.Lexer.err;

import io.github.rustlanglatam.cobolnum.BinarySize;
import io.github.rustlanglatam.cobolnum.edit.Category;
import io.github.rustlanglatam.cobolnum.edit.EditOptions;
import io.github.rustlanglatam.cobolnum.edit.Picture;
import io.github.rustlanglatam.cobolnum.edit.PictureException;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/** Classifies items, applies inherited clauses, and computes offsets and sizes. */
final class Layouter {
  /** What a group passes down to its subordinate items. */
  private record Inherit(
      Usage usage,
      boolean usageSet,
      boolean signSet,
      boolean signLeading,
      boolean signSeparate,
      boolean sync,
      String group) {
    static final Inherit NONE = new Inherit(Usage.DISPLAY, false, false, false, false, false, "");
  }

  private final CopybookOptions opt;
  private final Item root;

  private Layouter(CopybookOptions opt, Item root) {
    this.opt = opt;
    this.root = root;
  }

  static void finishRoot(Parser p, Item r) {
    List<Parser.PendingRename> pend = new ArrayList<>();
    for (Parser.PendingRename q : p.pending) {
      if (q.item().root == r) {
        pend.add(q);
      }
    }
    finalizeItem(p.opt, r, Inherit.NONE);
    Layouter lay = new Layouter(p.opt, r);
    lay.place(r, 0, 1);
    r.offset = 0;
    r.index();
    if (r.redefines == null && !r.redefName.isEmpty()) {
      for (Item o : p.roots) {
        if (o == r) {
          break;
        }
        if (o.name.equals(r.redefName)) {
          r.redefines = o;
        }
      }
      if (r.redefines == null) {
        throw err(r.line, r.col, "REDEFINES target " + r.redefName + " not found");
      }
    }
    lay.resolveOdo();
    for (Parser.PendingRename q : pend) {
      lay.resolveRename(q);
    }
    r.minSize = lay.minSize();
  }

  private static void finalizeItem(CopybookOptions opt, Item it, Inherit inhIn) {
    Inherit inh = inhIn;
    if (!it.children.isEmpty()) {
      it.kind = Kind.GROUP;
      if (!it.picture.isEmpty()) {
        throw err(it.picTok.line, it.picTok.col, "a group item cannot have a PICTURE");
      }
      if (it.justifiedRight || it.blankWhenZero) {
        throw err(it.line, it.col, "JUSTIFIED and BLANK WHEN ZERO cannot be given to a group item");
      }
      if (it.usageSet) {
        if (inh.usageSet() && inh.usage() != it.usage) {
          throw usageConflict(it, inh);
        }
        inh = new Inherit(it.usage, true, inh.signSet(), inh.signLeading(), inh.signSeparate(),
            inh.sync(), it.name);
      }
      if (it.signSet) {
        inh = new Inherit(inh.usage(), inh.usageSet(), true, it.signLeading, it.signSeparate,
            inh.sync(), inh.group());
      }
      if (it.sync && opt.dialect() == Dialect.IBM) {
        inh = new Inherit(inh.usage(), inh.usageSet(), inh.signSet(), inh.signLeading(),
            inh.signSeparate(), true, inh.group());
      }
      for (Item c : it.children) {
        finalizeItem(opt, c, inh);
      }
      return;
    }
    boolean explicitSign = it.signSet;
    if (!it.usageSet && inh.usageSet()) {
      it.usage = inh.usage();
    } else if (it.usageSet && inh.usageSet() && inh.usage() != it.usage) {
      throw usageConflict(it, inh);
    }
    if (!it.signSet && inh.signSet()) {
      it.signLeading = inh.signLeading();
      it.signSeparate = inh.signSeparate();
    }
    it.sync = it.sync || inh.sync();
    elementary(opt, it, explicitSign);
  }

  private static CopybookSyntaxException usageConflict(Item it, Inherit inh) {
    return err(
        it.line, it.col,
        "USAGE " + it.usage + " conflicts with USAGE " + inh.usage() + " of group " + inh.group());
  }

  private static void elementary(CopybookOptions opt, Item it, boolean explicitSign) {
    switch (it.usage) {
      case COMP1, COMP2, POINTER, INDEX -> {
        if (!it.picture.isEmpty()) {
          throw bad(it, it.usage + " items take no PICTURE");
        }
        it.kind =
            switch (it.usage) {
              case COMP1, COMP2 -> Kind.FLOAT;
              case POINTER -> Kind.POINTER;
              default -> Kind.INDEX;
            };
        return;
      }
      default -> { }
    }
    if (it.picture.isEmpty()) {
      throw bad(it, "item " + it.name + " has no PICTURE and no subordinate items");
    }
    int natural = nationalLen(it.picture);
    if (natural > 0) {
      if (it.usage != Usage.DISPLAY && it.usage != Usage.NATIONAL) {
        throw bad(it, "PICTURE N cannot have USAGE " + it.usage);
      }
      it.kind = Kind.NATIONAL;
      it.usage = Usage.NATIONAL;
      it.natLen = natural;
      return;
    }
    Picture pic;
    try {
      pic =
          Picture.parse(
              it.picture,
              EditOptions.DEFAULT
                  .withDecimalPointIsComma(opt.isDecimalPointComma())
                  .withCurrency(opt.currency(), opt.currencySymbol())
                  .withBlankWhenZero(it.blankWhenZero)
                  .withJustifiedRight(it.justifiedRight));
    } catch (PictureException e) {
      throw err(it.picTok.line, it.picTok.col, e.getMessage());
    }
    it.edit = pic;
    pic.numericPic()
        .ifPresent(
            np -> {
              it.pic = np;
              it.hasPic = true;
            });
    switch (pic.category()) {
      case NUMERIC -> {
        it.kind = Kind.NUMERIC;
        if (it.usage == Usage.NATIONAL) {
          throw bad(it, "numeric PICTURE cannot have USAGE NATIONAL");
        }
        if ((it.usage == Usage.BINARY || it.usage == Usage.COMP5) && it.pic.digits() > 18) {
          throw bad(it, "a binary item has at most 18 digits");
        }
      }
      case NUMERIC_EDITED -> it.kind = Kind.NUMERIC_EDITED;
      case ALPHABETIC -> it.kind = Kind.ALPHABETIC;
      case ALPHANUMERIC -> it.kind = Kind.ALPHANUMERIC;
      case ALPHANUMERIC_EDITED -> it.kind = Kind.ALPHANUMERIC_EDITED;
      default -> { }
    }
    if (it.kind != Kind.NUMERIC && it.usage != Usage.DISPLAY) {
      throw bad(it, "USAGE " + it.usage + " needs a numeric PICTURE");
    }
    if (it.signSet && !(it.kind == Kind.NUMERIC && it.usage == Usage.DISPLAY && it.pic.signed())) {
      if (explicitSign) {
        throw bad(it, "SIGN needs a signed numeric item with USAGE DISPLAY");
      }
      it.signLeading = false;
      it.signSeparate = false;
    }
  }

  private static CopybookSyntaxException bad(Item it, String message) {
    return err(it.line, it.col, message);
  }

  /** Returns the character count of a PICTURE made only of N, or 0 when it is not one. */
  static int nationalLen(String pic) {
    String s = pic.toUpperCase(Locale.ROOT);
    int n = 0;
    int i = 0;
    while (i < s.length()) {
      if (s.charAt(i) != 'N') {
        return 0;
      }
      int rep = 1;
      i++;
      if (i < s.length() && s.charAt(i) == '(') {
        int j = s.indexOf(')', i);
        if (j < 0) {
          return 0;
        }
        rep = 0;
        for (int k = i + 1; k < j; k++) {
          char c = s.charAt(k);
          if (c < '0' || c > '9' || rep > Limits.MAX_RECORD_SIZE) {
            return 0;
          }
          rep = rep * 10 + (c - '0');
        }
        i = j + 1;
      }
      n += rep;
      if (n > Limits.MAX_RECORD_SIZE) {
        return 0;
      }
    }
    return n;
  }

  private int pointerSize() {
    if (opt.pointerSize() > 0) {
      return opt.pointerSize();
    }
    return opt.dialect() == Dialect.GNU_COBOL ? 8 : 4;
  }

  private int size(Item it) {
    switch (it.kind) {
      case NUMERIC -> {
        switch (it.usage) {
          case BINARY, COMP5 -> {
            BinarySize rule =
                opt.dialect() == Dialect.GNU_COBOL ? BinarySize.SIZE_1_2_4_8 : BinarySize.SIZE_2_4_8;
            return it.pic.binaryBytes(rule);
          }
          case PACKED -> {
            return it.pic.digits() / 2 + 1;
          }
          default -> {
            return it.pic.signed() && it.signSeparate ? it.pic.digits() + 1 : it.pic.digits();
          }
        }
      }
      case NUMERIC_EDITED, ALPHANUMERIC, ALPHABETIC, ALPHANUMERIC_EDITED -> {
        return it.edit.size();
      }
      case NATIONAL -> {
        return 2 * it.natLen;
      }
      case FLOAT -> {
        return it.usage == Usage.COMP1 ? 4 : 8;
      }
      case POINTER -> {
        return pointerSize();
      }
      case INDEX -> {
        return 4;
      }
      default -> {
        return 0;
      }
    }
  }

  /** Returns the boundary a SYNCHRONIZED item needs. */
  private int alignment(Item it, int size) {
    if (!it.sync) {
      return 1;
    }
    switch (it.usage) {
      case BINARY, COMP5, COMP1, COMP2, POINTER, INDEX -> { }
      default -> {
        return 1;
      }
    }
    if (opt.dialect() == Dialect.GNU_COBOL) {
      return size;
    }
    switch (it.usage) {
      case BINARY, COMP5 -> {
        return it.pic.digits() <= 4 ? 2 : 4;
      }
      case COMP2 -> {
        return 8;
      }
      case POINTER -> {
        return size;
      }
      default -> {
        return 4;
      }
    }
  }

  private static void fits(Item it, int size, int count) {
    if (size < 1 || size > Limits.MAX_RECORD_SIZE
        || (long) size * count > Limits.MAX_RECORD_SIZE) {
      throw err(it.line, it.col, "item " + it.name + " is larger than MaxRecordSize");
    }
  }

  /**
   * Lays out an item at offset {@code off} and returns the offset after it at maximum
   * length. {@code prod} is the product of the OCCURS maxima of the enclosing tables.
   */
  private int place(Item it, int offIn, int prod) {
    int off = offIn;
    int count = 1;
    if (it.occurs != null) {
      count = it.occurs.max;
      if ((long) prod * count > Limits.MAX_OCCURS_PRODUCT) {
        throw err(it.line, it.col, "OCCURS product over MaxOccursProduct");
      }
    }
    if (it.kind != Kind.GROUP) {
      int size = size(it);
      if (size == 0) {
        throw err(it.line, it.col, "item " + it.name + " has no size");
      }
      int m = alignment(it, size);
      if (m > 1) {
        it.slack = (m - off % m) % m;
        off += it.slack;
      }
      it.offset = off;
      it.size = size;
      fits(it, size, count);
      it.total = size * count;
      return off + it.total;
    }
    int pos = off;
    int maxEnd = off;
    boolean first = true;
    for (int i = 0; i < it.children.size(); i++) {
      Item c = it.children.get(i);
      int end;
      if (!c.redefName.isEmpty()) {
        end = placeRedefines(it, i, c, prod * count);
      } else {
        end = place(c, pos, prod * count);
        pos = end;
      }
      if (end > Limits.MAX_RECORD_SIZE) {
        throw err(c.line, c.col, "record larger than MaxRecordSize");
      }
      maxEnd = Math.max(maxEnd, end);
      if (first) {
        it.offset = c.offset;
        first = false;
      }
    }
    it.size = maxEnd - it.offset;
    if (it.occurs != null) {
      int m = maxAlign(it);
      if (m > 1) {
        it.size += (m - it.size % m) % m;
      }
    }
    fits(it, it.size, count);
    it.total = it.size * count;
    return it.offset + it.total;
  }

  private int maxAlign(Item it) {
    int[] m = {1};
    it.walk(
        x -> {
          if (x.kind != Kind.GROUP) {
            m[0] = Math.max(m[0], alignment(x, x.size));
          }
          return true;
        });
    return m[0];
  }

  private int placeRedefines(Item parent, int i, Item c, int prod) {
    int j = -1;
    for (int k = i - 1; k >= 0; k--) {
      if (parent.children.get(k).name.equals(c.redefName)) {
        j = k;
        break;
      }
    }
    if (j < 0) {
      throw err(c.line, c.col, "REDEFINES target " + c.redefName + " not found");
    }
    for (int k = j + 1; k < i; k++) {
      if (parent.children.get(k).redefName.isEmpty()) {
        throw err(c.line, c.col, "REDEFINES target " + c.redefName + " is not the entry before it");
      }
    }
    Item t = parent.children.get(j);
    checkRedefinesOperands(c, t);
    c.redefines = t;
    int end = place(c, t.offset, prod);
    if (c.slack != 0 || c.offset != t.offset) {
      throw err(c.line, c.col, "a SYNCHRONIZED REDEFINES entry would need slack bytes");
    }
    Item orig = t;
    while (orig.redefines != null) {
      orig = orig.redefines;
    }
    if (opt.dialect() == Dialect.GNU_COBOL && c.total > orig.total) {
      throw err(
          c.line, c.col,
          "REDEFINES entry (" + c.total + " bytes) is larger than " + orig.name + " ("
              + orig.total + " bytes)");
    }
    return end;
  }

  /**
   * Applies the rules on the operands of REDEFINES. IBM: neither item can contain OCCURS
   * DEPENDING ON, and the object cannot have OCCURS. GnuCOBOL accepts an object with OCCURS
   * with a warning, which is taken here too under that dialect.
   */
  private void checkRedefinesOperands(Item c, Item t) {
    for (Item x : new Item[] {c, t}) {
      boolean[] found = {false};
      x.walk(
          d -> {
            found[0] = found[0] || d.hasOdo();
            return !found[0];
          });
      if (found[0]) {
        throw err(c.line, c.col, "REDEFINES cannot involve OCCURS DEPENDING ON (" + x.name + ")");
      }
    }
    if (opt.dialect() == Dialect.IBM && t.occurs != null) {
      throw err(c.line, c.col, "the REDEFINES object " + t.name + " cannot have OCCURS");
    }
  }

  private void resolveOdo() {
    root.walk(
        t -> {
          if (!t.hasOdo()) {
            return true;
          }
          for (Item a = t.parent; a != null; a = a.parent) {
            if (a.occurs != null) {
              throw err(t.line, t.col, "OCCURS DEPENDING ON inside another OCCURS is not supported");
            }
          }
          for (Item c : t.children) {
            c.walk(
                d -> {
                  if (d.hasOdo()) {
                    throw err(d.line, d.col,
                        "OCCURS DEPENDING ON inside a variable table is not supported");
                  }
                  return true;
                });
          }
          Item obj;
          try {
            obj = root.lookup(t.occurs.dependingOn.toArray(new String[0]));
          } catch (NotFoundException | AmbiguousException e) {
            throw err(t.line, t.col, "DEPENDING ON object: " + e.getMessage());
          }
          if (obj.kind != Kind.NUMERIC || obj.pic.scale() != 0) {
            throw err(t.line, t.col, "DEPENDING ON object " + obj.name + " must be an integer item");
          }
          if (hasOccurs(obj)) {
            throw err(t.line, t.col, "DEPENDING ON object " + obj.name + " is inside a table");
          }
          if (obj.offset + obj.size > t.offset) {
            throw err(t.line, t.col, "DEPENDING ON object " + obj.name + " must come before the table");
          }
          t.occurs.object = obj;
          root.odos.add(t);
          return true;
        });
  }

  private static boolean hasOccurs(Item it) {
    for (Item a = it; a != null; a = a.parent) {
      if (a.occurs != null) {
        return true;
      }
    }
    return false;
  }

  private void resolveRename(Parser.PendingRename q) {
    Item it = q.item();
    Item from;
    Item thru;
    try {
      from = root.lookup(q.from().toArray(new String[0]));
      thru = q.thru() == null ? from : root.lookup(q.thru().toArray(new String[0]));
    } catch (NotFoundException | AmbiguousException e) {
      throw err(it.line, it.col, "RENAMES: " + e.getMessage());
    }
    for (Item x : new Item[] {from, thru}) {
      if (x.level == 1 || x.level == 77 || x.level == 66 || hasOccurs(x)) {
        throw err(
            it.line, it.col,
            "RENAMES cannot name " + x.name + ": a record, a 66 entry or a table item");
      }
    }
    if (thru.offset + thru.total < from.offset + from.total || thru.offset < from.offset) {
      throw err(it.line, it.col, "RENAMES: " + thru.name + " must come after " + from.name);
    }
    it.renames.from = from;
    if (q.thru() != null) {
      it.renames.thru = thru;
    }
    it.offset = from.offset;
    it.size = thru.offset + thru.size - from.offset;
    it.total = it.size;
    if (q.thru() == null && from.kind != Kind.GROUP) {
      it.kind = from.kind;
      it.usage = from.usage;
      it.edit = from.edit;
      it.pic = from.pic;
      it.hasPic = from.hasPic;
      it.signLeading = from.signLeading;
      it.signSeparate = from.signSeparate;
      it.natLen = from.natLen;
    }
  }

  private int minSize() {
    try {
      return root.recordSize(
          o -> {
            for (Item t : root.odos) {
              if (t.occurs.object == o) {
                return t.occurs.min;
              }
            }
            return 0;
          });
    } catch (CopybookException e) {
      return root.size;
    }
  }
}
