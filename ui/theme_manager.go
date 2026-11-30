package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type themeID string

const (
	defaultThemeID   themeID = "default"
	cyberpunkThemeID themeID = "cyberpunk2077"
	themePreference          = "appearance.theme"
)

// Only the presentation layer is updated. Call on the Fyne UI thread.
type themeManager struct{ app fyne.App }

func (m themeManager) Select(id themeID) error {
	if id != defaultThemeID && id != cyberpunkThemeID {
		return fmt.Errorf("未知主题：%s", id)
	}
	m.app.Preferences().SetString(themePreference, string(id))
	m.Apply()
	return nil
}

func (m themeManager) Apply() {
	base, ok := m.app.Settings().Theme().(*installerTheme)
	if !ok {
		base = newTheme().(*installerTheme)
	}
	next := *base
	next.style = defaultThemeID
	if m.app.Preferences().String(themePreference) == string(cyberpunkThemeID) {
		next.style = cyberpunkThemeID
	}
	next.variant = theme.VariantLight
	if m.app.Preferences().Bool(darkModePreference) || next.style == cyberpunkThemeID {
		next.variant = theme.VariantDark
	}
	m.app.Settings().SetTheme(&next)
}

func currentInstallerTheme() *installerTheme {
	t, _ := fyne.CurrentApp().Settings().Theme().(*installerTheme)
	return t
}
func cyberpunkActive() bool {
	t := currentInstallerTheme()
	return t != nil && t.style == cyberpunkThemeID
}

func (t *installerTheme) palette() *materialPalette {
	if t.style == cyberpunkThemeID {
		return &cyberpunkPalette
	}
	return paletteFor(t.variant)
}
