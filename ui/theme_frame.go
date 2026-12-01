package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Fixed-size atlas-style corners and viewport-sized line segments. No raster
// shader, blurred backdrop, texture regeneration or frame timer is involved.
type themeFrame struct {
	widget.BaseWidget
	themeSource func() fyne.Theme
}

func newThemeFrame(source func() fyne.Theme) *themeFrame {
	f := &themeFrame{themeSource: source}
	f.ExtendBaseWidget(f)
	return f
}
func (f *themeFrame) CreateRenderer() fyne.WidgetRenderer {
	top := canvas.NewImageFromResource(nil)
	bottom := canvas.NewImageFromResource(nil)
	r := &themeFrameRenderer{owner: f, top: top, bottom: bottom}
	r.fills = []*canvas.Rectangle{canvas.NewRectangle(color.Transparent), canvas.NewRectangle(color.Transparent)}
	for i := 0; i < 8; i++ {
		r.lines = append(r.lines, canvas.NewLine(color.Transparent))
	}
	r.Refresh()
	return r
}

type themeFrameRenderer struct {
	owner       *themeFrame
	top, bottom *canvas.Image
	lines       []*canvas.Line
	fills       []*canvas.Rectangle
}

func (r *themeFrameRenderer) Objects() []fyne.CanvasObject {
	out := []fyne.CanvasObject{r.fills[0], r.fills[1], r.top, r.bottom}
	for _, l := range r.lines {
		out = append(out, l)
	}
	return out
}
func (r *themeFrameRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *themeFrameRenderer) Destroy()           {}
func (r *themeFrameRenderer) Layout(s fyne.Size) {
	c := fyne.Min(12, fyne.Min(s.Width, s.Height)/3)
	r.fills[0].Move(fyne.NewPos(c, 0))
	r.fills[0].Resize(fyne.NewSize(s.Width-c, s.Height-c))
	r.fills[1].Move(fyne.NewPos(0, c))
	r.fills[1].Resize(fyne.NewSize(s.Width-c, s.Height-c))
	r.top.Move(fyne.NewPos(0, 0))
	r.top.Resize(fyne.NewSize(c, c))
	r.bottom.Move(fyne.NewPos(s.Width-c, s.Height-c))
	r.bottom.Resize(fyne.NewSize(c, c))
	positions := [][4]float32{{c, 0, s.Width, 0}, {0, c, 0, s.Height}, {0, s.Height, s.Width - c, s.Height}, {s.Width, 0, s.Width, s.Height - c}, {0, c, c, 0}, {s.Width - c, s.Height, s.Width, s.Height - c}, {c + 8, 0, fyne.Min(c+64, s.Width), 0}, {s.Width - 48, s.Height, s.Width - c - 6, s.Height}}
	for i, p := range positions {
		r.lines[i].Position1 = fyne.NewPos(p[0], p[1])
		r.lines[i].Position2 = fyne.NewPos(p[2], p[3])
	}
}
func (r *themeFrameRenderer) Refresh() {
	th := r.owner.themeSource()
	// Fill the retained triangles instead of painting workspace-colored masks.
	// Transparent cuts now work over dialog backgrounds as well as the workspace.
	r.top.Resource = theme.NewColoredResource(fyne.NewStaticResource("panel-retained-top.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><path d="M12 0V12H0Z"/></svg>`)), colorPanelSurface)
	r.bottom.Resource = theme.NewColoredResource(fyne.NewStaticResource("panel-retained-bottom.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><path d="M0 0H12L0 12Z"/></svg>`)), colorPanelSurface)
	for _, fill := range r.fills {
		fill.FillColor = th.Color(colorPanelSurface, theme.VariantDark)
		fill.Refresh()
	}
	for i, l := range r.lines {
		l.StrokeColor = th.Color(colorPanelBorder, theme.VariantDark)
		l.StrokeWidth = 1
		if i == 6 {
			l.StrokeColor = th.Color(theme.ColorNamePrimary, theme.VariantDark)
			l.StrokeWidth = 2
		}
		if i == 7 {
			l.StrokeColor = th.Color(colorActivity, theme.VariantDark)
		}
		l.Refresh()
	}
	r.top.Refresh()
	r.bottom.Refresh()
	r.Layout(r.owner.Size())
}
