package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"
	"server-installer/internal/config"
)

func inset(o fyne.CanvasObject, n float32) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(n, n, n, n), o)
}
func surface(o fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.White)
	bg.CornerRadius = 14
	return container.NewStack(bg, inset(o, 16))
}
func section(title, description string, body fyne.CanvasObject) fyne.CanvasObject {
	sub := widget.NewLabel(description)
	sub.Wrapping = fyne.TextWrapWord
	return surface(container.NewVBox(widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), sub, body))
}
func heading(title, description string) fyne.CanvasObject {
	h := canvas.NewText(title, theme.Color(theme.ColorNameForeground))
	h.TextSize = 20
	h.TextStyle.Bold = true
	sub := widget.NewLabel(description)
	sub.Wrapping = fyne.TextWrapWord
	return container.NewVBox(h, sub)
}
func (u *application) shell(taskPage, executionPage, historyPage, settingsPage fyne.CanvasObject) fyne.CanvasObject {
	u.pages.Layout = &pageLayout{}
	home := u.templateHome()
	draft := &application{win: u.win, data: u.data, templateMode: true, owner: u, overrides: map[string]config.Auth{}}
	create := draft.taskPage()
	u.templateDraft = draft
	checkPage := u.checkPage()
	titles := []string{"安装模板", "自定义安装", "创建模板", "执行进度", "Check", "执行记录", "设置"}
	icons := []fyne.Resource{theme.HomeIcon(), theme.DocumentCreateIcon(), theme.ContentAddIcon(), theme.MediaPlayIcon(), theme.SearchIcon(), theme.HistoryIcon(), theme.SettingsIcon()}
	pages := []fyne.CanvasObject{home, taskPage, create, executionPage, checkPage, historyPage, settingsPage}
	buttons := make([]*widget.Button, len(titles))
	u.navigate = func(index int) {
		if index == 0 {
			u.refreshHome()
		}
		u.executionVisible = index == 3
		if index == 3 {
			u.refreshExecution()
		}
		u.checkVisible = index == 4
		if index == 4 {
			u.refreshCheckCommands()
			u.refreshCheck()
		}
		if index == 5 {
			u.refreshHistoryFilter()
		}
		u.pages.Objects = []fyne.CanvasObject{pages[index]}
		u.pages.Refresh()
		for i, b := range buttons {
			b.Importance = widget.LowImportance
			if i == index {
				b.Importance = widget.HighImportance
			}
			b.Refresh()
		}
	}
	brand := canvas.NewText("Server Installer", theme.Color(theme.ColorNamePrimary))
	brand.TextSize = 18
	brand.TextStyle.Bold = true
	nav := container.NewVBox(inset(container.NewVBox(brand, widget.NewLabel("Linux 批量安装")), 8))
	for i, title := range titles {
		index := i
		buttons[i] = widget.NewButtonWithIcon(title, icons[i], func() { u.navigate(index) })
		buttons[i].Alignment = widget.ButtonAlignLeading
		nav.Add(buttons[i])
	}
	rail := container.NewBorder(nil, inset(widget.NewLabel("本地运行\nSSH / SFTP"), 8), nil, nil, container.NewVScroll(nav))

	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(186, 0))
	u.navigate(0)
	return container.NewBorder(nil, nil, inset(surface(container.NewStack(width, rail)), 8), nil, inset(u.pages, 16))
}
