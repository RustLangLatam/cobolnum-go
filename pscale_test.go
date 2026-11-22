package cobolnum

import "testing"

func TestParsePic(t *testing.T) {
	good := []struct {
		in   string
		want Pic
		out  string
	}{
		{"9(3)PP", Pic{Digits: 3, Scale: -2}, "9(3)P(2)"},
		{"S9(3)PP", Pic{Digits: 3, Scale: -2, Signed: true}, "S9(3)P(2)"},
		{"PPP999", Pic{Digits: 3, Scale: 6}, "VP(3)9(3)"},
		{"SVPP9", Pic{Digits: 1, Scale: 3, Signed: true}, "SVP(2)9"},
		{"S9(5)V99", Pic{Digits: 7, Scale: 2, Signed: true}, "S9(5)V9(2)"},
		{"9999", Pic{Digits: 4}, "9(4)"},
		{"V99", Pic{Digits: 2, Scale: 2}, "V9(2)"},
		{"P9", Pic{Digits: 1, Scale: 2}, "VP9"},
		{"S9", Pic{Digits: 1, Signed: true}, "S9"},
	}
	for _, g := range good {
		got, err := ParsePic(g.in)
		if err != nil || got != g.want {
			t.Errorf("ParsePic(%q) = %+v, %v; want %+v", g.in, got, err, g.want)
			continue
		}
		if s := got.Picture(); s != g.out {
			t.Errorf("Picture(%q) = %q, want %q", g.in, s, g.out)
		}
		if back, err := ParsePic(got.Picture()); err != nil || back != got {
			t.Errorf("round trip of %q: %+v %v", g.in, back, err)
		}
	}
	for _, bad := range []string{"", "S", "V", "PP", "9X", "9(", "9()", "9(a)", "9(1001)", "P9P", "PP9V9", "9PV9", "9(32)", "SS9", "9PP9", "9(3", "VV9", "9(2)V9P", "9V9PP", "9(2)VPP"} {
		if p, err := ParsePic(bad); err == nil {
			t.Errorf("ParsePic(%q) = %+v, want an error", bad, p)
		}
	}
	if (Pic{Digits: 0}).Picture() != "" {
		t.Error("invalid picture must render empty")
	}
}

// Only the non-P positions are stored: images have Digits digits, and the value
// is the stored digits scaled by the P positions.
func TestPScalingStore(t *testing.T) {
	cases := []struct {
		pic, val string
		mode     Rounding
		plain    string
		packed   string
		se       bool
	}{
		{"9(3)PP", "4567", Truncation, "4500", "04 5F", false},
		{"9(3)PP", "4567", NearestAwayFromZero, "4600", "04 6F", false},
		{"S9(3)PP", "-98765", Truncation, "-98700", "98 7D", false},
		{"9(3)PP", "123456", Truncation, "23400", "23 4F", true},
		{"PPP999", "0.000987", Truncation, "0.000987", "98 7F", false},
		{"PPP999", "0.0004999", NearestAwayFromZero, "0.000500", "50 0F", false},
		{"SVPP9", "0.009", Truncation, "+0.009", "9C", false},
	}
	for _, c := range cases {
		p, err := ParsePic(c.pic)
		if err != nil {
			t.Fatal(err)
		}
		d, se := p.Store(MustNum(c.val), c.mode)
		if se != c.se {
			t.Errorf("%s %s: size error %v", c.pic, c.val, se)
		}
		want := c.plain
		if want[0] == '+' {
			want = want[1:]
		}
		if d.Plain() != want {
			t.Errorf("%s %s: got %s want %s", c.pic, c.val, d.Plain(), want)
		}
		if got := hexSpaced(d.Packed()); got != c.packed {
			t.Errorf("%s %s: packed %s want %s", c.pic, c.val, got, c.packed)
		}
		if n := len(d.Zoned(ASCII)); n != p.Digits {
			t.Errorf("%s: zoned image has %d bytes, want the %d stored digits", c.pic, n, p.Digits)
		}
	}
}

func hexSpaced(b []byte) string {
	const hexd = "0123456789ABCDEF"
	out := make([]byte, 0, len(b)*3)
	for i, x := range b {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, hexd[x>>4], hexd[x&15])
	}
	return string(out)
}
