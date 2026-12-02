package ui

import (
	"image/color"
	"server-installer/assets"
	"server-installer/ui/themes"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

const defaultThemeID themeID = "default"

func init() {
	icons := make(map[fyne.ThemeIconName]themes.Source)
	for role, file := range map[fyne.ThemeIconName]string{
		theme.IconNameHome: "home", theme.IconNameDocumentCreate: "edit_document", theme.IconNameContentAdd: "add", theme.IconNameMediaPlay: "play_arrow",
		theme.IconNameSearch: "search", theme.IconNameHistory: "history", theme.IconNameSettings: "settings", theme.IconNameDelete: "delete",
		theme.IconNameViewRefresh: "refresh", theme.IconNameConfirm: "check", theme.IconNameCancel: "close", theme.IconNameFolderOpen: "folder_open",
		theme.IconNameUpload: "upload", theme.IconNameDownload: "download", theme.IconNameContentCopy: "content_copy", theme.IconNameNavigateBack: "arrow_back",
		theme.IconNameNavigateNext: "arrow_forward", theme.IconNameMediaPause: "pause", theme.IconNameMediaStop: "stop", theme.IconNameDocument: "edit_document",
	} {
		icons[role] = themes.File(assets.MaterialSymbols, "material-symbols/"+file+".svg", "material-"+file+".svg")
	}
	mustRegisterTheme(themes.Definition{ID: defaultThemeID, Name: "默认主题", PreviewText: "默认主题预览", Style: themes.Style{TitleSize: 18}, Icons: icons,
		Description: "柔和配色与圆角控件，搭配清晰的中文排版，适合日常使用。",
		Light:       themes.Variant{Colors: paletteColors(&sakuraLight), Sizes: defaultThemeSizes()}, Dark: themes.Variant{Colors: paletteColors(&sakuraDark), Sizes: defaultThemeSizes()},
	})
}

func paletteColors(p *materialPalette) map[fyne.ThemeColorName]color.Color {
	return map[fyne.ThemeColorName]color.Color{
		themes.PanelSurface: p.surface, themes.PanelBorder: p.outlineVariant, themes.PanelShadow: p.shadow, themes.Activity: p.primary, themes.SecondaryText: p.onSurfaceVariant,
		theme.ColorNameBackground: p.background, theme.ColorNameForeground: p.onSurface, theme.ColorNameDisabled: p.onSurfaceVariant,
		theme.ColorNamePrimary: p.primary, theme.ColorNameHyperlink: p.primary, theme.ColorNameForegroundOnPrimary: p.onPrimary,
		theme.ColorNameButton: p.surfaceContainer, theme.ColorNameDisabledButton: p.surfaceContainer, theme.ColorNameInputBackground: p.input, theme.ColorNameInputBorder: p.outline,
		theme.ColorNameSeparator: p.outlineVariant, theme.ColorNameSelection: p.primaryContainer, theme.ColorNameFocus: p.focus, theme.ColorNameHover: p.hover, theme.ColorNamePressed: p.focus,
		theme.ColorNameScrollBar: p.scrollbar, theme.ColorNameShadow: color.Transparent, theme.ColorNameScrollBarBackground: color.Transparent,
		theme.ColorNameError: p.error, theme.ColorNameSuccess: p.success, theme.ColorNameWarning: p.warning,
		theme.ColorNameForegroundOnError: p.onStatus, theme.ColorNameForegroundOnSuccess: p.onStatus, theme.ColorNameForegroundOnWarning: p.onStatus,
		themes.TerminalBackground: p.background, themes.NavigationBackground: color.Transparent, themes.NavigationSelected: p.surfaceContainer,
		themes.NavigationForeground: p.onSurface, themes.NavigationActiveForeground: p.onSurface, themes.NavigationBorder: p.outlineVariant, themes.NavigationActiveBorder: p.outlineVariant,
		themes.NavigationPrimary: p.primary, themes.PreviewTitle: p.onSurface,
	}
}
func defaultThemeSizes() map[fyne.ThemeSizeName]float32 {
	return map[fyne.ThemeSizeName]float32{
		theme.SizeNameScrollBar: 8, theme.SizeNameScrollBarSmall: 4, theme.SizeNameScrollBarRadius: 4, theme.SizeNameButtonRadius: 10, theme.SizeNameCardRadius: 12,
		theme.SizeNameDialogRadius: 24, theme.SizeNamePadding: 10, theme.SizeNameInnerPadding: 8, theme.SizeNameInputRadius: 12, theme.SizeNameInputBorder: 1,
		theme.SizeNameMenuRadius: 12, theme.SizeNamePopupRadius: 12,
		theme.SizeNameSelectionRadius: 20, theme.SizeNameText: 15, themes.NavigationRadius: 12,
	}
}
