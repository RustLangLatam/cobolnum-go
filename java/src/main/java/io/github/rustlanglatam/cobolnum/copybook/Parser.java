package io.github.rustlanglatam.cobolnum.copybook;

import static io.github.rustlanglatam.cobolnum.copybook.Lexer.err;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Set;

/** Reads the sentences of a copybook into items, before classification and layout. */
final class Parser {
  final CopybookOptions opt;
  final List<Item> roots = new ArrayList<>();
  final List<Item> stack = new ArrayList<>();
  /** The last item that is not a level 88. */
  private Item last;
  final List<PendingRename> pending = new ArrayList<>();
  private int count;

  /** A level 66 entry waiting for its targets to be resolved. */
  record PendingRename(Item item, List<String> from, List<String> thru) {}

  Parser(CopybookOptions opt) {
    this.opt = opt;
  }

  static Layout parse(String src, CopybookOptions opt) {
    List<Token> toks = Lexer.lex(src, opt.format());
    Parser p = new Parser(opt);
    List<Token> cur = new ArrayList<>();
    for (Token t : toks) {
      if (t.type == Token.Type.PERIOD) {
        p.sentence(cur, t);
        cur.clear();
        continue;
      }
      if (cur.isEmpty() && t.type == Token.Type.WORD && isSkipWord(List.of(t))) {
        continue;
      }
      cur.add(t);
    }
    if (!cur.isEmpty()) {
      Token last = cur.get(cur.size() - 1);
      if (!isSkipWord(cur)) {
        throw err(last.line, last.col, "missing period at the end of the entry");
      }
    }
    for (Item r : p.roots) {
      Layouter.finishRoot(p, r);
    }
    return new Layout(p.roots, opt);
  }

  static boolean isSkipWord(List<Token> s) {
    if (s.size() != 1) {
      return false;
    }
    return switch (up(s.get(0))) {
      case "EJECT", "SKIP1", "SKIP2", "SKIP3" -> true;
      default -> false;
    };
  }

  static String up(Token t) {
    return t.text.toUpperCase(Locale.ROOT);
  }

  static boolean isNumber(String s) {
    if (s.isEmpty() || s.length() > 9) {
      return false;
    }
    for (int i = 0; i < s.length(); i++) {
      if (s.charAt(i) < '0' || s.charAt(i) > '9') {
        return false;
      }
    }
    return true;
  }

  private void sentence(List<Token> s, Token period) {
    if (s.isEmpty()) {
      throw err(period.line, period.col, "empty entry");
    }
    if (isSkipWord(s)) {
      return;
    }
    Token head = s.get(0);
    String first = up(head);
    if (!isNumber(head.text)) {
      if (first.equals("COPY")) {
        throw err(
            head.line, head.col,
            "COPY is not expanded by Parse: expand it first (see ApplyReplacing)");
      }
      if (first.equals("EXEC")) {
        throw err(head.line, head.col, "EXEC is not supported");
      }
      if (first.equals("FD") || first.equals("SD")) {
        return;
      }
      String end = up(s.get(s.size() - 1));
      if (s.size() >= 2 && (end.equals("SECTION") || end.equals("DIVISION"))) {
        return;
      }
      throw err(head.line, head.col, "expected a level number, found \"" + head.text + "\"");
    }
    int lvl = Integer.parseInt(head.text);
    if (++count > Limits.MAX_ITEMS) {
      throw err(head.line, head.col, "more than MaxItems entries");
    }
    if (lvl == 88) {
      condition(s);
    } else if (lvl == 66) {
      renames(s);
    } else if (lvl == 77 || lvl == 1) {
      entry(s, lvl, null);
    } else if (lvl >= 2 && lvl <= 49) {
      entry(s, lvl, parentFor(lvl));
    } else {
      throw err(head.line, head.col, "invalid level number " + head.text);
    }
  }

  /** Pops the open groups down to the parent of a level; null when no parent is open. */
  private Item parentFor(int lvl) {
    while (!stack.isEmpty() && stack.get(stack.size() - 1).level >= lvl) {
      stack.remove(stack.size() - 1);
    }
    return stack.isEmpty() ? null : stack.get(stack.size() - 1);
  }

  private void entry(List<Token> s, int lvl, Item parentIn) {
    Item parent = parentIn;
    EntryParser e = new EntryParser(s, 1, opt.isOmittedMinZero());
    Item it = new Item();
    it.level = lvl;
    it.line = s.get(0).line;
    it.col = s.get(0).col;
    if (parent == null && lvl >= 2 && lvl <= 49) {
      if (roots.isEmpty() || !roots.get(roots.size() - 1).implicit) {
        Item imp = new Item();
        imp.level = 1;
        imp.implicit = true;
        imp.line = s.get(0).line;
        imp.col = s.get(0).col;
        imp.root = imp;
        roots.add(imp);
      }
      parent = roots.get(roots.size() - 1);
      stack.clear();
      stack.add(parent);
    }
    e.header(it);
    e.clauses(it);
    if ((lvl == 1 || lvl == 77) && it.occurs != null) {
      throw err(it.line, it.col, "OCCURS is not allowed on level " + String.format("%02d", lvl));
    }
    if (lvl == 1 || lvl == 77) {
      it.root = it;
      roots.add(it);
      stack.clear();
      stack.add(it);
    } else {
      if (stack.size() >= Limits.MAX_DEPTH) {
        throw err(it.line, it.col, "group nesting deeper than MaxDepth");
      }
      if (!parent.children.isEmpty() && parent.children.get(0).level != lvl) {
        throw err(
            it.line, it.col,
            "level " + String.format("%02d", lvl) + " does not match the level "
                + String.format("%02d", parent.children.get(0).level) + " of its sibling");
      }
      it.parent = parent;
      it.root = parent.root;
      parent.children.add(it);
      stack.add(it);
    }
    last = it;
    if (lvl == 77) {
      stack.clear();
    }
  }

  private void condition(List<Token> s) {
    if (last == null) {
      throw err(s.get(0).line, s.get(0).col, "level 88 entry without a data item");
    }
    EntryParser e = new EntryParser(s, 1, false);
    if (!e.more() || EntryParser.isClauseWord(e.peekUp())) {
      throw e.fail("a condition name is expected");
    }
    Token nt = e.next();
    String w = e.peekUp();
    if (!w.equals("VALUE") && !w.equals("VALUES")) {
      throw e.fail("expected VALUE");
    }
    Token at = e.next();
    List<ValueRange> vals = e.values(at);
    if (e.more()) {
      throw e.fail("unexpected \"" + e.peek().text + "\" after the values");
    }
    last.conditions.add(
        new Condition(nt.text.toUpperCase(Locale.ROOT), List.copyOf(vals), last, s.get(0).line, s.get(0).col));
  }

  private void renames(List<Token> s) {
    if (roots.isEmpty() || roots.get(roots.size() - 1).level == 77) {
      throw err(s.get(0).line, s.get(0).col, "level 66 entry without a record");
    }
    Item root = roots.get(roots.size() - 1);
    EntryParser e = new EntryParser(s, 1, false);
    Item it = new Item();
    it.level = 66;
    it.line = s.get(0).line;
    it.col = s.get(0).col;
    it.kind = Kind.RENAMES;
    it.parent = root;
    it.root = root;
    e.header(it);
    if (it.filler) {
      throw e.fail("a RENAMES entry needs a name");
    }
    if (!e.skipWord("RENAMES")) {
      throw e.fail("expected RENAMES");
    }
    List<String> from = e.reference();
    List<String> thru = null;
    String w = e.peekUp();
    if (w.equals("THRU") || w.equals("THROUGH")) {
      e.skip();
      thru = e.reference();
    }
    if (e.more()) {
      throw e.fail("unexpected \"" + e.peek().text + "\"");
    }
    it.renames = new Renamed();
    root.renamings.add(it);
    pending.add(new PendingRename(it, from, thru));
  }

  /** The words that start a clause, and so cannot be a data name. */
  static final Set<String> CLAUSE_WORDS =
      Set.of(
          "REDEFINES", "PIC", "PICTURE", "USAGE", "SIGN", "SYNC", "SYNCHRONIZED", "JUST",
          "JUSTIFIED", "BLANK", "VALUE", "VALUES", "OCCURS", "GLOBAL", "EXTERNAL", "LEADING",
          "TRAILING", "SEPARATE", "COMP", "COMPUTATIONAL", "COMP-1", "COMP-2", "COMP-3",
          "COMP-4", "COMP-5", "COMPUTATIONAL-1", "COMPUTATIONAL-2", "COMPUTATIONAL-3",
          "COMPUTATIONAL-4", "COMPUTATIONAL-5", "BINARY", "PACKED-DECIMAL", "DISPLAY", "INDEX",
          "POINTER", "POINTER-32", "PROCEDURE-POINTER", "FUNCTION-POINTER", "NATIONAL",
          "DISPLAY-1", "DEPENDING", "ASCENDING", "DESCENDING", "INDEXED", "TIMES", "TO", "IS",
          "RENAMES", "THRU", "THROUGH", "ON", "BY");
}
