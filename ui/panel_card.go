package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"
)

// Retain Card's native layout while separating the panel from the workspace.
// Use a bright surface and a soft tinted shadow, without a visible outline.
type panelCard struct{ widget.Card }

func (c *panelCard) CreateRenderer() fyne.WidgetRenderer {
	r := &panelCardRenderer{WidgetRenderer: c.Card.CreateRenderer(), card: c}
	r.frame = newThemeFrame(c.Theme)
	r.Refresh()
	return r
}

type panelCardRenderer struct {
	fyne.WidgetRenderer
	card  *panelCard
	frame *themeFrame
}

func (r *panelCardRenderer) Objects() []fyne.CanvasObject {
	base := r.WidgetRenderer.Objects()
	return append([]fyne.CanvasObject{base[0], r.frame}, base[1:]...)
}
func (r *panelCardRenderer) Layout(s fyne.Size) {
	r.WidgetRenderer.Layout(s)
	p := r.WidgetRenderer.Objects()[0]
	r.frame.Move(p.Position())
	r.frame.Resize(p.Size())
}

func (r *panelCardRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	panel := r.WidgetRenderer.Objects()[0].(*canvas.Rectangle)
	th := r.card.Theme()
	panel.StrokeWidth = 0
	panel.FillColor = th.Color(colorPanelSurface, theme.VariantLight)
	panel.Shadow = canvas.Shadow{Color: th.Color(colorPanelShadow, theme.VariantLight), BlurRadius: 12, Offset: fyne.NewPos(0, 3)}
	if currentThemeStyle().PanelFrame {
		panel.FillColor = color.Transparent
		panel.Shadow = canvas.Shadow{}
		panel.CornerRadius = 0
		r.frame.Show()
		r.frame.Refresh()
		r.Layout(r.card.Size())
	} else {
		r.frame.Hide()
	}
	panel.Refresh()
}
