package io.github.rustlanglatam.cobolnum.record;

import static io.github.rustlanglatam.cobolnum.testkit.Golden.hex;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.objs;
import static io.github.rustlanglatam.cobolnum.testkit.Golden.str;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.rustlanglatam.cobolnum.Num;
import io.github.rustlanglatam.cobolnum.Pic;
import io.github.rustlanglatam.cobolnum.Rounding;
import io.github.rustlanglatam.cobolnum.copybook.CopybookOptions;
import io.github.rustlanglatam.cobolnum.copybook.Copybooks;
import io.github.rustlanglatam.cobolnum.copybook.Dialect;
import io.github.rustlanglatam.cobolnum.copybook.Item;
import io.github.rustlanglatam.cobolnum.copybook.Kind;
import io.github.rustlanglatam.cobolnum.copybook.Usage;
import io.github.rustlanglatam.cobolnum.ebcdic.CodePage;
import io.github.rustlanglatam.cobolnum.testkit.Failures;
import io.github.rustlanglatam.cobolnum.testkit.Json;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

/** Replays testdata/golden_record.jsonl (GnuCOBOL 3.1.2 record images, shared with the Go module). */
class GoldenRecordTest {
  private record Schemas(Item root, Schema ascii, Schema ebcdic, int[] records) {}

  private static Schemas schemasFor(Map<String, Schemas> cache, String name) throws IOException {
    Schemas g = cache.get(name);
    if (g != null) {
      return g;
    }
    byte[] src = Files.readAllBytes(Path.of("../record/testdata/" + name + ".cpy"));
    var l = Copybooks.parse(src, CopybookOptions.DEFAULT.withDialect(Dialect.GNU_COBOL));
    Item root = l.roots().get(0);
    Schema a = Schema.of(root, RecordConfig.GNU_COBOL);
    Schema e = Schema.of(root, RecordConfig.ibm(37).withFloat(FloatKind.IEEE_BIG));
    g = new Schemas(root, a, e, new int[1]);
    cache.put(name, g);
    return g;
  }

  private static String hexString(byte[] b) {
    StringBuilder sb = new StringBuilder();
    for (byte x : b) {
      sb.append(String.format("%02x", x & 0xFF));
    }
    return sb.toString();
  }

  private static int maskedEqual(byte[] a, byte[] b, boolean[] mask) {
    for (int i = 0; i < mask.length; i++) {
      if (mask[i] && a[i] != b[i]) {
        return i;
      }
    }
    return -1;
  }

  private static boolean isTextKind(Kind k) {
    return k == Kind.ALPHANUMERIC || k == Kind.ALPHABETIC;
  }

  private static String numString(Num n) {
    return new Pic(31, 0, true).store(n, Rounding.TRUNCATION).value().plain().trim();
  }

  @Test
  void replaysEveryRecordImage() throws IOException {
    Map<String, Schemas> cache = new HashMap<>();
    List<Map<String, Object>> recs = Json.lines("../record/testdata/golden_record.jsonl");
    assertEquals(575, recs.size());
    Failures f = new Failures();
    int n = 0;
    for (Map<String, Object> gr : recs) {
      String name = str(gr, "case");
      Schemas g = cache.get(name) != null ? cache.get(name) : schemasFor(cache, name);
      g.records()[0]++;
      String view = str(gr, "view");
      String[] views = view.isEmpty() ? new String[0] : new String[] {view};
      byte[] image = hex(str(gr, "hex"));
      String tag = "#" + n++ + " " + name + " view \"" + view + "\": ";
      CobolRecord rec = g.ascii().wrap(image.clone());
      List<Map<String, Object>> fields = objs(gr, "fields");
      for (Map<String, Object> gf : fields) {
        Field fld = rec.field(str(gf, "ref"));
        Kind k = fld.item().kind();
        if (isTextKind(k)) {
          f.check(tag + str(gf, "ref") + " text", fld.text(), str(gf, "want"));
        } else if (k != Kind.ALPHANUMERIC_EDITED) {
          Num want = Num.parse(str(gf, "v"));
          Num got = fld.num();
          if (got.compareTo(want) != 0) {
            f.add(tag + str(gf, "ref") + ": value " + numString(got) + ", want " + str(gf, "v"));
          }
        }
      }
      List<FieldError> bad = rec.validate(views);
      if (!bad.isEmpty()) {
        f.add(tag + "validate: " + bad.get(0).message());
      }
      Tree tree = rec.tree(views);
      if (!Arrays.equals(tree.bytes(), image)) {
        f.add(tag + "tree bytes differ");
      }
      boolean[] mask = new boolean[rec.length()];
      for (Map<String, Object> gf : fields) {
        Field fld = rec.field(str(gf, "ref"));
        for (int i = 0; i < fld.length(); i++) {
          mask[fld.offset() + i] = true;
        }
      }
      int at = maskedEqual(tree.canonical(), image, mask);
      if (at >= 0) {
        f.add(tag + "canonical differs at byte " + at);
      }
      Map<String, Integer> counts = new HashMap<>();
      if (gr.get("counts") != null) {
        for (Map.Entry<String, Object> e : Json.asMap(gr.get("counts")).entrySet()) {
          counts.put(e.getKey(), ((Number) e.getValue()).intValue());
        }
      }
      CobolRecord nr = g.ascii().newRecord(counts);
      for (Map<String, Object> gf : fields) {
        nr.field(str(gf, "ref")).setString(str(gf, "v"));
      }
      if (nr.length() != image.length) {
        f.add(tag + "new record is " + nr.length() + " bytes, GnuCOBOL wrote " + image.length);
      } else if ((at = maskedEqual(nr.bytes(), image, mask)) >= 0) {
        f.add(tag + "encoded bytes differ at byte " + at);
      }
      if (gr.get("conds") != null) {
        for (Map.Entry<String, Object> e : Json.asMap(gr.get("conds")).entrySet()) {
          f.check(tag + "condition " + e.getKey(), rec.cond(e.getKey()), e.getValue());
        }
      }
      if (gr.get("renames") != null) {
        for (Map.Entry<String, Object> e : Json.asMap(gr.get("renames")).entrySet()) {
          f.check(tag + "renames " + e.getKey(), hexString(rec.field(e.getKey()).bytes()), e.getValue());
        }
      }
      checkEbcdic(f, tag, g, rec, fields, hex(str(gr, "ebcdic")));
    }
    f.assertNone();
    for (Map.Entry<String, Schemas> e : cache.entrySet()) {
      assertTrue(e.getValue().records()[0] > 0, "case " + e.getKey() + " has no records");
    }
  }

  /** Re-encoding is stable, and display text and unsigned digits are the ASCII bytes transcoded. */
  private static void checkEbcdic(
      Failures f, String tag, Schemas g, CobolRecord rec, List<Map<String, Object>> fields, byte[] eimage) {
    CobolRecord erec = g.ebcdic().wrap(eimage);
    CodePage cp = CodePage.lookup(37).orElseThrow();
    for (Map<String, Object> gf : fields) {
      Field af = rec.field(str(gf, "ref"));
      Field ef = erec.field(str(gf, "ref"));
      Item it = af.item();
      boolean display =
          it.kind() == Kind.NUMERIC && it.usage() == Usage.DISPLAY && !it.pic().orElseThrow().signed();
      if (isTextKind(it.kind())
          || it.kind() == Kind.ALPHANUMERIC_EDITED
          || it.kind() == Kind.NUMERIC_EDITED
          || display) {
        byte[] want = cp.encode(new String(af.bytes(), java.nio.charset.StandardCharsets.ISO_8859_1));
        if (!Arrays.equals(want, ef.bytes())) {
          f.add(tag + str(gf, "ref") + ": EBCDIC bytes are not the transcoding of the ASCII bytes");
        }
      }
      if (it.kind() == Kind.NUMERIC || it.kind() == Kind.FLOAT) {
        Num a = af.num();
        Num e = ef.num();
        if (a.compareTo(e) != 0) {
          f.add(tag + str(gf, "ref") + ": EBCDIC value " + numString(e) + " differs from " + numString(a));
        }
      }
    }
  }
}
