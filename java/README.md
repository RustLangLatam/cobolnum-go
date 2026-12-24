# cobolnum for Java

COBOL fixed-point decimal arithmetic on `BigInteger`. This directory holds the
Java port of the Go module in the repository root. Both replay the same
GnuCOBOL golden files.

- Installation, a quick start, the feature table and the test summary are in
  the [root README](../README.md).
- Documentation: [java/docs](docs/README.md).
- Build and test: `mvn -B verify`. It needs JDK 17 or later and runs the
  golden replay, the examples, JaCoCo (90 percent minimum) and Javadoc with
  `-Xdoclint:all`.
- Sources: `src/main/java/io/github/rustlanglatam/cobolnum`. Tests read the
  golden files from `../testdata`, `../edit/testdata`, `../record/testdata`
  and `../copybook/testdata`, so run Maven from this directory.
