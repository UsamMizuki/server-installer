package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLongPreviewLineIsBounded(t *testing.T) {
	text := strings.Repeat("中", 10000)
	got := previewLine(text)
	if !utf8.ValidString(got) || utf8.RuneCountInString(got) != 301 || !strings.HasSuffix(got, "…") {
		t.Fatal("long line can create an unbounded render texture")
	}
	if previewLine("short") != "short" {
		t.Fatal("short output changed")
	}
}
func TestVirtualLogListBuildsOnlyVisibleRows(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	u := &application{selected: -1}
	u.initExecution()
	u.logRows = make([]string, 200)
	for i := range u.logRows {
		u.logRows[i] = strings.Repeat("stdout ", 50)
	}
	created := 0
	original := u.logs.CreateItem
	u.logs.CreateItem = func() fyne.CanvasObject { created++; return original() }
	w := a.NewWindow("virtual log test")
	defer w.Close()
	w.Resize(fyne.NewSize(600, 300))
	w.SetContent(u.logs)
	w.Canvas().Capture()
	if created >= 50 {
		t.Fatalf("created %d rows for a 300px viewport", created)
	}
}
