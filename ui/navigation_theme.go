package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"image/color"
	"server-installer/ui/themes"
)

type navigationTheme struct{ selected bool }

func (n *navigationTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	t := fyne.CurrentApp().Settings().Theme()
	switch name {
	case theme.ColorNameButton:
		role := themes.NavigationBackground
		if n.selected {
			role = themes.NavigationSelected
		}
		return t.Color(role, variant)
	case theme.ColorNameForeground:
		role := themes.NavigationForeground
		if n.selected {
			role = themes.NavigationActiveForeground
		}
		return t.Color(role, variant)
	case theme.ColorNamePrimary:
		return t.Color(themes.NavigationPrimary, variant)
	case colorPanelBorder:
		role := themes.NavigationBorder
		if n.selected {
			role = themes.NavigationActiveBorder
		}
		return t.Color(role, variant)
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
		return fyne.CurrentApp().Settings().Theme().Size(themes.NavigationRadius)
	}
	if name == theme.SizeNameInnerPadding {
		return 10
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}
