package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"sync"
)

// Existing buttons keep a role-based handle. It never captures a theme instance
// or both themes' byte resources, so already-open pages switch glyphs in place.
type adaptiveIcon struct{ role fyne.ThemeIconName }

func (r *adaptiveIcon) active() fyne.Resource {
	if t := currentInstallerTheme(); t != nil {
		if resource := t.prepared.Icons[r.role]; resource != nil {
			return resource
		}
	}
	if resource := theme.DefaultTheme().Icon(r.role); resource != nil {
		return resource
	}
	return theme.BrokenImageIcon()
}
func (r *adaptiveIcon) Name() string    { return r.active().Name() }
func (r *adaptiveIcon) Content() []byte { return r.active().Content() }

var themeIconHandles sync.Map

func (t *installerTheme) Icon(role fyne.ThemeIconName) fyne.Resource {
	if t.prepared.Icons[role] == nil {
		return t.Theme.Icon(role)
	}
	resource, _ := themeIconHandles.LoadOrStore(role, theme.NewThemedResource(&adaptiveIcon{role: role}))
	return resource.(fyne.Resource)
}
