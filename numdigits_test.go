package cobolnum

import (
	"math/big"
	"testing"
)

// numDigits is exact on both sides of every power of ten and of two that the
// bit-length estimate can misjudge.
func TestNumDigitsExactAtPowerBoundaries(t *testing.T) {
	for _, e := range []int{11369, 15373, 30000} {
		p := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(e)), nil)
		below := new(big.Int).Sub(p, big.NewInt(1))
		if got := numDigits(p); got != e+1 {
			t.Errorf("10^%d: %d digits, want %d", e, got, e+1)
		}
		if got := numDigits(below); got != e {
			t.Errorf("10^%d-1: %d digits, want %d", e, got, e)
		}
	}
	for _, b := range []int{13301, 13302} {
		p := new(big.Int).Lsh(big.NewInt(1), uint(b))
		for _, v := range []*big.Int{p, new(big.Int).Sub(p, big.NewInt(1)), new(big.Int).Neg(p)} {
			if got, want := numDigits(v), len(new(big.Int).Abs(v).String()); got != want {
				t.Errorf("2^%d: %d digits, want %d", b, got, want)
			}
		}
	}
}

func TestNumDigitsMatchesFormattingForEveryBitLength(t *testing.T) {
	for b := 0; b < 20000; b += 1 {
		p := new(big.Int).Lsh(big.NewInt(1), uint(b))
		for _, v := range []*big.Int{p, new(big.Int).Sub(p, big.NewInt(1))} {
			if got, want := numDigits(v), len(v.String()); v.Sign() != 0 && got != want {
				t.Fatalf("bits %d: %d digits, want %d", b, got, want)
			}
		}
	}
}
