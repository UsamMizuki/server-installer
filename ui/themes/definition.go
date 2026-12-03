// Package themes defines compile-time themes without depending on business UI.
package themes

import (
	"fmt"
	"image/color"
	"io/fs"

	"fyne.io/fyne/v2"
)

type ID string
type Region string
type FontRole string
type TextureRole string

const (
	Menu         Region      = "menu"
	Config       Region      = "config"
	Terminal     Region      = "terminal"
	Execution    Region      = "execution"
	Scanner      Region      = "scanner"
	Journal      Region      = "journal"
	Body         FontRole    = "body"
	Bold         FontRole    = "bold"
	Monospace    FontRole    = "monospace"
	Title        FontRole    = "title"
	CornerTop    TextureRole = "corner-top"
	CornerBottom TextureRole = "corner-bottom"
)

const (
	PanelSurface               fyne.ThemeColorName = "installer.panel.surface"
	PanelBorder                fyne.ThemeColorName = "installer.panel.border"
	PanelShadow                fyne.ThemeColorName = "installer.panel.shadow"
	Activity                   fyne.ThemeColorName = "installer.activity"
	PlanProgressBackground     fyne.ThemeColorName = "installer.planProgress.background"
	PlanProgressFill           fyne.ThemeColorName = "installer.planProgress.fill"
	PlanProgressHighlight      fyne.ThemeColorName = "installer.planProgress.highlight"
	PlanProgressTrack          fyne.ThemeColorName = "installer.planProgress.track"
	SecondaryText              fyne.ThemeColorName = "installer.secondaryText"
	TerminalBackground         fyne.ThemeColorName = "installer.terminal.background"
	NavigationBackground       fyne.ThemeColorName = "installer.navigation.background"
	NavigationSelected         fyne.ThemeColorName = "installer.navigation.selected"
	NavigationForeground       fyne.ThemeColorName = "installer.navigation.foreground"
	NavigationActiveForeground fyne.ThemeColorName = "installer.navigation.activeForeground"
	NavigationBorder           fyne.ThemeColorName = "installer.navigation.border"
	NavigationActiveBorder     fyne.ThemeColorName = "installer.navigation.activeBorder"
	NavigationPrimary          fyne.ThemeColorName = "installer.navigation.primary"
	PreviewTitle               fyne.ThemeColorName = "installer.preview.title"
	NavigationRadius           fyne.ThemeSizeName  = "installer.navigation.radius"
)

// Source is lazy. Key must uniquely identify immutable contents across themes.
// Reusing a key shares the same fyne.Resource and Fyne's parsed font model.
type Source struct {
	Key  string
	Load func() (fyne.Resource, error)
}

func File(files fs.FS, path, key string) Source {
	return Source{Key: key, Load: func() (fyne.Resource, error) {
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, fmt.Errorf("resource %s: %w", path, err)
		}
		return fyne.NewStaticResource(key, data), nil
	}}
}

type Variant struct {
	Colors  map[fyne.ThemeColorName]color.Color
	Sizes   map[fyne.ThemeSizeName]float32
	Regions map[Region]map[fyne.ThemeColorName]color.Color
}

// Style describes reusable rendering capabilities, never a theme identity.
type Style struct {
	PanelFrame, ButtonOutline, LogHeader          bool
	ColorizeStatus, ColorizeLogs, CompactProgress bool
	SegmentedPlanProgress                         bool
	TitleSize                                     float32
}

type Definition struct {
	ID                ID
	Name, PreviewText string
	Description       string
	DarkOnly          bool
	Light, Dark       Variant
	Style             Style
	Fonts             map[FontRole]Source
	Icons             map[fyne.ThemeIconName]Source
	Textures          map[TextureRole]Source
}

// Prepared is immutable after preparation. Callers must not mutate its maps.
// It contains resource handles, not parsed font faces or GPU objects.
type Prepared struct {
	Definition Definition
	Fonts      map[FontRole]fyne.Resource
	Icons      map[fyne.ThemeIconName]fyne.Resource
	Textures   map[TextureRole]fyne.Resource
}
