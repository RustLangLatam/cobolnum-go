package io.github.rustlanglatam.cobolnum.copybook;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Set;

/** Splits source text into tokens. It is the only place that knows about columns. */
final class Lexer {
  private static final Set<String> LITERAL_PREFIXES =
      Set.of("X", "H", "N", "NX", "Z", "B", "BX", "G", "GX");
  private static final int MARGIN = 72;

  private Format format;
  private final List<Token> toks = new ArrayList<>();
  private boolean openLit;
  private char quote;
  private boolean gap;
  /** Makes '(', ')' and ':' tokens of their own (used by ApplyReplacing). */
  private final boolean split;

  private Lexer(Format format, boolean split) {
    this.format = format;
    this.split = split;
  }

  static List<Token> lex(String src, Format format) {
    return lex(src, format, false);
  }

  static List<Token> lex(String src, Format format, boolean split) {
    if (src.length() > Limits.MAX_SOURCE) {
      throw new CopybookSyntaxException("source larger than MaxSource");
    }
    Lexer lx = new Lexer(format, split);
    int lineNo = 0;
    int pos = 0;
    while (pos < src.length()) {
      int nl = src.indexOf('\n', pos);
      String line;
      if (nl >= 0) {
        line = src.substring(pos, nl);
        pos = nl + 1;
      } else {
        line = src.substring(pos);
        pos = src.length();
      }
      lineNo++;
      if (line.endsWith("\r")) {
        line = line.substring(0, line.length() - 1);
      }
      lx.line(line, lineNo);
    }
    if (lx.openLit) {
      Token last = lx.toks.get(lx.toks.size() - 1);
      throw err(last.line, last.col, "unterminated literal");
    }
    return lx.toks;
  }

  static CopybookSyntaxException err(int line, int col, String message) {
    return new CopybookSyntaxException(line, col, message);
  }

  static boolean isBlank(char c) {
    return c == ' ' || c == '\t' || c == '\r' || c == '\f';
  }

  private static String trimLeft(String s) {
    int i = 0;
    while (i < s.length() && (s.charAt(i) == ' ' || s.charAt(i) == '\t')) {
      i++;
    }
    return s.substring(i);
  }

  private void emit(Token t) {
    t.sp = gap;
    gap = false;
    toks.add(t);
  }

  private Token last() {
    return toks.get(toks.size() - 1);
  }

  private void line(String line, int no) {
    String area = line;
    int base = 1;
    boolean continuation = false;
    String d = trimLeft(line);
    if (d.startsWith(">>") && !openLit) {
      directive(d);
      return;
    }
    if (format == Format.FIXED) {
      if (line.length() < 7) {
        if (openLit) {
          throw err(no, 1, "continuation line expected for an open literal");
        }
        return;
      }
      char ind = line.charAt(6);
      switch (ind) {
        case '*', '/', 'D', 'd' -> {
          if (openLit) {
            throw err(no, 7, "continuation line expected for an open literal");
          }
          return;
        }
        case '-' -> continuation = true;
        case ' ' -> { }
        default -> throw err(no, 7, "invalid indicator '" + ind + "' in column 7");
      }
      int end = Math.min(line.length(), MARGIN);
      area = line.substring(7, end);
      base = 8;
      if (openLit && !continuation) {
        if (area.isBlank()) {
          return;
        }
        throw err(no, 7, "literal is open: a continuation line must have '-' in column 7");
      }
    } else if (line.startsWith("*")) {
      return;
    }
    String trimmed = trimLeft(area);
    if (trimmed.startsWith(">>")) {
      directive(trimmed);
      return;
    }
    scan(area, no, base, continuation);
  }

  /** Handles ">>SOURCE FORMAT IS FREE" and "... FIXED"; any other directive is ignored. */
  private void directive(String s) {
    String[] f = s.substring(2).toUpperCase(Locale.ROOT).trim().split("\\s+");
    if (f.length >= 2 && f[0].equals("SOURCE")) {
      switch (f[f.length - 1]) {
        case "FREE" -> format = Format.FREE;
        case "FIXED" -> format = Format.FIXED;
        default -> { }
      }
    }
  }

  private void scan(String s, int no, int base, boolean continuation) {
    int i = 0;
    if (!openLit) {
      gap = true;
    }
    if (openLit) {
      while (i < s.length() && isBlank(s.charAt(i))) {
        i++;
      }
      if (i >= s.length() || s.charAt(i) != quote) {
        throw err(no, base + i, "continuation of a literal must start with " + quote);
      }
      i++;
      Token tok = last();
      int[] r = litBody(s, i, tok);
      i = r[0];
      openLit = r[1] == 0;
      if (openLit) {
        padOpen(s, tok, base);
        return;
      }
    } else if (continuation) {
      while (i < s.length() && isBlank(s.charAt(i))) {
        i++;
      }
      if (i < s.length()
          && !toks.isEmpty()
          && last().type == Token.Type.WORD
          && lastEndsAtMargin()) {
        int j = i;
        while (j < s.length() && !isBlank(s.charAt(j)) && s.charAt(j) != '"' && s.charAt(j) != '\'') {
          j++;
        }
        last().text += s.substring(i, j);
        i = j;
      }
    }
    while (i < s.length()) {
      char c = s.charAt(i);
      if (isBlank(c)) {
        gap = true;
        i++;
      } else if (format == Format.FREE && c == '*' && i + 1 < s.length() && s.charAt(i + 1) == '>') {
        return;
      } else if ((c == ',' || c == ';') && (i + 1 >= s.length() || isBlank(s.charAt(i + 1)))) {
        gap = true;
        i++;
      } else if (split && (c == '(' || c == ')' || c == ':')) {
        emit(new Token(Token.Type.WORD, s.substring(i, i + 1), no, base + i));
        i++;
      } else if (c == '.' && (i + 1 >= s.length() || isBlank(s.charAt(i + 1)))) {
        emit(new Token(Token.Type.PERIOD, ".", no, base + i));
        i++;
      } else {
        i = word(s, i, no, base);
      }
      if (toks.size() > Limits.MAX_TOKENS) {
        throw err(no, base + i, "too many tokens");
      }
    }
  }

  /** Reports whether the last token ended at column 72, the only case in which a word continues. */
  private boolean lastEndsAtMargin() {
    Token t = last();
    return format == Format.FIXED && t.col + t.text.length() - 1 == MARGIN;
  }

  /** Scans one word or literal starting at s[i]. */
  private int word(String s, int start, int no, int base) {
    int i = start;
    while (i < s.length() && !isBlank(s.charAt(i))) {
      char c = s.charAt(i);
      if (c == '"' || c == '\'') {
        return literal(s, start, i, no, base);
      }
      if ((c == ',' || c == ';') && (i + 1 >= s.length() || isBlank(s.charAt(i + 1)))) {
        break;
      }
      if (split && (c == '(' || c == ')' || c == ':')) {
        break;
      }
      i++;
    }
    String text = s.substring(start, i);
    if (text.length() > Limits.MAX_TOKEN_LEN) {
      throw err(no, base + start, "token longer than MaxTokenLen");
    }
    boolean period = false;
    if (text.endsWith(".")
        && text.length() > 1
        && (i >= s.length() || isBlank(s.charAt(i)) || s.charAt(i) == ',' || s.charAt(i) == ';')) {
      text = text.substring(0, text.length() - 1);
      period = true;
    }
    emit(new Token(Token.Type.WORD, text, no, base + start));
    if (period) {
      emit(new Token(Token.Type.PERIOD, ".", no, base + i - 1));
    }
    return i;
  }

  /** Scans a literal whose quote is at s[q]; s[start:q] is its prefix. */
  private int literal(String s, int startIn, int q, int no, int base) {
    int start = startIn;
    if (q > start && !LITERAL_PREFIXES.contains(s.substring(start, q).toUpperCase(Locale.ROOT))) {
      emit(new Token(Token.Type.WORD, s.substring(start, q), no, base + start));
      start = q;
    }
    emit(new Token(Token.Type.LIT, s.substring(start, q + 1), no, base + start));
    Token p = last();
    quote = s.charAt(q);
    int[] r = litBody(s, q + 1, p);
    if (r[1] == 0) {
      if (format == Format.FREE) {
        throw err(no, base + start, "unterminated literal");
      }
      openLit = true;
      padOpen(s, p, base);
      return s.length();
    }
    return r[0];
  }

  /**
   * Appends literal text from s[i:] to the token. Returns the index after the closing quote
   * and 1 when the literal closed on this line, else 0.
   */
  private int[] litBody(String s, int from, Token tok) {
    int i = from;
    char q = quote;
    StringBuilder b = new StringBuilder(tok.text);
    while (i < s.length()) {
      char c = s.charAt(i);
      b.append(c);
      i++;
      if (c == q) {
        if (i < s.length() && s.charAt(i) == q) {
          b.append(q);
          i++;
          continue;
        }
        tok.text = b.toString();
        if (tok.text.length() > Limits.MAX_TOKEN_LEN) {
          throw err(tok.line, tok.col, "token longer than MaxTokenLen");
        }
        return new int[] {i, 1};
      }
      if (b.length() > Limits.MAX_TOKEN_LEN + 2) {
        throw err(tok.line, tok.col, "token longer than MaxTokenLen");
      }
    }
    tok.text = b.toString();
    return new int[] {i, 0};
  }

  /** Pads an open literal to column 72: a line that ends inside a literal is padded with spaces. */
  private void padOpen(String s, Token tok, int base) {
    if (format == Format.FIXED) {
      int n = MARGIN - (base - 1) - s.length();
      if (n > 0) {
        tok.text += " ".repeat(n);
      }
    }
  }
}
