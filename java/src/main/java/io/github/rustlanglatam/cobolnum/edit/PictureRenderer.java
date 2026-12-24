package io.github.rustlanglatam.cobolnum.edit;

import io.github.rustlanglatam.cobolnum.Dec;
import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.Pic;
import io.github.rustlanglatam.cobolnum.Rounding;
import java.util.Locale;

/** Edits digits into a numeric-edited receiver, and reads edited text back (de-editing). */
final class PictureRenderer {
  private PictureRenderer() {}

  /** The stored digits of a value, zero-padded to its picture, and its sign. */
  record Digits(String digits, boolean negative) {}

  static Digits digitsOf(Dec d) {
    String s = d.plain();
    boolean neg = s.startsWith("-");
    if (neg) {
      s = s.substring(1);
    }
    Pic pic = d.pic();
    int dot = s.indexOf('.');
    if (dot >= 0) {
      s = s.substring(0, dot) + s.substring(dot + 1);
    }
    if (pic.scale() < 0 && !s.equals("0")) {
      s = s.substring(0, s.length() + pic.scale());
    }
    if (s.length() > pic.digits()) {
      s = s.substring(s.length() - pic.digits());
    }
    if (s.length() < pic.digits()) {
      s = "0".repeat(pic.digits() - s.length()) + s;
    }
    return new Digits(s, neg);
  }

  private static boolean isAllZero(String digits) {
    return digits.chars().allMatch(c -> c == '0');
  }

  private static char signChar(char sym, boolean neg) {
    if (neg) {
      return '-';
    }
    return sym == '+' ? '+' : ' ';
  }

  /** Mutable state of one render pass. */
  private static final class State {
    boolean suppress = true;
    int first = -1;

    void shown(int i) {
      suppress = false;
      if (first < 0) {
        first = i;
      }
    }
  }

  /** Edits digits (exactly ip + dp of them) into the receiver. */
  static String render(Picture p, String digits, boolean negative) {
    boolean zero = isAllZero(digits);
    boolean neg = negative && !zero;
    int n = p.pos.size();
    char[] out = new char[n];
    if (zero && p.opt.isBlankWhenZero()) {
      return " ".repeat(n);
    }
    char pad = p.star ? '*' : ' ';
    State st = new State();
    int j = 0;
    for (int i = 0; i < n; i++) {
      Position ps = p.pos.get(i);
      boolean afterPoint = j >= p.ip;
      switch (ps.kind()) {
        case NINE -> {
          out[i] = digits.charAt(j++);
          st.shown(i);
        }
        case Z, STAR, FLOAT -> {
          char d = digits.charAt(j++);
          if (st.suppress && d == '0' && !(afterPoint && !zero)) {
            out[i] = pad;
          } else {
            out[i] = d;
            st.shown(i);
          }
        }
        case FLOAT_LEAD -> out[i] = pad;
        case INS -> {
          out[i] = ps.ch();
          if ((ps.ch() == ',' || ps.ch() == '.' || ps.ch() == ' ') && st.suppress) {
            out[i] = pad;
          }
        }
        case POINT -> {
          out[i] = ps.ch();
          if (!zero && st.first < 0) {
            st.shown(i);
          }
        }
        case CUR -> out[i] = ps.ch();
        case SIGN_LEAD, SIGN_TRAIL -> out[i] = signChar(ps.ch(), neg);
        case CR, DB -> out[i] = neg ? ps.ch() : ' ';
        default -> { }
      }
    }
    if (st.suppress && zero) {
      return allSuppressed(p, out, pad);
    }
    if (!p.fsym.isEmpty() && st.first >= 0) {
      placeFloating(p, out, st.first, neg);
    }
    return new String(out);
  }

  private static void placeFloating(Picture p, char[] out, int first, boolean neg) {
    String sym = p.fsym;
    if (p.fsign) {
      sym = String.valueOf(signChar(p.fsym.charAt(0), neg));
    }
    // The symbol stands immediately left of the first position that shows something,
    // but never to the right of the floating string itself.
    int end = Math.min(first, p.fend + 1);
    // 0 and / insertion characters are never replaced (GnuCOBOL): the symbol stands to their left.
    while (end > 0
        && p.pos.get(end - 1).kind() == Kind.INS
        && (p.pos.get(end - 1).ch() == '0' || p.pos.get(end - 1).ch() == '/')) {
      end--;
    }
    if (end < p.fstart + sym.length()) {
      end = p.fstart + sym.length();
    }
    sym.getChars(0, sym.length(), out, end - sym.length());
  }

  /** The result when no digit position showed a digit: Z gives spaces, * gives asterisks except at the point. */
  private static String allSuppressed(Picture p, char[] out, char pad) {
    for (int i = 0; i < out.length; i++) {
      if (p.pos.get(i).kind() == Kind.POINT && pad == '*') {
        continue;
      }
      out[i] = pad;
    }
    return new String(out);
  }

  private static InvalidSourceException bad(String s, int i) {
    return new InvalidSourceException(
        "edit: invalid source value: \"" + s + "\" at position " + i);
  }

  private static boolean floatChar(Picture p, char c) {
    if (p.fsign) {
      return c == '+' || c == '-' || c == ' ';
    }
    return p.fsym.indexOf(c) >= 0;
  }

  static Dec deedit(Picture p, String s) {
    if (p.cat != Category.NUMERIC_EDITED) {
      throw new ReceiverCategoryException(
          "edit: receiver category does not accept this source: " + p.cat + " receiver");
    }
    if (s.length() != p.pos.size()) {
      throw new InvalidSourceException(
          "edit: invalid source value: " + s.length() + " characters for a picture of "
              + p.pos.size());
    }
    if (s.chars().allMatch(c -> c == ' ')) {
      return p.pic.zero();
    }
    StringBuilder digits = new StringBuilder();
    boolean neg = false;
    for (int i = 0; i < p.pos.size(); i++) {
      Position ps = p.pos.get(i);
      char c = s.charAt(i);
      switch (ps.kind()) {
        case NINE -> {
          if (c < '0' || c > '9') {
            throw bad(s, i);
          }
          digits.append(c);
        }
        case Z, STAR, FLOAT -> {
          if (c >= '0' && c <= '9') {
            digits.append(c);
          } else if (c == ' ' || c == '*' || (ps.kind() == Kind.FLOAT && floatChar(p, c))) {
            digits.append('0');
            neg = neg || (ps.kind() == Kind.FLOAT && c == '-');
          } else {
            throw bad(s, i);
          }
        }
        case INS ->
            // a floating sign may stand where an insertion character would be
            neg = neg || (p.fsign && i <= p.fend && c == '-');
        case FLOAT_LEAD -> {
          if (c != ' ' && c != '*' && !floatChar(p, c)) {
            throw bad(s, i);
          }
          neg = neg || c == '-';
        }
        case SIGN_LEAD, SIGN_TRAIL -> {
          if (c == '-') {
            neg = true;
          } else if (!(c == '*' || (c == ' ' && ps.ch() == '-') || (c == '+' && ps.ch() == '+'))) {
            throw bad(s, i);
          }
        }
        case CR, DB -> {
          if (ps.ch() != 'C' && ps.ch() != 'D') {
            continue; // the second character is read with the first
          }
          String pair = s.substring(i, i + 2).toUpperCase(Locale.ROOT);
          if (pair.equals("  ") || pair.equals("**")) {
            continue;
          }
          if (pair.equals("" + ps.ch() + p.pos.get(i + 1).ch())) {
            neg = true;
          } else {
            throw bad(s, i);
          }
        }
        default -> { }
      }
    }
    if (digits.length() == 0) {
      throw bad(s, 0);
    }
    // A trailing P stands for integer zeros that are never stored.
    String text = digits.substring(0, p.ip) + "0".repeat(p.pscl);
    if (p.dp > 0) {
      text += "." + digits.substring(p.ip);
    }
    if (p.ip == 0) {
      text = "0" + text;
    }
    Num num = Num.parse((neg ? "-" : "") + text);
    return p.pic.store(num, Rounding.TRUNCATION).value();
  }
}
