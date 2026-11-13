package ui

import (
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestBatchAttachmentsAppendWithoutDuplicates(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	for _, templateMode := range []bool{false, true} {
		u := &application{templateMode: templateMode, files: widget.NewLabel("无附件（可直接执行脚本）")}
		dir := t.TempDir()
		first, second, third := filepath.Join(dir, "包 一.tar.gz"), filepath.Join(dir, "配置.conf"), filepath.Join(dir, "app.rpm")
		u.addAttachments([]string{first, second, first, ""})
		u.addAttachments(nil) // Closing a picker without confirming preserves selection.
		u.addAttachments([]string{filepath.Join(dir, "child", "..", "配置.conf"), third})
		if runtime.GOOS == "windows" {
			u.addAttachments([]string{strings.ToUpper(first)})
		}
		want := []string{first, second, third}
		if !reflect.DeepEqual(u.attachments, want) || u.files.Text != strings.Join(want, "\n") {
			t.Fatalf("template=%t got %q / %q", templateMode, u.attachments, u.files.Text)
		}
	}
}
