package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"testing"
)

func TestPanelSplitDrag(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	for _, horizontal := range []bool{true, false} {
		left, right := widget.NewLabel("服务器"), widget.NewLabel("输出")
		s := newPanelSplit(left, right, horizontal)
		s.Resize(fyne.NewSize(600, 400))
		r := test.WidgetRenderer(s).(*panelSplitRenderer)
		before := left.Size()
		r.grip.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 40, DY: 40}})
		after := left.Size()
		if horizontal && after.Width != before.Width+40 {
			t.Fatal("horizontal drag did not follow pointer")
		}
		if !horizontal && after.Height != before.Height+40 {
			t.Fatal("vertical drag did not follow pointer")
		}
		r.grip.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 10000, DY: 10000}})
		if right.Size().Width < right.MinSize().Width || right.Size().Height < right.MinSize().Height {
			t.Fatal("drag exceeded panel minimum")
		}
		r.grip.DragEnd()
		if r.grip.dragging {
			t.Fatal("drag state not cleared")
		}
	}
}
