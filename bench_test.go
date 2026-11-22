package cobolnum

import "testing"

var (
	benchA   = MustNum("12345678.1234")
	benchB   = MustNum("-987.654321")
	benchNum Num
	benchOut []byte
)

func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		benchNum = GnuExtend.Add(benchA, benchB)
	}
}

func BenchmarkMul(b *testing.B) {
	for i := 0; i < b.N; i++ {
		benchNum = GnuExtend.Mul(benchA, benchB)
	}
}

func BenchmarkDiv(b *testing.B) {
	for i := 0; i < b.N; i++ {
		benchNum = GnuExtend.Div(benchA, benchB)
	}
}

func BenchmarkDivIBM(b *testing.B) {
	c := IBMExtend.Stmt(4)
	for i := 0; i < b.N; i++ {
		benchNum = c.Div(benchA, benchB)
	}
}

func BenchmarkPackedEncode(b *testing.B) {
	d, _ := Pic{Digits: 15, Scale: 2, Signed: true}.Store(benchA, Truncation)
	for i := 0; i < b.N; i++ {
		benchOut = d.Packed()
	}
}

func BenchmarkPackedDecode(b *testing.B) {
	p := Pic{Digits: 15, Scale: 2, Signed: true}
	d, _ := p.Store(benchA, Truncation)
	img := d.Packed()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := p.UnpackPacked(img); err != nil {
			b.Fatal(err)
		}
	}
}
