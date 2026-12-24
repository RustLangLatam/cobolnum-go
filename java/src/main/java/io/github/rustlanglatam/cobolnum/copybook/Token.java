package io.github.rustlanglatam.cobolnum.copybook;

/** A COBOL text-word: a word, a literal with its delimiters and prefix, or the separator period. */
final class Token {
  enum Type {
    WORD,
    LIT,
    PERIOD
  }

  final Type type;
  String text;
  final int line;
  final int col;
  /** White space before the token, which the replacement output keeps so 9(5)V99 stays glued. */
  boolean sp;

  Token(Type type, String text, int line, int col) {
    this.type = type;
    this.text = text;
    this.line = line;
    this.col = col;
  }

  static final Token NONE = new Token(Type.WORD, "", 0, 0);
}
