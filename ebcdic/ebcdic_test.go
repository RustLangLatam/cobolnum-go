package ebcdic_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/RustLangLatam/cobolnum-go/ebcdic"
)

var tablePages = []int{37, 273, 277, 278, 280, 284, 285, 297, 500, 871, 1047,
	1140, 1141, 1142, 1143, 1144, 1145, 1146, 1147, 1148, 1149}

func page(t testing.TB, ccsid int) ebcdic.CodePage {
	t.Helper()
	cp, ok := ebcdic.Lookup(ccsid)
	if !ok {
		t.Fatalf("Lookup(%d) not found", ccsid)
	}
	return cp
}

func all256() []byte {
	b := make([]byte, 256)
	for i := range b {
		b[i] = byte(i)
	}
	return b
}

func TestLookup(t *testing.T) {
	for _, id := range append(append([]int{}, tablePages...), 65535) {
		cp := page(t, id)
		if cp.CCSID() != id || cp.Name() == "" {
			t.Errorf("%d: CCSID %d name %q", id, cp.CCSID(), cp.Name())
		}
		if want := id >= 1140 && id <= 1149; cp.Euro() != want {
			t.Errorf("%d: Euro()=%v want %v", id, cp.Euro(), want)
		}
		if id != 65535 && !strings.Contains(cp.Source(), ".ucm") {
			t.Errorf("%d: Source()=%q", id, cp.Source())
		}
	}
	for _, id := range []int{0, 1, 36, 38, -37, 1139, 1150, 65534} {
		if _, ok := ebcdic.Lookup(id); ok {
			t.Errorf("Lookup(%d) found", id)
		}
	}
	if n := len(ebcdic.All()); n != 22 {
		t.Errorf("All() has %d pages, want 22", n)
	}
	if !page(t, 65535).PassThrough() || page(t, 37).PassThrough() {
		t.Error("PassThrough flags wrong")
	}
}

func TestRoundTripAllBytesEveryPage(t *testing.T) {
	for _, id := range tablePages {
		cp := page(t, id)
		seen := map[rune]byte{}
		for i := 0; i < 256; i++ {
			b := byte(i)
			s, err := cp.Decode([]byte{b})
			if err != nil || !utf8.ValidString(s) || utf8.RuneCountInString(s) != 1 {
				t.Fatalf("%d: Decode(%#02x) = %q, %v", id, b, s, err)
			}
			r, _ := utf8.DecodeRuneInString(s)
			if prev, dup := seen[r]; dup {
				t.Fatalf("%d: bytes %#02x and %#02x both decode to %U", id, prev, b, r)
			}
			seen[r] = b
			back, err := cp.Strict().Encode(s)
			if err != nil || !bytes.Equal(back, []byte{b}) {
				t.Fatalf("%d: Encode(%q) = %#v, %v; want %#02x", id, s, back, err, b)
			}
		}
		whole, err := cp.Decode(all256())
		if err != nil {
			t.Fatal(err)
		}
		back, err := cp.Strict().Encode(whole)
		if err != nil || !bytes.Equal(back, all256()) {
			t.Errorf("%d: whole-buffer round trip failed: %v", id, err)
		}
	}
}

func TestPassThroughIsIdentity(t *testing.T) {
	cp := page(t, 65535)
	in := append(all256(), 0xFF, 0xC3, 0x28)
	s, err := cp.Decode(in)
	if err != nil || s != string(in) {
		t.Fatalf("Decode: %v", err)
	}
	out, err := cp.Strict().Encode(string(in))
	if err != nil || !bytes.Equal(out, in) {
		t.Fatalf("Encode: %v", err)
	}
}

func TestInvariantCharacters(t *testing.T) {
	// The EBCDIC invariant set: the same byte in every supported page.
	inv := map[byte]rune{0x40: ' ', 0x4B: '.', 0x4C: '<', 0x4D: '(', 0x4E: '+', 0x50: '&',
		0x5C: '*', 0x5D: ')', 0x5E: ';', 0x60: '-', 0x61: '/', 0x6B: ',', 0x6C: '%',
		0x6D: '_', 0x6E: '>', 0x6F: '?', 0x7A: ':', 0x7D: '\'', 0x7E: '=', 0x7F: '"'}
	for b := byte(0); b <= 9; b++ {
		inv[0xF0+b] = '0' + rune(b)
	}
	for r := 'A'; r <= 'Z'; r++ {
		var up, low byte
		switch {
		case r <= 'I':
			up, low = 0xC1+byte(r-'A'), 0x81+byte(r-'A')
		case r <= 'R':
			up, low = 0xD1+byte(r-'J'), 0x91+byte(r-'J')
		default:
			up, low = 0xE2+byte(r-'S'), 0xA2+byte(r-'S')
		}
		inv[up], inv[low] = r, r+('a'-'A')
	}
	for _, id := range tablePages {
		cp := page(t, id)
		for b, want := range inv {
			s, _ := cp.Decode([]byte{b})
			if s != string(want) {
				t.Errorf("%d: %#02x = %q, want %q", id, b, s, want)
			}
		}
	}
}

func TestKnownTraps(t *testing.T) {
	type tc struct {
		ccsid int
		b     byte
		want  rune
	}
	for _, c := range []tc{
		// Line control: the Unicode tables keep LF at 0x25 and NEL at 0x15 in
		// 037, 500 and 1047 alike. z/OS UNIX iconv swaps them for 1047; that
		// variant ("swaplfnl" in ICU) is not provided.
		{37, 0x25, '\n'}, {37, 0x15, 0x85},
		{1047, 0x25, '\n'}, {1047, 0x15, 0x85},
		{500, 0x25, '\n'}, {500, 0x15, 0x85},
		{1140, 0x25, '\n'}, {1148, 0x25, '\n'},
		// 0x4F and 0x5A: bar and bang in 037/1047, bang and right bracket in 500.
		{37, 0x4F, '|'}, {37, 0x5A, '!'},
		{1047, 0x4F, '|'}, {1047, 0x5A, '!'},
		{500, 0x4F, '!'}, {500, 0x5A, ']'}, {500, 0x4A, '['},
		// Brackets, caret and not sign.
		{37, 0xBA, '['}, {37, 0xBB, ']'}, {37, 0xB0, '^'}, {37, 0x5F, '¬'}, {37, 0x4A, '¢'},
		{1047, 0xAD, '['}, {1047, 0xBD, ']'}, {1047, 0x5F, '^'}, {1047, 0xB0, '¬'},
		// National letters.
		{273, 0x4A, 'Ä'}, {273, 0x5A, 'Ü'}, {273, 0xA1, 'ß'},
		// Euro sign at 0x9F in the 114x pages, currency sign in the base pages.
		{37, 0x9F, '¤'}, {500, 0x9F, '¤'},
		// ... except 1142 and 1143 (Nordic), where the euro replaces the
		// currency sign at 0x5A and 0x9F stays a bracket.
		{1140, 0x9F, '€'}, {1141, 0x9F, '€'},
		{1142, 0x5A, '€'}, {277, 0x5A, '¤'}, {1142, 0x9F, ']'},
		{1143, 0x5A, '€'}, {278, 0x5A, '¤'}, {1143, 0x9F, ']'},
		{1144, 0x9F, '€'}, {1145, 0x9F, '€'},
		{1146, 0x9F, '€'}, {1147, 0x9F, '€'}, {1148, 0x9F, '€'},
		{1149, 0x9F, '€'},
	} {
		s, err := page(t, c.ccsid).Decode([]byte{c.b})
		if err != nil || s != string(c.want) {
			t.Errorf("CCSID %d byte %#02x = %q, want %q", c.ccsid, c.b, s, c.want)
		}
	}
}

func TestEuroPagesDifferFromBaseOnlyAtTheEuroByte(t *testing.T) {
	base := map[int]int{1140: 37, 1141: 273, 1142: 277, 1143: 278, 1144: 280,
		1145: 284, 1146: 285, 1147: 297, 1148: 500, 1149: 871}
	euroAt := map[int]int{1142: 0x5A, 1143: 0x5A} // every other euro page: 0x9F
	for euro, plain := range base {
		at := 0x9F
		if v, ok := euroAt[euro]; ok {
			at = v
		}
		e, _ := page(t, euro).Decode(all256())
		p, _ := page(t, plain).Decode(all256())
		er, pr := []rune(e), []rune(p)
		for i := range er {
			if i == at {
				if er[i] != '€' || pr[i] != '¤' {
					t.Errorf("%d vs %d at %#02x: %U %U", euro, plain, at, er[i], pr[i])
				}
			} else if er[i] != pr[i] {
				t.Errorf("%d vs %d differ at %#02x: %U %U", euro, plain, i, er[i], pr[i])
			}
		}
	}
}

func TestPagesAreDistinct(t *testing.T) {
	// Every pair of base pages differs somewhere, so a table copied to the
	// wrong CCSID is caught.
	seen := map[string]int{}
	for _, id := range tablePages {
		s, _ := page(t, id).Decode(all256())
		if prev, dup := seen[s]; dup {
			t.Errorf("%d and %d have identical tables", prev, id)
		}
		seen[s] = id
	}
}

func TestUnmappableStrict(t *testing.T) {
	cp := page(t, 37).Strict()
	_, err := cp.Encode("ab€c")
	var ue *ebcdic.UnmappableError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v", err)
	}
	if ue.CCSID != 37 || ue.Offset != 2 || ue.Rune != '€' {
		t.Errorf("%+v", ue)
	}
	if !strings.Contains(err.Error(), "U+20AC") {
		t.Error(err)
	}
	_, err = cp.Encode("a\xffb")
	if !errors.As(err, &ue) || ue.Offset != 1 || ue.Rune != utf8.RuneError {
		t.Errorf("invalid UTF-8: %v", err)
	}
	if !strings.Contains(err.Error(), "invalid UTF-8") {
		t.Error(err)
	}
	// Fullwidth forms are one-way fallbacks upstream and are not encoded.
	if _, err = cp.Encode("Ａ"); err == nil {
		t.Error("fullwidth A encoded")
	}
}

func TestUnmappableSubstitute(t *testing.T) {
	cp := page(t, 37)
	got, err := cp.Encode("a€b")
	if err != nil || !bytes.Equal(got, []byte{0x81, 0x3F, 0x82}) {
		t.Errorf("default SUB: %#v %v", got, err)
	}
	got, _ = cp.Substitute(0x6F).Encode("€")
	if !bytes.Equal(got, []byte{0x6F}) {
		t.Errorf("custom: %#v", got)
	}
	got, _ = cp.Substitute(0x00).Encode("€")
	if !bytes.Equal(got, []byte{0x00}) {
		t.Errorf("sub 0x00: %#v", got)
	}
	// One substitute per invalid byte, one per unmappable rune.
	got, _ = cp.Encode("\xff\xfe�")
	if !bytes.Equal(got, []byte{0x3F, 0x3F, 0x3F}) {
		t.Errorf("invalid UTF-8: %#v", got)
	}
	// Substitute and Strict switch the policy back and forth.
	if _, err := cp.Strict().Substitute(0x3F).Encode("€"); err != nil {
		t.Error(err)
	}
	// The euro page encodes the euro.
	got, _ = page(t, 1140).Strict().Encode("€")
	if !bytes.Equal(got, []byte{0x9F}) {
		t.Errorf("1140 euro: %#v", got)
	}
}

func TestEmptyAndZero(t *testing.T) {
	cp := page(t, 37)
	s, err := cp.Decode(nil)
	if s != "" || err != nil {
		t.Error(s, err)
	}
	b, err := cp.Encode("")
	if len(b) != 0 || err != nil {
		t.Error(b, err)
	}
	var zero ebcdic.CodePage
	if _, err := zero.Decode([]byte{1}); !errors.Is(err, ebcdic.ErrInvalidCodePage) {
		t.Error(err)
	}
	if _, err := zero.Encode("a"); !errors.Is(err, ebcdic.ErrInvalidCodePage) {
		t.Error(err)
	}
	if zero.CCSID() != 0 {
		t.Error("zero CCSID")
	}
}

func TestAppendVariants(t *testing.T) {
	cp := page(t, 1047)
	dst := []byte("pre:")
	out, err := cp.AppendEncode(dst, "Hi!")
	if err != nil || !bytes.Equal(out, append([]byte("pre:"), 0xC8, 0x89, 0x5A)) {
		t.Errorf("%#v %v", out, err)
	}
	out, err = cp.AppendDecode([]byte("x="), []byte{0xC8, 0x89, 0x5A, 0x25})
	if err != nil || string(out) != "x=Hi!\n" {
		t.Errorf("%q %v", out, err)
	}
	// On a strict failure dst comes back unchanged.
	dst = []byte("keep")
	out, err = cp.Strict().AppendEncode(dst, "ok€")
	if err == nil || string(out) != "keep" {
		t.Errorf("%q %v", out, err)
	}
	// Multi-byte output: C1 controls take two bytes, the euro three.
	out, _ = page(t, 1140).AppendDecode(nil, []byte{0x04, 0x9F})
	if string(out) != "\u009C€" {
		t.Errorf("%q", out)
	}
}

func TestAppendZeroAlloc(t *testing.T) {
	cp := page(t, 37).Strict()
	src := bytes.Repeat([]byte("Hello, World 123 "), 50)
	text := strings.Repeat("Hello, World 123 ", 50)
	decBuf := make([]byte, 0, 4*len(src))
	encBuf := make([]byte, 0, len(text))
	if n := testing.AllocsPerRun(20, func() { _, _ = cp.AppendDecode(decBuf[:0], src) }); n != 0 {
		t.Errorf("AppendDecode allocs = %v", n)
	}
	enc, _ := cp.AppendEncode(nil, text)
	if n := testing.AllocsPerRun(20, func() { _, _ = cp.AppendEncode(encBuf[:0], text) }); n != 0 {
		t.Errorf("AppendEncode allocs = %v", n)
	}
	if len(enc) != len(text) {
		t.Error("length")
	}
}

func TestLargeData(t *testing.T) {
	cp := page(t, 1047)
	big := bytes.Repeat(all256(), 4096) // 1 MiB
	s, err := cp.Decode(big)
	if err != nil {
		t.Fatal(err)
	}
	back, err := cp.Strict().Encode(s)
	if err != nil || !bytes.Equal(back, big) {
		t.Fatal("large round trip failed")
	}
}

func TestSpecialCharacters(t *testing.T) {
	cp := page(t, 1148).Strict() // 500 + euro
	for _, s := range []string{"é à ü ß ñ", "€100", "a'b\"c;--", "tab\there\r\n", "\u0000\u0001"} {
		b, err := cp.Encode(s)
		if err != nil {
			t.Errorf("%q: %v", s, err)
			continue
		}
		if got, _ := cp.Decode(b); got != s {
			t.Errorf("%q -> %q", s, got)
		}
	}
	// Emoji and CJK have no single-byte mapping.
	if _, err := cp.Encode("\U0001F600"); err == nil {
		t.Error("emoji encoded")
	}
}

func TestConcurrentUse(t *testing.T) {
	cp := page(t, 37)
	done := make(chan bool)
	for i := 0; i < 8; i++ {
		go func() {
			for j := 0; j < 200; j++ {
				b, _ := cp.Encode("Concurrent 123")
				if s, _ := cp.Decode(b); s != "Concurrent 123" {
					t.Error(s)
				}
			}
			done <- true
		}()
	}
	for i := 0; i < 8; i++ {
		<-done
	}
}
