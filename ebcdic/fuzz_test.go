//go:build go1.18

package ebcdic_test

import (
	"bytes"
	"testing"
	"unicode/utf8"

	"github.com/RustLangLatam/cobolnum-go/ebcdic"
)

// FuzzRoundTrip checks, for every page, that any byte string survives
// decode then encode, and that any string the page can encode survives
// encode then decode.
func FuzzRoundTrip(f *testing.F) {
	f.Add([]byte("Hello"), "Hello €")
	f.Add(all256(), "\xff\xfe")
	f.Add([]byte{}, "")
	f.Fuzz(func(t *testing.T, raw []byte, text string) {
		for _, cp := range ebcdic.All() {
			s, err := cp.Decode(raw)
			if err != nil {
				t.Fatalf("%d: %v", cp.CCSID(), err)
			}
			if !cp.PassThrough() && !utf8.ValidString(s) {
				t.Fatalf("%d: invalid UTF-8 from Decode", cp.CCSID())
			}
			back, err := cp.Strict().Encode(s)
			if err != nil || !bytes.Equal(back, raw) {
				t.Fatalf("%d: decode/encode mismatch: %v", cp.CCSID(), err)
			}
			enc, err := cp.Strict().Encode(text)
			if err != nil {
				// The default policy must still succeed.
				if _, lerr := cp.Encode(text); lerr != nil {
					t.Fatalf("%d: lenient encode: %v", cp.CCSID(), lerr)
				}
				continue
			}
			if dec, _ := cp.Decode(enc); dec != text {
				t.Fatalf("%d: encode/decode mismatch for %q", cp.CCSID(), text)
			}
		}
	})
}
