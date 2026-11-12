package ui

import "testing"

func TestIMECandidateCoordinates(t *testing.T) {
	for _, c := range []struct {
		w, h         int
		wantX, wantY int32
	}{{800, 600, 100, 120}, {1200, 900, 150, 180}, {1600, 1200, 200, 240}} {
		x, y, height := imePixelPosition(100, 120, 20, 800, 600, c.w, c.h)
		if x != c.wantX || y != c.wantY || height < 20 {
			t.Fatalf("DPI conversion: %d %d %d", x, y, height)
		}
	}
	x, y, _ := imePixelPosition(-200, 9999, 20, 800, 600, 1200, 900)
	if x != 0 || y != 899 {
		t.Fatal("candidate can leave the client area")
	}
}
func TestCommandAutoHeight(t *testing.T) {
	measure := func(s string) float32 { return float32(len([]rune(s)) * 10) }
	for _, c := range []struct {
		text string
		want int
	}{{"", 1}, {"pwd", 1}, {"一二三四五六七八九十十一", 2}, {"a\nb\nc", 3}, {"a\nb\nc\nd\ne\nf\ng\nh\ni", 8}} {
		if n := commandRows(c.text, 100, measure); n != c.want {
			t.Fatalf("%q -> %d want %d", c.text, n, c.want)
		}
	}
}
