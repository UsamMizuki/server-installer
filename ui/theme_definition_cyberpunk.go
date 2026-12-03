package ui

import (
	"image/color"
	assets "server-installer/assets/themes"
	"server-installer/ui/themes"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

const cyberpunkThemeID themeID = "cyberpunk2077"

var cyberCyan = rgb(0x7FE2D7)
var cyberRed = rgb(0xFF6268)
var cyberpunkPalette = materialPalette{
	background: rgb(0x100F16), surface: rgb(0x19151E), surfaceContainer: rgb(0x2D1B25), input: rgb(0x100F16),
	onSurface: rgb(0xE5E8EA), onSurfaceVariant: rgb(0xABB4BA), outline: rgb(0x8B606A), outlineVariant: rgb(0x64343F),
	primary: rgb(0xFCEE0A), onPrimary: rgb(0x101316), primaryContainer: rgb(0x3F3540),
	focus: color.NRGBA{R: 127, G: 226, B: 215, A: 48}, hover: color.NRGBA{R: 255, G: 98, B: 104, A: 28}, scrollbar: rgb(0xAD535D),
	error: rgb(0xFF6268), success: rgb(0x80E0BC), warning: rgb(0xFCEE0A), onStatus: rgb(0x101316),
}

func init() {
	source := func(file string) themes.Source {
		return themes.File(assets.Resources, "cyberpunk/"+file, "cyberpunk-"+file)
	}
	icons := make(map[fyne.ThemeIconName]themes.Source)
	for role, file := range map[fyne.ThemeIconName]string{
		theme.IconNameHome: "inventory", theme.IconNameDocumentCreate: "configuration", theme.IconNameDocument: "configuration", theme.IconNameContentAdd: "add",
		theme.IconNameMediaPlay: "execute", theme.IconNameSearch: "scanner", theme.IconNameHistory: "journal", theme.IconNameSettings: "settings", theme.IconNameCancel: "close",
		theme.IconNameConfirm: "confirm", theme.IconNameDelete: "delete", theme.IconNameViewRefresh: "retry", theme.IconNameContentCopy: "copy", theme.IconNameDownload: "download",
		theme.IconNameUpload: "upload", theme.IconNameFolderOpen: "folder",
	} {
		icons[role] = source(file + ".svg")
	}
	colors := paletteColors(&cyberpunkPalette)
	for _, name := range []fyne.ThemeColorName{theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground, theme.ColorNameHeaderBackground} {
		colors[name] = rgb(0x22282E)
	}
	colors[theme.ColorNamePlaceHolder] = cyberpunkPalette.onSurfaceVariant
	colors[themes.Activity] = cyberCyan
	colors[themes.PlanProgressBackground] = rgb(0x0B1015)
	colors[themes.PlanProgressFill] = rgb(0xFCEE0A)
	colors[themes.PlanProgressHighlight] = rgb(0x42D9E8)
	colors[themes.PlanProgressTrack] = rgb(0x25313B)
	colors[themes.TerminalBackground] = rgb(0x0C1117)
	colors[themes.NavigationForeground] = cyberRed
	colors[themes.NavigationActiveForeground] = cyberCyan
	colors[themes.NavigationSelected] = rgb(0x4D2831)
	colors[themes.NavigationPrimary] = cyberCyan
	colors[themes.NavigationActiveBorder] = cyberRed
	colors[themes.PreviewTitle] = cyberpunkPalette.primary
	sizes := map[fyne.ThemeSizeName]float32{themes.NavigationRadius: 0}
	for _, name := range []fyne.ThemeSizeName{theme.SizeNameButtonRadius, theme.SizeNameCardRadius, theme.SizeNameDialogRadius, theme.SizeNameInputRadius, theme.SizeNameSelectionRadius, theme.SizeNameScrollBarRadius, theme.SizeNameMenuRadius, theme.SizeNamePopupRadius} {
		sizes[name] = 0
	}
	regions := make(map[themes.Region]map[fyne.ThemeColorName]color.Color)
	for _, role := range []themes.Region{themes.Menu, themes.Config, themes.Terminal, themes.Execution, themes.Scanner, themes.Journal} {
		accent := cyberpunkPalette.primary
		if role == themes.Config || role == themes.Scanner || role == themes.Terminal {
			accent = cyberCyan
		}
		if role == themes.Journal {
			accent = cyberRed
		}
		selection := rgb(0x3E2833)
		if role == themes.Scanner || role == themes.Journal {
			selection = rgb(0x17383C)
		}
		regions[role] = map[fyne.ThemeColorName]color.Color{theme.ColorNamePrimary: accent, theme.ColorNameHyperlink: accent, theme.ColorNameForegroundOnPrimary: cyberpunkPalette.onPrimary, theme.ColorNameSelection: selection, themes.Activity: cyberCyan}
		if role == themes.Terminal || role == themes.Journal {
			regions[role][theme.ColorNameInputBackground] = rgb(0x0E1118)
		}
		if role == themes.Scanner {
			regions[role][themes.PanelBorder] = rgb(0x38575B)
		}
	}
	v := themes.Variant{Colors: colors, Sizes: sizes, Regions: regions}
	mustRegisterTheme(themes.Definition{ID: cyberpunkThemeID, Name: "Cyberpunk 2077", PreviewText: "Cyberpunk 2077", DarkOnly: true, Light: v, Dark: v,
		Description: "深色背景搭配霓虹强调色、切角轮廓与终端风格，呈现赛博朋克视觉。",
		Style:       themes.Style{PanelFrame: true, ButtonOutline: true, LogHeader: true, ColorizeStatus: true, ColorizeLogs: true, CompactProgress: true, SegmentedPlanProgress: true, TitleSize: 24},
		Icons:       icons, Fonts: map[themes.FontRole]themes.Source{themes.Monospace: source("JetBrainsMono-Regular.ttf"), themes.Title: source("Rajdhani-SemiBold.ttf")},
		Textures: map[themes.TextureRole]themes.Source{themes.CornerTop: source("cut-top.svg"), themes.CornerBottom: source("cut-bottom.svg")},
	})
}
