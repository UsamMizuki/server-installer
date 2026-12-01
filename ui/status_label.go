package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Uses real application state names; no classification is written to history.
func stateColor(state string) fyne.ThemeColorName {
	switch state {
	case "成功":
		return theme.ColorNameSuccess
	case "失败":
		return theme.ColorNameError
	case "已取消":
		return theme.ColorNameWarning
	case "执行中", "运行中", "上传中", "连接中":
		return colorActivity
	default:
		return colorSecondaryText
	}
}

type statusLabel struct {
	widget.Label
	state       string
	role        fyne.ThemeColorName
	prefixState bool
}

func newRoleLabel(text string, role fyne.ThemeColorName) *statusLabel {
	l := &statusLabel{role: role}
	l.Text = text
	l.ExtendBaseWidget(l)
	return l
}

func newStatusLabel(state string) *statusLabel {
	l := &statusLabel{state: state}
	l.Text = state
	l.ExtendBaseWidget(l)
	return l
}
func (l *statusLabel) SetState(state string) { l.state = state; l.SetText(state) }
func (l *statusLabel) CreateRenderer() fyne.WidgetRenderer {
	return &statusRenderer{WidgetRenderer: l.Label.CreateRenderer(), label: l}
}

type statusRenderer struct {
	fyne.WidgetRenderer
	label *statusLabel
}

func (r *statusRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	if !currentThemeStyle().ColorizeStatus {
		return
	}
	role := r.label.role
	if role == "" {
		role = stateColor(r.label.state)
	}
	for _, o := range r.WidgetRenderer.Objects() {
		if text, ok := o.(*widget.RichText); ok {
			for _, s := range text.Segments {
				if seg, ok := s.(*widget.TextSegment); ok {
					seg.Style.ColorName = role
					if r.label.prefixState && r.label.state != "" {
						seg.Text = r.label.state + " · " + r.label.Text
					}
				}
			}
			text.Refresh()
		}
		if text, ok := o.(*canvas.Text); ok {
			text.Color = r.label.Theme().Color(role, theme.VariantDark)
			text.Refresh()
		}
	}
}
