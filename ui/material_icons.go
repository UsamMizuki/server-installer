package ui

import (
	"server-installer/assets"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var materialIcons = func() map[fyne.ThemeIconName]fyne.Resource {
	names := map[fyne.ThemeIconName]string{
		theme.IconNameHome: "home", theme.IconNameDocumentCreate: "edit_document",
		theme.IconNameContentAdd: "add", theme.IconNameMediaPlay: "play_arrow",
		theme.IconNameSearch: "search", theme.IconNameHistory: "history",
		theme.IconNameSettings: "settings", theme.IconNameDelete: "delete",
		theme.IconNameViewRefresh: "refresh", theme.IconNameConfirm: "check",
		theme.IconNameCancel: "close", theme.IconNameFolderOpen: "folder_open",
		theme.IconNameUpload: "upload", theme.IconNameDownload: "download",
		theme.IconNameContentCopy: "content_copy", theme.IconNameNavigateBack: "arrow_back",
		theme.IconNameNavigateNext: "arrow_forward", theme.IconNameMediaPause: "pause",
		theme.IconNameMediaStop: "stop", theme.IconNameDocument: "edit_document",
	}
	icons := make(map[fyne.ThemeIconName]fyne.Resource, len(names))
	for name, file := range names {
		data, err := assets.MaterialSymbols.ReadFile("material-symbols/" + file + ".svg")
		if err != nil {
			panic(err)
		}
		icons[name] = theme.NewThemedResource(fyne.NewStaticResource("material-"+file+".svg", data))
	}
	return icons
}()

func (t *installerTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	if icon, ok := adaptiveIcons[name]; ok {
		return icon
	}
	return t.Theme.Icon(name)
}

// Existing buttons retain their Resource pointer. Resolve its content and cache
// key against the current theme so their glyph also switches without rebuilding.
type adaptiveIcon struct{ normal, cyber fyne.Resource }

func (r *adaptiveIcon) active() fyne.Resource {
	if cyberpunkActive() && r.cyber != nil {
		return r.cyber
	}
	return r.normal
}
func (r *adaptiveIcon) Name() string    { return r.active().Name() }
func (r *adaptiveIcon) Content() []byte { return r.active().Content() }

var adaptiveIcons = func() map[fyne.ThemeIconName]fyne.Resource {
	out := map[fyne.ThemeIconName]fyne.Resource{}
	for name, normal := range materialIcons {
		out[name] = theme.NewThemedResource(&adaptiveIcon{normal: normal, cyber: cyberIcons[name]})
	}
	return out
}()
