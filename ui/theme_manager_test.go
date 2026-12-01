package ui

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"server-installer/internal/check"
	"server-installer/internal/config"
	"server-installer/internal/task"
)

// Compatibility assertion helper: production widgets do not inspect theme IDs.
func cyberpunkActive() bool {
	t := currentInstallerTheme()
	return t != nil && t.prepared.Definition.ID == cyberpunkThemeID
}

func TestThemeRoundTripPreservesDefaultAndGlyphs(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	m := themeManager{a}
	before := a.Settings().Theme().(*installerTheme)
	icon := before.Icon(theme.IconNameHome)
	glyph := append([]byte(nil), icon.Content()...)
	if err := m.Select(cyberpunkThemeID); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(glyph, icon.Content()) {
		t.Fatal("existing icon resource did not switch glyph")
	}
	if a.Preferences().Bool(darkModePreference) {
		t.Fatal("cyberpunk changed default dark preference")
	}
	if err := m.Select(defaultThemeID); err != nil {
		t.Fatal(err)
	}
	after := a.Settings().Theme()
	for _, n := range []fyne.ThemeColorName{theme.ColorNamePrimary, theme.ColorNameBackground, theme.ColorNameInputBackground, colorPanelSurface, colorPanelShadow} {
		if before.Color(n, theme.VariantLight) != after.Color(n, theme.VariantLight) {
			t.Fatalf("default color changed: %s", n)
		}
	}
	for _, n := range []fyne.ThemeSizeName{theme.SizeNamePadding, theme.SizeNameButtonRadius, theme.SizeNameText, theme.SizeNameInputRadius} {
		if before.Size(n) != after.Size(n) {
			t.Fatalf("default size changed: %s", n)
		}
	}
	if !bytes.Equal(glyph, icon.Content()) {
		t.Fatal("default glyph not restored")
	}
	if err := m.Select(themeID("invalid")); err == nil {
		t.Fatal("invalid theme accepted")
	}
}

func TestUploadReadoutFitsNarrowCyberpunkPane(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	if err := (themeManager{a}).Select(cyberpunkThemeID); err != nil {
		t.Fatal(err)
	}
	p := newUploadProgress()
	p.TextFormatter = func() string { return "64.00/128.00 MB · 50%" }
	p.Resize(fyne.NewSize(100, 36))
	p.SetValue(0.5)
	r := test.WidgetRenderer(p)
	if got := r.Objects()[2].(*canvas.Text).Text; got != "50%" {
		t.Fatalf("narrow readout: %s", got)
	}
	if err := (themeManager{a}).Select(defaultThemeID); err != nil {
		t.Fatal(err)
	}
	p.Refresh()
	if got := r.Objects()[2].(*canvas.Text).Text; got != p.TextFormatter() {
		t.Fatalf("default readout changed: %s", got)
	}
}

func TestButtonBehaviorAndOpenDialogThemeSwitch(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	w := a.NewWindow("theme switch")
	defer w.Close()
	w.Resize(fyne.NewSize(640, 480))
	count := 0
	b := newActionButtonWithIcon("执行", theme.MediaPlayIcon(), func() { count++ })
	w.SetContent(container.NewVBox(b))
	test.Tap(b)
	b.Disable()
	test.Tap(b)
	if count != 1 {
		t.Fatal("disabled action executed")
	}
	b.Enable()
	b.FocusGained()
	b.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	b.FocusLost()
	if count != 2 {
		t.Fatal("keyboard action did not execute")
	}
	d := dialog.NewConfirm("切换测试", "此弹窗在切换前已经打开。", func(bool) {}, w)
	d.Show()
	before := w.Canvas().Capture()
	if err := (themeManager{a}).Select(cyberpunkThemeID); err != nil {
		t.Fatal(err)
	}
	after := w.Canvas().Capture()
	changed := false
	for y := 0; y < after.Bounds().Dy() && !changed; y += 10 {
		for x := 0; x < after.Bounds().Dx(); x += 10 {
			if before.At(x, y) != after.At(x, y) {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Fatal("open dialog did not reflect theme switch")
	}
	d.Hide()
}

type themeTestExecutor struct{ entered, release chan struct{} }

func (e themeTestExecutor) Execute(ctx context.Context, _ config.Job, _ config.Target, update func(task.Result), out, stderr io.Writer) (int, error) {
	update(task.Result{State: task.Running})
	io.WriteString(out, "[INFO] test executor running\n")
	close(e.entered)
	select {
	case <-e.release:
		return 0, nil
	case <-ctx.Done():
		return -1, ctx.Err()
	}
}
func TestThemeSwitchDoesNotInterruptInstallOrCheck(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	dir := t.TempDir()
	script := filepath.Join(dir, "install.sh")
	if err := os.WriteFile(script, []byte("exit 0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	target := config.Target{Address: "192.0.2.10:22", Auth: config.Auth{User: "deploy", Password: "test"}}
	j := config.Job{Script: script, Targets: []config.Target{target}, Concurrency: 1, MaxConcurrency: 1, ConnectTimeout: time.Second, ExecuteTimeout: time.Minute}
	e := themeTestExecutor{make(chan struct{}), make(chan struct{})}
	var manager task.Manager
	manager.LogDir = dir
	defer manager.ClearSpools()
	defer manager.Cancel()
	if err := manager.Start(j, e, func(task.Record) {}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-e.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("executor did not start")
	}
	var runner check.Runner
	defer runner.Cancel()
	checkStarted := make(chan struct{})
	checkRelease := make(chan struct{})
	if err := runner.Start(j.Targets, check.Command{Name: "test", Body: "echo test", TimeoutSeconds: 60}, 1, func(ctx context.Context, _ config.Target, _ check.Command, out io.Writer) (int, error) {
		close(checkStarted)
		select {
		case <-checkRelease:
			return 0, nil
		case <-ctx.Done():
			return -1, ctx.Err()
		}
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-checkStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("check did not start")
	}
	for _, id := range []themeID{cyberpunkThemeID, defaultThemeID, cyberpunkThemeID} {
		if err := (themeManager{a}).Select(id); err != nil {
			t.Fatal(err)
		}
	}
	if !runner.Active() || manager.StatusSnapshot()[0].State != task.Running {
		t.Fatal("theme switch interrupted an active task")
	}
	close(e.release)
	close(checkRelease)
	select {
	case <-manager.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("installation did not finish")
	}
	select {
	case <-runner.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("check did not finish")
	}
	if manager.StatusSnapshot()[0].State != task.Success || runner.Snapshot()[0].ExitCode != 0 {
		t.Fatal("active tasks did not complete successfully")
	}
}
