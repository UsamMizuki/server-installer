package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"math"
	"testing"
)

func TestTerminalFontIsActuallyMonospaced(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	tTheme := newTheme()
	a.Settings().SetTheme(tTheme)
	style := fyne.TextStyle{Monospace: true}
	narrow := fyne.MeasureText("iiii", 14, style).Width
	wide := fyne.MeasureText("WWWW", 14, style).Width
	if math.Abs(float64(narrow-wide)) > 0.1 {
		t.Fatalf("proportional font in terminal: %.2f vs %.2f", narrow, wide)
	}
	if font := theme.Font(style); font == nil {
		t.Fatal("terminal font missing")
	}
}
