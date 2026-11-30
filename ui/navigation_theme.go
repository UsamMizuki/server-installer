package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// A tonal container marks the current destination without competing with
// the filled primary action buttons in the workspace.
type navigationTheme struct{ selected bool }

func (n *navigationTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	t := fyne.CurrentApp().Settings().Theme()
	if name == theme.ColorNameButton {
		if !n.selected {
			return color.Transparent
		}
		if it, ok := t.(*installerTheme); ok {
			return paletteFor(it.variant).surfaceContainer
		}
		return sakuraLight.surfaceContainer
	}
	return t.Color(name, variant)
}
func (n *navigationTheme) Font(style fyne.TextStyle) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Font(style)
}
func (n *navigationTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Icon(name)
}
func (n *navigationTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameButtonRadius {
		return 12
	}
	if name == theme.SizeNameInnerPadding {
		return 10
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}
