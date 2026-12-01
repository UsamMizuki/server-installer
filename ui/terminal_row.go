package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"
	"server-installer/internal/terminal"
	"server-installer/ui/themes"
	"strings"
)

type terminalTheme struct{ fyne.Theme }

func (t terminalTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameBackground {
		return fyne.CurrentApp().Settings().Theme().Color(themes.TerminalBackground, variant)
	}
	return fyne.CurrentApp().Settings().Theme().Color(name, variant)
}

func (t terminalTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNamePadding {
		return 0
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}
func (t terminalTheme) Font(style fyne.TextStyle) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Font(style)
}
func (t terminalTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Icon(name)
}
func terminalSurface(list *widget.List) fyne.CanvasObject {
	return newTerminalLog(list, nil, nil)
}

type terminalView struct {
	list   *widget.List
	rows   []string
	source string
	log    *terminalLog
}

func newTerminalView() *terminalView {
	v := &terminalView{}
	v.list = newSpacedList(func() int { return len(v.rows) }, func() fyne.CanvasObject { return newTerminalRow() }, func(i widget.ListItemID, o fyne.CanvasObject) { o.(*terminalRow).SetText(v.rows[i]) })
	v.log = newTerminalLog(v.list, func() string { return v.source }, func() string { return strings.Join(v.rows, "\n") })
	return v
}
func (v *terminalView) SetText(text string) {
	v.rows = terminal.Lines(text)
	if v.log != nil {
		v.log.Refresh()
	} else {
		v.list.Refresh()
	}
}

type terminalRow struct {
	widget.BaseWidget
	text string
}

func newTerminalRow() *terminalRow { r := &terminalRow{}; r.ExtendBaseWidget(r); return r }
func (r *terminalRow) SetText(text string) {
	if text == r.text {
		return
	}
	r.text = text
	r.Refresh()
}
func (r *terminalRow) CreateRenderer() fyne.WidgetRenderer { return &terminalRowRenderer{row: r} }

type terminalRowRenderer struct {
	row     *terminalRow
	objects []fyne.CanvasObject
	columns []int
}

func (r *terminalRowRenderer) Layout(size fyne.Size) {
	d := fyne.CurrentApp().Driver()
	monoStyle := fyne.TextStyle{Monospace: true}
	cell, monoBase := d.RenderedTextSize("M", 14, monoStyle, theme.Font(monoStyle))
	_, cjkBase := d.RenderedTextSize("中", 14, fyne.TextStyle{}, theme.Font(fyne.TextStyle{}))
	baseline := max(monoBase, cjkBase) + 1
	for i, o := range r.objects {
		t := o.(*canvas.Text)
		base := monoBase
		if !t.TextStyle.Monospace {
			base = cjkBase
		}
		t.Move(fyne.NewPos(float32(r.columns[i])*cell.Width, baseline-base))
		t.Resize(t.MinSize())
	}
}
func (r *terminalRowRenderer) MinSize() fyne.Size { return fyne.NewSize(1, 23) }
func (r *terminalRowRenderer) Refresh() {
	runs := terminal.Runs(previewLine(r.row.text))
	var roles []fyne.ThemeColorName
	if currentThemeStyle().ColorizeLogs {
		styled := styledTerminalRuns(previewLine(r.row.text))
		runs = nil
		for _, run := range styled {
			runs = append(runs, run.Run)
			roles = append(roles, run.role)
		}
	}
	if len(runs) > 64 {
		runs = runs[:64]
		runs[len(runs)-1].Text += "…"
	}
	if len(r.objects) != len(runs) {
		r.objects = make([]fyne.CanvasObject, len(runs))
		r.columns = make([]int, len(runs))
		for i := range runs {
			t := canvas.NewText("", theme.Color(theme.ColorNameForeground))
			t.TextSize = 14
			r.objects[i] = t
		}
	}
	for i, run := range runs {
		t := r.objects[i].(*canvas.Text)
		t.Text = run.Text
		t.Color = theme.Color(theme.ColorNameForeground)
		if i < len(roles) {
			t.Color = theme.Color(roles[i])
		}
		t.TextStyle.Monospace = run.Monospace
		r.columns[i] = run.Column
		t.Refresh()
	}
	r.Layout(r.row.Size())
	canvas.Refresh(r.row)
}
func (r *terminalRowRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *terminalRowRenderer) Destroy()                     {}
