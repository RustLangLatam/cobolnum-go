package io.github.rustlanglatam.cobolnum.edit;

import io.github.rustlanglatam.cobolnum.InvalidPictureException;
import io.github.rustlanglatam.cobolnum.Pic;

/** Reads PICTURE strings: tokenizing, validation of numeric-edited pictures and layout. */
final class PictureParser {
  /** Bounds the expanded length of a picture (a resource guard, Chosen). */
  private static final int MAX_SIZE = 1 << 16;

  // Token codes after repetition expansion.
  static final char T_CR = 'c';
  static final char T_DB = 'd';
  static final char T_CUR = '$';
  static final char T_POINT = 'p';
  static final char T_GROUP = 'g';

  private static final int ROLE_NONE = 0;
  private static final int ROLE_LEAD = 1;
  private static final int ROLE_FLOAT = 2;

  private PictureParser() {}

  static PictureException perr(String message) {
    return new PictureException("edit: invalid picture: " + message);
  }

  private static boolean printable(char c) {
    return c >= 0x21 && c <= 0x7e;
  }

  /** Validated currency: the string and its picture symbol. */
  private record Currency(String str, char sym) {}

  private static Currency currency(EditOptions o) {
    String str = o.currency().isEmpty() ? "$" : o.currency();
    for (int i = 0; i < str.length(); i++) {
      if (!printable(str.charAt(i))) {
        throw perr("currency string \"" + str + "\" has a character outside printable ASCII");
      }
    }
    char sym = o.currencySymbol();
    if (sym == 0) {
      if (str.length() != 1) {
        throw perr("a currency string of " + str.length() + " characters needs a CurrencySymbol");
      }
      sym = str.charAt(0);
    }
    if (sym >= 'a' && sym <= 'z') {
      sym = (char) (sym - ('a' - 'A'));
    }
    if (!printable(sym)
        || (sym >= '0' && sym <= '9')
        || "ABCDENPRSVXZ+-,.*/;()\"'=".indexOf(sym) >= 0) {
      throw perr("'" + sym + "' cannot be a currency picture symbol");
    }
    return new Currency(str, sym);
  }

  /** Expands repetition counts and folds case: one char per symbol. */
  private static String tokenize(String s, char sym, boolean dpc) {
    if (s.isEmpty()) {
      throw perr("empty picture");
    }
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < s.length(); i++) {
      char c = s.charAt(i);
      if (c >= 'a' && c <= 'z') {
        c = (char) (c - ('a' - 'A'));
      }
      char tok;
      if (c == sym) {
        tok = T_CUR;
      } else if (c == 'C' || c == 'D') {
        char want = c == 'D' ? 'B' : 'R';
        if (i + 1 >= s.length() || Character.toUpperCase(s.charAt(i + 1)) != want) {
          throw perr(c + " must be followed by " + want);
        }
        i++;
        tok = c == 'D' ? T_DB : T_CR;
        if (i + 1 < s.length() && s.charAt(i + 1) == '(') {
          throw perr("CR and DB cannot be repeated");
        }
      } else if (c == '.' || c == ',') {
        tok = (c == '.') != dpc ? T_POINT : T_GROUP;
      } else if ("9Z*+-B0/VPSXA".indexOf(c) >= 0) {
        tok = c;
      } else {
        throw perr("character '" + s.charAt(i) + "' is not a PICTURE symbol");
      }
      int n = 1;
      if (i + 1 < s.length() && s.charAt(i + 1) == '(') {
        int j = i + 2;
        int v = 0;
        for (; j < s.length() && s.charAt(j) >= '0' && s.charAt(j) <= '9'; j++) {
          v = v * 10 + (s.charAt(j) - '0');
          if (v > MAX_SIZE) {
            throw perr("repetition count exceeds " + MAX_SIZE);
          }
        }
        if (j >= s.length() || s.charAt(j) != ')' || j == i + 2) {
          throw perr("malformed repetition count");
        }
        if (v == 0) {
          throw perr("repetition count must be at least 1");
        }
        n = v;
        i = j;
      }
      if (out.length() + n > MAX_SIZE) {
        throw perr("picture longer than " + MAX_SIZE + " characters");
      }
      for (; n > 0; n--) {
        out.append(tok);
      }
    }
    return out.toString();
  }

  static Picture parse(String pic, EditOptions opt) {
    Currency cur = currency(opt);
    String toks = tokenize(pic, cur.sym(), opt.isDecimalPointComma());
    Picture p = new Picture();
    p.opt = opt;
    p.cur = cur.str();
    p.point = opt.isDecimalPointComma() ? ',' : '.';
    boolean hasText = false;
    boolean hasEdit = false;
    for (int i = 0; i < toks.length(); i++) {
      switch (toks.charAt(i)) {
        case 'X', 'A' -> hasText = true;
        case '9', 'S', 'V', 'P' -> { }
        default -> hasEdit = true;
      }
    }
    if (hasText) {
      parseText(p, toks);
    } else if (hasEdit) {
      new EditedParser(p, toks).parse();
    } else {
      parseNumeric(p, toks);
    }
    if (opt.isJustifiedRight()
        && p.cat != Category.ALPHABETIC
        && p.cat != Category.ALPHANUMERIC) {
      throw perr("JUSTIFIED RIGHT applies to alphabetic and alphanumeric items only");
    }
    if (opt.isBlankWhenZero() && p.cat != Category.NUMERIC_EDITED) {
      throw perr("BLANK WHEN ZERO applies to numeric-edited items only");
    }
    if (opt.isBlankWhenZero() && p.star) {
      throw perr("BLANK WHEN ZERO cannot be used with the asterisk");
    }
    return p;
  }

  private static void parseText(Picture p, String toks) {
    boolean allA = true;
    boolean ins = false;
    for (int i = 0; i < toks.length(); i++) {
      char t = toks.charAt(i);
      switch (t) {
        case 'X', '9' -> {
          allA = false;
          p.pos.add(new Position(Kind.TEXT, t));
        }
        case 'A' -> p.pos.add(new Position(Kind.TEXT, t));
        case 'B' -> {
          ins = true;
          p.pos.add(new Position(Kind.INS, ' '));
        }
        case '0', '/' -> {
          ins = true;
          p.pos.add(new Position(Kind.INS, t));
        }
        default ->
            throw perr(
                "symbol \"" + displayTok(t) + "\" is not allowed in an alphabetic or"
                    + " alphanumeric picture");
      }
    }
    p.cat = ins ? Category.ALPHANUMERIC_EDITED : allA ? Category.ALPHABETIC : Category.ALPHANUMERIC;
  }

  static String displayTok(char t) {
    return switch (t) {
      case T_CR -> "CR";
      case T_DB -> "DB";
      case T_POINT, T_GROUP -> ".";
      default -> String.valueOf(t);
    };
  }

  /** Hands a numeric picture (9, S, V, P) to the root parser, so its P scaling rules apply. */
  private static void parseNumeric(Picture p, String toks) {
    try {
      p.pic = Pic.parse(toks);
    } catch (InvalidPictureException e) {
      throw perr(e.getMessage());
    }
    p.cat = Category.NUMERIC;
  }

  /** The left-to-right validation of a numeric-edited picture, and its layout. */
  private static final class EditedParser {
    private final Picture p;
    private final String toks;
    private final int[] roles;

    private boolean leadSign;
    private boolean leadCur;
    private boolean trailSign;
    private char floatSym;
    private int nines;
    private char suppCh;
    private boolean digitSeen;
    private boolean pointSeen;
    private boolean suppAfterPoint;
    private boolean floatAfterPoint;
    private boolean prefix = true;
    private int trailP;
    private boolean signAny;
    private int ip;
    private int dp;

    EditedParser(Picture p, String toks) {
      this.p = p;
      this.toks = toks;
      this.roles = new int[toks.length()];
    }

    private void addDigit() {
      if (pointSeen) {
        dp++;
      } else {
        ip++;
      }
    }

    void parse() {
      for (int i = 0; i < toks.length(); i++) {
        char t = toks.charAt(i);
        if (trailSign) {
          throw perr("nothing may follow the trailing sign, CR or DB");
        }
        if (trailP > 0 && t != 'P') {
          throw perr("only P may follow a trailing P");
        }
        if (roles[i] != ROLE_NONE) {
          if (pointSeen) {
            floatAfterPoint = true;
          }
          if (roles[i] == ROLE_FLOAT) {
            addDigit();
          }
          digitSeen = true;
          prefix = false;
          continue;
        }
        step(i, t);
      }
      if (ip + dp == 0) {
        throw perr("a numeric-edited picture needs a digit position");
      }
      if (ip + dp > Pic.MAX_DIGITS) {
        throw perr(ip + dp + " digit positions exceed " + Pic.MAX_DIGITS);
      }
      p.cat = Category.NUMERIC_EDITED;
      p.ip = ip;
      p.dp = dp;
      p.pscl = trailP;
      p.sign = signAny;
      p.floatPast = floatAfterPoint;
      p.trailSign = trailSign;
      p.star = suppCh == '*';
      p.pic = new Pic(ip + dp, dp - trailP, p.sign);
      if (!p.pic.isValid()) {
        throw perr("scale " + p.pic.scale() + " out of range");
      }
      build();
    }

    private void step(int i, char t) {
      switch (t) {
        case '9' -> {
          if (suppAfterPoint) {
            throw perr("9 cannot follow Z or * after the decimal point");
          }
          if (floatAfterPoint) {
            throw perr("9 cannot follow a floating string that reaches past the decimal point");
          }
          nines++;
          digitSeen = true;
          prefix = false;
          addDigit();
        }
        case 'Z', '*' -> {
          if (floatSym != 0) {
            throw perr("Z and * cannot follow a floating insertion string");
          }
          if (nines > 0) {
            throw perr("Z and * cannot follow 9");
          }
          if (suppCh != 0 && suppCh != t) {
            throw perr("Z and * cannot both occur");
          }
          suppCh = t;
          suppAfterPoint = suppAfterPoint || pointSeen;
          digitSeen = true;
          prefix = false;
          addDigit();
        }
        case T_CUR, '+', '-' -> symbol(i);
        case T_CR, T_DB -> {
          if (!digitSeen) {
            throw perr("CR and DB must follow the digit positions");
          }
          if (signAny) {
            throw perr("only one of + - CR DB may be used");
          }
          trailSign = true;
          signAny = true;
          prefix = false;
        }
        case 'B', '0', '/', T_GROUP -> prefix = false;
        case T_POINT, 'V' -> {
          if (pointSeen) {
            throw perr("the decimal point (or V) may occur only once");
          }
          pointSeen = true;
          prefix = false;
          p.hasV = p.hasV || t == 'V';
        }
        case 'P' -> {
          if (!digitSeen || pointSeen) {
            throw perr("P is allowed only after the integer digit positions");
          }
          trailP++;
          prefix = false;
        }
        default ->
            throw perr(
                "symbol \"" + displayTok(t) + "\" is not allowed in a numeric-edited picture");
      }
    }

    private static boolean isInsertion(char t) {
      return t == 'B' || t == '0' || t == '/' || t == T_GROUP;
    }

    /** Returns the last index of the floating string that starts at i, and its symbol count. */
    private int[] floatGroup(int i) {
      char t = toks.charAt(i);
      int last = i;
      int count = 1;
      for (int k = i + 1; k < toks.length(); k++) {
        char x = toks.charAt(k);
        if (x == t) {
          last = k;
          count++;
        } else if (!(isInsertion(x) || x == T_POINT || x == 'V')) {
          break;
        }
      }
      return new int[] {last, count};
    }

    /** Validates a currency or sign token and marks floating strings. */
    private void symbol(int i) {
      char t = toks.charAt(i);
      boolean isSign = t != T_CUR;
      if (digitSeen) {
        if (!isSign) {
          throw perr("a currency symbol cannot follow a digit position");
        }
        if (signAny) {
          throw perr("only one of + - CR DB may be used");
        }
        trailSign = true;
        signAny = true;
        prefix = false;
        return;
      }
      int[] g = floatGroup(i);
      if (g[1] >= 2) {
        if (floatSym != 0) {
          throw perr("only one floating insertion string may occur");
        }
        if (isSign && signAny) {
          throw perr("only one of + - CR DB may be used");
        }
        floatSym = t;
        if (isSign) {
          signAny = true;
        }
        roles[i] = ROLE_LEAD;
        for (int k = i + 1; k <= g[0]; k++) {
          if (toks.charAt(k) == t) {
            roles[k] = ROLE_FLOAT;
          }
        }
        digitSeen = true;
        prefix = false;
        return;
      }
      if (!prefix) {
        throw perr("a fixed leading " + (isSign ? "sign" : "currency symbol") + " must come first");
      }
      if (isSign) {
        if (i != 0) {
          throw perr("a fixed leading sign must be the first symbol");
        }
        leadSign = true;
        signAny = true;
        return;
      }
      if (leadCur) {
        throw perr("a fixed leading currency symbol may occur only once");
      }
      leadCur = true;
    }

    /** Turns the validated tokens into positions. */
    private void build() {
      int curLen = p.cur.length();
      for (int i = 0; i < toks.length(); i++) {
        char t = toks.charAt(i);
        if (roles[i] == ROLE_LEAD) {
          p.fstart = p.pos.size();
          if (t == T_CUR) {
            p.fsym = p.cur;
            for (int k = 0; k < curLen; k++) {
              p.pos.add(new Position(Kind.FLOAT_LEAD, p.cur.charAt(k)));
            }
          } else {
            p.fsym = String.valueOf(t);
            p.fsign = true;
            p.fplus = t == '+';
            p.pos.add(new Position(Kind.FLOAT_LEAD, t));
          }
          continue;
        }
        if (roles[i] == ROLE_FLOAT) {
          p.pos.add(new Position(Kind.FLOAT, t));
          p.fend = p.pos.size() - 1;
          continue;
        }
        switch (t) {
          case '9' -> p.pos.add(new Position(Kind.NINE, '9'));
          case 'Z' -> p.pos.add(new Position(Kind.Z, 'Z'));
          case '*' -> p.pos.add(new Position(Kind.STAR, '*'));
          case T_CUR -> {
            for (int k = 0; k < curLen; k++) {
              p.pos.add(new Position(Kind.CUR, p.cur.charAt(k)));
            }
          }
          case '+', '-' ->
              p.pos.add(new Position(i == 0 && leadSign ? Kind.SIGN_LEAD : Kind.SIGN_TRAIL, t));
          case T_CR -> {
            p.pos.add(new Position(Kind.CR, 'C'));
            p.pos.add(new Position(Kind.CR, 'R'));
          }
          case T_DB -> {
            p.pos.add(new Position(Kind.DB, 'D'));
            p.pos.add(new Position(Kind.DB, 'B'));
          }
          case 'B' -> p.pos.add(new Position(Kind.INS, ' '));
          case '0', '/' -> p.pos.add(new Position(Kind.INS, t));
          case T_GROUP ->
              p.pos.add(new Position(Kind.INS, p.opt.isDecimalPointComma() ? '.' : ','));
          case T_POINT -> p.pos.add(new Position(Kind.POINT, p.point));
          default -> { }
        }
      }
    }
  }
}
