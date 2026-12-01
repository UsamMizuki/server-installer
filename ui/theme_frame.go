package ui

import (
	"image/color"
	"server-installer/ui/themes"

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
}

func (r *themeFrameRenderer) Objects() []fyne.CanvasObject {
	out := []fyne.CanvasObject{r.top, r.bottom}
	for _, l := range r.lines {
		out = append(out, l)
	}
	return out
}
func (r *themeFrameRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *themeFrameRenderer) Destroy()           {}
func (r *themeFrameRenderer) Layout(s fyne.Size) {
	c := fyne.Min(12, fyne.Min(s.Width, s.Height)/3)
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
	r.top.Resource = nil
	if resource := currentThemeTexture(themes.CornerTop); resource != nil {
		r.top.Resource = theme.NewColoredResource(resource, theme.ColorNameBackground)
	}
	r.bottom.Resource = nil
	if resource := currentThemeTexture(themes.CornerBottom); resource != nil {
		r.bottom.Resource = theme.NewColoredResource(resource, theme.ColorNameBackground)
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
