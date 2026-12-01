package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"server-installer/internal/connection"
)

// Exercise the original settings dropdown without installation tasks or data.
// Run in a fresh process with MIZUKI_MEMORY_PROFILE=1.
func TestThemeSwitchMemoryProfile(t *testing.T) {
	if os.Getenv("MIZUKI_MEMORY_PROFILE") == "" {
		t.Skip("memory profiling is opt-in")
	}
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	w := a.NewWindow("Theme switch memory")
	defer w.Close()
	data := t.TempDir()
	u := &application{app: a, win: w, data: data, hosts: &connection.Hosts{Path: filepath.Join(data, "known_hosts")}, maxConcurrent: entry("128")}
	w.SetContent(u.settingsPage())
	w.Resize(fyne.NewSize(900, 640))
	general := u.settingsTabs.Items[1].Content.(*container.Scroll).Content.(*fyne.Container).Objects[0].(*fyne.Container)
	appearance := general.Objects[1].(*fyne.Container).Objects[0].(*panelCard).Content.(*fyne.Container)
	controls := appearance.Objects[0].(*fyne.Container).Objects[2].(*fyne.Container)
	choice := controls.Objects[0].(*widget.Form).Items[0].Widget.(*widget.Select)
	var warmHeap uint64
	for i := 0; i <= 40; i++ {
		name := "默认主题"
		if i%2 == 1 {
			name = "Cyberpunk 2077"
		}
		choice.SetSelected(name)
		_ = w.Canvas().Capture()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		t.Logf("switch %d: heap=%.1f MiB, system=%.1f MiB", i, float64(m.HeapAlloc)/(1<<20), float64(m.HeapSys)/(1<<20))
		if i == 2 {
			warmHeap = m.HeapAlloc
		} else if i > 2 && m.HeapAlloc > warmHeap+(32<<20) {
			t.Fatal("theme switching retained more than 32 MiB beyond the warm font set")
		}
	}
	runtime.KeepAlive(u)
}
