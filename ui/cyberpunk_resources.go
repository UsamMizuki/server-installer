package ui

import (
	themeassets "server-installer/assets/themes"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func cyberResource(name string) fyne.Resource {
	data, err := themeassets.Resources.ReadFile("cyberpunk/" + name)
	if err != nil {
		panic(err)
	}
	return fyne.NewStaticResource("cyberpunk-"+name, data)
}

var cyberMonoFont = cyberResource("JetBrainsMono-Regular.ttf")
var cyberTitleFont = cyberResource("Rajdhani-SemiBold.ttf")
var cyberIcons = func() map[fyne.ThemeIconName]fyne.Resource {
	out := map[fyne.ThemeIconName]fyne.Resource{}
	for key, file := range map[fyne.ThemeIconName]string{
		theme.IconNameHome: "inventory", theme.IconNameDocumentCreate: "configuration", theme.IconNameDocument: "configuration",
		theme.IconNameContentAdd: "add", theme.IconNameMediaPlay: "execute", theme.IconNameSearch: "scanner",
		theme.IconNameHistory: "journal", theme.IconNameSettings: "settings", theme.IconNameCancel: "close",
		theme.IconNameConfirm: "confirm", theme.IconNameDelete: "delete", theme.IconNameViewRefresh: "retry",
		theme.IconNameContentCopy: "copy", theme.IconNameDownload: "download", theme.IconNameUpload: "upload",
		theme.IconNameFolderOpen: "folder",
	} {
		out[key] = theme.NewThemedResource(cyberResource(file + ".svg"))
	}
	return out
}()
