package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"math"
	"strings"
)

type growingCommand struct {
	widget.Entry
	rows  int
	width float32
}

func newGrowingCommand() *growingCommand {
	e := &growingCommand{}
	e.MultiLine = true
	e.Wrapping = fyne.TextWrapBreak
	e.ExtendBaseWidget(e)
	e.rows = 1
	e.SetMinRowsVisible(1)
	e.OnChanged = func(string) { e.fitRows() }
	return e
}
func (e *growingCommand) Resize(size fyne.Size) {
	e.Entry.Resize(size)
	if e.width != size.Width {
		e.width = size.Width
		e.fitRows()
	}
}
func (e *growingCommand) fitRows() {
	width := max(40, e.width-2*theme.Size(theme.SizeNameInnerPadding)-24)
	rows := commandRows(e.Text, width, func(s string) float32 {
		return fyne.MeasureText(s, theme.Size(theme.SizeNameText), fyne.TextStyle{}).Width
	})
	if rows != e.rows {
		e.rows = rows
		e.SetMinRowsVisible(rows)
	}
}
func commandRows(text string, width float32, measure func(string) float32) int {
	rows := 0
	for _, line := range strings.Split(text, "\n") {
		rows += max(1, int(math.Ceil(float64(measure(line)/max(1, width)))))
	}
	return min(8, max(1, rows))
}
