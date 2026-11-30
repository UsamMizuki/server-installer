package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type themeSampleTitle struct{ widget.BaseWidget }

func newThemeSampleTitle() *themeSampleTitle {
	t := &themeSampleTitle{}
	t.ExtendBaseWidget(t)
	return t
}
func (t *themeSampleTitle) CreateRenderer() fyne.WidgetRenderer {
	r := &sampleTitleRenderer{title: canvas.NewText("", theme.Color(theme.ColorNameForeground))}
	r.Refresh()
	return r
}

type sampleTitleRenderer struct{ title *canvas.Text }

func (r *sampleTitleRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.title} }
func (r *sampleTitleRenderer) MinSize() fyne.Size           { return fyne.NewSize(160, 30) }
func (r *sampleTitleRenderer) Layout(s fyne.Size)           { r.title.Move(fyne.NewPos(8, 0)); r.title.Resize(s) }
func (r *sampleTitleRenderer) Destroy()                     {}
func (r *sampleTitleRenderer) Refresh() {
	r.title.Text = "默认主题预览"
	r.title.FontSource = theme.Font(fyne.TextStyle{Bold: true})
	r.title.TextSize = 18
	r.title.Color = theme.Color(theme.ColorNameForeground)
	if cyberpunkActive() {
		r.title.Text = "Cyberpunk 2077"
		r.title.FontSource = cyberTitleFont
		r.title.TextSize = 24
		r.title.Color = cyberpunkPalette.primary
	}
	r.title.Refresh()
}
