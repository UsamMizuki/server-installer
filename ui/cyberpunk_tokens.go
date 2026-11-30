package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

const (
	colorPanelSurface  fyne.ThemeColorName = "installer.panel.surface"
	colorPanelBorder   fyne.ThemeColorName = "installer.panel.border"
	colorPanelShadow   fyne.ThemeColorName = "installer.panel.shadow"
	colorActivity      fyne.ThemeColorName = "installer.activity"
	colorSecondaryText fyne.ThemeColorName = "installer.secondaryText"
)

var cyberCyan = rgb(0x7FE2D7)
var cyberRed = rgb(0xFF6268)
var cyberpunkPalette = materialPalette{
	background: rgb(0x100F16), surface: rgb(0x19151E), surfaceContainer: rgb(0x2D1B25), input: rgb(0x100F16),
	onSurface: rgb(0xE5E8EA), onSurfaceVariant: rgb(0xABB4BA), outline: rgb(0x8B606A), outlineVariant: rgb(0x64343F),
	primary: rgb(0xFCEE0A), onPrimary: rgb(0x101316), primaryContainer: rgb(0x3F3540),
	focus: color.NRGBA{R: 127, G: 226, B: 215, A: 48}, hover: color.NRGBA{R: 255, G: 98, B: 104, A: 28}, scrollbar: rgb(0xAD535D),
	error: rgb(0xFF6268), success: rgb(0x80E0BC), warning: rgb(0xFCEE0A), onStatus: rgb(0x101316),
}

type visualRegion uint8

const (
	regionMenu visualRegion = iota
	regionConfig
	regionTerminal
	regionExecution
	regionScanner
	regionJournal
)

func themedRegion(content fyne.CanvasObject, role visualRegion) fyne.CanvasObject {
	return container.NewThemeOverride(content, regionTheme{role: role})
}

// Resolve the current immutable app theme at refresh time, including for hidden
// pages and already-open dialogs. Never capture an obsolete theme instance.
type regionTheme struct{ role visualRegion }

func (r regionTheme) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	t := fyne.CurrentApp().Settings().Theme()
	if cyberpunkActive() {
		accent := cyberpunkPalette.primary
		switch r.role {
		case regionConfig, regionScanner, regionTerminal:
			accent = cyberCyan
		case regionJournal:
			accent = cyberRed
		}
		switch name {
		case theme.ColorNamePrimary, theme.ColorNameHyperlink:
			return accent
		case theme.ColorNameForegroundOnPrimary:
			return cyberpunkPalette.onPrimary
		case theme.ColorNameSelection:
			if r.role == regionScanner || r.role == regionJournal {
				return rgb(0x17383C)
			}
			return rgb(0x3E2833)
		case theme.ColorNameInputBackground:
			if r.role == regionTerminal || r.role == regionJournal {
				return rgb(0x0E1118)
			}
		case colorPanelBorder:
			if r.role == regionScanner {
				return rgb(0x38575B)
			}
		case colorActivity:
			return cyberCyan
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
