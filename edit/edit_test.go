package edit

import (
	"errors"
	"strings"
	"sync"
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

func mustPic(t *testing.T, pic string, o Options) Picture {
	t.Helper()
	p, err := Parse(pic, o)
	if err != nil {
		t.Fatalf("Parse(%q): %v", pic, err)
	}
	return p
}

func TestParseCategories(t *testing.T) {
	tests := []struct {
		pic    string
		cat    Category
		size   int
		digits int
		scale  int
		signed bool
	}{
		{"X(5)", Alphanumeric, 5, 0, 0, false},
		{"x9A", Alphanumeric, 3, 0, 0, false},
		{"A(3)", Alphabetic, 3, 0, 0, false},
		{"AAB", AlphanumericEdited, 3, 0, 0, false},
		{"XX/XX", AlphanumericEdited, 5, 0, 0, false},
		{"9(5)", Numeric, 5, 5, 0, false},
		{"S9(5)V99", Numeric, 7, 7, 2, true},
		{"S99PPP", Numeric, 2, 2, -3, true},
		{"SPP99", Numeric, 2, 2, 4, true},
		{"ZZ,ZZ9.99", NumericEdited, 9, 7, 2, false},
		{"Z(5)9", NumericEdited, 6, 6, 0, false},
		{"$$$9.99", NumericEdited, 7, 5, 2, false}, // floating: the first $ is no digit
		{"+9.99", NumericEdited, 5, 3, 2, true},
		{"9.99CR", NumericEdited, 6, 3, 2, true},
		{"ZZ9V99", NumericEdited, 5, 5, 2, false}, // V takes no space
		{"ZZ9PP", NumericEdited, 3, 3, -2, false}, // nor does P
		{"99/99/99", NumericEdited, 8, 6, 0, false},
		{"99B99", NumericEdited, 5, 4, 0, false},
		{"9(3).9(2)", NumericEdited, 6, 5, 2, false},
		{"--,--9", NumericEdited, 6, 4, 0, true},
		{".99", NumericEdited, 3, 2, 2, false},
		{"99.", NumericEdited, 3, 2, 0, false}, // a trailing point is allowed here
	}
	for _, tt := range tests {
		p := mustPic(t, tt.pic, Options{})
		np, _ := p.NumericPic()
		if p.Category() != tt.cat || p.Size() != tt.size || np.Digits != tt.digits || np.Scale != tt.scale || np.Signed != tt.signed {
			t.Errorf("%q: got %v size %d pic %+v, want %v size %d digits %d scale %d signed %v",
				tt.pic, p.Category(), p.Size(), np, tt.cat, tt.size, tt.digits, tt.scale, tt.signed)
		}
	}
}

func TestParseRejects(t *testing.T) {
	bad := []string{
		"", " ", "9 9", "Q", "9(", "9()", "9(0)", "9(x)", "9(2", "(3)9", "9(99999999999)", "X(65537)",
		"CR99", "9C", "99D", "99CR9", "9CRDB", "99CR(2)", "99+-", "+9+", "+9CR", "9+9",
		"$", "+", "B", "0", ".", "V", "P", "9V9V9", "9.9.9", "V.9", ".V9", "9.V9",
		"Z*9", "9Z", "ZZ9.ZZ", "ZZ.Z9", "$$ZZ9", "ZZ$$9", "$$$.$$9", "$$9.$$", "$$.$9", "$9$", "9$",
		"--$$9", "$$--9", "-$-9", "$-9", "$+9", "B+9", "B$9", "99+B", "99CRB",
		"S99.99", "99S", "S9$", "PPZZ9", "9P9", "ZPP9", "99.99PP", "SP", "P9P",
		"9(32)", "Z(32)", "XA9N", "X$", "XV", "X+", "XZ", "A9S",
		"9(3)(2)", "9é", "X(5)\x00",
	}
	for _, pic := range bad {
		p, err := Parse(pic, Options{})
		if !errors.Is(err, ErrPicture) {
			t.Errorf("Parse(%q) = %v, %v; want ErrPicture", pic, p.Category(), err)
		}
	}
}

func TestParseOptionsAreValidated(t *testing.T) {
	tests := []struct {
		name string
		pic  string
		o    Options
	}{
		{"blank when zero on alphanumeric", "X(3)", Options{BlankWhenZero: true}},
		{"blank when zero on numeric", "9(3)", Options{BlankWhenZero: true}},
		{"blank when zero with asterisk", "***9", Options{BlankWhenZero: true}},
		{"justified on numeric-edited", "ZZ9", Options{JustifiedRight: true}},
		{"justified on alphanumeric-edited", "XBX", Options{JustifiedRight: true}},
		{"currency is a picture letter", "ZZ9", Options{Currency: "Z"}},
		{"currency is a digit", "ZZ9", Options{Currency: "5"}},
		{"currency is a space", "ZZ9", Options{Currency: " "}},
		{"currency is a period", "ZZ9", Options{Currency: "."}},
		{"currency string needs a symbol", "ZZ9", Options{Currency: "EUR"}},
		{"currency symbol is a plus", "ZZ9", Options{Currency: "EUR", CurrencySymbol: '+'}},
		{"currency string is not ASCII", "ZZ9", Options{Currency: "\xe2\x82\xac", CurrencySymbol: '#'}},
		{"old currency still in the picture", "$9", Options{Currency: "#"}},
	}
	for _, tt := range tests {
		if _, err := Parse(tt.pic, tt.o); !errors.Is(err, ErrPicture) {
			t.Errorf("%s: Parse(%q) err = %v, want ErrPicture", tt.name, tt.pic, err)
		}
	}
}

func TestMoveNumNumericEdited(t *testing.T) {
	comma := Options{DecimalPointIsComma: true}
	tests := []struct {
		name string
		pic  string
		o    Options
		val  string
		want string
	}{
		// zero suppression
		{"Z suppresses leading zeros", "ZZ,ZZ9.99", Options{}, "1234.5", " 1,234.50"},
		{"Z comma goes with the zeros", "ZZ,ZZ9.99", Options{}, "12.5", "    12.50"},
		{"Z all zero keeps the 9", "ZZ,ZZ9.99", Options{}, "0", "     0.00"},
		{"Z string past the point, value zero", "ZZ.ZZ", Options{}, "0", "     "},
		{"Z string past the point, small value", "ZZ.ZZ", Options{}, "0.05", "  .05"},
		{"Z does not suppress after a nonzero digit", "ZZ9", Options{}, "100", "100"},
		// check protection
		{"asterisk fill", "***,**9.99", Options{}, "1234.5", "**1,234.50"},
		{"asterisk fill small", "***,**9.99", Options{}, "7", "******7.00"},
		{"asterisk all zero keeps the point", "***.**", Options{}, "0", "***.**"},
		// floating insertion
		{"floating currency", "$$$,$$9.99", Options{}, "1234.5", " $1,234.50"},
		{"floating currency small", "$$$,$$9.99", Options{}, "12.5", "    $12.50"},
		{"floating currency zero", "$$$,$$9.99", Options{}, "0", "     $0.00"},
		{"floating currency over the point, zero", "$$$.$$", Options{}, "0", "      "},
		{"floating currency over the point, value", "$$$.$$", Options{}, "1.5", " $1.50"},
		{"floating minus positive", "--,--9.99", Options{}, "12.5", "    12.50"},
		{"floating minus negative", "--,--9.99", Options{}, "-12.5", "   -12.50"},
		{"floating plus negative", "++,++9.99", Options{}, "-12.5", "   -12.50"},
		{"floating plus positive", "++,++9.99", Options{}, "12.5", "   +12.50"},
		{"floating sign takes the comma position", "--,---", Options{}, "-1234", "-1,234"},
		{"fixed sign then floating currency", "+$$$9", Options{}, "5", "+  $5"},
		// sign editing
		{"fixed plus", "+999.99", Options{}, "12.3", "+012.30"},
		{"fixed plus negative", "+999.99", Options{}, "-12.3", "-012.30"},
		{"fixed minus positive", "-999.99", Options{}, "12.3", " 012.30"},
		{"fixed minus negative", "-999.99", Options{}, "-12.3", "-012.30"},
		{"trailing minus", "999.99-", Options{}, "-12.3", "012.30-"},
		{"trailing plus", "999.99+", Options{}, "12.3", "012.30+"},
		{"CR negative", "999.99CR", Options{}, "-12.3", "012.30CR"},
		{"CR positive", "999.99CR", Options{}, "12.3", "012.30  "},
		{"DB negative", "999.99DB", Options{}, "-12.3", "012.30DB"},
		{"lower case CR", "999.99cr", Options{}, "-1", "001.00CR"},
		{"negative zero is positive", "-9.99", Options{}, "-0.001", " 0.00"},
		{"negative that truncates to zero", "999.99CR", Options{}, "-0.004", "000.00  "},
		// fixed currency and insertion
		{"fixed currency", "$9(3).99", Options{}, "5", "$005.00"},
		{"B inserts a space", "99B99B99", Options{}, "123456", "12 34 56"},
		{"0 inserts a zero", "99099", Options{}, "1234", "12034"},
		{"slash inserts a slash", "99/99/99", Options{}, "311299", "31/12/99"},
		{"B inside a Z string is suppressed", "ZZBZZ9", Options{}, "5", "     5"},
		{"B after a digit is kept", "ZZBZZ9", Options{}, "1234", " 1 234"},
		// the MOVE rule: truncate, never round, drop high-order digits
		{"decimals truncate", "999.99", Options{}, "1.999", "001.99"},
		{"high-order digits drop", "99.9", Options{}, "1234.56", "34.5"},
		{"trailing P", "ZZ9PP", Options{}, "12345", "123"},
		{"trailing P small", "ZZ9PP", Options{}, "99", "  0"},
		{"V takes no space", "ZZ9V99", Options{}, "1.5", "  150"},
		// BLANK WHEN ZERO
		{"blank when zero blanks zero", "ZZ9.99", Options{BlankWhenZero: true}, "0", "      "},
		{"blank when zero blanks a 9 string", "999.99", Options{BlankWhenZero: true}, "0.001", "      "},
		{"blank when zero keeps a value", "ZZ9.99", Options{BlankWhenZero: true}, "1", "  1.00"},
		{"blank when zero over a floating sign", "---9", Options{BlankWhenZero: true}, "0", "    "},
		// DECIMAL-POINT IS COMMA
		{"comma point", "ZZ.ZZ9,99", comma, "1234.5", " 1.234,50"},
		{"comma point floating", "$$.$$9,99", comma, "12.5", "   $12,50"},
		{"comma point zero", "ZZ.ZZ9,99", comma, "0", "     0,00"},
		// CURRENCY SIGN
		{"other currency sign", "##,##9.99", Options{Currency: "#"}, "1234.5", "#1,234.50"},
		{"currency string, dollar picture symbol", "$$9", Options{Currency: "#", CurrencySymbol: '$'}, "5", " #5"},
		{"multi-character currency", "UUU9", Options{Currency: "EUR", CurrencySymbol: 'U'}, "5", "  EUR5"},
		{"multi-character currency fills the string", "UUU9", Options{Currency: "EUR", CurrencySymbol: 'u'}, "123", "EUR123"},
		{"multi-character fixed currency", "U9(3).99", Options{Currency: "EUR", CurrencySymbol: 'U'}, "5", "EUR005.00"},
		{"floating string that starts after the point", ".$$", Options{}, "0.7", ".$7"},
		{"multi-character floating currency, zero", "UUU9", Options{Currency: "EUR", CurrencySymbol: 'U'}, "0", "  EUR0"},
	}
	for _, tt := range tests {
		p := mustPic(t, tt.pic, tt.o)
		got, err := p.MoveNum(cobolnum.MustNum(tt.val))
		if err != nil || got != tt.want {
			t.Errorf("%s: PIC %s MOVE %s = %q, %v; want %q", tt.name, tt.pic, tt.val, got, err, tt.want)
		}
		if err == nil && len(got) != p.Size() {
			t.Errorf("%s: result %q is %d characters, Size is %d", tt.name, got, len(got), p.Size())
		}
	}
}

func TestMoveNumRejectsWhatHasNoValue(t *testing.T) {
	p := mustPic(t, "ZZ9", Options{})
	noValue := cobolnum.GnuExtend.Div(cobolnum.MustNum("1"), cobolnum.MustNum("0"))
	invalid := cobolnum.IBMExtend.Add(cobolnum.MustNum("1"), cobolnum.MustNum("1")) // no Stmt
	for name, n := range map[string]cobolnum.Num{"zero divisor": noValue, "invalid context": invalid} {
		if got, err := p.MoveNum(n); !errors.Is(err, ErrSource) {
			t.Errorf("%s: got %q, %v; want ErrSource", name, got, err)
		}
	}
	if _, err := p.MoveDec(cobolnum.Dec{}); !errors.Is(err, ErrSource) {
		t.Errorf("MoveDec of an invalid Dec: %v, want ErrSource", err)
	}
	var zero Picture
	if _, err := zero.MoveNum(cobolnum.MustNum("1")); !errors.Is(err, ErrCategory) {
		t.Errorf("zero Picture: %v, want ErrCategory", err)
	}
}

func TestMoveNumHugeValuesAreCut(t *testing.T) {
	p := mustPic(t, "ZZ9", Options{})
	got, err := p.MoveNum(cobolnum.MustNum("123456789012345678901234567890123456789012345678901234567890"))
	if err != nil || got != "890" {
		t.Errorf("got %q, %v; want the low-order digits 890", got, err)
	}
}

func TestMoveDec(t *testing.T) {
	d := func(pic cobolnum.Pic, v string) cobolnum.Dec {
		t.Helper()
		x, _, err := pic.ParseDec(v, cobolnum.Truncation)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	edited := mustPic(t, "ZZ,ZZ9.99-", Options{})
	if got, err := edited.MoveDec(d(cobolnum.Pic{Digits: 7, Scale: 2, Signed: true}, "-1234.5")); err != nil || got != " 1,234.50-" {
		t.Errorf("edited: %q, %v", got, err)
	}
	alnum := mustPic(t, "X(6)", Options{})
	src := d(cobolnum.Pic{Digits: 4, Signed: true}, "-42")
	for pic, want := range map[string]string{"X(6)": "0042  ", "X(3)": "004", "XBXX": "0 04"} {
		p := mustPic(t, pic, Options{})
		if got, err := p.MoveDec(src); err != nil || got != want {
			t.Errorf("PIC %s: %q, %v; want %q (digits only, no sign)", pic, got, err, want)
		}
	}
	if got, err := mustPic(t, "X(6)", Options{JustifiedRight: true}).MoveDec(src); err != nil || got != "  0042" {
		t.Errorf("justified: %q, %v", got, err)
	}
	if _, err := alnum.MoveDec(d(cobolnum.Pic{Digits: 5, Scale: 2}, "1.5")); !errors.Is(err, ErrSource) {
		t.Errorf("a scaled item to alphanumeric: %v, want ErrSource", err)
	}
	if _, err := mustPic(t, "A(5)", Options{}).MoveDec(src); !errors.Is(err, ErrCategory) {
		t.Errorf("numeric to alphabetic: %v, want ErrCategory", err)
	}
	if _, err := mustPic(t, "9(5)", Options{}).MoveDec(src); !errors.Is(err, ErrCategory) {
		t.Errorf("numeric to numeric: %v, want ErrCategory (use Pic.Store)", err)
	}
	if _, err := alnum.MoveNum(cobolnum.MustNum("1")); !errors.Is(err, ErrCategory) {
		t.Errorf("MoveNum to alphanumeric: %v, want ErrCategory", err)
	}
}

func TestMoveText(t *testing.T) {
	tests := []struct {
		pic  string
		o    Options
		src  string
		want string
	}{
		{"X(5)", Options{}, "AB", "AB   "},
		{"X(5)", Options{}, "ABCDEFG", "ABCDE"},
		{"X(5)", Options{}, "", "     "},
		{"X(5)", Options{JustifiedRight: true}, "AB", "   AB"},
		{"X(5)", Options{JustifiedRight: true}, "ABCDEFG", "CDEFG"},
		{"A(4)", Options{}, "ab", "ab  "},
		{"A(4)", Options{JustifiedRight: true}, "ab", "  ab"},
		{"X(3)", Options{}, "a\xffb", "a\xffb"}, // bytes, as COBOL storage
		{"XXBXX", Options{}, "ABCD", "AB CD"},
		{"XXBXX", Options{}, "AB", "AB   "},
		{"XXBXX", Options{}, "ABCDEFGH", "AB CD"},
		{"XX/XX/0X", Options{}, "ABCDE", "AB/CD/0E"},
		{"99B99", Options{}, "12", "00 12"}, // numeric-edited: the unsigned integer 12
	}
	for _, tt := range tests {
		p := mustPic(t, tt.pic, tt.o)
		if got, err := p.MoveText(tt.src); err != nil || got != tt.want {
			t.Errorf("PIC %s %+v MOVE %q = %q, %v; want %q", tt.pic, tt.o, tt.src, got, err, tt.want)
		}
	}
}

func TestMoveTextToNumericEdited(t *testing.T) {
	p := mustPic(t, "ZZ,ZZ9.99", Options{})
	if got, err := p.MoveText("12345"); err != nil || got != "12,345.00" {
		t.Errorf("got %q, %v; want the unsigned integer 12345", got, err)
	}
	if got, err := p.MoveText("1234567"); err != nil || got != "34,567.00" {
		t.Errorf("got %q, %v; want the high-order digits dropped", got, err)
	}
	for _, bad := range []string{"", "-12", "1.5", " 12", "12A"} {
		if _, err := p.MoveText(bad); !errors.Is(err, ErrSource) {
			t.Errorf("%q: %v, want ErrSource", bad, err)
		}
	}
	if _, err := mustPic(t, "9(5)", Options{}).MoveText("12345"); !errors.Is(err, ErrCategory) {
		t.Errorf("text to numeric through MoveText: %v, want ErrCategory (use ToNumeric)", err)
	}
}

func TestToNumeric(t *testing.T) {
	tests := []struct {
		pic  cobolnum.Pic
		src  string
		want string
	}{
		{cobolnum.Pic{Digits: 5}, "123", "00123"[2:]},
		{cobolnum.Pic{Digits: 3}, "12345", "345"},
		{cobolnum.Pic{Digits: 5, Scale: 2}, "12345", "345.00"},
		{cobolnum.Pic{Digits: 5, Scale: 2}, "7", "7.00"},
		{cobolnum.Pic{Digits: 3, Scale: -2}, "12345", "12300"},
		{cobolnum.Pic{Digits: 4, Signed: true}, "0042", "42"},
		{cobolnum.Pic{Digits: 2}, "000", "0"},
	}
	for _, tt := range tests {
		d, err := ToNumeric(tt.src, tt.pic)
		if err != nil {
			t.Errorf("%+v %q: %v", tt.pic, tt.src, err)
			continue
		}
		if got := d.Plain(); got != tt.want {
			t.Errorf("%+v MOVE %q = %s, want %s", tt.pic, tt.src, got, tt.want)
		}
	}
	for _, bad := range []string{"", "+1", "-1", "1.5", " 1", "1 ", "1e3", "١"} {
		if _, err := ToNumeric(bad, cobolnum.Pic{Digits: 5}); !errors.Is(err, ErrSource) {
			t.Errorf("%q: %v, want ErrSource", bad, err)
		}
	}
	if _, err := ToNumeric("1", cobolnum.Pic{}); err == nil {
		t.Error("an invalid numeric picture must be an error")
	}
	long := make([]byte, 300)
	for i := range long {
		long[i] = '7'
	}
	if d, err := ToNumeric(string(long), cobolnum.Pic{Digits: 4}); err != nil || d.Plain() != "7777" {
		t.Errorf("300 digits: %v, %v", d.Plain(), err)
	}
}

func TestDeedit(t *testing.T) {
	tests := []struct {
		pic  string
		o    Options
		text string
		want string // Dec.Plain of the result
	}{
		{"ZZ,ZZ9.99", Options{}, " 1,234.50", "1234.50"},
		{"ZZ,ZZ9.99", Options{}, "     0.00", "0.00"},
		{"ZZ,ZZ9.99", Options{}, "         ", "0.00"},
		{"$$$,$$9.99", Options{}, " $1,234.50", "1234.50"},
		{"$$$,$$9.99", Options{}, "    $12.50", "12.50"},
		{"---,--9.99", Options{}, " -1,234.50", "-1234.50"},
		{"---,--9.99", Options{}, "  1,234.50", "1234.50"},
		{"--,---", Options{}, "-1,234", "-1234"}, // the sign sits where the comma would be
		{"+++9", Options{}, "-123", "-123"},
		{"+++9", Options{}, "+123", "123"},
		{"999.99-", Options{}, "012.30-", "-12.30"},
		{"999.99-", Options{}, "012.30 ", "12.30"},
		{"999.99CR", Options{}, "012.30CR", "-12.30"},
		{"999.99CR", Options{}, "012.30  ", "12.30"},
		{"999.99DB", Options{}, "012.30DB", "-12.30"},
		{"***,**9.99", Options{}, "**1,234.50", "1234.50"},
		{"***,**9.99", Options{}, "***,**0.00", "0.00"},
		{"***.**", Options{}, "***.**", "0.00"},
		{"99/99/99", Options{}, "31/12/99", "311299"},
		{"ZZ.ZZ9,99", Options{DecimalPointIsComma: true}, " 1.234,50", "1234.50"},
		{"ZZ9PP", Options{}, " 12", "1200"},
		{"ZZ9V99", Options{}, " 1250", "12.50"},
		{"##9.99", Options{Currency: "#"}, " #1.50", "1.50"},
	}
	for _, tt := range tests {
		p := mustPic(t, tt.pic, tt.o)
		d, err := p.Deedit(tt.text)
		if err != nil || d.Plain() != tt.want {
			t.Errorf("PIC %s de-edit %q = %q, %v; want %s", tt.pic, tt.text, d.Plain(), err, tt.want)
		}
	}
}

func TestDeeditThenStore(t *testing.T) {
	p := mustPic(t, "ZZ,ZZ9.99-", Options{})
	text, _ := p.MoveNum(cobolnum.MustNum("-1234.567"))
	d, err := p.Deedit(text)
	if err != nil {
		t.Fatal(err)
	}
	// MOVE edited TO S9(3)V9: the high-order digit drops, the decimals truncate.
	got, _ := cobolnum.Pic{Digits: 4, Scale: 1, Signed: true}.Store(d.Num(), cobolnum.Truncation)
	if got.Plain() != "-234.5" {
		t.Errorf("got %s, want -234.5", got.Plain())
	}
}

func TestDeeditRejects(t *testing.T) {
	p := mustPic(t, "ZZ9.99CR", Options{})
	for _, bad := range []string{"", "  1.50", "  1.50CRX", " 1x.50  ", "  1.50CX", "  1.50 R", " -1.50  "} {
		if d, err := p.Deedit(bad); !errors.Is(err, ErrSource) {
			t.Errorf("%q = %v, %v; want ErrSource", bad, d.Plain(), err)
		}
	}
	for _, pic := range []string{"X(3)", "9(3)", "A"} {
		if _, err := mustPic(t, pic, Options{}).Deedit("123"); !errors.Is(err, ErrCategory) {
			t.Errorf("PIC %s: want ErrCategory", pic)
		}
	}
}

func TestRoundTripKeepsTheStoredValue(t *testing.T) {
	pics := []string{"ZZ,ZZ9.99", "$$$,$$9.99CR", "---,--9.99", "***,**9.99-", "+999.99", "99/99/99", "ZZ9PP", "$ZZ,ZZ9.99"}
	vals := []string{"0", "1", "-1", "0.5", "-0.5", "12345.67", "-99999.99", "999999.999"}
	for _, pic := range pics {
		p := mustPic(t, pic, Options{})
		np, _ := p.NumericPic()
		for _, v := range vals {
			n := cobolnum.MustNum(v)
			text, err := p.MoveNum(n)
			if err != nil {
				t.Fatal(err)
			}
			d, err := p.Deedit(text)
			if err != nil {
				t.Errorf("PIC %s %s: de-edit %q: %v", pic, v, text, err)
				continue
			}
			want, _ := np.Store(n, cobolnum.Truncation)
			if !np.Signed && want.Num().Sign() < 0 {
				want, _ = np.Store(want.Num().Neg(), cobolnum.Truncation)
			}
			// An unsigned edited picture loses the sign: compare magnitudes.
			if d.Plain() != want.Plain() && !(!np.Signed && d.Plain() == want.Plain()[1:]) {
				t.Errorf("PIC %s %s: %q de-edits to %s, stored %s", pic, v, text, d.Plain(), want.Plain())
			}
		}
	}
}

func TestPictureIsSafeForConcurrentUse(t *testing.T) {
	p := mustPic(t, "$$$,$$9.99CR", Options{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				got, err := p.MoveNum(cobolnum.FromInt64(int64(-i*1000 - j)))
				if err != nil || len(got) != p.Size() {
					t.Errorf("%q %v", got, err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestHostilePicturesNeverPanic(t *testing.T) {
	hostile := []string{
		"Z(65535)", "9(65535)", "X(65536)", "B(65535)9", "$(65535)", "((((", "))))", "9((((3))))",
		"9(00000000000000000000003)", "9(2147483648)", "9(4294967296)", "\xff\xfe\xfd", "99\x009",
		"+(30000)9", "Z(31)Z(31)", "9.9.9.9.9", "CRCRCR", "DBDBDB", "S", "SS9", "VVV", "PPPP", "PPP9PPP",
	}
	for _, pic := range hostile {
		p, err := Parse(pic, Options{})
		if err != nil {
			continue
		}
		// an accepted picture must also be usable
		_, _ = p.MoveNum(cobolnum.MustNum("-123.456"))
		_, _ = p.MoveText("abc")
		_, _ = p.Deedit("")
	}
}

// De-editing agrees with the root package's NUMVAL on the text both can read.
func TestDeeditAgreesWithNumval(t *testing.T) {
	tests := []struct{ pic, text string }{
		{"ZZ,ZZ9.99-", " 1,234.50-"}, {"ZZ,ZZ9.99-", "    12.00 "}, {"ZZ9.99CR", "  1.50CR"},
		{"ZZ9.99CR", " 12.00  "}, {"ZZ9.99DB", "  1.50DB"}, {"+999.99", "-012.30"}, {"-999.99", " 012.30"},
		{"Z99", " 42"},
	}
	for _, tt := range tests {
		p := mustPic(t, tt.pic, Options{})
		got, err := p.Deedit(tt.text)
		clean := strings.ReplaceAll(tt.text, ",", "")
		want, err2 := cobolnum.Numval(clean)
		if err != nil || err2 != nil || got.Num().Cmp(want) != 0 {
			t.Errorf("PIC %s %q: Deedit %v (%v), Numval %v (%v)", tt.pic, tt.text, got.Plain(), err, want, err2)
		}
	}
}

func TestNumericPicturesAgreeWithParsePic(t *testing.T) {
	for _, s := range []string{"S9(5)V99", "9(3)PP", "PPP999", "SVPP9", "S99PPP", "SPP99"} {
		want, err := cobolnum.ParsePic(s)
		p := mustPic(t, s, Options{})
		if got, _ := p.NumericPic(); err != nil || got != want {
			t.Errorf("%s: %+v, root %+v (%v)", s, got, want, err)
		}
	}
}
