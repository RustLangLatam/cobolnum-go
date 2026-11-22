package main

import (
	"testing"

	"golang.org/x/text/encoding/charmap"

	"github.com/RustLangLatam/cobolnum-go/ebcdic"
)

// TestAgainstXText compares every byte of the generated tables with
// golang.org/x/text/encoding/charmap, which has CCSIDs 37, 1047 and 1140. The
// decode direction is compared for all 256 bytes; the encode direction for all
// 256 code points the page decodes to.
func TestAgainstXText(t *testing.T) {
	for ccsid, cm := range map[int]*charmap.Charmap{
		37:   charmap.CodePage037,
		1047: charmap.CodePage1047,
		1140: charmap.CodePage1140,
	} {
		cp, ok := ebcdic.Lookup(ccsid)
		if !ok {
			t.Fatalf("CCSID %d missing", ccsid)
		}
		cp = cp.Strict()
		for i := 0; i < 256; i++ {
			b := byte(i)
			want := cm.DecodeByte(b)
			got, _ := cp.Decode([]byte{b})
			if got != string(want) {
				t.Errorf("%d: decode %#02x = %U, x/text %U", ccsid, b, []rune(got)[0], want)
			}
			enc, err := cm.NewEncoder().Bytes([]byte(string(want)))
			if err != nil || len(enc) != 1 || enc[0] != b {
				t.Errorf("%d: x/text does not round-trip %#02x", ccsid, b)
			}
			mine, err := cp.Encode(string(want))
			if err != nil || len(mine) != 1 || mine[0] != b {
				t.Errorf("%d: encode %U = %v %v, want %#02x", ccsid, want, mine, err, b)
			}
		}
	}
}
