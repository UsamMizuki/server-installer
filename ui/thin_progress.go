package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type thinProgress struct {
	widget.BaseWidget
	value float64
}

func newThinProgress() *thinProgress { p := &thinProgress{}; p.ExtendBaseWidget(p); return p }
func (p *thinProgress) SetValue(v float64) {
	value := max(0, min(1, v))
	if p.value == value {
		return
	}
	p.value = value
	p.Refresh()
}
func (p *thinProgress) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	fill := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	track.CornerRadius = 3
	fill.CornerRadius = 3
	return &thinProgressRenderer{p: p, track: track, fill: fill}
}

type thinProgressRenderer struct {
	p           *thinProgress
	track, fill *canvas.Rectangle
}

func (r *thinProgressRenderer) Layout(s fyne.Size) {
	r.track.Move(fyne.NewPos(0, (s.Height-6)/2))
	r.fill.Move(fyne.NewPos(0, (s.Height-6)/2))
	r.track.Resize(fyne.NewSize(s.Width, 6))
	r.fill.Resize(fyne.NewSize(s.Width*float32(r.p.value), 6))
}
func (r *thinProgressRenderer) MinSize() fyne.Size { return fyne.NewSize(100, 8) }
func (r *thinProgressRenderer) Refresh() {
	r.track.FillColor = theme.Color(theme.ColorNameInputBackground)
	r.fill.FillColor = theme.Color(theme.ColorNamePrimary)
	r.Layout(r.p.Size())
	r.track.Refresh()
	r.fill.Refresh()
}
func (r *thinProgressRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.fill}
}
func (r *thinProgressRenderer) Destroy() {}
