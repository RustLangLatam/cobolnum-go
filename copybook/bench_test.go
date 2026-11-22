package copybook

import (
	"os"
	"testing"
)

func BenchmarkParseCardDemoExport(b *testing.B) {
	src, err := os.ReadFile("testdata/carddemo/CVEXPORT.cpy")
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(src, Options{}); err != nil {
			b.Fatal(err)
		}
	}
}
