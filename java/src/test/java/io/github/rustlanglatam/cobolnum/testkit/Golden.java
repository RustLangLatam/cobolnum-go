package io.github.rustlanglatam.cobolnum.testkit;

import java.util.List;
import java.util.Map;

/** Typed accessors over a parsed golden case. */
public final class Golden {
  private Golden() {}

  /** A string field, or the empty string when absent. */
  public static String str(Map<String, Object> m, String key) {
    Object v = m.get(key);
    return v == null ? "" : (String) v;
  }

  /** A boolean field, false when absent. */
  public static boolean flag(Map<String, Object> m, String key) {
    return Boolean.TRUE.equals(m.get(key));
  }

  /** An integer field, 0 when absent. */
  public static int num(Map<String, Object> m, String key) {
    Object v = m.get(key);
    return v == null ? 0 : ((Number) v).intValue();
  }

  /** A list of strings, empty when absent. */
  @SuppressWarnings("unchecked")
  public static List<String> strs(Map<String, Object> m, String key) {
    Object v = m.get(key);
    return v == null ? List.of() : (List<String>) v;
  }

  /** A nested object. */
  @SuppressWarnings("unchecked")
  public static Map<String, Object> obj(Map<String, Object> m, String key) {
    return (Map<String, Object>) m.get(key);
  }

  /** A list of nested objects. */
  @SuppressWarnings("unchecked")
  public static List<Map<String, Object>> objs(Map<String, Object> m, String key) {
    Object v = m.get(key);
    return v == null ? List.of() : (List<Map<String, Object>>) v;
  }

  /** Decodes a hexadecimal string, upper or lower case. */
  public static byte[] hex(String s) {
    byte[] out = new byte[s.length() / 2];
    for (int i = 0; i < out.length; i++) {
      out[i] = (byte) Integer.parseInt(s.substring(2 * i, 2 * i + 2), 16);
    }
    return out;
  }

  /** Formats bytes as zero-padded decimal numbers separated by spaces ("008 001"). */
  public static String bytesDecimal(byte[] b) {
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < b.length; i++) {
      if (i > 0) {
        sb.append(' ');
      }
      sb.append(String.format("%03d", b[i] & 0xFF));
    }
    return sb.toString();
  }

  /** Removes trailing spaces, like Go's strings.TrimRight(s, " "). */
  public static String trimRight(String s) {
    int n = s.length();
    while (n > 0 && s.charAt(n - 1) == ' ') {
      n--;
    }
    return s.substring(0, n);
  }
}
