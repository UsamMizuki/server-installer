package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"image/png"
	"os"
	"path/filepath"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/history"
	"server-installer/internal/task"
	"server-installer/internal/templates"
	"testing"
)

func TestPagesAndConfiguration(t *testing.T) {
	if _, err := os.Stat(`C:\Windows\Fonts\msyh.ttc`); err == nil {
		t.Setenv("FYNE_FONT", `C:\Windows\Fonts\msyh.ttc`)
	}
	a := test.NewApp()
	a.Settings().SetTheme(newTheme())
	defer a.Quit()
	w := a.NewWindow("UI smoke test")
	defer w.Close()
	w.Resize(fyne.NewSize(1220, 850))
	repo, err := history.Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	u := &application{app: a, win: w, repo: repo, data: t.TempDir(), hosts: &connection.Hosts{Path: "known_hosts"}, overrides: map[string]config.Auth{}, selected: -1, pages: container.NewStack()}
	u.initExecution()
	form := u.taskPage()
	execution := u.executionPage()
	historyPage := u.historyPage()
	settings := u.settingsPage()
	root := u.shell(form, execution, historyPage, settings)
	if u.templateDraft == u || u.templateDraft.script == u.script || !u.templateDraft.templateMode {
		t.Fatal("template creator shares execution state")
	}
	u.templateDraft.script.SetText("template-only.sh")
	if u.script.Text != "" {
		t.Fatal("template editing modified custom execution")
	}
	w.SetContent(root)
	w.Resize(fyne.NewSize(1040, 700))
	minimum := root.MinSize()
	for i := 0; i < 4; i++ {
		u.taskSteps.SetSelectedIndex(i)
		if root.MinSize() != minimum {
			t.Fatalf("step %d changed minimum from %v to %v", i, minimum, root.MinSize())
		}
	}
	for i := 0; i < 7; i++ {
		u.navigate(i)
		if root.MinSize() != minimum {
			t.Fatalf("page %d changed window minimum", i)
		}
	}
	u.targets.SetText("127.0.0.1\n127.0.0.2:2222")
	u.password.SetText("memory-only")
	u.overrides["127.0.0.2:2222"] = config.Auth{User: "deploy", KeyPath: "id_ed25519"}
	j, err := u.job()
	if err != nil {
		t.Fatal(err)
	}
	if j.Concurrency != 5 || len(j.Targets) != 2 || j.Targets[1].Auth.User != "deploy" || j.Targets[0].Auth.Password != "memory-only" {
		t.Fatalf("wrong UI configuration %+v", j)
	}
	for _, name := range []string{"基础环境初始化", "应用服务部署", "监控组件安装", "日志与网络诊断"} {
		if err := templates.Save(filepath.Join(u.data, "templates.json"), templates.Template{Name: name, Script: "/scripts/install.sh", ScriptDir: "/opt/deploy", Concurrency: 5, Files: []string{"app.tar.gz"}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, preview := range []struct {
		name  string
		width float32
		dark  bool
	}{
		{"workspace-light.png", 1040, false},
		{"workspace-dark.png", 1040, true},
		{"templates-narrow.png", 680, false},
		{"templates-wide.png", 1440, false},
	} {
		a.Preferences().SetBool(darkModePreference, preview.dark)
		applyAppearance(a)
		w.Resize(fyne.NewSize(preview.width, 700))
		u.navigate(0)
		root.Refresh()
		dest := filepath.Join("..", ".build", "screenshots")
		if err := os.MkdirAll(dest, 0700); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dest, preview.name))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, w.Canvas().Capture())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	w.Resize(fyne.NewSize(1040, 700))
	a.Preferences().SetBool(darkModePreference, false)
	applyAppearance(a)
	for name, page := range map[string]fyne.CanvasObject{"task": form, "execution": u.executionPage(), "history": u.historyPage(), "settings": u.settingsPage()} {
		w.SetContent(page)
		if name == "history" {
			u.refreshHistory(history.Filter{})
		}
		if name == "execution" {
			u.rows = []task.Result{}
			u.refreshExecution()
		}
		dest := filepath.Join("..", ".build", "screenshots")
		if err = os.MkdirAll(dest, 0700); err != nil {
			t.Fatal(err)
		}
		f, e := os.Create(filepath.Join(dest, name+".png"))
		if e != nil {
			t.Fatal(e)
		}
		err = png.Encode(f, w.Canvas().Capture())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}
