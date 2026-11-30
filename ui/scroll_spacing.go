package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Fyne draws scrollbars over the viewport. Reserve space inside its content
// for the expanded 8px scrollbar plus a visible gap.
const scrollContentGutter float32 = 18

func scrollContent(content fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(0, 0, 0, scrollContentGutter), content)
}

func newVScroll(content fyne.CanvasObject) *container.Scroll {
	return container.NewVScroll(scrollContent(content))
}

// Pad pooled rows rather than nesting scrollers, preserving virtualization.
func newSpacedList(length func() int, create func() fyne.CanvasObject, update func(widget.ListItemID, fyne.CanvasObject)) *widget.List {
	return widget.NewList(length, func() fyne.CanvasObject {
		return scrollContent(create())
	}, func(id widget.ListItemID, row fyne.CanvasObject) {
		update(id, row.(*fyne.Container).Objects[0])
	})
}
