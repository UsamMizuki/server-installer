package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"
)

// panelSplit gives the small visible grip a generous, transparent drag target.
type panelSplit struct {
	widget.BaseWidget
	Offset            float64
	horizontal        bool
	leading, trailing fyne.CanvasObject
}

func newHSplit(a, b fyne.CanvasObject) *panelSplit { return newPanelSplit(a, b, true) }
func newVSplit(a, b fyne.CanvasObject) *panelSplit { return newPanelSplit(a, b, false) }
func newPanelSplit(a, b fyne.CanvasObject, horizontal bool) *panelSplit {
	s := &panelSplit{Offset: .5, horizontal: horizontal, leading: a, trailing: b}
	s.ExtendBaseWidget(s)
	return s
}
func (s *panelSplit) CreateRenderer() fyne.WidgetRenderer {
	grip := &splitGrip{split: s}
	grip.ExtendBaseWidget(grip)
	return &panelSplitRenderer{s: s, grip: grip}
}

const splitHitSize float32 = 16

type panelSplitRenderer struct {
	s    *panelSplit
	grip *splitGrip
}

func (r *panelSplitRenderer) Destroy() {}
func (r *panelSplitRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.s.leading, r.s.trailing, r.grip}
}
func (r *panelSplitRenderer) MinSize() fyne.Size {
	a, b := r.s.leading.MinSize(), r.s.trailing.MinSize()
	if r.s.horizontal {
		return fyne.NewSize(a.Width+b.Width+splitHitSize, fyne.Max(a.Height, b.Height))
	}
	return fyne.NewSize(fyne.Max(a.Width, b.Width), a.Height+b.Height+splitHitSize)
}
func (r *panelSplitRenderer) Layout(size fyne.Size) {
	a, b := r.s.leading.MinSize(), r.s.trailing.MinSize()
	total, amin, bmin := size.Height, a.Height, b.Height
	if r.s.horizontal {
		total, amin, bmin = size.Width, a.Width, b.Width
	}
	available := fyne.Max(0, total-splitHitSize)
	first := available * float32(r.s.Offset)
	if amin+bmin <= available {
		first = fyne.Max(amin, fyne.Min(available-bmin, first))
	} else if amin+bmin > 0 {
		first = available * amin / (amin + bmin)
	}
	second := available - first
	r.s.leading.Move(fyne.NewPos(0, 0))
	if r.s.horizontal {
		r.s.leading.Resize(fyne.NewSize(first, size.Height))
		r.grip.Move(fyne.NewPos(first, 0))
		r.grip.Resize(fyne.NewSize(splitHitSize, size.Height))
		r.s.trailing.Move(fyne.NewPos(first+splitHitSize, 0))
		r.s.trailing.Resize(fyne.NewSize(second, size.Height))
	} else {
		r.s.leading.Resize(fyne.NewSize(size.Width, first))
		r.grip.Move(fyne.NewPos(0, first))
		r.grip.Resize(fyne.NewSize(size.Width, splitHitSize))
		r.s.trailing.Move(fyne.NewPos(0, first+splitHitSize))
		r.s.trailing.Resize(fyne.NewSize(size.Width, second))
	}
}
func (r *panelSplitRenderer) Refresh() {
	r.Layout(r.s.Size())
	r.s.leading.Refresh()
	r.s.trailing.Refresh()
	r.grip.Refresh()
}

type splitGrip struct {
	widget.BaseWidget
	split             *panelSplit
	hovered, dragging bool
}

func (g *splitGrip) Cursor() desktop.Cursor {
	if g.split.horizontal {
		return desktop.HResizeCursor
	}
	return desktop.VResizeCursor
}
func (g *splitGrip) MouseIn(*desktop.MouseEvent)    { g.hovered = true; g.Refresh() }
func (g *splitGrip) MouseMoved(*desktop.MouseEvent) {}
func (g *splitGrip) MouseOut()                      { g.hovered = false; g.Refresh() }
func (g *splitGrip) DragEnd()                       { g.dragging = false; g.Refresh() }
func (g *splitGrip) Dragged(e *fyne.DragEvent) {
	s := g.split
	total, position, delta := s.Size().Height, g.Position().Y, e.Dragged.DY
	amin, bmin := s.leading.MinSize().Height, s.trailing.MinSize().Height
	if s.horizontal {
		total, position, delta = s.Size().Width, g.Position().X, e.Dragged.DX
		amin, bmin = s.leading.MinSize().Width, s.trailing.MinSize().Width
	}
	available := total - splitHitSize
	if available <= 0 || available < amin+bmin {
		return
	}
	first := fyne.Max(amin, fyne.Min(available-bmin, position+delta))
	s.Offset = float64(first / available)
	g.dragging = true
	s.Refresh()
}
func (g *splitGrip) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(color.Transparent)
	track.CornerRadius = 6
	handle := canvas.NewRectangle(theme.Color(theme.ColorNameInputBorder))
	handle.CornerRadius = 2
	return &splitGripRenderer{g: g, track: track, handle: handle}
}

type splitGripRenderer struct {
	g             *splitGrip
	track, handle *canvas.Rectangle
}

func (r *splitGripRenderer) Destroy()           {}
func (r *splitGripRenderer) MinSize() fyne.Size { return fyne.NewSize(splitHitSize, splitHitSize) }
func (r *splitGripRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.handle}
}
func (r *splitGripRenderer) Layout(size fyne.Size) {
	w, h := float32(4), fyne.Min(32, size.Height)
	tw, th := float32(12), fyne.Min(56, size.Height)
	if !r.g.split.horizontal {
		w, h = fyne.Min(32, size.Width), 4
		tw, th = fyne.Min(56, size.Width), 12
	}
	r.track.Move(fyne.NewPos((size.Width-tw)/2, (size.Height-th)/2))
	r.track.Resize(fyne.NewSize(tw, th))
	r.handle.Move(fyne.NewPos((size.Width-w)/2, (size.Height-h)/2))
	r.handle.Resize(fyne.NewSize(w, h))
}
func (r *splitGripRenderer) Refresh() {
	r.track.FillColor = color.Transparent
	r.handle.FillColor = theme.Color(theme.ColorNameInputBorder)
	if r.g.hovered || r.g.dragging {
		r.track.FillColor = theme.Color(theme.ColorNameHover)
		r.handle.FillColor = theme.Color(theme.ColorNamePrimary)
	}
	r.Layout(r.g.Size())
	r.track.Refresh()
	r.handle.Refresh()
}
