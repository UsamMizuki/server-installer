package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"server-installer/internal/connection"
	"server-installer/ui/themes"
)

func isolatedThemeCatalog(t *testing.T) {
	t.Helper()
	previous := themeCatalog
	themeCatalog = themes.NewRegistry(defaultThemeID)
	for _, d := range previous.List() {
		if err := themeCatalog.Register(d); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { themeCatalog = previous })
}

func TestThirdThemeIsDiscoveredWithoutManagerOrPageChanges(t *testing.T) {
	isolatedThemeCatalog(t)
	var loads atomic.Int32
	font := themes.Source{Key: "test-shared-font", Load: func() (fyne.Resource, error) { loads.Add(1); return theme.DefaultTextFont(), nil }}
	accent := color.NRGBA{R: 20, G: 120, B: 180, A: 255}
	if err := RegisterTheme(themes.Definition{ID: "ocean", Name: "Ocean test", DarkOnly: true, Fonts: map[themes.FontRole]themes.Source{themes.Monospace: font},
		Light: themes.Variant{Colors: map[fyne.ThemeColorName]color.Color{theme.ColorNamePrimary: accent}}, Dark: themes.Variant{Colors: map[fyne.ThemeColorName]color.Color{theme.ColorNamePrimary: accent}},
		Icons: map[fyne.ThemeIconName]themes.Source{theme.IconNameHome: {Key: "ocean-home.svg", Load: func() (fyne.Resource, error) {
			return fyne.NewStaticResource("ocean-home.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="M1 1h20v20H1z"/></svg>`)), nil
		}}},
	}); err != nil {
		t.Fatal(err)
	}
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	if loads.Load() != 0 {
		t.Fatal("unselected theme font loaded at startup")
	}
	u := &application{app: a, hosts: &connection.Hosts{Path: "data/known_hosts"}, data: t.TempDir(), maxConcurrent: entry("128")}
	w := a.NewWindow("registry theme")
	defer w.Close()
	w.SetContent(u.settingsPage())
	w.Resize(fyne.NewSize(900, 640))
	general := u.settingsTabs.Items[0].Content.(*container.Scroll).Content.(*fyne.Container).Objects[0].(*fyne.Container)
	appearance := general.Objects[1].(*fyne.Container).Objects[0].(*panelCard).Content.(*fyne.Container)
	controls := appearance.Objects[0].(*fyne.Container).Objects[2].(*fyne.Container)
	choice := controls.Objects[0].(*widget.Form).Items[0].Widget.(*widget.Select)
	if len(choice.Options) != 3 {
		t.Fatal("registered third theme was not discovered")
	}
	icon := theme.HomeIcon()
	before := append([]byte(nil), icon.Content()...)
	choice.SetSelected("Ocean test")
	if currentInstallerTheme().prepared.Definition.ID != "ocean" || a.Settings().Theme().Color(theme.ColorNamePrimary, theme.VariantDark) != accent || !controls.Objects[1].(*widget.Check).Disabled() {
		t.Fatal("new theme was not applied through existing settings")
	}
	if bytes.Equal(before, icon.Content()) {
		t.Fatal("existing icon handle did not switch to the third theme")
	}
	entry := widget.NewEntry()
	entry.SetText("retain input 中文")
	d := dialog.NewCustom("Keep open", "Close", entry, w)
	d.Show()
	mono := currentInstallerTheme().mono
	for i := 0; i < 48; i++ {
		id := themeID("ocean")
		if i%3 == 1 {
			id = defaultThemeID
		}
		if i%3 == 2 {
			id = cyberpunkThemeID
		}
		if err := (themeManager{a}).Select(id); err != nil {
			t.Fatal(err)
		}
		_ = w.Canvas().Capture()
		if entry.Text != "retain input 中文" || currentInstallerTheme().mono != mono {
			t.Fatal("switch changed business input or duplicated base font resources")
		}
	}
	if loads.Load() != 1 {
		t.Fatalf("third-theme font was loaded %d times", loads.Load())
	}
	d.Hide()
}

func TestThemeFailuresPreserveSelectionAndRestoreSavedDefault(t *testing.T) {
	isolatedThemeCatalog(t)
	if err := RegisterTheme(themes.Definition{ID: "broken", Name: "Broken", Fonts: map[themes.FontRole]themes.Source{themes.Body: {Key: "missing-font", Load: func() (fyne.Resource, error) { return nil, fmt.Errorf("font missing") }}}}); err != nil {
		t.Fatal(err)
	}
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	m := themeManager{a}
	if err := m.Select(cyberpunkThemeID); err != nil {
		t.Fatal(err)
	}
	previous := a.Settings().Theme()
	saved := a.Preferences().String(themePreference)
	if err := m.Select("broken"); err == nil || a.Settings().Theme() != previous || a.Preferences().String(themePreference) != saved {
		t.Fatal("resource failure changed the current theme or preference")
	}
	for _, id := range []string{"removed-theme", "broken"} {
		a.Preferences().SetString(themePreference, id)
		if err := m.Apply(); err == nil {
			t.Fatal("saved-theme recovery hid the failure")
		}
		if currentInstallerTheme().prepared.Definition.ID != defaultThemeID || a.Preferences().String(themePreference) != string(defaultThemeID) {
			t.Fatal("saved-theme recovery failed")
		}
	}
	if err := RegisterTheme(themes.Definition{ID: "panic-theme", Name: "Panic test"}); err != nil {
		t.Fatal(err)
	}
	previous = a.Settings().Theme()
	a.Settings().AddListener(func(s fyne.Settings) {
		if t, ok := s.Theme().(*installerTheme); ok && t.prepared.Definition.ID == "panic-theme" {
			panic("injected renderer failure")
		}
	})
	if err := m.Select("panic-theme"); err == nil || a.Settings().Theme() != previous || a.Preferences().String(themePreference) != string(defaultThemeID) {
		t.Fatal("apply panic did not restore the previous theme")
	}
}

func TestBusinessRenderersDoNotBranchOnThemeIdentity(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "theme_definition_") {
			continue
		}
		data, err := os.ReadFile(filepath.Clean(name))
		if err != nil {
			t.Fatal(err)
		}
		for _, identity := range []string{"cyberpunkActive", "cyberpunkThemeID", "cyberResource", "\"Cyberpunk 2077\""} {
			if bytes.Contains(data, []byte(identity)) {
				t.Errorf("theme identity %s leaked into %s", identity, name)
			}
		}
	}
}
