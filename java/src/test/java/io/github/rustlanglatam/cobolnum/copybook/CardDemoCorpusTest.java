package io.github.rustlanglatam.cobolnum.copybook;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.io.IOException;
import java.nio.file.DirectoryStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.Set;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import org.junit.jupiter.api.Test;

/**
 * Parses the public AWS CardDemo copybooks of {@code copybook/testdata/carddemo} (see
 * testdata/README.md there for the source and the licence).
 */
class CardDemoCorpusTest {
  private static final Set<String> PROCEDURE_COPYBOOKS =
      Set.of("CSSETATY.cpy", "CSSTRPFY.cpy", "CSUTLDPY.cpy");
  private static final Pattern RECLEN = Pattern.compile("RECLN\\s*[:=]?\\s*(\\d+)");
  private static final Path DIR = Path.of("../copybook/testdata/carddemo");

  @Test
  void parsesTheWholeCorpus() throws IOException {
    List<Path> files = new ArrayList<>();
    try (DirectoryStream<Path> ds = Files.newDirectoryStream(DIR)) {
      ds.forEach(files::add);
    }
    assertEquals(30, files.size());
    int checked = 0;
    for (Path f : files) {
      byte[] src = Files.readAllBytes(f);
      String name = f.getFileName().toString();
      if (PROCEDURE_COPYBOOKS.contains(name)) {
        try {
          Copybooks.parse(src, CopybookOptions.DEFAULT);
          throw new AssertionError(name + ": a procedure copybook must fail");
        } catch (CopybookSyntaxException e) {
          assertTrue(e.line() != 0 && e.col() != 0, name);
        }
        continue;
      }
      Layout l = Copybooks.parse(src, CopybookOptions.DEFAULT);
      for (Item r : l.roots()) {
        r.walk(
            it -> {
              assertTrue(
                  it.size() >= 1 && it.offset() + it.total() <= r.size(),
                  name + ": " + it.path() + " offset " + it.offset() + " total " + it.total());
              return true;
            });
      }
      Matcher m = RECLEN.matcher(new String(src, java.nio.charset.StandardCharsets.ISO_8859_1));
      if (m.find() && l.roots().size() == 1) {
        assertEquals(Integer.parseInt(m.group(1)), l.roots().get(0).size(), name);
        checked++;
      }
    }
    assertTrue(checked >= 5, "only " + checked + " record lengths were checked");
  }

  @Test
  void redefinesOverlayOfCvexport() throws IOException {
    Layout l = Copybooks.parse(Files.readAllBytes(DIR.resolve("CVEXPORT.cpy")), CopybookOptions.DEFAULT);
    Item data = l.roots().get(0).lookup("EXPORT-RECORD-DATA");
    int n = 0;
    for (Item c : data.parent().orElseThrow().children()) {
      if (c.redefines().orElse(null) == data) {
        n++;
        assertEquals(data.offset(), c.offset(), c.name());
      }
    }
    assertTrue(n >= 4, n + " overlays");
  }
}
