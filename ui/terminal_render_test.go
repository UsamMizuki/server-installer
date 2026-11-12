package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestTerminalLayoutPreview(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	v := newTerminalView()
	v.SetText("PID\tCPU\tMEM\tCOMMAND\n1024\t0.1\t12M\tnginx\n2048\t1.2\t64M\tmysql\n中文\t状态\t结果\n服务\t运行\t正常\n\x1b[32mOK\x1b[0m\tcompleted\n下载 10%\r\x1b[2K下载 100%")
	w := a.NewWindow("terminal layout")
	defer w.Close()
	w.Resize(fyne.NewSize(800, 340))
	w.SetContent(terminalSurface(v.list))
	dir := filepath.Join("..", ".build", "screenshots")
	os.MkdirAll(dir, 0755)
	f, err := os.Create(filepath.Join(dir, "terminal.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}
