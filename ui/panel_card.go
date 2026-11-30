package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Retain Card's native layout while separating the panel from the workspace.
// Use a bright surface and a soft tinted shadow, without a visible outline.
type panelCard struct{ widget.Card }

func (c *panelCard) CreateRenderer() fyne.WidgetRenderer {
	r := &panelCardRenderer{WidgetRenderer: c.Card.CreateRenderer(), card: c}
	r.Refresh()
	return r
}

type panelCardRenderer struct {
	fyne.WidgetRenderer
	card *panelCard
}

func (r *panelCardRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	panel := r.WidgetRenderer.Objects()[0].(*canvas.Rectangle)
	p := paletteFor(theme.VariantLight)
	if t, ok := r.card.Theme().(*installerTheme); ok {
		p = paletteFor(t.variant)
	}
	panel.StrokeWidth = 0
	panel.FillColor = p.surface
	panel.StrokeColor = p.outlineVariant
	panel.Shadow = canvas.Shadow{Color: p.shadow, BlurRadius: 12, Offset: fyne.NewPos(0, 3)}
	panel.Refresh()
}
