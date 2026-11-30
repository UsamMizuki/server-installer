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
	if icon, ok := materialIcons[name]; ok {
		return icon
	}
	return t.Theme.Icon(name)
}
