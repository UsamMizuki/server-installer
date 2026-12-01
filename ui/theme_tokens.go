package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"image/color"
	"server-installer/ui/themes"
)

const (
	colorPanelSurface  = themes.PanelSurface
	colorPanelBorder   = themes.PanelBorder
	colorPanelShadow   = themes.PanelShadow
	colorActivity      = themes.Activity
	colorSecondaryText = themes.SecondaryText
)

type visualRegion = themes.Region

const (
	regionMenu      = themes.Menu
	regionConfig    = themes.Config
	regionTerminal  = themes.Terminal
	regionExecution = themes.Execution
	regionScanner   = themes.Scanner
	regionJournal   = themes.Journal
)

func themedRegion(content fyne.CanvasObject, role visualRegion) fyne.CanvasObject {
	return container.NewThemeOverride(content, regionTheme{role: role})
}

type regionTheme struct{ role visualRegion }

func (r regionTheme) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	t := fyne.CurrentApp().Settings().Theme()
	if provider, ok := t.(interface {
		RegionColor(themes.Region, fyne.ThemeColorName) (color.Color, bool)
	}); ok {
		if c, found := provider.RegionColor(r.role, name); found {
			return c
		}
	}
	return t.Color(name, v)
}
func (r regionTheme) Font(s fyne.TextStyle) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Font(s)
}
func (r regionTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Icon(n)
}
func (r regionTheme) Size(n fyne.ThemeSizeName) float32 {
	return fyne.CurrentApp().Settings().Theme().Size(n)
}
