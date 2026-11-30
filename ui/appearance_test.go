package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"server-installer/internal/connection"
)

func TestAppearanceSettings(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	u := &application{app: a, hosts: &connection.Hosts{Path: "data/known_hosts"}, data: t.TempDir(), maxConcurrent: entry("128")}
	page := u.settingsPage()
	general := u.settingsTabs.Items[0].Content.(*container.Scroll).Content.(*fyne.Container).Objects[0].(*fyne.Container)
	cards := general.Objects[1].(*fyne.Container)
	appearance := cards.Objects[0].(*panelCard).Content.(*fyne.Container)
	controls := appearance.Objects[0].(*fyne.Container).Objects[2].(*fyne.Container)
	toggle := controls.Objects[1].(*widget.Check)
	choice := controls.Objects[0].(*widget.Form).Items[0].Widget.(*widget.Select)
	light := a.Settings().Theme().Color(theme.ColorNameBackground, theme.VariantLight)
	toggle.SetChecked(true)
	if !a.Preferences().Bool(darkModePreference) {
		t.Fatal("dark mode preference was not saved")
	}
	dark := a.Settings().Theme().Color(theme.ColorNameBackground, theme.VariantLight)
	if dark == light {
		t.Fatal("dark mode did not change the background")
	}
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	if a.Settings().Theme().Color(theme.ColorNameBackground, theme.VariantLight) != dark {
		t.Fatal("saved appearance was not restored")
	}
	w := a.NewWindow("Settings preview")
	defer w.Close()
	w.SetContent(page)
	for _, preview := range []struct {
		name  string
		width float32
	}{{"settings-dark", 900}, {"settings-dark-narrow", 480}} {
		w.Resize(fyne.NewSize(preview.width, 640))
		image := w.Canvas().Capture()
		dest := t.TempDir()
		if err := os.MkdirAll(dest, 0700); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dest, preview.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, image)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	toggle.SetChecked(false)
	if a.Settings().Theme().Color(theme.ColorNameBackground, theme.VariantDark) != light {
		t.Fatal("light mode was not restored")
	}
	choice.SetSelected("Cyberpunk 2077")
	if !cyberpunkActive() || !toggle.Disabled() {
		t.Fatal("cyberpunk theme selection was not applied")
	}
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	if !cyberpunkActive() {
		t.Fatal("theme selection was not restored")
	}
	choice.SetSelected("默认主题")
	if cyberpunkActive() || toggle.Disabled() {
		t.Fatal("default appearance was not restored")
	}
}
