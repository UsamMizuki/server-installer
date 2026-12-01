package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Native progress behavior with an optional compact readout when a pane is
// too narrow for the original MB/percentage text. The formatter is unchanged.
type uploadProgress struct{ widget.ProgressBar }

func newUploadProgress() *uploadProgress {
	p := &uploadProgress{ProgressBar: widget.ProgressBar{Max: 1}}
	p.ExtendBaseWidget(p)
	return p
}
func (p *uploadProgress) CreateRenderer() fyne.WidgetRenderer {
	r := &uploadProgressRenderer{WidgetRenderer: p.ProgressBar.CreateRenderer(), bar: p}
	r.Refresh()
	return r
}

type uploadProgressRenderer struct {
	fyne.WidgetRenderer
	bar *uploadProgress
}

func (r *uploadProgressRenderer) MinSize() fyne.Size {
	if currentThemeStyle().CompactProgress {
		return fyne.NewSize(64, r.WidgetRenderer.MinSize().Height)
	}
	return r.WidgetRenderer.MinSize()
}
func (r *uploadProgressRenderer) Layout(s fyne.Size) { r.WidgetRenderer.Layout(s); r.readout() }
func (r *uploadProgressRenderer) Refresh()           { r.WidgetRenderer.Refresh(); r.readout() }
func (r *uploadProgressRenderer) readout() {
	label := r.WidgetRenderer.Objects()[2].(*canvas.Text)
	if r.bar.TextFormatter != nil {
		label.Text = r.bar.TextFormatter()
	}
	if currentThemeStyle().CompactProgress && fyne.MeasureText(label.Text, label.TextSize, label.TextStyle).Width > r.bar.Size().Width-2*theme.InnerPadding() {
		label.Text = fmt.Sprintf("%.0f%%", r.bar.Value*100)
	}
	label.Refresh()
}
