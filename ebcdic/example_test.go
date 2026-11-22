package ebcdic_test

import (
	"bytes"
	"fmt"

	"github.com/RustLangLatam/cobolnum-go/ebcdic"
)

func ExampleLookup() {
	cp, ok := ebcdic.Lookup(1140)
	fmt.Println(ok, cp.Name(), cp.Euro())
	_, ok = ebcdic.Lookup(9999)
	fmt.Println(ok)
	// Output:
	// true IBM1140 true
	// false
}

func ExampleCodePage_Decode() {
	cp, _ := ebcdic.Lookup(37)
	s, _ := cp.Decode([]byte{0xC8, 0x85, 0x93, 0x93, 0x96}) // PIC X(5)
	fmt.Println(s)
	// Output: Hello
}

func ExampleCodePage_Encode() {
	cp, _ := ebcdic.Lookup(37)
	b, _ := cp.Encode("COBOL 85")
	fmt.Printf("% X\n", b)
	// Output: C3 D6 C2 D6 D3 40 F8 F5
}

// A character the page cannot hold becomes the substitute byte by default,
// or an error under Strict.
func ExampleCodePage_Strict() {
	cp, _ := ebcdic.Lookup(37)
	b, _ := cp.Encode("5€") // the euro is not in 037
	fmt.Printf("% X\n", b)
	_, err := cp.Strict().Encode("5€")
	fmt.Println(err)
	b, _ = cp.Substitute(0x6F).Encode("5€")
	fmt.Printf("% X\n", b)
	// Output:
	// F5 3F
	// ebcdic: U+20AC at byte 1 has no mapping in CCSID 37
	// F5 6F
}

// The same byte is a different character in other pages.
func ExampleCodePage_Decode_pages() {
	for _, id := range []int{37, 500, 1047} {
		cp, _ := ebcdic.Lookup(id)
		s, _ := cp.Decode([]byte{0x4F, 0x5A})
		fmt.Println(id, s)
	}
	// Output:
	// 37 |!
	// 500 !]
	// 1047 |!
}

func ExampleCodePage_AppendEncode() {
	cp, _ := ebcdic.Lookup(1047)
	buf := make([]byte, 0, 64)
	buf, _ = cp.AppendEncode(buf, "ID=")
	buf, _ = cp.AppendEncode(buf, "42")
	fmt.Printf("% X\n", buf)
	// Output: C9 C4 7E F4 F2
}

func ExampleNewReader() {
	cp, _ := ebcdic.Lookup(37)
	src := bytes.NewReader([]byte{0xC1, 0xC2, 0xC3})
	var out bytes.Buffer
	_, _ = out.ReadFrom(ebcdic.NewReader(cp, src))
	fmt.Println(out.String())
	// Output: ABC
}

func ExampleNewWriter() {
	cp, _ := ebcdic.Lookup(37)
	var out bytes.Buffer
	w := ebcdic.NewWriter(cp, &out)
	_, _ = w.Write([]byte("A"))
	_ = w.Close()
	fmt.Printf("% X\n", out.Bytes())
	// Output: C1
}
