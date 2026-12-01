package painter_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type resourceTheme struct {
	fyne.Theme
	font fyne.Resource
}

func (t resourceTheme) Font(fyne.TextStyle) fyne.Resource { return t.font }

func TestFontCacheReusesResourceAcrossThemeScopes(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	painter.ClearFontCache()
	th := resourceTheme{Theme: theme.DefaultTheme(), font: theme.DefaultTextFont()}
	one, two := widget.NewLabel("one"), widget.NewLabel("two")
	firstScope := container.NewThemeOverride(one, th)
	secondScope := container.NewThemeOverride(two, th)
	style := fyne.TextStyle{}
	first := painter.CachedFontFace(style, nil, one)
	if painter.CachedFontFace(style, nil, two) != first {
		t.Fatal("identical font resources were parsed separately for different scopes")
	}
	for i := 0; i < 10; i++ {
		firstScope.Refresh()
		secondScope.Refresh()
		if painter.CachedFontFace(style, nil, one) != first || painter.CachedFontFace(style, nil, two) != first {
			t.Fatal("refreshing a theme scope replaced the shared font cache entry")
		}
	}
}

func TestFontCacheSeparatesFontsAndStyles(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	painter.ClearFontCache()
	one, two := widget.NewLabel("regular"), widget.NewLabel("alternate")
	container.NewThemeOverride(one, resourceTheme{Theme: theme.DefaultTheme(), font: theme.DefaultTextFont()})
	container.NewThemeOverride(two, resourceTheme{Theme: theme.DefaultTheme(), font: theme.DefaultTextBoldFont()})
	first := painter.CachedFontFace(fyne.TextStyle{}, nil, one)
	if painter.CachedFontFace(fyne.TextStyle{}, nil, two) == first {
		t.Fatal("different font resources shared a cache entry")
	}
	if painter.CachedFontFace(fyne.TextStyle{Bold: true}, nil, one) == first {
		t.Fatal("different text styles shared a cache entry")
	}
	a.Settings().SetTheme(resourceTheme{Theme: theme.DefaultTheme(), font: theme.DefaultTextFont()})
	before := painter.CachedFontFace(fyne.TextStyle{}, nil, nil)
	a.Settings().SetTheme(resourceTheme{Theme: theme.DefaultTheme(), font: theme.DefaultTextBoldFont()})
	if painter.CachedFontFace(fyne.TextStyle{}, nil, nil) == before {
		t.Fatal("changing the application font reused the previous font entry")
	}
}
