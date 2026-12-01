package ui

import (
	"regexp"
	"server-installer/ui/themes"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"server-installer/internal/terminal"
)

// terminalLog decorates the existing virtual list. It never owns the SSH stream,
// spools, database records or a refresh goroutine. Copy is explicitly a preview.
type terminalLog struct {
	widget.BaseWidget
	list   *widget.List
	body   fyne.CanvasObject
	source func() string
	text   func() string
}

func newTerminalLog(list *widget.List, source func() string, text func() string) *terminalLog {
	list.HideSeparators = true
	l := &terminalLog{list: list, source: source, text: text, body: container.NewThemeOverride(list, terminalTheme{})}
	l.ExtendBaseWidget(l)
	return l
}
func (l *terminalLog) CreateRenderer() fyne.WidgetRenderer {
	source := widget.NewLabel("")
	source.Truncation = fyne.TextTruncateEllipsis
	copy := newActionButtonWithIcon("复制可见输出", theme.ContentCopyIcon(), func() {
		if l.text != nil {
			fyne.CurrentApp().Clipboard().SetContent(l.text())
		}
	})
	copy.Importance = widget.LowImportance
	head := container.NewBorder(nil, nil, nil, copy, source)
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	line := canvas.NewLine(theme.Color(colorActivity))
	r := &terminalLogRenderer{log: l, source: source, head: head, bg: bg, line: line}
	r.Refresh()
	return r
}

type terminalLogRenderer struct {
	log    *terminalLog
	source *widget.Label
	head   *fyne.Container
	bg     *canvas.Rectangle
	line   *canvas.Line
}

func (r *terminalLogRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.head, r.line, r.log.body}
}
func (r *terminalLogRenderer) MinSize() fyne.Size { return r.log.body.MinSize() }
func (r *terminalLogRenderer) Destroy()           {}
func (r *terminalLogRenderer) Layout(s fyne.Size) {
	r.bg.Resize(s)
	h := float32(0)
	if currentThemeStyle().LogHeader {
		h = r.head.MinSize().Height
		r.head.Resize(fyne.NewSize(s.Width, h))
		r.line.Position1 = fyne.NewPos(0, h)
		r.line.Position2 = fyne.NewPos(s.Width, h)
		h += 6
	}
	r.log.body.Move(fyne.NewPos(0, h))
	r.log.body.Resize(fyne.NewSize(s.Width, max(0, s.Height-h)))
}
func (r *terminalLogRenderer) Refresh() {
	if currentThemeStyle().LogHeader {
		r.bg.FillColor = theme.Color(themes.TerminalBackground)
		r.line.StrokeColor = theme.Color(colorActivity)
		r.bg.Show()
		r.head.Show()
		r.line.Show()
		source := "原始输出"
		if r.log.source != nil && r.log.source() != "" {
			source = r.log.source() + " · 原始输出"
		}
		r.source.SetText(source)
	} else {
		r.bg.Hide()
		r.head.Hide()
		r.line.Hide()
	}
	r.Layout(r.log.Size())
	r.bg.Refresh()
	r.line.Refresh()
	r.log.body.Refresh()
}

type logSpan struct {
	text string
	role fyne.ThemeColorName
}

// Only recognize explicit leading fields; never infer severity from prose.
var logPrefix = regexp.MustCompile(`^(?:(\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.[0-9]+)?(?:Z|[+-]\d{2}:\d{2})?|\d{2}:\d{2}:\d{2}(?:\.[0-9]+)?)\s+)?(?:\[(INFO|DEBUG|WARN|WARNING|ERROR|SUCCESS|PROGRESS)\]\s*)?(?:\[([A-Za-z0-9_-]+)\]\s*)?`)

func parseLogMetadata(text string) []logSpan {
	m := logPrefix.FindStringSubmatchIndex(text)
	if len(m) == 0 || m[1] == 0 {
		return []logSpan{{text, theme.ColorNameForeground}}
	}
	var spans []logSpan
	start := 0
	for group := 1; group <= 3; group++ {
		a, b := m[group*2], m[group*2+1]
		if a < 0 {
			continue
		}
		role := colorSecondaryText
		if group == 2 {
			switch strings.ToUpper(text[a:b]) {
			case "ERROR":
				role = theme.ColorNameError
			case "WARN", "WARNING":
				role = theme.ColorNameWarning
			case "SUCCESS":
				role = theme.ColorNameSuccess
			default:
				role = colorActivity
			}
		}
		if group == 3 {
			role = colorActivity
		}
		if a > start {
			spans = append(spans, logSpan{text[start:a], theme.ColorNameForeground})
		}
		spans = append(spans, logSpan{text[a:b], role})
		start = b
	}
	spans = append(spans, logSpan{text[start:], theme.ColorNameForeground})
	return spans
}

type styledLogRun struct {
	terminal.Run
	role fyne.ThemeColorName
}

func styledTerminalRuns(text string) []styledLogRun {
	var out []styledLogRun
	column := 0
	for _, span := range parseLogMetadata(text) {
		for _, run := range terminal.Runs(span.text) {
			run.Column += column
			out = append(out, styledLogRun{run, span.role})
		}
		for _, c := range span.text {
			column += terminal.Width(c)
		}
	}
	return out
}
