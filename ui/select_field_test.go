package ui

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestMenuHighlightHeightAcrossScripts(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	w := a.NewWindow("Menu row layout")
	defer w.Close()
	w.Resize(fyne.NewSize(640, 480))
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		w.Canvas().(test.WindowlessCanvas).SetScale(scale)
		for _, id := range []themeID{defaultThemeID, cyberpunkThemeID} {
			if err := (themeManager{app: a}).Select(id); err != nil {
				t.Fatal(err)
			}
			menu := widget.NewPopUpMenu(fyne.NewMenu("",
				fyne.NewMenuItem("默认主题", func() {}),
				fyne.NewMenuItem("Cyberpunk 2077", func() {}),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("中文 English é Á", func() {}),
			), w.Canvas())
			menu.ShowAtPosition(fyne.NewPos(20, 20))
			baseline := w.Canvas().Capture()
			pixelHeight := 0
			rowHeight, highlightHeight := float32(0), float32(0)
			for _, index := range []int{0, 1, 3} {
				menu.ActivateNext()
				item := menu.Items[index].(fyne.Widget)
				objects := test.WidgetRenderer(item).Objects()
				background := objects[0].(*canvas.Rectangle)
				label := objects[1].(*canvas.Text)
				if !background.Visible() {
					t.Fatalf("%s: active row %d has no highlight", id, index)
				}
				if index == 0 {
					rowHeight, highlightHeight = item.Size().Height, background.Size().Height
				} else if item.Size().Height != rowHeight || background.Size().Height != highlightHeight {
					t.Fatalf("%s: mixed-script rows have different heights", id)
				}
				selected := w.Canvas().Capture()
				position := a.Driver().AbsolutePositionForObject(item)
				first, last := selected.Bounds().Max.Y, -1
				for y := int(math.Floor(float64(position.Y * scale))); y < int(math.Ceil(float64((position.Y+item.Size().Height)*scale))); y++ {
					for x := int(math.Floor(float64(position.X * scale))); x < int(math.Ceil(float64((position.X+item.Size().Width)*scale))); x++ {
						br, bg, bb, ba := baseline.At(x, y).RGBA()
						sr, sg, sb, sa := selected.At(x, y).RGBA()
						if br != sr || bg != sg || bb != sb || ba != sa {
							first, last = min(first, y), max(last, y)
						}
					}
				}
				if last < first {
					t.Fatal("active highlight did not change any pixels")
				}
				if index == 0 {
					pixelHeight = last - first + 1
				} else if last-first+1 != pixelHeight {
					t.Fatalf("%s at scale %g: highlight pixel heights differ: %d vs %d", id, scale, pixelHeight, last-first+1)
				}
				if math.Abs(float64(label.Position().Y+label.Size().Height/2-rowHeight/2)) > 0.1 {
					t.Fatalf("%s: row %d text is not vertically centred", id, index)
				}
			}
			if menu.Items[2].Size().Height >= rowHeight {
				t.Fatal("separator was expanded to a menu row")
			}
			menu.Hide()
		}
	}
}
