package io.github.rustlanglatam.cobolnum.copybook;

import static io.github.rustlanglatam.cobolnum.copybook.Lexer.err;

import io.github.rustlanglatam.cobolnum.FormatException;
import io.github.rustlanglatam.cobolnum.Num;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;

/** Reads the clauses of one data description entry. */
final class EntryParser {
  private static final Map<String, Usage> USAGE_OF =
      Map.ofEntries(
          Map.entry("DISPLAY", Usage.DISPLAY), Map.entry("COMP", Usage.BINARY),
          Map.entry("COMPUTATIONAL", Usage.BINARY), Map.entry("COMP-4", Usage.BINARY),
          Map.entry("COMPUTATIONAL-4", Usage.BINARY), Map.entry("BINARY", Usage.BINARY),
          Map.entry("COMP-5", Usage.COMP5), Map.entry("COMPUTATIONAL-5", Usage.COMP5),
          Map.entry("COMP-3", Usage.PACKED), Map.entry("COMPUTATIONAL-3", Usage.PACKED),
          Map.entry("PACKED-DECIMAL", Usage.PACKED), Map.entry("COMP-1", Usage.COMP1),
          Map.entry("COMPUTATIONAL-1", Usage.COMP1), Map.entry("COMP-2", Usage.COMP2),
          Map.entry("COMPUTATIONAL-2", Usage.COMP2), Map.entry("POINTER", Usage.POINTER),
          Map.entry("POINTER-32", Usage.POINTER), Map.entry("PROCEDURE-POINTER", Usage.POINTER),
          Map.entry("FUNCTION-POINTER", Usage.POINTER), Map.entry("INDEX", Usage.INDEX),
          Map.entry("NATIONAL", Usage.NATIONAL), Map.entry("DISPLAY-1", Usage.NATIONAL));

  private static final Map<String, String> FIGURATIVES =
      Map.ofEntries(
          Map.entry("ZERO", "ZERO"), Map.entry("ZEROS", "ZERO"), Map.entry("ZEROES", "ZERO"),
          Map.entry("SPACE", "SPACE"), Map.entry("SPACES", "SPACE"),
          Map.entry("HIGH-VALUE", "HIGH-VALUE"), Map.entry("HIGH-VALUES", "HIGH-VALUE"),
          Map.entry("LOW-VALUE", "LOW-VALUE"), Map.entry("LOW-VALUES", "LOW-VALUE"),
          Map.entry("QUOTE", "QUOTE"), Map.entry("QUOTES", "QUOTE"),
          Map.entry("NULL", "NULL"), Map.entry("NULLS", "NULL"));

  private final List<Token> toks;
  private int i;
  private final boolean zeroMin;
  private final Set<String> seen = new HashSet<>();

  EntryParser(List<Token> toks, int start, boolean zeroMin) {
    this.toks = toks;
    this.i = start;
    this.zeroMin = zeroMin;
  }

  static boolean isClauseWord(String w) {
    return Parser.CLAUSE_WORDS.contains(w);
  }

  boolean more() {
    return i < toks.size();
  }

  Token peek() {
    return i < toks.size() ? toks.get(i) : Token.NONE;
  }

  String peekUp() {
    return i < toks.size() ? toks.get(i).text.toUpperCase(Locale.ROOT) : "";
  }

  Token next() {
    Token t = peek();
    i++;
    return t;
  }

  void skip() {
    i++;
  }

  private void skipIs() {
    if (peekUp().equals("IS")) {
      i++;
    }
  }

  boolean skipWord(String w) {
    if (peekUp().equals(w)) {
      i++;
      return true;
    }
    return false;
  }

  private int[] here() {
    if (i < toks.size()) {
      return new int[] {toks.get(i).line, toks.get(i).col};
    }
    Token t = toks.get(toks.size() - 1);
    return new int[] {t.line, t.col + t.text.length()};
  }

  CopybookSyntaxException fail(String message) {
    int[] p = here();
    return err(p[0], p[1], message);
  }

  private void once(String name) {
    if (!seen.add(name)) {
      throw fail(name + " clause specified twice");
    }
  }

  void header(Item it) {
    if (!more()) {
      return;
    }
    String w = peekUp();
    if (w.equals("FILLER")) {
      it.filler = true;
      i++;
    } else if (!isClauseWord(w)) {
      Token t = next();
      it.name = t.text.toUpperCase(Locale.ROOT);
      if (t.type != Token.Type.WORD || containsAny(t.text, "()'\"")) {
        throw err(t.line, t.col, "invalid data name \"" + t.text + "\"");
      }
    } else {
      it.filler = true;
    }
  }

  private static boolean containsAny(String s, String chars) {
    for (int k = 0; k < chars.length(); k++) {
      if (s.indexOf(chars.charAt(k)) >= 0) {
        return true;
      }
    }
    return false;
  }

  void clauses(Item it) {
    while (more()) {
      Token t = peek();
      String w = Parser.up(t);
      switch (w) {
        case "REDEFINES" -> {
          once("REDEFINES");
          i++;
          Token n = next();
          if (n.text.isEmpty() || n.type != Token.Type.WORD) {
            throw fail("REDEFINES needs a data name");
          }
          it.redefName = n.text.toUpperCase(Locale.ROOT);
        }
        case "PIC", "PICTURE" -> {
          once("PICTURE");
          i++;
          skipIs();
          Token n = next();
          if (n.text.isEmpty() || n.type != Token.Type.WORD) {
            throw err(t.line, t.col, "PICTURE needs a picture string");
          }
          it.picture = n.text;
          it.picTok = n;
        }
        case "USAGE" -> {
          i++;
          skipIs();
          Usage u = USAGE_OF.get(peekUp());
          if (u == null) {
            throw fail("unsupported USAGE \"" + peek().text + "\"");
          }
          setUsage(it, u);
          i++;
        }
        case "SIGN" -> {
          i++;
          skipIs();
          sign(it);
        }
        case "LEADING", "TRAILING" -> sign(it);
        case "SYNC", "SYNCHRONIZED" -> {
          i++;
          it.sync = true;
          String d = peekUp();
          if (d.equals("LEFT") || d.equals("RIGHT")) {
            i++;
          }
        }
        case "JUST", "JUSTIFIED" -> {
          i++;
          skipWord("RIGHT");
          it.justifiedRight = true;
        }
        case "BLANK" -> {
          i++;
          skipWord("WHEN");
          String z = peekUp();
          if (!z.equals("ZERO") && !z.equals("ZEROS") && !z.equals("ZEROES")) {
            throw fail("expected ZERO after BLANK WHEN");
          }
          i++;
          it.blankWhenZero = true;
        }
        case "VALUE", "VALUES" -> {
          once("VALUE");
          i++;
          List<ValueRange> vals = values(t);
          if (vals.size() != 1 || vals.get(0).thru() != null) {
            throw err(t.line, t.col, "VALUE of a data item takes one literal");
          }
          it.value = vals.get(0).from();
        }
        case "OCCURS" -> {
          once("OCCURS");
          i++;
          occurs(it);
        }
        case "GLOBAL", "EXTERNAL" -> i++;
        default -> {
          Usage u = USAGE_OF.get(w);
          if (u == null) {
            throw err(t.line, t.col, "unexpected \"" + t.text + "\" in a data description entry");
          }
          setUsage(it, u);
          i++;
        }
      }
    }
  }

  private void setUsage(Item it, Usage u) {
    once("USAGE");
    it.usage = u;
    it.usageSet = true;
  }

  private void sign(Item it) {
    once("SIGN");
    switch (peekUp()) {
      case "LEADING" -> it.signLeading = true;
      case "TRAILING" -> { }
      default -> throw fail("expected LEADING or TRAILING");
    }
    i++;
    it.signSet = true;
    if (skipWord("SEPARATE")) {
      it.signSeparate = true;
      skipWord("CHARACTER");
    }
  }

  private int integer(String what) {
    Token t = next();
    if (!Parser.isNumber(t.text)) {
      int l = t.line;
      int c = t.col;
      if (t.text.isEmpty()) {
        int[] p = here();
        l = p[0];
        c = p[1];
      }
      throw err(l, c, what + " must be an unsigned integer");
    }
    return Integer.parseInt(t.text);
  }

  private void occurs(Item it) {
    Occurs o = new Occurs();
    int[] at = here();
    int n = integer("OCCURS count");
    o.min = n;
    o.max = n;
    boolean to = false;
    if (skipWord("TO")) {
      to = true;
      o.max = integer("OCCURS maximum");
    }
    skipWord("TIMES");
    if (skipWord("DEPENDING")) {
      skipWord("ON");
      o.dependingOn = reference();
      if (!to) {
        o.min = zeroMin ? 0 : 1; // OCCURS n DEPENDING ON: minimum assumed 1 (IBM Language Reference)
      }
    } else if (to) {
      throw err(at[0], at[1], "OCCURS n TO m needs DEPENDING ON");
    }
    if (o.max > Limits.MAX_OCCURS || o.max < 1 || o.min > o.max || (o.min < 1 && !o.isVariable())) {
      throw err(
          at[0], at[1],
          "OCCURS counts " + o.min + " to " + o.max + " outside 1 to " + Limits.MAX_OCCURS);
    }
    while (more()) {
      String w = peekUp();
      if (w.equals("ASCENDING") || w.equals("DESCENDING")) {
        i++;
        skipWord("KEY");
        skipIs();
        for (String name : names()) {
          o.keys.add(new Key(name, w.equals("DESCENDING")));
        }
      } else if (w.equals("INDEXED")) {
        i++;
        skipWord("BY");
        o.indexes.addAll(names());
      } else {
        break;
      }
    }
    it.occurs = o;
  }

  /** Reads one or more data names, dropping OF/IN qualification. */
  private List<String> names() {
    List<String> out = new ArrayList<>();
    while (more() && !isClauseWord(peekUp())) {
      out.add(next().text.toUpperCase(Locale.ROOT));
      while (peekUp().equals("OF") || peekUp().equals("IN")) {
        i += 2;
      }
    }
    if (out.isEmpty()) {
      throw fail("a data name is expected");
    }
    return out;
  }

  /** Reads "name [OF|IN name]..." innermost first. */
  List<String> reference() {
    Token t = next();
    if (t.type != Token.Type.WORD || t.text.isEmpty()) {
      int l = t.line;
      int c = t.col;
      if (t.text.isEmpty()) {
        int[] p = here();
        l = p[0];
        c = p[1];
      }
      throw err(l, c, "a data name is expected");
    }
    List<String> ref = new ArrayList<>();
    ref.add(t.text.toUpperCase(Locale.ROOT));
    while (peekUp().equals("OF") || peekUp().equals("IN")) {
      i++;
      Token q = next();
      if (q.type != Token.Type.WORD || q.text.isEmpty()) {
        throw err(q.line, q.col, "a qualifier is expected");
      }
      ref.add(q.text.toUpperCase(Locale.ROOT));
    }
    return ref;
  }

  private boolean literalStarts() {
    Token t = peek();
    if (t.text.isEmpty()) {
      return false;
    }
    if (t.type == Token.Type.LIT) {
      return true;
    }
    String w = t.text.toUpperCase(Locale.ROOT);
    if (FIGURATIVES.containsKey(w) || w.equals("ALL")) {
      return true;
    }
    char c = t.text.charAt(0);
    return (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.';
  }

  /** Reads "[IS|ARE] value [THRU value] ..." for VALUE. */
  List<ValueRange> values(Token at) {
    skipIs();
    skipWord("ARE");
    List<ValueRange> out = new ArrayList<>();
    while (literalStarts()) {
      if (out.size() >= Limits.MAX_VALUES) {
        throw fail("more than MaxValues values");
      }
      Literal lit = literal();
      Literal thru = null;
      String w = peekUp();
      if (w.equals("THRU") || w.equals("THROUGH")) {
        i++;
        thru = literal();
      }
      out.add(new ValueRange(lit, thru));
    }
    if (out.isEmpty()) {
      throw err(at.line, at.col, "VALUE needs a literal");
    }
    return out;
  }

  private Literal literal() {
    Token t = next();
    if (t.text.isEmpty()) {
      int[] p = here();
      throw err(p[0], p[1], "a literal is expected");
    }
    String w = t.text.toUpperCase(Locale.ROOT);
    if (w.equals("ALL")) {
      Literal inner = literal();
      if (inner.kind() == LitKind.NUMBER) {
        throw err(t.line, t.col, "ALL needs a string or a figurative constant");
      }
      return new Literal(inner.kind(), inner.text(), inner.number(), true, t.line, t.col);
    }
    String fig = FIGURATIVES.get(w);
    if (fig != null && t.type == Token.Type.WORD) {
      return new Literal(LitKind.FIGURATIVE, fig, Num.ZERO, false, t.line, t.col);
    }
    if (t.type == Token.Type.LIT) {
      String[] parts = Replacing.literalParts(t.text);
      String pre = parts[0];
      String body = parts[1];
      switch (pre) {
        case "", "N", "G", "NX", "GX", "Z" -> {
          return new Literal(
              LitKind.STRING, pre.equals("Z") ? body + "\0" : body, Num.ZERO, false, t.line, t.col);
        }
        case "X", "H" -> {
          return new Literal(LitKind.HEX, hexBytes(body, t), Num.ZERO, false, t.line, t.col);
        }
        default -> throw err(t.line, t.col, "unsupported literal prefix " + pre);
      }
    }
    try {
      return new Literal(LitKind.NUMBER, t.text, Num.parse(t.text), false, t.line, t.col);
    } catch (FormatException e) {
      throw err(t.line, t.col, "invalid literal \"" + t.text + "\"");
    }
  }

  /** Decodes hex digits to a string of one char per byte. */
  private static String hexBytes(String body, Token t) {
    if (body.length() % 2 != 0) {
      throw err(t.line, t.col, "invalid hexadecimal literal");
    }
    StringBuilder sb = new StringBuilder(body.length() / 2);
    for (int k = 0; k < body.length(); k += 2) {
      int hi = Character.digit(body.charAt(k), 16);
      int lo = Character.digit(body.charAt(k + 1), 16);
      if (hi < 0 || lo < 0 || body.charAt(k) > 'f' || body.charAt(k + 1) > 'f') {
        throw err(t.line, t.col, "invalid hexadecimal literal");
      }
      sb.append((char) (hi * 16 + lo));
    }
    return sb.toString();
  }
}
