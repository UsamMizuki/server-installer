package ui

import "testing"

func TestWindowFitsWorkArea(t *testing.T) {
	for _, r := range [][4]int{{0, 0, 1366, 728}, {0, 0, 1920, 1040}, {-1920, -200, 0, 840}, {0, 0, 800, 560}} {
		x, y, w, h := fitBounds(2080, 1400, r[0], r[1], r[2], r[3])
		if x < r[0] || y < r[1] || x+w > r[2] || y+h > r[3] {
			t.Fatalf("offscreen: %v -> %d,%d %dx%d", r, x, y, w, h)
		}
	}
}
