package ebcdic_test

import (
	"bytes"
	"testing"

	"github.com/RustLangLatam/cobolnum-go/ebcdic"
)

func BenchmarkAppendDecode(b *testing.B) {
	cp, _ := ebcdic.Lookup(37)
	src := bytes.Repeat(all256(), 16) // 4 KiB
	dst := make([]byte, 0, 4*len(src))
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		dst, _ = cp.AppendDecode(dst[:0], src)
	}
}

func BenchmarkAppendEncode(b *testing.B) {
	cp, _ := ebcdic.Lookup(1140)
	src, _ := cp.Decode(bytes.Repeat(all256(), 16))
	dst := make([]byte, 0, len(src))
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		dst, _ = cp.AppendEncode(dst[:0], src)
	}
}

func BenchmarkDecode(b *testing.B) {
	cp, _ := ebcdic.Lookup(37)
	src := bytes.Repeat([]byte{0xC8, 0x85, 0x93, 0x93, 0x96, 0x40}, 700) // 4.2 KB of ASCII-range text
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = cp.Decode(src)
	}
}
