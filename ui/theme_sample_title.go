package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"server-installer/ui/themes"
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
	r.title.Text = ""
	r.title.FontSource = theme.Font(fyne.TextStyle{Bold: true})
	if t := currentInstallerTheme(); t != nil {
		r.title.Text = t.prepared.Definition.PreviewText
		r.title.FontSource = t.titleFont()
	}
	r.title.TextSize = currentThemeStyle().TitleSize
	r.title.Color = theme.Color(themes.PreviewTitle)
	r.title.Refresh()
}
