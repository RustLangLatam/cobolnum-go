# Golden files

Two fixture files under `testdata/` pin the arithmetic. Both are replayed by
`go test` with no COBOL compiler and no Python.

## testdata/golden.jsonl: GnuCOBOL output

740 cases, one JSON object per line: the statement kind (`op`), the
receiver's picture and initial value, the ROUNDED phrase, whether ON SIZE
ERROR is present, the operands with their pictures, and `want`, the text
GnuCOBOL 3.1.2 printed.

| `op` | COBOL statement | Cases |
|---|---|---|
| `ADD` | `ADD A TO T` | 167 |
| `SUB` | `SUBTRACT A FROM T` | 72 |
| `MUL` | `MULTIPLY A BY B GIVING T` | 75 |
| `DIV` | `DIVIDE A INTO B GIVING T` | 88 |
| `DIVR` | `DIVIDE A INTO B GIVING T REMAINDER R` | 75 |
| `COMP` | `COMPUTE T = ...`, six expression templates | 147 |
| `DIVZ` | `COMPUTE T = A / 0` | 40 |
| `PACK` | `COMPUTE T = A` into a COMP-3 item, bytes printed | 25 |
| `ZONE` | `COMPUTE T = A` into a DISPLAY item, bytes printed | 30 |
| `BIN` | `COMPUTE T = A` into a COMP item | 21 |

The six COMPUTE templates are `A * B + C`, `A / B * C`, `(A + B) * C - D`,
`A * B / C`, `A - B * C` and `A / B + C / D`.

### How it was produced

`golden_gen_test.go` (build tag `cobc`, never part of a normal test run):

1. builds the case list from a fixed seed (`goldenSeed`), so a rerun gives
   the same program;
2. writes one free-format COBOL program that declares every item, runs every
   statement and DISPLAYs each result (receiver, remainder and size-error
   flag, or the bytes of COMP-3 and zoned items);
3. compiles it with `cobc -x -free`, runs it, and writes each output line as
   the `want` of its case.

To regenerate, with GnuCOBOL installed:

```sh
COBC_BIN=$(command -v cobc) go test -tags cobc -run TestGenerateGolden .
```

`COBC_INCLUDE` and `COBC_LIB` add `-I` and `-L` paths when libcob is not
installed system-wide. The environment that libcob itself needs
(`LD_LIBRARY_PATH`, `COB_CONFIG_DIR`) is the caller's to set.

### How it is replayed

`TestGoldenAgainstGnuCOBOL` (`golden_test.go`) parses the operands with
`ParseDec`, evaluates each statement with `GnuExtend`, stores with `Set`,
renders the result the way GnuCOBOL DISPLAYs it, and compares the text byte
for byte. It requires all 740 to match. The only masked field is the
remainder of a `DIVR` case whose quotient overflowed (see
[GnuCOBOL](./dialects/gnucobol.md)).

## testdata/golden_ibm.jsonl: IBM expectations

589 lines, one per arithmetic case of `golden.jsonl` (`ADD`, `SUB`, `MUL`,
`DIV`, `DIVZ`, `COMP`): the case id and the text an IBM Enterprise COBOL
program would print under ARITH(EXTEND), according to the rules of
SC27-8714-03, Appendix A.

This is **not** compiler output. It is produced by
`testdata/gen_golden_ibm.py`, a separate implementation of the rules in
Python with exact fractions, written apart from the Go code so that a coding
error in either shows up as a mismatch. A misreading of the manual would be
shared by both.

```sh
python3 -I testdata/gen_golden_ibm.py testdata/golden.jsonl > testdata/golden_ibm.jsonl
```

The script needs Python 3 and its standard library. CI checks that the
committed file equals the script's output.

`TestGoldenIBMMode` replays every case under `IBMExtend`. Arithmetic cases
must equal `golden_ibm.jsonl`; the others (`DIVR`, `PACK`, `ZONE`, `BIN`)
must still equal the GnuCOBOL output. The test also fails if the IBM and
GnuCOBOL expectations differ in fewer than 5 cases, so the dialect cannot
silently become the exact one. Today they differ in 10 (see
[IBM Enterprise COBOL](./dialects/ibm-enterprise.md)).

## testdata/golden_*.jsonl: the numeric surface

Nine more files, all produced by GnuCOBOL 3.1.2 with
`golden_numeric_gen_test.go` (build tag `cobc`) and replayed by
`golden_numeric_test.go` without cobc. One JSON object per line: `family`,
`flags` (extra cobc options), `pic`, `usage`, `init`, `mode`, `se`, `args`,
`fn` and `want`, the text the program printed.

| File | Cases | What it checks |
|---|---|---|
| `golden_pscale.jsonl` | 160 | stores into P pictures: DISPLAY bytes, COMP with trailing P, value read back |
| `golden_binary.jsonl` | 350 | COMPUTE into COMP, COMP-4, BINARY, COMP-5, bytes and size error, five flag sets |
| `golden_binary_decode.jsonl` | 200 | bytes read back through a MOVE |
| `golden_pow.jsonl` | 164 | `**` with ON SIZE ERROR |
| `golden_intrinsic.jsonl` | 392 | 14 functions, 28 cases each |
| `golden_numval.jsonl` | 434 | NUMVAL, TEST-NUMVAL, NUMVAL-C, TEST-NUMVAL-C on each string |
| `golden_class.jsonl` | 249 | IS NUMERIC, POSITIVE, NEGATIVE, ZERO on 152 packed and 97 zoned images |
| `golden_float.jsonl` | 208 | decimals stored in COMP-1 and COMP-2, bytes printed |
| `golden_float_decode.jsonl` | 200 | COMP-1 and COMP-2 bytes read as decimals |

Regenerate with the same environment as above:

```sh
COBC_BIN=$(command -v cobc) go test -tags cobc -run TestGenerateNumericGolden .
```

The seed is `numericSeed`. The generator filters out the cases where GnuCOBOL
3.1.2 is known to be wrong (see [P scaling](./pscale.md)) and keeps the cases
where it is only different from this module's choice: those are counted in
the replay test, and the Fidelity page lists each one.

Programs read a float by moving it to `PIC S9(15)V9(16)`, which truncates to 16
decimals; the replay truncates the same way.

## Record golden files

`record/testdata/golden_record.jsonl` (575 records of 15 copybooks) and the two
file images `golden_flat.dat` and `golden_lines.txt` are written by GnuCOBOL
3.1.2 from the copybooks in `record/testdata`. They are regenerated with
`COBC_BIN=... go test -tags cobc -run TestGenerateRecordGolden ./record`. The seed
is `recordSeed`. See [Records](./records.md) for what the replay checks.
