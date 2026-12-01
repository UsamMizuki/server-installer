package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"image/color"
	"os"
	"path/filepath"
	"server-installer/ui/themes"
	"strings"
)

type installerTheme struct {
	fyne.Theme
	font     fyne.Resource
	bold     fyne.Resource
	mono     fyne.Resource
	variant  fyne.ThemeVariant
	prepared *themes.Prepared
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
	prepared, err := themeCatalog.Prepare(defaultThemeID)
	if err != nil {
		fyne.LogError("Loading default theme resources", err)
		definition, _ := themeCatalog.Lookup(defaultThemeID)
		prepared = &themes.Prepared{Definition: definition}
	}
	t.prepared = prepared
	return t
}
func (t *installerTheme) Font(style fyne.TextStyle) fyne.Resource {
	role := themes.Body
	if style.Monospace {
		role = themes.Monospace
	} else if style.Bold {
		role = themes.Bold
	}
	if !style.Symbol {
		if resource := t.prepared.Fonts[role]; resource != nil {
			return resource
		}
	}
	if style.Monospace && t.mono != nil {
		return t.mono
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
	if err := (themeManager{app: a}).Apply(); err != nil {
		fyne.LogError("Applying appearance", err)
	}
}
func (t *installerTheme) selectedVariant() themes.Variant {
	if t.variant == theme.VariantDark {
		return t.prepared.Definition.Dark
	}
	return t.prepared.Definition.Light
}
func (t *installerTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if c := t.selectedVariant().Colors[name]; c != nil {
		return c
	}
	return t.Theme.Color(name, t.variant)
}
func (t *installerTheme) Size(name fyne.ThemeSizeName) float32 {
	if size, ok := t.selectedVariant().Sizes[name]; ok {
		return size
	}
	return t.Theme.Size(name)
}
func (t *installerTheme) RegionColor(role themes.Region, name fyne.ThemeColorName) (color.Color, bool) {
	c, ok := t.selectedVariant().Regions[role][name]
	return c, ok
}
func (t *installerTheme) titleFont() fyne.Resource {
	if font := t.prepared.Fonts[themes.Title]; font != nil {
		return font
	}
	return t.Font(fyne.TextStyle{Bold: true})
}
