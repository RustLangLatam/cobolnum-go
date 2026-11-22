package cobolnum

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

// numCase is one record of the numeric-completion golden files
// testdata/golden_<family>.jsonl, produced by GnuCOBOL 3.1.2 (see
// golden_numeric_gen_test.go, build tag cobc) and replayed here without cobc.
type numCase struct {
	Family string   `json:"family"`
	ID     int      `json:"id"`
	Flags  string   `json:"flags,omitempty"` // extra cobc flags: -fnotrunc, -std=ibm ...
	Pic    string   `json:"pic,omitempty"`
	Usage  string   `json:"usage,omitempty"`
	Init   string   `json:"init,omitempty"`
	Mode   string   `json:"mode,omitempty"`
	SE     bool     `json:"se,omitempty"`
	Args   []string `json:"args,omitempty"`
	Fn     string   `json:"fn,omitempty"`
	Want   string   `json:"want"`
}

func loadNumGolden(t testing.TB, family string) []numCase {
	t.Helper()
	f, err := os.Open("testdata/golden_" + family + ".jsonl")
	if err != nil {
		t.Fatalf("golden fixture missing: %v", err)
	}
	defer f.Close()
	var cases []numCase
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var c numCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		cases = append(cases, c)
	}
	return cases
}

// wideDisplay renders a value as GnuCOBOL DISPLAYs the wide receiver the
// generators move it to: PIC S9(15)V9(16).
var wideRecv = Pic{Digits: 31, Scale: 16, Signed: true}

func wideDisplay(n Num) string {
	d, _ := wideRecv.Store(n, Truncation)
	return gnuDisplay(d)
}

// binaryFormatFor maps a golden case (cobc flags and usage) to the format.
func binaryFormatFor(c numCase) BinaryFormat {
	f := BinaryFormat{}
	switch c.Flags {
	case "-fnotrunc":
		f.Trunc = TruncBIN
	case "-std=rm":
		f.Rule = Size248
	case "-std=ibm":
		f.Rule, f.Trunc = Size248, TruncBIN
	case "-std=mf":
		f.Rule, f.Trunc = Size1to8, TruncBIN
	}
	if c.Usage == "COMP-5" {
		f.Trunc, f.Little = TruncBIN, true // native binary: never truncated, little-endian host
		if f.Rule == Size248 {
			f.Rule = Size1248 // GnuCOBOL sizes COMP-5 as 1-2-4-8 whatever binary-size says
		}
	}
	return f
}

// noPointDisplay turns "+0001.5000" into "000015000+": the digits without the
// decimal point and the sign last.
func noPointDisplay(s string) string {
	return strings.Replace(s[1:], ".", "", 1) + s[:1]
}

func hexToBytes(s string) []byte {
	out := make([]byte, len(s)/2)
	for i := range out {
		fmt.Sscanf(s[2*i:2*i+2], "%02X", &out[i])
	}
	return out
}

func TestGoldenPScale(t *testing.T) {
	cases := loadNumGolden(t, "pscale")
	if len(cases) < 100 {
		t.Fatalf("fixture too small: %d", len(cases))
	}
	for _, c := range cases {
		p, err := ParsePic(c.Pic)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		mode, ok := goldenModes[c.Mode]
		if !ok {
			t.Fatalf("case %d: mode %q", c.ID, c.Mode)
		}
		d, _ := p.Store(MustNum(c.Args[0]), mode)
		var img []byte
		switch c.Usage {
		case "":
			img = d.Zoned(ASCII)
		case "COMP-3":
			img = d.Packed()
		case "COMP":
			var err error
			if img, err = d.Binary(BinaryFormat{}); err != nil {
				t.Fatalf("case %d: %v", c.ID, err)
			}
		default:
			t.Fatalf("case %d: usage %q", c.ID, c.Usage)
		}
		got := bytesDecimal(img) + " |" + wideDisplay(d.Num())
		if got != strings.TrimRight(c.Want, " ") && got != c.Want {
			t.Errorf("case %d %s %s %q %s\n got  %q\n want %q", c.ID, c.Pic, c.Usage, c.Mode, c.Args[0], got, c.Want)
		}
	}
}

func TestGoldenBinaryStore(t *testing.T) {
	cases := loadNumGolden(t, "binary")
	if len(cases) < 250 {
		t.Fatalf("fixture too small: %d", len(cases))
	}
	for _, c := range cases {
		p, err := ParsePic(c.Pic)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		f := binaryFormatFor(c)
		old, se0 := p.StoreBinaryAs(MustNum(c.Init), Truncation, f)
		if se0 {
			t.Fatalf("case %d: initial value %s does not fit", c.ID, c.Init)
		}
		nd, se := old.SetBinary(MustNum(c.Args[0]), goldenModes[c.Mode], f, c.SE)
		img, err := nd.Binary(f)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		got := fmt.Sprintf("%s|%d", bytesDecimal(img)+" ", b2i(se && c.SE))
		if got != c.Want {
			t.Errorf("case %d %s %s %s se=%v mode=%q value=%s init=%s\n got  %q\n want %q", c.ID, c.Flags, c.Usage, c.Pic, c.SE, c.Mode, c.Args[0], c.Init, got, c.Want)
		}
	}
}

func TestGoldenBinaryDecode(t *testing.T) {
	cases := loadNumGolden(t, "binary_decode")
	if len(cases) < 100 {
		t.Fatalf("fixture too small: %d", len(cases))
	}
	for _, c := range cases {
		p, err := ParsePic(c.Pic)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		d, err := p.UnpackBinary(hexToBytes(c.Args[0]), binaryFormatFor(c))
		if err != nil {
			t.Errorf("case %d %s %s %s %s: %v", c.ID, c.Flags, c.Usage, c.Pic, c.Args[0], err)
			continue
		}
		got := wideDisplay(d.Num())
		if c.Flags == "-fnotrunc" || c.Flags == "-std=ibm" || c.Flags == "-std=rm" {
			got = noPointDisplay(got) // these options also switch DISPLAY to digits plus a trailing sign
		}
		if got != c.Want {
			t.Errorf("case %d %s %s %s %s\n got  %q\n want %q", c.ID, c.Flags, c.Usage, c.Pic, c.Args[0], got, c.Want)
		}
	}
}

func TestGoldenPow(t *testing.T) {
	cases := loadNumGolden(t, "pow")
	recv := Pic{Digits: 30, Scale: 10, Signed: true}
	exact, approx, zz := 0, 0, 0
	for _, c := range cases {
		base, exp := MustNum(c.Args[0]), MustNum(c.Args[1])
		r := GnuExtend.Pow(base, exp)
		old, _ := recv.Store(MustNum("99"), Truncation)
		nd, se := old.Set(r, Truncation, true)
		got := fmt.Sprintf("%s|%d", gnuDisplay(nd), b2i(se))
		switch {
		case base.Sign() == 0 && exp.Sign() == 0:
			// GnuCOBOL raises the size error but still stores 1; Set keeps the receiver.
			zz++
			one, _ := recv.Store(MustNum("1"), Truncation)
			if got != gnuDisplay(old)+"|1" || c.Want != gnuDisplay(one)+"|1" {
				t.Errorf("case %d 0**0: got %q want %q", c.ID, got, c.Want)
			}
		case r.Invalid():
			// Irrational result: GnuCOBOL approximates, this module reports Invalid.
			approx++
			// (A result too large for the receiver is a size error in both.)
			if exp.scale == 0 || base.Sign() <= 0 || !se {
				t.Errorf("case %d %s ** %s: Invalid but GnuCOBOL says %q", c.ID, c.Args[0], c.Args[1], c.Want)
			}
		default:
			exact++
			if got != c.Want {
				t.Errorf("case %d %s ** %s\n got  %q\n want %q", c.ID, c.Args[0], c.Args[1], got, c.Want)
			}
		}
	}
	if exact < 100 || approx < 10 || zz != 1 {
		t.Errorf("coverage: %d exact, %d approximated by GnuCOBOL, %d 0**0", exact, approx, zz)
	}
	t.Logf("%d exact cases match, %d irrational results are Invalid here", exact, approx)
}

func intrinsicResult(c Ctx, fn string, a []Num) (Num, bool) {
	switch fn {
	case "ABS":
		return Abs(a[0]), true
	case "SIGN":
		return Sign(a[0]), true
	case "INTEGER":
		return Integer(a[0]), true
	case "INTEGER-PART":
		return IntegerPart(a[0]), true
	case "MOD":
		return Mod(a[0], a[1]), true
	case "REM":
		return Rem(a[0], a[1]), true
	case "MAX":
		return Max(a[0], a[1:]...), true
	case "MIN":
		return Min(a[0], a[1:]...), true
	case "SUM":
		return c.Sum(a...), true
	case "RANGE":
		return c.Range(a...), true
	case "MEDIAN":
		return c.Median(a...), true
	case "MEAN":
		return c.Mean(a...), true
	case "ORD-MAX":
		return FromInt64(int64(OrdMax(a...))), true
	case "ORD-MIN":
		return FromInt64(int64(OrdMin(a...))), true
	}
	return Num{}, false
}

func TestGoldenIntrinsic(t *testing.T) {
	cases := loadNumGolden(t, "intrinsic")
	perFn := map[string]int{}
	for _, c := range cases {
		args := make([]Num, len(c.Args))
		for i, s := range c.Args {
			args[i] = MustNum(s)
		}
		r, ok := intrinsicResult(GnuExtend, c.Fn, args)
		if !ok {
			t.Fatalf("case %d: function %s", c.ID, c.Fn)
		}
		var got string
		if strings.HasPrefix(c.Fn, "ORD") {
			n, _ := r.unscaled().Int64(), 0
			got = fmt.Sprintf("%03d", n)
		} else {
			got = wideDisplay(r)
		}
		if got != c.Want {
			t.Errorf("case %d %s(%s)\n got  %q\n want %q", c.ID, c.Fn, strings.Join(c.Args, ", "), got, c.Want)
		}
		perFn[c.Fn]++
	}
	if len(perFn) != 14 {
		t.Errorf("functions covered: %v", perFn)
	}
}

// numvalRecv renders a value as GnuCOBOL DISPLAYs PIC S9(20)V9(18), the receiver of
// the NUMVAL cases. It has 38 digits, more than a Dec holds, so it is done by hand.
func numvalRecv(n Num) string {
	u, _ := roundScale(n.unscaled(), n.scale, 18, Truncation)
	neg := u.Sign() < 0
	u = new(big.Int).Abs(u)
	u.Rem(u, pow10(38))
	s := fmt.Sprintf("%038s", u.String())
	s = strings.Replace(s, " ", "0", -1)
	out := "+"
	if neg && u.Sign() != 0 {
		out = "-"
	}
	return out + s[:20] + "." + s[20:]
}

// signInsideNumber: a + or - with a digit, dot or comma before it and a digit or
// dot after it.
func signInsideNumber(s string) bool {
	isNum := func(b byte, comma bool) bool { return (b >= '0' && b <= '9') || b == '.' || (comma && b == ',') }
	for k := 1; k+1 < len(s); k++ {
		if (s[k] == '+' || s[k] == '-') && isNum(s[k-1], true) && isNum(s[k+1], false) {
			return true
		}
	}
	return false
}

func TestGoldenNumval(t *testing.T) {
	cases := loadNumGolden(t, "numval")
	valid, invalid, validC, lax := 0, 0, 0, 0
	for _, c := range cases {
		s := c.Args[0]
		n1, e1 := Numval(s)
		n2, e2 := NumvalC(s, "")
		got := fmt.Sprintf("%s|%09d|%s|%09d", numvalRecv(n1), TestNumval(s), numvalRecv(n2), TestNumvalC(s, ""))
		if (e1 == nil) != (TestNumval(s) == 0) || (e2 == nil) != (TestNumvalC(s, "") == 0) {
			t.Errorf("case %d %q: value and test disagree", c.ID, s)
		}
		if signInsideNumber(s) {
			// GnuCOBOL takes a sign between digits ("5.-1" is -5.1); the standard syntax
			// (and this module) does not. The fixture keeps the cases; they are counted.
			lax++
			if TestNumval(s) == 0 || TestNumvalC(s, "") == 0 {
				t.Errorf("case %d %q: a sign inside the number must be invalid here", c.ID, s)
			}
			continue
		}
		if got != c.Want {
			t.Errorf("case %d %q\n got  %q\n want %q", c.ID, s, got, c.Want)
		}
		if TestNumval(s) == 0 {
			valid++
		} else {
			invalid++
		}
		if TestNumvalC(s, "") == 0 {
			validC++
		}
	}
	t.Logf("%d valid, %d invalid, %d valid as NUMVAL-C, %d with a sign inside the number (GnuCOBOL laxness, not copied)", valid, invalid, validC, lax)
	if valid < 100 || invalid < 100 || validC < 100 {
		t.Errorf("coverage: %d valid, %d invalid, %d valid NUMVAL-C", valid, invalid, validC)
	}
}

func classFlags(c Class) string {
	switch c {
	case ClassPositive:
		return "NP"
	case ClassNegative:
		return "NM"
	case ClassZero:
		return "NZ"
	}
	return "x"
}

// classPic builds the item of a class case and its zoned format.
func classItem(c numCase) (Pic, ZonedFormat, error) {
	p, err := ParsePic(c.Pic)
	if err != nil {
		return p, ZonedFormat{}, err
	}
	f := ZonedFormat{Charset: ASCII, Policy: SignStrict}
	switch c.Usage {
	case "SIGN IS LEADING":
		f.Sign = SignLeading
	case "SIGN IS TRAILING SEPARATE":
		f.Separate = true
	case "SIGN IS LEADING SEPARATE":
		f.Sign, f.Separate = SignLeading, true
	}
	return p, f, nil
}

func TestGoldenClass(t *testing.T) {
	cases := loadNumGolden(t, "class")
	packed, zoned, numeric := 0, 0, 0
	for _, c := range cases {
		p, f, err := classItem(c)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		raw := hexToBytes(c.Args[0])
		var got Class
		if c.Usage == "COMP-3" {
			packed++
			got = p.ClassifyPacked(raw, SignStrict)
		} else {
			zoned++
			got = p.ClassifyZoned(raw, f)
		}
		want := strings.TrimRight(c.Want, " ")
		if want[0] == 'x' {
			want = "x" // GnuCOBOL evaluates POSITIVE and the others on garbage; not copied
		} else {
			numeric++
		}
		if classFlags(got) != want {
			t.Errorf("case %d %s %s %s: got %s want %q", c.ID, c.Pic, c.Usage, c.Args[0], classFlags(got), c.Want)
		}
	}
	if packed < 100 || zoned < 90 || numeric < 30 {
		t.Errorf("coverage: %d packed, %d zoned, %d numeric", packed, zoned, numeric)
	}
}

// GnuCOBOL 3.1.2 stores a decimal in a COMP-2 item by converting it to a double
// with truncation toward zero (the multiple-precision conversion truncates), and
// in a COMP-1 item by casting that double to float (nearest even). Both steps are
// reproduced with EncodeFloat, so the cases verify Truncation and NearestEven.
func TestGoldenFloatEncode(t *testing.T) {
	cases := loadNumGolden(t, "float")
	for _, c := range cases {
		n := MustNum(c.Args[0])
		dbl, err := EncodeFloat(n, IEEE64LE, Truncation)
		if err != nil {
			t.Fatal(err)
		}
		got := dbl
		if c.Usage == "COMP-1" {
			exact, err := DecodeFloat(dbl, IEEE64LE)
			if err != nil && !exact.SizeError() { // more than 31 digits is fine here
				t.Fatal(err)
			}
			exact.sizeErr = false
			if got, err = EncodeFloat(exact, IEEE32LE, NearestEven); err != nil {
				t.Fatal(err)
			}
		}
		if bytesDecimal(got) != strings.TrimRight(c.Want, " ") {
			t.Errorf("case %d %s %s\n got  %s\n want %q", c.ID, c.Usage, c.Args[0], bytesDecimal(got), c.Want)
		}
	}
}

// GnuCOBOL's float-to-decimal conversion is exact (the first 30 digits of the
// stored double 0.1 are 0.099999999999999991673327315311...), so decoding is
// checked against it directly, after truncation to the receiver's 16 decimals.
func TestGoldenFloatDecode(t *testing.T) {
	cases := loadNumGolden(t, "float_decode")
	if len(cases) < 100 {
		t.Fatalf("fixture too small: %d", len(cases))
	}
	for _, c := range cases {
		f := IEEE64LE
		if c.Usage == "COMP-1" {
			f = IEEE32LE
		}
		n, err := DecodeFloatRounded(hexToBytes(c.Args[0]), f, 16, Truncation)
		if err != nil {
			t.Fatalf("case %d: %v", c.ID, err)
		}
		if got := wideDisplay(n); got != c.Want {
			t.Errorf("case %d %s %s\n got  %q\n want %q", c.ID, c.Usage, c.Args[0], got, c.Want)
		}
	}
}
