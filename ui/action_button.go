package ui

import (
	"server-installer/ui/themes"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Extend native Button focus, keyboard, disabled and tap handling.
// Only the renderer is extended; the default renderer remains visually intact.
type actionButton struct{ widget.Button }

func newActionButton(text string, tapped func()) *actionButton {
	return newActionButtonWithIcon(text, nil, tapped)
}
func newActionButtonWithIcon(text string, icon fyne.Resource, tapped func()) *actionButton {
	b := &actionButton{Button: widget.Button{Text: text, Icon: icon, OnTapped: tapped}}
	b.ExtendBaseWidget(b)
	return b
}
func (b *actionButton) CreateRenderer() fyne.WidgetRenderer {
	cut := canvas.NewImageFromResource(nil)
	line := canvas.NewLine(theme.Color(theme.ColorNameError))
	r := &actionButtonRenderer{WidgetRenderer: b.Button.CreateRenderer(), button: b, cut: cut, line: line}
	r.Refresh()
	return r
}

type actionButtonRenderer struct {
	fyne.WidgetRenderer
	button *actionButton
	cut    *canvas.Image
	line   *canvas.Line
}

func (r *actionButtonRenderer) Objects() []fyne.CanvasObject {
	return append(append([]fyne.CanvasObject{}, r.WidgetRenderer.Objects()...), r.cut, r.line)
}
func (r *actionButtonRenderer) Layout(s fyne.Size) {
	r.WidgetRenderer.Layout(s)
	r.cut.Move(fyne.NewPos(s.Width-7, s.Height-7))
	r.cut.Resize(fyne.NewSize(7, 7))
	r.line.Position1 = fyne.NewPos(s.Width-7, s.Height)
	r.line.Position2 = fyne.NewPos(s.Width, s.Height-7)
}
func (r *actionButtonRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	if currentThemeStyle().ButtonOutline {
		r.cut.Resource = theme.NewColoredResource(currentThemeTexture(themes.CornerBottom), colorPanelSurface)
		th := r.button.Theme()
		bg := r.WidgetRenderer.Objects()[0].(*canvas.Rectangle)
		bg.StrokeWidth = 1
		bg.StrokeColor = th.Color(colorPanelBorder, theme.VariantDark)
		r.line.StrokeColor = th.Color(theme.ColorNamePrimary, theme.VariantDark)
		if strings.HasPrefix(r.button.Text, "取消") || strings.HasPrefix(r.button.Text, "删除") {
			bg.StrokeColor = th.Color(theme.ColorNameError, theme.VariantDark)
			r.line.StrokeColor = bg.StrokeColor
		}
		if r.button.Disabled() {
			bg.StrokeColor = th.Color(colorPanelBorder, theme.VariantDark)
			r.line.StrokeColor = bg.StrokeColor
		}
		if nav, ok := th.(*navigationTheme); ok && r.button.Icon != nil {
			role := theme.ColorNameError
			if nav.selected {
				role = colorActivity
			}
			for _, o := range r.WidgetRenderer.Objects() {
				if image, ok := o.(*canvas.Image); ok {
					image.Resource = theme.NewColoredResource(r.button.Icon, role)
					image.Refresh()
				}
			}
		}
		if r.button.Importance == widget.LowImportance {
			bg.StrokeWidth = 0
			r.cut.Hide()
			r.line.Hide()
		} else {
			r.cut.Show()
			r.line.Show()
		}
		bg.Refresh()
		r.Layout(r.button.Size())
		r.cut.Refresh()
		r.line.Refresh()
	} else {
		r.cut.Hide()
		r.line.Hide()
		if bg, ok := r.WidgetRenderer.Objects()[0].(*canvas.Rectangle); ok {
			bg.StrokeWidth = 0
			bg.Refresh()
		}
	}
}
