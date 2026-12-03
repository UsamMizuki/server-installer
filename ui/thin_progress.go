package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type thinProgress struct {
	widget.BaseWidget
	value               float64
	trackRole, fillRole fyne.ThemeColorName
	plan                bool
	phase               float32
}

func newThinProgress(track, fill fyne.ThemeColorName) *thinProgress {
	p := &thinProgress{trackRole: track, fillRole: fill}
	p.ExtendBaseWidget(p)
	return p
}
func (p *thinProgress) SetValue(v float64) {
	p.setFrame(v, 1)
}
func (p *thinProgress) setFrame(v float64, phase float32) {
	value := max(0, min(1, v))
	if p.value == value && p.phase == phase {
		return
	}
	p.value = value
	p.phase = phase
	p.Refresh()
}
func (p *thinProgress) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(theme.ColorForWidget(p.trackRole, p))
	fill := canvas.NewRectangle(theme.ColorForWidget(p.fillRole, p))
	track.CornerRadius = 3
	fill.CornerRadius = 3
	r := &thinProgressRenderer{p: p, track: track, fill: fill}
	if p.plan {
		r.segments = canvas.NewRaster(p.drawPlanSegments)
		r.segments.Hide()
		r.syncAppearance()
	}
	return r
}

type thinProgressRenderer struct {
	p           *thinProgress
	track, fill *canvas.Rectangle
	segments    *canvas.Raster
}

func (r *thinProgressRenderer) Layout(s fyne.Size) {
	if r.segments != nil && r.segments.Visible() {
		r.segments.Move(fyne.NewPos(0, (s.Height-12)/2))
		r.segments.Resize(fyne.NewSize(s.Width, 12))
		return
	}
	r.track.Move(fyne.NewPos(0, (s.Height-6)/2))
	r.fill.Move(fyne.NewPos(0, (s.Height-6)/2))
	r.track.Resize(fyne.NewSize(s.Width, 6))
	r.fill.Resize(fyne.NewSize(s.Width*float32(r.p.value), 6))
}
func (r *thinProgressRenderer) MinSize() fyne.Size {
	if r.p.plan {
		return fyne.NewSize(68, 14)
	}
	return fyne.NewSize(100, 8)
}

func (r *thinProgressRenderer) syncAppearance() {
	if r.segments == nil {
		return
	}
	segmented := currentThemeStyle().SegmentedPlanProgress
	if r.segments.Visible() == segmented {
		return
	}
	if segmented {
		r.track.Hide()
		r.fill.Hide()
		r.segments.Show()
	} else {
		r.segments.Hide()
		r.track.Show()
		r.fill.Show()
	}
}

func (r *thinProgressRenderer) Refresh() {
	r.syncAppearance()
	r.Layout(r.p.Size())
	if r.segments != nil && r.segments.Visible() {
		r.segments.Refresh()
		return
	}
	r.track.FillColor = theme.ColorForWidget(r.p.trackRole, r.p)
	r.fill.FillColor = theme.ColorForWidget(r.p.fillRole, r.p)
	r.track.Refresh()
	r.fill.Refresh()
}
func (r *thinProgressRenderer) Objects() []fyne.CanvasObject {
	if r.segments != nil {
		return []fyne.CanvasObject{r.track, r.fill, r.segments}
	}
	return []fyne.CanvasObject{r.track, r.fill}
}
func (r *thinProgressRenderer) Destroy() {}
