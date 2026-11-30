package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"image/color"
	"os"
	"path/filepath"
	"strings"
)

type installerTheme struct {
	fyne.Theme
	font    fyne.Resource
	bold    fyne.Resource
	mono    fyne.Resource
	variant fyne.ThemeVariant
}

func newTheme() fyne.Theme {
	t := &installerTheme{Theme: theme.DefaultTheme(), variant: theme.VariantLight}
	exe, _ := os.Executable()
	for _, p := range []string{filepath.Join(filepath.Dir(exe), "fonts", "PingFang.ttc"), filepath.Join(filepath.Dir(exe), "fonts", "PingFang.ttf"), "assets/fonts/PingFang.ttc", "assets/fonts/PingFang.ttf", `C:\Windows\Fonts\PingFang.ttc`, `C:\Windows\Fonts\PingFang SC.ttf`, filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts", "PingFang.ttc"), `C:\Windows\Fonts\msyh.ttc`, `C:\Windows\Fonts\simhei.ttf`, "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", "/usr/share/fonts/truetype/wqy/wqy-microhei.ttc"} {
		if r, err := loadFont(p); err == nil {
			t.font = r
			break
		}
	}
	for _, p := range []string{`C:\Windows\Fonts\consola.ttf`, "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"} {
		if r, err := loadFont(p); err == nil {
			t.mono = r
			break
		}
	}
	t.bold, _ = loadFont(`C:\Windows\Fonts\msyhbd.ttc`)
	if t.font != nil && !strings.Contains(strings.ToLower(t.font.Name()), "msyh") {
		t.bold = t.font
	}
	return t
}
func (t *installerTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Monospace {
		if t.mono != nil {
			return t.mono
		}
		return t.Theme.Font(style)
	}
	if t.font != nil && !style.Symbol {
		if style.Bold && t.bold != nil {
			return t.bold
		}
		return t.font
	}
	return t.Theme.Font(style)
}

const darkModePreference = "appearance.dark"

func applyAppearance(a fyne.App) {
	variant := theme.VariantLight
	if a.Preferences().Bool(darkModePreference) {
		variant = theme.VariantDark
	}
	t := *a.Settings().Theme().(*installerTheme)
	t.variant = variant
	a.Settings().SetTheme(&t)
}

func (t *installerTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	p := paletteFor(t.variant)
	switch name {
	case theme.ColorNameBackground:
		return p.background
	case theme.ColorNameForeground:
		return p.onSurface
	case theme.ColorNameDisabled:
		return p.onSurfaceVariant
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return p.primary
	case theme.ColorNameForegroundOnPrimary:
		return p.onPrimary
	case theme.ColorNameButton:
		return p.surfaceContainer
	case theme.ColorNameDisabledButton:
		return p.surfaceContainer
	case theme.ColorNameInputBackground:
		return p.input
	case theme.ColorNameInputBorder:
		return p.outline
	case theme.ColorNameSeparator:
		return p.outlineVariant
	case theme.ColorNameSelection:
		return p.primaryContainer
	case theme.ColorNameFocus:
		return p.focus
	case theme.ColorNameHover:
		return p.hover
	case theme.ColorNamePressed:
		return p.focus
	case theme.ColorNameScrollBar:
		return p.scrollbar
	case theme.ColorNameShadow, theme.ColorNameScrollBarBackground:
		return color.Transparent
	case theme.ColorNameError:
		return p.error
	case theme.ColorNameSuccess:
		return p.success
	case theme.ColorNameWarning:
		return p.warning
	case theme.ColorNameForegroundOnError, theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return p.onStatus
	}
	return t.Theme.Color(name, t.variant)
}

func (t *installerTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameScrollBar:
		return 8
	case theme.SizeNameScrollBarSmall:
		return 4
	case theme.SizeNameScrollBarRadius:
		return 4
	case theme.SizeNameButtonRadius:
		return 10
	case theme.SizeNameCardRadius:
		return 12
	case theme.SizeNameDialogRadius:
		return 24
	case theme.SizeNamePadding:
		return 10
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameInputRadius:
		return 12
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameSelectionRadius:
		return 20
	case theme.SizeNameText:
		return 15
	}
	return t.Theme.Size(name)
}
