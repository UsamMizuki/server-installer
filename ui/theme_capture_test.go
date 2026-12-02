package ui

import (
	"context"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"server-installer/internal/check"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/history"
	"server-installer/internal/task"
	"server-installer/internal/templates"
)

// Opt-in, reproducible screenshots: synthetic data only, no SSH connections.
func TestThemeCapture(t *testing.T) {
	stage := os.Getenv("MIZUKI_THEME_CAPTURE")
	if stage == "" {
		t.Skip("visual review is opt-in")
	}
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	if stage == "after" {
		if err := (themeManager{app: a}).Select(cyberpunkThemeID); err != nil {
			t.Fatal(err)
		}
	}
	w := a.NewWindow("Theme review")
	defer w.Close()
	data := t.TempDir()
	repo, err := history.Open(filepath.Join(data, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	u := &application{app: a, win: w, repo: repo, data: data, hosts: &connection.Hosts{Path: filepath.Join(data, "known_hosts")}, overrides: map[string]config.Auth{}, selected: -1, pages: container.NewStack()}
	for _, name := range []string{"基础环境初始化", "应用服务部署", "监控组件安装"} {
		if err := templates.Save(filepath.Join(data, "templates.json"), templates.Template{Name: name, Script: "/scripts/install.sh", ScriptDir: "/opt/deploy", User: "deploy", Files: []string{"app.tar.gz"}, Concurrency: 5, MaxConcurrency: 32, ConnectSeconds: 30, ExecuteSeconds: 1800}); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	log := "10:00:01 [INFO] [SSH] 正在建立连接\n10:00:02 [INFO] [UPLOAD] app.tar.gz 64 / 128 MB\n10:00:03 [WARN] [VERIFY] 正在校验远端摘要\n10:00:04 [SUCCESS] [INSTALL] 服务启动成功\n10:00:05 [ERROR] [CHECK] node-03 连接超时\n原始脚本输出保持不变，日志可以复制和翻页。"
	results := []task.Result{{Address: "192.0.2.10:22", State: task.Success, Start: start, End: start.Add(time.Minute), Log: log}, {Address: "192.0.2.11:22", State: task.Failed, Start: start, End: start.Add(time.Minute), ExitCode: 1, Error: "连接超时", Log: log}}
	if err := repo.Save(task.Record{ID: "visual-review", Name: "应用服务部署", Script: "install.sh", Start: start, End: start.Add(time.Minute), Results: results}); err != nil {
		t.Fatal(err)
	}
	u.initExecution()
	form, execution, historyPage, settings := u.taskPage(), u.executionPage(), u.historyPage(), u.settingsPage()
	root := u.shell(form, execution, historyPage, settings)
	u.targets.SetText("192.0.2.10\n192.0.2.11\n192.0.2.12")
	u.script.SetText("/scripts/install.sh")
	u.scriptDir.SetText("/opt/deploy")
	u.templateDraft.script.SetText("/scripts/install.sh")
	u.last.Targets = []config.Target{{Address: "192.0.2.10:22"}, {Address: "192.0.2.11:22"}}
	if err := u.checkRunner.Start(u.last.Targets, check.Command{Name: "服务状态", Body: "systemctl status app", TimeoutSeconds: 30}, 2, func(_ context.Context, target config.Target, _ check.Command, out io.Writer) (int, error) {
		fmt.Fprintln(out, log)
		return 0, nil
	}); err != nil {
		t.Fatal(err)
	}
	<-u.checkRunner.Done()
	w.SetContent(root)
	w.Resize(fyne.NewSize(1180, 780))
	capture := func(name string) {
		t.Helper()
		root.Refresh()
		dir := filepath.Join("..", ".build", "cyberpunk-review", stage)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, w.Canvas().Capture())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	prepareExecution := func() {
		u.selected = 0
		u.rows = append([]task.Result{{Address: "192.0.2.12:22", State: task.Running}}, results...)
		u.servers.Refresh()
		u.summary.SetText("共3 · 成功1 · 失败1 · 进行1 · 等待0 · 取消0")
		u.overallMini.SetValue(0.66)
		u.detail.SetText("192.0.2.12:22 · 执行中")
		u.logRows = []string{}
		for _, line := range splitCaptureLines(log) {
			u.logRows = append(u.logRows, line)
		}
		u.logs.Refresh()
		u.logText = log
		u.logView.Refresh()
		u.uploadRows = []task.UploadProgress{{Name: "app.tar.gz", Done: 64e6, Total: 128e6}}
		u.uploadList.Refresh()
		u.uploadEmpty.Hide()
	}
	for i, name := range []string{"01-templates", "02-install", "03-create", "04-execution", "05-check", "06-history", "07-settings"} {
		u.navigate(i)
		if i == 1 {
			u.taskSteps.SetSelectedIndex(2)
		}
		if i == 3 {
			prepareExecution()
		}
		if i == 5 {
			u.historyTable.Select(widget.TableCellID{Row: 1, Col: 0})
		}
		capture(name)
	}
	if stage == "after" {
		for _, size := range []struct {
			name          string
			page          int
			width, height float32
		}{
			{"15-templates-960", 0, 960, 640}, {"16-templates-680", 0, 680, 640}, {"17-settings-960", 6, 960, 640}, {"18-execution-960", 3, 960, 640}, {"19-check-960", 4, 960, 640},
		} {
			w.Resize(fyne.NewSize(size.width, size.height))
			u.navigate(size.page)
			if size.page == 3 {
				prepareExecution()
			}
			if w.Canvas().Size() != fyne.NewSize(size.width, size.height) {
				t.Fatalf("page %d forced window growth: %v", size.page, w.Canvas().Size())
			}
			capture(size.name)
		}
		w.Resize(fyne.NewSize(1180, 780))
	}
	u.navigate(6)
	d := dialog.NewConfirm("删除模板", "删除此模板？脚本文件不会被删除。", func(bool) {}, w)
	d.Show()
	capture("08-confirm-dialog")
	d.Hide()
	f := dialog.NewFileOpen(func(fyne.URIReadCloser, error) {}, w)
	if location, err := storage.ListerForURI(storage.NewFileURI(data)); err == nil {
		f.SetLocation(location)
	}
	f.Resize(fyne.NewSize(850, 600))
	f.Show()
	capture("09-file-dialog")
	f.Hide()
	template := templates.Template{Name: "应用服务部署", Script: "/scripts/install.sh", ScriptDir: "/opt/deploy", User: "deploy", Concurrency: 5, MaxConcurrency: 32, ConnectSeconds: 30, ExecuteSeconds: 1800}
	closeTop := func() {
		if top := w.Canvas().Overlays().Top(); top != nil {
			top.Hide()
		}
	}
	u.editTemplate(template)
	capture("10-edit-dialog")
	closeTop()
	u.runTemplate(template)
	capture("11-run-dialog")
	closeTop()
	u.editOverride()
	capture("12-auth-dialog")
	closeTop()
	u.navigate(5)
	u.historyTable.Select(widget.TableCellID{Row: 1, Col: 0})
	u.showHistoryOutput()
	capture("13-history-dialog")
	closeTop()
	u.navigate(6)
	u.settingsTabs.SelectIndex(1)
	capture("20-appearance")
	w.Resize(fyne.NewSize(960, 640))
	appearance := u.settingsTabs.Items[1].Content.(*container.Scroll).Content.(*fyne.Container).Objects[0].(*fyne.Container)
	controls := appearance.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
	choice := controls.Objects[2].(*fyne.Container).Objects[0].(*outlinedSelect)
	capture("22-theme-select-closed")
	test.Tap(choice)
	capture("23-theme-select-open")
	if menu, ok := w.Canvas().Focused().(*widget.PopUpMenu); ok {
		t.Logf("theme select field: absolute=%v size=%v; popup: position=%v size=%v; column=%v",
			a.Driver().AbsolutePositionForObject(choice), choice.Size(), menu.Position(), menu.Size(), controls.Position())
		menu.ActivateNext()
		capture("24-theme-select-chinese-highlight")
		menu.ActivateNext()
		capture("25-theme-select-english-highlight")
	}
	closeTop()
	w.Resize(fyne.NewSize(680, 640))
	capture("21-appearance-narrow")
	w.Resize(fyne.NewSize(1180, 780))
	u.settingsTabs.SelectIndex(2)
	capture("14-check-settings")
}

func splitCaptureLines(s string) []string {
	var out []string
	start := 0
	for i, c := range s {
		if c == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
