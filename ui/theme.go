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
	variant := t.variant
	if variant == theme.VariantDark {
		switch name {
		case theme.ColorNamePrimary, theme.ColorNameHyperlink:
			return color.NRGBA{R: 244, G: 151, B: 184, A: 255}
		case theme.ColorNameButton, theme.ColorNameInputBackground:
			return color.NRGBA{R: 53, G: 40, B: 49, A: 255}
		case theme.ColorNameSelection, theme.ColorNameFocus:
			return color.NRGBA{R: 105, G: 57, B: 78, A: 255}
		case theme.ColorNameScrollBarBackground:
			return color.Transparent
		case theme.ColorNameScrollBar:
			return color.NRGBA{R: 164, G: 116, B: 137, A: 180}
		case theme.ColorNameInputBorder:
			return color.NRGBA{R: 128, G: 87, B: 105, A: 255}
		case theme.ColorNameBackground:
			return color.NRGBA{R: 29, G: 24, B: 30, A: 255}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 242, G: 226, B: 234, A: 255}
		}
	}
	if variant == theme.VariantLight {
		switch name {
		case theme.ColorNamePrimary, theme.ColorNameHyperlink:
			return color.NRGBA{R: 184, G: 63, B: 105, A: 255}
		case theme.ColorNameButton, theme.ColorNameInputBackground:
			return color.NRGBA{R: 255, G: 237, B: 244, A: 255}
		case theme.ColorNameSelection, theme.ColorNameFocus:
			return color.NRGBA{R: 248, G: 187, B: 208, A: 255}
		case theme.ColorNameScrollBarBackground:
			return color.Transparent
		case theme.ColorNameScrollBar:
			return color.NRGBA{R: 164, G: 116, B: 137, A: 180}
		case theme.ColorNameInputBorder:
			return color.NRGBA{R: 229, G: 181, B: 199, A: 255}
		case theme.ColorNameBackground:
			return color.NRGBA{R: 255, G: 247, B: 250, A: 255}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 68, G: 43, B: 54, A: 255}
		}
	}
	return t.Theme.Color(name, variant)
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
	case theme.SizeNameCardRadius, theme.SizeNameDialogRadius:
		return 14
	case theme.SizeNamePadding:
		return 10
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameInputRadius:
		return 12
	case theme.SizeNameSelectionRadius:
		return 20
	case theme.SizeNameText:
		return 15
	}
	return t.Theme.Size(name)
}
