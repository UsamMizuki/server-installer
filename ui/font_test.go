package ui

import (
	"golang.org/x/image/font/sfnt"
	"testing"
)

func TestWindowsFontExtraction(t *testing.T) {
	r, err := loadFont(`C:\Windows\Fonts\msyh.ttc`)
	if err != nil {
		t.Skip("Windows font not installed")
	}
	f, err := sfnt.Parse(r.Content())
	if err != nil {
		t.Fatal(err)
	}
	index, err := f.GlyphIndex(nil, '服')
	if err != nil || index == 0 {
		t.Fatalf("Chinese glyph missing: %d %v", index, err)
	}
}
func TestRejectInvalidFontCollection(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("ttcf000000000000"), []byte("ttcf00000000\xff\xff\xff\xff")} {
		if _, err := singleFace(data); err == nil {
			t.Fatal("invalid collection accepted")
		}
	}
}
