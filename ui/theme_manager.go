package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"server-installer/ui/themes"
)

type themeID = themes.ID

const themePreference = "appearance.theme"

var themeCatalog = themes.NewRegistry("default")

// RegisterTheme adds a definition without loading its resources. Call during
// startup (normally init in a definition file), before building settings.
func RegisterTheme(d themes.Definition) error { return themeCatalog.Register(d) }
func mustRegisterTheme(d themes.Definition) {
	if err := RegisterTheme(d); err != nil {
		panic(err)
	}
}

type themeManager struct{ app fyne.App }

// Prepare first, apply on the Fyne thread, then persist the ID. Resource errors
// preserve both the current appearance and saved selection.
func (m themeManager) Select(id themeID) error {
	p, err := themeCatalog.Prepare(id)
	if err != nil {
		return err
	}
	base, ok := m.app.Settings().Theme().(*installerTheme)
	if !ok {
		base = newTheme().(*installerTheme)
	}
	next := *base
	next.prepared = p
	next.variant = theme.VariantLight
	if m.app.Preferences().Bool(darkModePreference) || p.Definition.DarkOnly {
		next.variant = theme.VariantDark
	}
	if err := setThemeSafely(m.app, &next); err != nil {
		return err
	}
	m.app.Preferences().SetString(themePreference, string(id))
	return nil
}

// Recover an obsolete or unavailable saved theme with the default.
func (m themeManager) Apply() error {
	id := themeID(m.app.Preferences().StringWithFallback(themePreference, string(defaultThemeID)))
	if err := m.Select(id); err != nil {
		if fallbackErr := m.Select(defaultThemeID); fallbackErr != nil {
			_ = setThemeSafely(m.app, theme.DefaultTheme())
			return fmt.Errorf("theme %s failed: %v; default failed: %w", id, err, fallbackErr)
		}
		return fmt.Errorf("theme %s failed; restored default: %w", id, err)
	}
	return nil
}

func setThemeSafely(app fyne.App, next fyne.Theme) error {
	previous := app.Settings().Theme()
	if err := applyFyneTheme(app, next); err != nil {
		if restoreErr := applyFyneTheme(app, previous); restoreErr != nil {
			if fallbackErr := applyFyneTheme(app, theme.DefaultTheme()); fallbackErr != nil {
				return fmt.Errorf("%v; restore failed: %v; builtin fallback failed: %w", err, restoreErr, fallbackErr)
			}
		}
		return err
	}
	return nil
}
func applyFyneTheme(app fyne.App, next fyne.Theme) (err error) {
	defer func() {
		if cause := recover(); cause != nil {
			err = fmt.Errorf("applying theme failed: %v", cause)
		}
	}()
	app.Settings().SetTheme(next)
	return nil
}
func currentInstallerTheme() *installerTheme {
	app := fyne.CurrentApp()
	if app == nil {
		return nil
	}
	t, _ := app.Settings().Theme().(*installerTheme)
	return t
}
func currentThemeStyle() themes.Style {
	if t := currentInstallerTheme(); t != nil {
		return t.prepared.Definition.Style
	}
	return themes.Style{TitleSize: 18}
}
func currentThemeTexture(role themes.TextureRole) fyne.Resource {
	if t := currentInstallerTheme(); t != nil {
		return t.prepared.Textures[role]
	}
	return nil
}
