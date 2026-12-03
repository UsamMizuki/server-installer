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
	c := &panelCard{Card: widget.Card{Content: inset(o, 4)}}
	c.ExtendBaseWidget(c)
	return c
}
func section(title, description string, body fyne.CanvasObject) fyne.CanvasObject {
	sub := widget.NewLabel(description)
	sub.Wrapping = fyne.TextWrapWord
	sub.Importance = widget.LowImportance
	label := newRoleLabel(title, theme.ColorNamePrimary)
	label.TextStyle.Bold = true
	return surface(container.NewVBox(label, sub, body))
}
func heading(title, description string) fyne.CanvasObject {
	h := widget.NewRichText(&widget.TextSegment{Text: title, Style: widget.RichTextStyle{TextStyle: fyne.TextStyle{Bold: true}, SizeName: theme.SizeNameHeadingText}})
	sub := widget.NewLabel(description)
	sub.Wrapping = fyne.TextWrapWord
	sub.Importance = widget.LowImportance
	return container.NewVBox(h, sub)
}
func (u *application) shell(taskPage, executionPage, historyPage, settingsPage fyne.CanvasObject) fyne.CanvasObject {
	u.pages.Layout = &pageLayout{}
	home := u.templateHome()
	draft := &application{win: u.win, data: u.data, templateMode: true, owner: u, overrides: map[string]config.Auth{}}
	create := draft.taskPage()
	u.templateDraft = draft
	checkPage := u.checkPage()
	plansPage, refreshPlans := u.installPlansPage()
	const settingsIndex, plansIndex = 6, 7
	titles := []string{"安装模板", "自定义安装", "创建模板", "执行进度", "Check", "执行记录", "设置", "安装计划"}
	icons := []fyne.Resource{theme.HomeIcon(), theme.DocumentCreateIcon(), theme.ContentAddIcon(), theme.MediaPlayIcon(), theme.SearchIcon(), theme.HistoryIcon(), theme.SettingsIcon(), theme.ListIcon()}
	pages := []fyne.CanvasObject{home, taskPage, create, executionPage, checkPage, historyPage, settingsPage, plansPage}
	for i, role := range []visualRegion{regionMenu, regionConfig, regionTerminal, regionExecution, regionScanner, regionJournal, regionMenu, regionJournal} {
		pages[i] = themedRegion(pages[i], role)
	}
	buttons := make([]*actionButton, len(titles))
	navThemes := make([]*navigationTheme, len(titles))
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
		if index == settingsIndex && u.refreshStorageUsage != nil && u.settingsTabs.SelectedIndex() == 0 {
			u.refreshStorageUsage()
		}
		u.refreshInstallPlans = nil
		if index == plansIndex {
			u.refreshInstallPlans = refreshPlans
			refreshPlans()
		}
		u.pages.Objects = []fyne.CanvasObject{pages[index]}
		u.pages.Refresh()
		for i, b := range buttons {
			navThemes[i].selected = i == index
			b.Refresh()
		}
	}
	nav := container.NewVBox()
	var settingsEntry fyne.CanvasObject
	for _, i := range []int{0, plansIndex, 1, 2, 3, 4, 5, settingsIndex} {
		buttons[i] = newActionButtonWithIcon(titles[i], icons[i], func() { u.navigate(i) })
		buttons[i].Alignment = widget.ButtonAlignLeading
		navThemes[i] = &navigationTheme{}
		item := container.NewThemeOverride(buttons[i], navThemes[i])
		if i == settingsIndex {
			settingsEntry = item
		} else {
			nav.Add(item)
		}
	}
	rail := container.NewBorder(nil, settingsEntry, nil, nil, newVScroll(nav))

	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(176, 0))
	u.navigate(0)
	return container.NewBorder(nil, nil, inset(container.NewStack(width, rail), 16), nil, inset(u.pages, 16))
}
