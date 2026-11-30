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
	if cyberpunkActive() {
		switch name {
		case theme.ColorNameForeground:
			if n.selected {
				return cyberCyan
			}
			return cyberRed
		case theme.ColorNamePrimary:
			return cyberCyan
		case colorPanelBorder:
			if n.selected {
				return cyberRed
			}
		}
	}
	if name == theme.ColorNameButton {
		if !n.selected {
			return color.Transparent
		}
		if it, ok := t.(*installerTheme); ok {
			if it.style == cyberpunkThemeID && n.selected {
				return rgb(0x4D2831)
			}
			return it.palette().surfaceContainer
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
		if cyberpunkActive() {
			return 0
		}
		return 12
	}
	if name == theme.SizeNameInnerPadding {
		return 10
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}
