package io.github.rustlanglatam.cobolnum.copybook;

import static io.github.rustlanglatam.cobolnum.copybook.Lexer.err;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/** The COPY ... REPLACING phrase: reading it, and applying it to library text. */
final class Replacing {
  private Replacing() {}

  /** A replacement pair with its operands lexed. */
  private record Compiled(Match mode, List<Token> from, List<Token> to) {
    /** Result of a match: tokens consumed and replacement text. */
    record Hit(int consumed, String text) {}

    /** Tries the pair at toks[i]; null when it does not match. */
    Hit match(List<Token> toks, int i) {
      if (mode == Match.WHOLE) {
        if (i + from.size() > toks.size()) {
          return null;
        }
        for (int k = 0; k < from.size(); k++) {
          if (!sameToken(from.get(k), toks.get(i + k))) {
            return null;
          }
        }
        StringBuilder b = new StringBuilder();
        for (int k = 0; k < to.size(); k++) {
          if (k > 0 && to.get(k).sp) {
            b.append(' ');
          }
          b.append(to.get(k).text);
        }
        return new Hit(from.size(), b.toString());
      }
      // A partial replacement works on a whole glued word, such as :TAG:-ID, which the
      // lexer split at the colons.
      if (i > 0 && !toks.get(i).sp && toks.get(i - 1).type == Token.Type.WORD) {
        return null;
      }
      int n = 0;
      StringBuilder word = new StringBuilder();
      for (int j = i;
          j < toks.size() && toks.get(j).type == Token.Type.WORD && (j == i || !toks.get(j).sp);
          j++) {
        word.append(toks.get(j).text);
        n++;
      }
      String w = from.get(0).text;
      if (n == 0 || word.length() < w.length()) {
        return null;
      }
      String repl = to.size() == 1 ? to.get(0).text : "";
      String ws = word.toString();
      if (mode == Match.LEADING && ws.substring(0, w.length()).equalsIgnoreCase(w)) {
        return new Hit(n, repl + ws.substring(w.length()));
      }
      if (mode == Match.TRAILING
          && ws.substring(ws.length() - w.length()).equalsIgnoreCase(w)) {
        return new Hit(n, ws.substring(0, ws.length() - w.length()) + repl);
      }
      return null;
    }
  }

  private record Piece(String text, int line, boolean sp) {}

  static String apply(String src, Format format, List<Replacement> reps) {
    if (reps.size() > Limits.MAX_REPLACEMENTS) {
      throw new CopybookSyntaxException("too many replacement pairs");
    }
    List<Token> toks = Lexer.lex(src, format, true);
    if ((long) toks.size() * (reps.size() + 1) > 1 << 26) {
      throw new CopybookSyntaxException("source and REPLACING phrase too large");
    }
    List<Compiled> cs = new ArrayList<>();
    for (Replacement r : reps) {
      cs.add(compile(r));
    }
    List<Piece> out = new ArrayList<>();
    for (int i = 0; i < toks.size(); ) {
      Compiled.Hit hit = null;
      for (Compiled c : cs) {
        hit = c.match(toks, i);
        if (hit != null) {
          break;
        }
      }
      Token t = toks.get(i);
      if (hit != null) {
        if (!hit.text().isEmpty()) {
          out.add(new Piece(hit.text(), t.line, t.sp));
        }
        i += hit.consumed();
      } else {
        out.add(new Piece(t.text, t.line, t.sp));
        i++;
      }
    }
    StringBuilder b = new StringBuilder();
    int line = 1;
    boolean start = true;
    for (Piece p : out) {
      while (line < p.line()) {
        b.append('\n');
        line++;
        start = true;
      }
      if (!start && p.sp()) {
        b.append(' ');
      }
      b.append(p.text());
      start = false;
    }
    b.append('\n');
    return b.toString();
  }

  /** Reports text that the lexer would drop: a comment, or a line that starts with a directive. */
  private static boolean hasCommentOrDirective(String s) {
    for (String line : s.split("\n", -1)) {
      if (line.startsWith("*") || line.stripLeading().startsWith(">>")) {
        return true;
      }
      char q = 0;
      for (int i = 0; i < line.length(); i++) {
        char c = line.charAt(i);
        if (q != 0) {
          if (c == q) {
            q = 0;
          }
        } else if (c == '"' || c == '\'') {
          q = c;
        } else if (c == '*' && i + 1 < line.length() && line.charAt(i + 1) == '>') {
          return true;
        }
      }
    }
    return false;
  }

  private static Compiled compile(Replacement r) {
    if (hasCommentOrDirective(r.from()) || hasCommentOrDirective(r.to())) {
      throw new CopybookSyntaxException("REPLACING text contains a comment or a compiler directive");
    }
    boolean split = r.match() == Match.WHOLE;
    List<Token> from = Lexer.lex(r.from(), Format.FREE, split);
    List<Token> to = Lexer.lex(r.to(), Format.FREE, split);
    if (from.isEmpty()) {
      throw new CopybookSyntaxException("REPLACING: empty From text");
    }
    if (r.match() != Match.WHOLE
        && (from.size() != 1
            || from.get(0).type != Token.Type.WORD
            || to.size() > 1
            || (to.size() == 1 && to.get(0).type != Token.Type.WORD))) {
      throw new CopybookSyntaxException(
          "REPLACING LEADING and TRAILING take a single word on each side");
    }
    return new Compiled(r.match(), from, to);
  }

  private static boolean sameToken(Token a, Token b) {
    if (a.type != b.type) {
      return false;
    }
    switch (a.type) {
      case WORD:
        return a.text.equalsIgnoreCase(b.text);
      case LIT:
        String[] pa = literalParts(a.text);
        String[] pb = literalParts(b.text);
        return pa[0].equals(pb[0]) && pa[1].equals(pb[1]);
      default:
        return true;
    }
  }

  /**
   * Splits a literal token into its upper-case prefix and its content, with the delimiters
   * removed and doubled quotes folded.
   */
  static String[] literalParts(String s) {
    int q = -1;
    for (int i = 0; i < s.length(); i++) {
      if (s.charAt(i) == '"' || s.charAt(i) == '\'') {
        q = i;
        break;
      }
    }
    if (q < 0) {
      return new String[] {"", s};
    }
    char d = s.charAt(q);
    String body = s.substring(q + 1, s.length() - 1);
    return new String[] {
      s.substring(0, q).toUpperCase(Locale.ROOT), body.replace("" + d + d, "" + d)
    };
  }

  /** Reads REPLACING text into pairs. */
  static List<Replacement> parse(String clause) {
    PhraseReader p = new PhraseReader(clause);
    List<Replacement> out = new ArrayList<>();
    if (p.peekWord().equalsIgnoreCase("REPLACING")) {
      p.word();
    }
    while (true) {
      p.skip();
      if (p.atEnd()) {
        break;
      }
      if (out.size() >= Limits.MAX_REPLACEMENTS) {
        throw p.error("too many replacement pairs");
      }
      Match match = Match.WHOLE;
      String w = p.peekWord();
      if (w.equalsIgnoreCase("LEADING") || w.equalsIgnoreCase("TRAILING")) {
        p.word();
        match = w.equalsIgnoreCase("TRAILING") ? Match.TRAILING : Match.LEADING;
      }
      String from = p.operand();
      if (from.isBlank()) {
        throw p.error("the text to replace is empty");
      }
      if (!p.peekWord().equalsIgnoreCase("BY")) {
        throw p.error("expected BY");
      }
      p.word();
      out.add(new Replacement(from, p.operand(), match));
    }
    if (out.isEmpty()) {
      throw p.error("REPLACING phrase has no pairs");
    }
    return out;
  }

  /** A cursor over the text of a REPLACING phrase. */
  private static final class PhraseReader {
    private final String s;
    private int i;
    private int line = 1;
    private int col = 1;

    PhraseReader(String s) {
      this.s = s;
    }

    CopybookSyntaxException error(String msg) {
      return err(line, col, msg);
    }

    void advance(int n) {
      for (int k = n; k > 0 && i < s.length(); k--) {
        if (s.charAt(i) == '\n') {
          line++;
          col = 1;
        } else {
          col++;
        }
        i++;
      }
    }

    void skip() {
      while (i < s.length() && (Lexer.isBlank(s.charAt(i)) || s.charAt(i) == '\n')) {
        advance(1);
      }
    }

    boolean atEnd() {
      return i >= s.length() || (s.charAt(i) == '.' && s.substring(i + 1).isBlank());
    }

    String peekWord() {
      int si = i;
      int sl = line;
      int sc = col;
      String w = word();
      i = si;
      line = sl;
      col = sc;
      return w;
    }

    String word() {
      skip();
      int j = i;
      while (j < s.length() && !Lexer.isBlank(s.charAt(j)) && s.charAt(j) != '\n') {
        j++;
      }
      String w = s.substring(i, j);
      advance(j - i);
      return w;
    }

    String operand() {
      skip();
      if (i >= s.length()) {
        throw error("operand expected");
      }
      if (s.startsWith("==", i)) {
        int end = s.indexOf("==", i + 2);
        if (end < 0) {
          throw error("unterminated pseudo-text");
        }
        String text = s.substring(i + 2, end);
        advance(end - i + 2);
        return text;
      }
      char c = s.charAt(i);
      if (c == '"' || c == '\'') {
        int j = i + 1;
        while (j < s.length()) {
          if (s.charAt(j) == c) {
            if (j + 1 < s.length() && s.charAt(j + 1) == c) {
              j += 2;
              continue;
            }
            break;
          }
          j++;
        }
        if (j >= s.length()) {
          throw error("unterminated literal");
        }
        String text = s.substring(i, j + 1);
        advance(j + 1 - i);
        return text;
      }
      return word();
    }
  }
}
