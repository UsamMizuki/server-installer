package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Keep the native select's menu and keyboard interaction, with a visible field
// boundary even when the input and page backgrounds share the same colour.
type outlinedSelect struct{ widget.Select }

func newOutlinedSelect(options []string, changed func(string)) *outlinedSelect {
	s := &outlinedSelect{Select: widget.Select{Options: options, PlaceHolder: "选择主题", OnChanged: changed}}
	s.ExtendBaseWidget(s)
	return s
}

func (s *outlinedSelect) CreateRenderer() fyne.WidgetRenderer {
	r := &outlinedSelectRenderer{WidgetRenderer: s.Select.CreateRenderer(), owner: s}
	r.Refresh()
	return r
}

type outlinedSelectRenderer struct {
	fyne.WidgetRenderer
	owner *outlinedSelect
}

func (r *outlinedSelectRenderer) MinSize() fyne.Size {
	size := r.WidgetRenderer.MinSize()
	th := r.owner.Theme()
	for _, option := range r.owner.Options {
		text := fyne.MeasureText(option, th.Size(theme.SizeNameText), fyne.TextStyle{})
		size.Width = max(size.Width, text.Width+64)
		size.Height = max(size.Height, text.Height+20)
	}
	size.Height = max(44, size.Height)
	return size
}

func (r *outlinedSelectRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	th := r.owner.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	role := theme.ColorNameInputBorder
	if c := fyne.CurrentApp().Driver().CanvasForObject(r.owner); c != nil && c.Focused() == r.owner {
		role = theme.ColorNamePrimary
	}
	if r.owner.Disabled() {
		role = theme.ColorNameDisabled
	}
	bg := r.WidgetRenderer.Objects()[0].(*canvas.Rectangle)
	bg.CornerRadius = th.Size(theme.SizeNameInputRadius)
	bg.StrokeWidth = max(1, th.Size(theme.SizeNameInputBorder))
	bg.StrokeColor = th.Color(role, variant)
	bg.Refresh()
}
