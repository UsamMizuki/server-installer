package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/history"
)

// Run in a fresh process with MIZUKI_MEMORY_PROFILE=1 and -memprofile to
// inspect startup without tasks, saved history, or SSH connections.
func TestIdleMemoryProfile(t *testing.T) {
	if os.Getenv("MIZUKI_MEMORY_PROFILE") == "" {
		t.Skip("memory profiling is opt-in")
	}
	report := func(stage string) {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		t.Logf("%s: heap=%.1f MiB, heap system=%.1f MiB, total allocated=%.1f MiB", stage, float64(m.HeapAlloc)/(1<<20), float64(m.HeapSys)/(1<<20), float64(m.TotalAlloc)/(1<<20))
	}
	report("before app")
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	report("theme loaded")
	w := a.NewWindow("Idle memory profile")
	defer w.Close()
	data := t.TempDir()
	repo, err := history.Open(filepath.Join(data, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	u := &application{app: a, win: w, repo: repo, data: data, selected: -1, overrides: map[string]config.Auth{}, hosts: &connection.Hosts{Path: filepath.Join(data, "known_hosts")}, pages: container.New(&pageLayout{})}
	u.initExecution()
	form, execution, historyPage, settings := u.taskPage(), u.executionPage(), u.historyPage(), u.settingsPage()
	report("pages constructed")
	w.SetContent(u.shell(form, execution, historyPage, settings))
	w.Resize(fyne.NewSize(960, 640))
	_ = w.Canvas().Capture()
	report("idle home rendered")
	rounds := 1
	if value := os.Getenv("MIZUKI_MEMORY_ROUNDS"); value != "" {
		rounds, err = strconv.Atoi(value)
		if err != nil || rounds < 1 || rounds > 10 {
			t.Fatal("MIZUKI_MEMORY_ROUNDS must be between 1 and 10")
		}
	}
	for round := 0; round < rounds; round++ {
		for i := 0; i < 7; i++ {
			u.navigate(i)
			_ = w.Canvas().Capture()
		}
		report("all pages rendered, round " + strconv.Itoa(round+1))
	}
	runtime.KeepAlive(u)
}
