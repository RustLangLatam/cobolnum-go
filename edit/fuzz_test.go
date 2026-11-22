//go:build go1.18

package edit

import (
	"testing"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
)

// FuzzParsePicture checks that no picture, however hostile, panics Parse or
// any method of an accepted Picture, and that an accepted numeric-edited
// picture edits to exactly Size characters.
func FuzzParsePicture(f *testing.F) {
	seeds := []string{
		"ZZ,ZZ9.99CR", "$$$,$$9.99", "***,**9.99-", "+++9", "S9(5)V99", "X(10)", "XXBXX", "99/99/99", "9(65535)",
		"Z(31)9", "$$.$$", "ZZ9PP", "9(2", "9()", "CRDB", "((", "\x00", "9\xff", "A(1)B(1)0(1)/(1)", "$(40)", "-$-9",
	}
	for _, s := range seeds {
		f.Add(s, false, "$", false, false)
		f.Add(s, true, "#", true, false)
	}
	n := cobolnum.MustNum("-123456.789")
	f.Fuzz(func(t *testing.T, pic string, comma bool, cur string, blank, just bool) {
		p, err := Parse(pic, Options{DecimalPointIsComma: comma, Currency: cur, BlankWhenZero: blank, JustifiedRight: just})
		if err != nil {
			return
		}
		if s, err := p.MoveNum(n); err == nil {
			if len(s) != p.Size() {
				t.Fatalf("PIC %q: %q is %d characters, Size is %d", pic, s, len(s), p.Size())
			}
			if p.Category() == NumericEdited {
				if _, err := p.Deedit(s); err != nil {
					t.Fatalf("PIC %q: cannot de-edit its own result %q: %v", pic, s, err)
				}
			}
		}
		p.MoveText("abc")
		p.MoveText("123")
		p.Deedit(pic)
		p.NumericPic()
	})
}
