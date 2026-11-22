//go:build cobc

package cobolnum

// Regenerates testdata/golden_<family>.jsonl with GnuCOBOL (never part of CI):
//
//	COBC_BIN=/path/to/cobc go test -tags cobc -run TestGenerateNumericGolden .
//
// COBC_INCLUDE and COBC_LIB add -I and -L like the arithmetic generator. The
// case lists are seeded, so a rerun reproduces the same programs. Each family is
// one COBOL program per cobc flag set; every case prints exactly one line.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const numericSeed = 20261123

type family struct {
	name  string
	build func(r *rand.Rand) []numCase
	decl  func(c numCase, id string) string // data division lines
	stmt  func(c numCase, id string) string // procedure lines; must print one line
}

const dumpLoop = `MOVE LENGTH OF T%[1]s TO N
PERFORM VARYING I FROM 1 BY 1 UNTIL I > N
  COMPUTE OV = FUNCTION ORD(X%[1]s(I:1)) - 1
  DISPLAY OV " " WITH NO ADVANCING
END-PERFORM
`

func usageClause(u string) string {
	if u == "" {
		return ""
	}
	return " " + u
}

func rndClause(mode string) string {
	if mode == "" {
		return ""
	}
	return " " + mode
}

func decimalLit(r *rand.Rand, intDigits, fracDigits int, neg bool) string {
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	n := 1 + r.Intn(intDigits)
	for i := 0; i < n; i++ {
		d := byte('0' + r.Intn(10))
		if i == 0 && n > 1 && d == '0' {
			d = '1'
		}
		b.WriteByte(d)
	}
	if fracDigits > 0 {
		b.WriteByte('.')
		for i := 0; i < fracDigits; i++ {
			b.WriteByte(byte('0' + r.Intn(10)))
		}
	}
	return b.String()
}

func pickMode(r *rand.Rand) string {
	if r.Intn(2) == 0 {
		return ""
	}
	return modeNames[r.Intn(len(modeNames))]
}

// ---- P scaling ----

func randPPic(r *rand.Rand) string {
	sign := ""
	if r.Intn(3) != 0 {
		sign = "S"
	}
	d := 1 + r.Intn(7)
	k := 1 + r.Intn(5)
	switch r.Intn(4) {
	case 0, 1:
		return fmt.Sprintf("%s9(%d)P(%d)", sign, d, k)
	case 2:
		return fmt.Sprintf("%sP(%d)9(%d)", sign, k, d)
	case 3:
		return fmt.Sprintf("%sVP(%d)9(%d)", sign, k, d)
	}
	return fmt.Sprintf("%s9(%d)P(%d)", sign, d, k)
}

func buildPScale(r *rand.Rand) []numCase {
	var out []numCase
	for i := 0; i < 160; i++ {
		c := numCase{Family: "pscale", Pic: randPPic(r), Mode: pickMode(r)}
		p, _ := ParsePic(c.Pic)
		// GnuCOBOL 3.1.2 stores COMP-3 items with any P, and COMP items with a leading
		// P, wrongly (see docs/book/src/pscale.md), so only DISPLAY and COMP with a
		// trailing P are oracle cases.
		c.Usage = ""
		if p.Scale < 0 && r.Intn(2) == 0 {
			c.Usage = "COMP"
		}
		frac := p.Scale
		if frac < 0 {
			frac = 0
		}
		frac += r.Intn(3)
		if frac > 12 {
			frac = 12
		}
		ints := p.Digits - p.Scale
		if ints < 1 {
			ints = 1
		}
		ints += r.Intn(3)
		if ints > 14 {
			ints = 14
		}
		mode := goldenModes[c.Mode]
		for {
			v := decimalLit(r, ints, frac, r.Intn(3) == 0)
			d, se := p.Store(MustNum(v), mode)
			if c.Usage == "COMP" && se {
				continue // GnuCOBOL wraps at the binary width instead of truncating the digits
			}
			if p.Signed && d.u.Sign() == 0 && v[0] == '-' {
				continue // GnuCOBOL keeps a negative zero in DISPLAY; Dec has none
			}
			c.Args = []string{v}
			break
		}
		out = append(out, c)
	}
	return out
}

// ---- binary ----

var binaryFlagSets = []string{"", "-fnotrunc", "-std=rm", "-std=ibm", "-std=mf"}

func randBinPic(r *rand.Rand) Pic {
	d := 1 + r.Intn(9)
	if r.Intn(4) == 0 {
		d = 10 + r.Intn(9)
	}
	return Pic{Digits: d, Scale: r.Intn(3) % (d + 1), Signed: r.Intn(2) == 0}
}

func binaryValue(r *rand.Rand, p Pic) string {
	special := []string{"127", "128", "255", "256", "32767", "32768", "65535", "65536", "2147483647", "2147483648", "4294967295", "4294967296", "8388607", "8388608", "16777215", "16777216", "549755813887", "549755813888", "9223372036854775807", "9223372036854775808", "18446744073709551615", "18446744073709551616"}
	var s string
	switch r.Intn(4) {
	case 0:
		s = special[r.Intn(len(special))]
		if p.Scale > 0 {
			s += "." + strings.Repeat("5", p.Scale)
		}
	case 1: // one digit over the picture
		s = decimalLit(r, p.Digits+1, p.Scale, false)
	default:
		s = decimalLit(r, p.Digits-p.Scale+1, p.Scale+r.Intn(2), false)
	}
	if r.Intn(3) == 0 {
		s = "-" + s
	}
	return s
}

func buildBinary(r *rand.Rand) []numCase {
	var out []numCase
	for _, fl := range binaryFlagSets {
		for i := 0; i < 70; i++ {
			p := randBinPic(r)
			c := numCase{Family: "binary", Flags: fl, Pic: p.Picture(), Mode: pickMode(r), SE: r.Intn(2) == 0}
			c.Usage = [...]string{"COMP", "COMP", "BINARY", "COMP-4", "COMP-5"}[r.Intn(5)]
			c.Init = decimalLit(r, p.Digits-p.Scale+1, p.Scale, p.Signed && r.Intn(2) == 0)
			if p.Digits-p.Scale < 1 {
				c.Init = "0"
			}
			if strings.TrimLeft(c.Init, "-0.") == "" {
				c.Init = "0"
			}
			// keep the initial value inside the picture
			if _, se := p.Store(MustNum(c.Init), Truncation); se {
				c.Init = "0"
			}
			c.Args = []string{binaryValue(r, p)}
			out = append(out, c)
		}
	}
	return out
}

func buildBinaryDecode(r *rand.Rand) []numCase {
	var out []numCase
	for _, fl := range binaryFlagSets {
		for i := 0; i < 40; i++ {
			p := randBinPic(r)
			c := numCase{Family: "binary_decode", Flags: fl, Pic: p.Picture()}
			c.Usage = [...]string{"COMP", "BINARY", "COMP-5"}[r.Intn(3)]
			f := binaryFormatFor(c)
			w := f.width(p)
			raw := make([]byte, w)
			if f.Trunc == TruncBIN {
				for j := range raw {
					raw[j] = byte(r.Intn(256))
				}
			} else { // TRUNC(STD): bytes of a value inside the picture
				v := MustNum(decimalLit(r, p.Digits-p.Scale+1, p.Scale, p.Signed && r.Intn(2) == 0))
				d, se := p.StoreBinaryAs(v, Truncation, f)
				if se {
					d, _ = p.StoreBinaryAs(MustNum("0"), Truncation, f)
				}
				raw, _ = d.BinaryAs(f)
			}
			c.Args = []string{fmt.Sprintf("%X", raw)}
			out = append(out, c)
		}
	}
	return out
}

// ---- exponentiation ----

func buildPow(r *rand.Rand) []numCase {
	pairs := [][2]string{
		{"2", "10"}, {"2", "-2"}, {"0", "0"}, {"0", "-1"}, {"-2", "3"}, {"-2", "2"}, {"-2", "0.5"}, {"4", "0.5"},
		{"2", "0.5"}, {"1.5", "2"}, {"2.5", "-1"}, {"10", "20"}, {"10", "21"}, {"0", "2"}, {"0", "0.5"}, {"9", "0.5"},
		{"8", "0.3333"}, {"0.25", "0.5"}, {"100", "1.5"}, {"16", "0.25"}, {"16", "-0.25"}, {"4", "-0.5"}, {"2", "0.25"},
		{"3", "40"}, {"1", "0.5"}, {"-8", "0.5"}, {"0.5", "3"}, {"7", "0"}, {"2", "100"}, {"-1", "1000001"}, {"1.1", "25"},
		{"0.1", "15"}, {"10", "-10"}, {"-27", "0.3333"}, {"0.0001", "0.5"}, {"1000000", "0.5"}, {"2", "63"}, {"2", "64"},
		{"3", "50"}, {"16", "0.75"}, {"8", "2"}, {"27", "1.5"}, {"0.04", "1.5"}, {"125", "-0.5"}, {"9", "-0.5"}, {"1.44", "0.5"},
		{"0", "-0.5"}, {"-0.5", "3"}, {"-0.5", "-3"}, {"5", "-3"}, {"3", "-1"}, {"2", "1"}, {"12.5", "0"}, {"1000", "0.5"},
	}
	var out []numCase
	for _, p := range pairs {
		out = append(out, numCase{Family: "pow", Args: []string{p[0], p[1]}})
	}
	for i := 0; i < 100; i++ {
		base := decimalLit(r, 3, r.Intn(4), r.Intn(4) == 0)
		var exp string
		switch r.Intn(4) {
		case 0:
			exp = fmt.Sprint(r.Intn(40) - 12)
		case 1:
			exp = fmt.Sprint(r.Intn(8) - 2)
		case 2:
			exp = [...]string{"0.5", "1.5", "0.25", "-0.5", "0.75", "2.5", "-1.5", "0.2", "0.125"}[r.Intn(9)]
		default:
			exp = decimalLit(r, 1, 1+r.Intn(3), r.Intn(3) == 0)
		}
		out = append(out, numCase{Family: "pow", Args: []string{base, exp}})
	}
	// Bases that equal +-1 by value but are written with decimals. They are added
	// after the seeded cases so the earlier case numbers do not move.
	for _, p := range [][2]string{
		{"1.0", "100000"}, {"1.00", "5000"}, {"1.0", "0.5"}, {"1.000", "-100000"}, {"1.0", "999999999"},
		{"-1.0", "7"}, {"-1.00", "100001"}, {"-1.00", "100000"}, {"-1.0", "-3"}, {"-1.00", "0.5"},
	} {
		out = append(out, numCase{Family: "pow", Args: []string{p[0], p[1]}})
	}
	return out
}

// ---- intrinsic functions ----

var intrinsicFns = []struct {
	name       string
	min, max   int
	nonZeroArg int // index of an argument that must not be zero, or -1
	ord        bool
}{
	{"ABS", 1, 1, -1, false}, {"SIGN", 1, 1, -1, false}, {"INTEGER", 1, 1, -1, false}, {"INTEGER-PART", 1, 1, -1, false},
	{"MOD", 2, 2, 1, false}, {"REM", 2, 2, 1, false}, {"MAX", 1, 5, -1, false}, {"MIN", 1, 5, -1, false},
	{"SUM", 1, 5, -1, false}, {"RANGE", 1, 5, -1, false}, {"MEDIAN", 1, 6, -1, false}, {"MEAN", 1, 6, -1, false},
	{"ORD-MAX", 1, 5, -1, true}, {"ORD-MIN", 1, 5, -1, true},
}

func buildIntrinsic(r *rand.Rand) []numCase {
	var out []numCase
	for _, fn := range intrinsicFns {
		for i := 0; i < 28; i++ {
			n := fn.min + r.Intn(fn.max-fn.min+1)
			c := numCase{Family: "intrinsic", Fn: fn.name}
			for j := 0; j < n; j++ {
				frac := r.Intn(4)
				if r.Intn(3) == 0 {
					frac = 0
				}
				a := decimalLit(r, 1+r.Intn(5), frac, r.Intn(2) == 0)
				if r.Intn(8) == 0 && j != fn.nonZeroArg {
					a = "0"
				}
				if j == fn.nonZeroArg && strings.Trim(a, "-0.") == "" {
					a = "3"
				}
				c.Args = append(c.Args, a)
			}
			// ties for ORD-MAX / ORD-MIN / MAX / MIN
			if len(c.Args) > 1 && r.Intn(4) == 0 {
				c.Args[len(c.Args)-1] = c.Args[0]
			}
			if fn.nonZeroArg >= 0 && strings.Trim(c.Args[fn.nonZeroArg], "-0.") == "" {
				c.Args[fn.nonZeroArg] = "3" // a zero divisor is not an oracle case (see the docs)
			}
			out = append(out, c)
		}
	}
	return out
}

// ---- NUMVAL ----

func buildNumval(r *rand.Rand) []numCase {
	alpha := []string{" ", " ", "+", "-", ".", ",", "0", "1", "2", "3", "4", "5", "7", "9", "$", "C", "R", "D", "B", "x"}
	fixed := []string{" -12.50 ", "12-", "+ 12", "- 12.5", ".5", "5.", "abc", "1,000", "- 3", "--3", "1 2", "  ", "+", "-", "12 +", "12.5.6", "1e5", "0012", "+.5", "- .5", "5 -", "5 CR ", "CR", "12 - ", "12CRX", "12 D B", "12.5cr",
		"1234567890123456789012345678901234567.8", "123456789012345678901234567890.123456789012345678", "9999999999999999999999999999999999999999", "0.0000000000000000000000000000000000001",
		"$1,234.50 ", "1,234.50", "-$5", "$-5", "$ -5", "$5-", "$5 CR ", "1,234,567.89 CR ", "$1,2,3", "1,,2", "5$", ",5", ".5,", "  -  1,000  ", "+ $ 7", "- $ 5", "1,234.", "$", "-$", "1,234.50-", "1 000", "12 DB ", "7 DB "}
	var out []numCase
	for _, s := range fixed {
		out = append(out, numCase{Family: "numval", Args: []string{s}})
	}
	for i := 0; i < 260; i++ {
		var b strings.Builder
		for j, n := 0, 1+r.Intn(9); j < n; j++ {
			b.WriteString(alpha[r.Intn(len(alpha))])
		}
		out = append(out, numCase{Family: "numval", Args: []string{b.String()}})
	}
	// well-formed strings
	for i := 0; i < 120; i++ {
		num := decimalLit(r, 6, r.Intn(4), false)
		if r.Intn(2) == 0 {
			num = strings.TrimSuffix(num, ".")
		}
		sp := func() string { return strings.Repeat(" ", r.Intn(3)) }
		s := sp() + num + sp()
		switch r.Intn(6) {
		case 0:
			s = sp() + "-" + sp() + num + sp()
		case 1:
			s = sp() + "+" + sp() + num + sp()
		case 2:
			s = sp() + num + sp() + "-" + sp()
		case 3:
			s = sp() + num + " " + [...]string{"CR", "DB"}[r.Intn(2)] + " "
		case 4:
			s = sp() + "$" + sp() + num + sp()
		}
		out = append(out, numCase{Family: "numval", Args: []string{s}})
	}
	return out
}

// ---- numeric class tests ----

func buildClass(r *rand.Rand) []numCase {
	var out []numCase
	hexd := "0123456789ABCDEF"
	// packed: every sign nibble on valid digits, then every invalid digit nibble
	for _, pic := range []string{"S9(3)", "9(3)", "S9(4)", "9(4)"} {
		digits := 3
		if strings.Contains(pic, "(4)") {
			digits = 4
		}
		w := digits/2 + 1
		for sgn := 0; sgn < 16; sgn++ {
			for _, body := range []string{"1", "0"} {
				raw := strings.Repeat("0", 2*w-1-1) + body + string(hexd[sgn])
				out = append(out, numCase{Family: "class", Pic: pic, Usage: "COMP-3", Args: []string{raw}})
			}
		}
		for bad := 10; bad < 16; bad++ {
			pos := r.Intn(2*w - 1)
			raw := []byte(strings.Repeat("1", 2*w-1) + "C")
			raw[pos] = hexd[bad]
			out = append(out, numCase{Family: "class", Pic: pic, Usage: "COMP-3", Args: []string{string(raw)}})
		}
	}
	// zoned ASCII DISPLAY, trailing overpunch: every plausible final byte, and bad
	// bytes elsewhere
	finals := []byte{'0', '5', '9', 'p', 'q', 'y', 'z', 'o', '{', '}', 'A', 'I', 'J', 'R', ' ', '+', '-', '@', 0x00, 0xF0, 0xC1, 0xD1}
	for _, pic := range []string{"S9(3)", "9(3)"} {
		for _, fb := range finals {
			out = append(out, numCase{Family: "class", Pic: pic, Usage: "DISPLAY", Args: []string{fmt.Sprintf("3132%02X", fb)}})
		}
		for _, mid := range []byte{'p', ' ', '-', 'A', '.', 'x'} {
			out = append(out, numCase{Family: "class", Pic: pic, Usage: "DISPLAY", Args: []string{fmt.Sprintf("31%02X32", mid)}})
			out = append(out, numCase{Family: "class", Pic: pic, Usage: "DISPLAY", Args: []string{fmt.Sprintf("%02X3132", mid)}})
		}
	}
	// signed zoned with a leading overpunch and with separate signs
	forms := map[string][]string{
		"SIGN IS LEADING":           {"313233", "703233", "713233", "793233", "303030", "703030", "7B3233", "2B3233", "313270", "413233"},
		"SIGN IS TRAILING SEPARATE": {"3132332B", "3132332D", "31323320", "3132332E", "3132342B", "3132702B", "3132332B", "30303030"[:6] + "2D", "3030302D", "3030302B"},
		"SIGN IS LEADING SEPARATE":  {"2B313233", "2D313233", "20313233", "2E313233", "2B303030", "2D303030", "2B313270", "3132332B", "2B313233"[:6] + "20"},
	}
	for _, u := range []string{"SIGN IS LEADING", "SIGN IS TRAILING SEPARATE", "SIGN IS LEADING SEPARATE"} {
		for _, rw := range forms[u] {
			out = append(out, numCase{Family: "class", Pic: "S9(3)", Usage: u, Args: []string{rw}})
		}
	}
	return out
}

// ---- COMP-1 / COMP-2 encode ----

func buildFloat(r *rand.Rand) []numCase {
	var out []numCase
	fixed := []string{"0", "1", "-1", "0.5", "0.1", "-0.1", "0.2", "0.3", "1.5", "100", "123.456", "-123.456", "3.14159265358979", "0.000001", "16777216", "16777217", "1.1", "2.5", "0.75", "1234567.89", "99999999999999.5", "0.3333333333333333", "100000000000000", "4294967296.5"}
	for _, v := range fixed {
		for _, u := range []string{"COMP-1", "COMP-2"} {
			out = append(out, numCase{Family: "float", Usage: u, Args: []string{v}})
		}
	}
	for i := 0; i < 160; i++ {
		v := decimalLit(r, 1+r.Intn(10), r.Intn(10), r.Intn(2) == 0)
		out = append(out, numCase{Family: "float", Usage: []string{"COMP-1", "COMP-2"}[i%2], Args: []string{v}})
	}
	return out
}

func buildFloatDecode(r *rand.Rand) []numCase {
	var out []numCase
	for i := 0; i < 200; i++ {
		c := numCase{Family: "float_decode", Usage: "COMP-2"}
		var bits uint64
		if i%2 == 0 {
			exp := uint64(1023 - 26 + r.Intn(66))
			bits = r.Uint64()&(1<<52-1) | exp<<52
			bits |= uint64(r.Intn(2)) << 63
			raw := make([]byte, 8)
			for j := range raw {
				raw[j] = byte(bits >> (8 * uint(j)))
			}
			c.Args = []string{fmt.Sprintf("%X", raw)}
		} else {
			c.Usage = "COMP-1"
			exp := uint32(127 - 26 + r.Intn(60))
			b32 := uint32(r.Uint32()&(1<<23-1)) | exp<<23 | uint32(r.Intn(2))<<31
			raw := make([]byte, 4)
			for j := range raw {
				raw[j] = byte(b32 >> (8 * uint(j)))
			}
			c.Args = []string{fmt.Sprintf("%X", raw)}
		}
		out = append(out, c)
	}
	return out
}

var families = []family{
	{name: "pscale", build: buildPScale,
		decl: func(c numCase, id string) string {
			return fmt.Sprintf("01 T%[1]s PIC %[2]s%[3]s.\n01 X%[1]s REDEFINES T%[1]s PIC X(40).\n01 S%[1]s PIC S9(16)V9(16) VALUE %[4]s.\n", id, c.Pic, usageClause(c.Usage), c.Args[0])
		},
		stmt: func(c numCase, id string) string {
			return fmt.Sprintf("COMPUTE T%[1]s%[2]s = S%[1]s\n", id, rndClause(c.Mode)) + fmt.Sprintf(dumpLoop, id) + fmt.Sprintf("MOVE T%[1]s TO W\nDISPLAY \"|\" W\n", id)
		}},
	{name: "binary", build: buildBinary,
		decl: func(c numCase, id string) string {
			return fmt.Sprintf("01 T%[1]s PIC %[2]s %[3]s VALUE %[4]s.\n01 X%[1]s REDEFINES T%[1]s PIC X(40).\n01 S%[1]s PIC S9(20)V9(16) VALUE %[5]s.\n01 F%[1]s PIC 9 VALUE 0.\n", id, c.Pic, c.Usage, c.Init, c.Args[0])
		},
		stmt: func(c numCase, id string) string {
			se := ""
			if c.SE {
				se = fmt.Sprintf(" ON SIZE ERROR MOVE 1 TO F%s END-COMPUTE", id)
			}
			return fmt.Sprintf("COMPUTE T%[1]s%[2]s = S%[1]s%[3]s\n", id, rndClause(c.Mode), se) + fmt.Sprintf(dumpLoop, id) + fmt.Sprintf("DISPLAY \"|\" F%s\n", id)
		}},
	{name: "binary_decode", build: buildBinaryDecode,
		decl: func(c numCase, id string) string {
			return fmt.Sprintf("01 T%[1]s PIC %[2]s %[3]s.\n01 X%[1]s REDEFINES T%[1]s PIC X(40).\n", id, c.Pic, c.Usage)
		},
		stmt: func(c numCase, id string) string {
			return fmt.Sprintf("MOVE X\"%[2]s\" TO X%[1]s(1:%[3]d)\nMOVE T%[1]s TO W\nDISPLAY W\n", id, c.Args[0], len(c.Args[0])/2)
		}},
	{name: "pow", build: buildPow,
		decl: func(c numCase, id string) string {
			return fmt.Sprintf("01 B%[1]s PIC S9(9)V9(9) VALUE %[2]s.\n01 E%[1]s PIC S9(9)V9(9) VALUE %[3]s.\n01 T%[1]s PIC S9(20)V9(10) VALUE 99.\n01 F%[1]s PIC 9 VALUE 0.\n", id, c.Args[0], c.Args[1])
		},
		stmt: func(c numCase, id string) string {
			return fmt.Sprintf("COMPUTE T%[1]s = B%[1]s ** E%[1]s ON SIZE ERROR MOVE 1 TO F%[1]s END-COMPUTE\nDISPLAY T%[1]s \"|\" F%[1]s\n", id)
		}},
	{name: "intrinsic", build: buildIntrinsic,
		decl: func(c numCase, id string) string {
			var b strings.Builder
			for j, a := range c.Args {
				fmt.Fprintf(&b, "01 A%s-%d PIC S9(9)V9(9) VALUE %s.\n", id, j, a)
			}
			return b.String()
		},
		stmt: func(c numCase, id string) string {
			names := make([]string, len(c.Args))
			for j := range c.Args {
				names[j] = fmt.Sprintf("A%s-%d", id, j)
			}
			recv := "W"
			if strings.HasPrefix(c.Fn, "ORD") {
				recv = "WO"
			}
			return fmt.Sprintf("MOVE FUNCTION %s(%s) TO %s\nDISPLAY %s\n", c.Fn, strings.Join(names, ", "), recv, recv)
		}},
	{name: "numval", build: buildNumval,
		decl: func(c numCase, id string) string { return "" },
		stmt: func(c numCase, id string) string {
			s := c.Args[0]
			if s == "" {
				s = " "
			}
			return fmt.Sprintf("MOVE FUNCTION NUMVAL(\"%[1]s\") TO N1\nMOVE FUNCTION NUMVAL-C(\"%[1]s\") TO N2\nDISPLAY N1 \"|\" FUNCTION TEST-NUMVAL(\"%[1]s\") \"|\" N2 \"|\" FUNCTION TEST-NUMVAL-C(\"%[1]s\")\n", s)
		}},
	{name: "class", build: buildClass,
		decl: func(c numCase, id string) string {
			sz := len(c.Args[0]) / 2
			sign := ""
			usage := c.Usage
			if strings.HasPrefix(usage, "SIGN") {
				sign, usage = " "+usage, ""
			}
			if usage == "DISPLAY" {
				usage = ""
			}
			return fmt.Sprintf("01 T%[1]s PIC %[2]s %[3]s%[4]s.\n01 X%[1]s REDEFINES T%[1]s PIC X(%[5]d).\n", id, c.Pic, usage, sign, sz)
		},
		stmt: func(c numCase, id string) string {
			t := "T" + id
			return fmt.Sprintf("MOVE X\"%[2]s\" TO X%[1]s\nIF %[3]s IS NUMERIC DISPLAY \"N\" WITH NO ADVANCING ELSE DISPLAY \"x\" WITH NO ADVANCING END-IF\nIF %[3]s IS POSITIVE DISPLAY \"P\" WITH NO ADVANCING END-IF\nIF %[3]s IS NEGATIVE DISPLAY \"M\" WITH NO ADVANCING END-IF\nIF %[3]s IS ZERO DISPLAY \"Z\" WITH NO ADVANCING END-IF\nDISPLAY \"\"\n", id, c.Args[0], t)
		}},
	{name: "float_decode", build: buildFloatDecode,
		decl: func(c numCase, id string) string {
			return fmt.Sprintf("01 T%[1]s %[2]s.\n01 X%[1]s REDEFINES T%[1]s PIC X(40).\n", id, c.Usage)
		},
		stmt: func(c numCase, id string) string {
			return fmt.Sprintf("MOVE X\"%[2]s\" TO X%[1]s(1:%[3]d)\nMOVE T%[1]s TO W\nDISPLAY W\n", id, c.Args[0], len(c.Args[0])/2)
		}},
	{name: "float", build: buildFloat,
		decl: func(c numCase, id string) string {
			return fmt.Sprintf("01 T%[1]s %[2]s.\n01 X%[1]s REDEFINES T%[1]s PIC X(40).\n01 S%[1]s PIC S9(16)V9(16) VALUE %[3]s.\n", id, c.Usage, c.Args[0])
		},
		stmt: func(c numCase, id string) string {
			return fmt.Sprintf("COMPUTE T%[1]s = S%[1]s\n", id) + fmt.Sprintf(dumpLoop, id) + "DISPLAY \"\"\n"
		}},
}

func numericSource(f family, cases []numCase) string {
	var data, proc strings.Builder
	proc.WriteString("PROCEDURE DIVISION.\n")
	for i, c := range cases {
		id := fmt.Sprint(i + 1)
		data.WriteString(f.decl(c, id))
		proc.WriteString(f.stmt(c, id))
	}
	proc.WriteString("STOP RUN.\n")
	return ">>SOURCE FORMAT IS FREE\nIDENTIFICATION DIVISION.\nPROGRAM-ID. GOLD.\nDATA DIVISION.\nWORKING-STORAGE SECTION.\n01 I PIC 99.\n01 N PIC 99.\n01 OV PIC 999.\n01 W PIC S9(15)V9(16).\n01 WO PIC 9(3).\n01 N1 PIC S9(20)V9(18).\n01 N2 PIC S9(20)V9(18).\n" + data.String() + proc.String()
}

func runCobol(t *testing.T, src, flags string) []string {
	t.Helper()
	dir := t.TempDir()
	cob, bin := filepath.Join(dir, "g.cob"), filepath.Join(dir, "g")
	if err := os.WriteFile(cob, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-x", "-free"}
	if flags != "" {
		args = append(args, flags)
	}
	if inc := os.Getenv("COBC_INCLUDE"); inc != "" {
		args = append(args, "-I"+inc, "-L"+os.Getenv("COBC_LIB"))
	}
	args = append(args, "-o", bin, cob)
	if out, err := exec.Command(os.Getenv("COBC_BIN"), args...).CombinedOutput(); err != nil {
		t.Fatalf("cobc %s: %v\n%s", flags, err, out)
	}
	out, err := exec.Command(bin).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(out), "\n"), "\n")
}

func TestGenerateNumericGolden(t *testing.T) {
	if os.Getenv("COBC_BIN") == "" {
		t.Skip("COBC_BIN not set")
	}
	r := rand.New(rand.NewSource(numericSeed))
	for _, f := range families {
		cases := f.build(r)
		byFlags := map[string][]int{}
		var order []string
		for i := range cases {
			fl := cases[i].Flags
			if _, ok := byFlags[fl]; !ok {
				order = append(order, fl)
			}
			byFlags[fl] = append(byFlags[fl], i)
		}
		for _, fl := range order {
			idx := byFlags[fl]
			sub := make([]numCase, len(idx))
			for j, i := range idx {
				sub[j] = cases[i]
			}
			lines := runCobol(t, numericSource(f, sub), fl)
			if len(lines) != len(sub) {
				t.Fatalf("%s %q: %d lines for %d cases", f.name, fl, len(lines), len(sub))
			}
			for j, i := range idx {
				cases[i].Want = lines[j]
			}
		}
		file, err := os.Create("testdata/golden_" + f.name + ".jsonl")
		if err != nil {
			t.Fatal(err)
		}
		w := bufio.NewWriter(file)
		for i, c := range cases {
			c.ID = i + 1
			b, _ := json.Marshal(c)
			w.Write(b)
			w.WriteByte('\n')
		}
		if err := w.Flush(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		t.Logf("%s: %d cases", f.name, len(cases))
	}
}
