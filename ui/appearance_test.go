package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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
	general := u.settingsTabs.Items[1].Content.(*container.Scroll).Content.(*fyne.Container).Objects[0].(*fyne.Container)
	columns := general.Objects[1].(*fyne.Container)
	controls := columns.Objects[0].(*fyne.Container)
	information := columns.Objects[1].(*fyne.Container)
	toggle := controls.Objects[3].(*widget.Check)
	choice := controls.Objects[2].(*fyne.Container).Objects[0].(*outlinedSelect)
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
	field := test.WidgetRenderer(choice).(*outlinedSelectRenderer).WidgetRenderer.Objects()[0].(*canvas.Rectangle)
	if field.CornerRadius != 0 || choice.Theme().Size(theme.SizeNameMenuRadius) != 0 {
		t.Fatal("cyberpunk select and menu must have square corners")
	}
	if information.Objects[1].(*widget.Label).Text != "Cyberpunk 2077" || information.Objects[3].(*widget.Label).Text != "显示模式 · 固定暗色" {
		t.Fatal("theme information did not follow the selected theme")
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
	if field.CornerRadius <= 0 || choice.Theme().Size(theme.SizeNameMenuRadius) <= 0 {
		t.Fatal("default select and menu must restore rounded corners")
	}
	if information.Objects[1].(*widget.Label).Text != "默认主题" || information.Objects[3].(*widget.Label).Text != "显示模式 · 明亮 · 支持明暗切换" {
		t.Fatal("default theme information was not restored")
	}
}
