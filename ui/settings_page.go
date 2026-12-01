package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (u *application) settingsPage() fyne.CanvasObject {
	manager := themeManager{app: u.app}
	definitions := themeCatalog.List()
	names := make([]string, len(definitions))
	byName := make(map[string]themeID, len(definitions))
	for i, definition := range definitions {
		names[i] = definition.Name
		byName[definition.Name] = definition.ID
	}
	choice := widget.NewSelect(names, nil)
	selectedName := func() string {
		if current := currentInstallerTheme(); current != nil {
			return current.prepared.Definition.Name
		}
		return ""
	}
	choice.SetSelected(selectedName())
	dark := widget.NewCheck("暗色模式", nil)
	dark.SetChecked(u.app.Preferences().Bool(darkModePreference))
	updateDarkControl := func() {
		if current := currentInstallerTheme(); current != nil && current.prepared.Definition.DarkOnly {
			dark.Disable()
		} else {
			dark.Enable()
		}
	}
	dark.OnChanged = func(enabled bool) { u.app.Preferences().SetBool(darkModePreference, enabled); applyAppearance(u.app) }
	updating := false
	choice.OnChanged = func(value string) {
		if updating {
			return
		}
		if err := manager.Select(byName[value]); err != nil {
			updating = true
			choice.SetSelected(selectedName())
			updating = false
			u.err(err)
		}
		updateDarkControl()
	}
	updateDarkControl()
	preview := surface(container.NewVBox(newThemeSampleTitle(),
		widget.NewLabel("正文与辅助信息"), container.NewHBox(newActionButton("普通操作", func() {}), primaryPreviewButton()),
		container.NewHBox(newStatusLabel("运行中"), newStatusLabel("成功"), newStatusLabel("失败"))))
	wrapped := func(text string) *widget.Label {
		label := widget.NewLabel(text)
		label.Wrapping = fyne.TextWrapBreak
		return label
	}
	cards := container.New(&settingsGrid{},
		section("执行限制", "对下一次任务生效，最大支持 128 并发。", widget.NewForm(widget.NewFormItem("最大并发数", u.maxConcurrent))),
		section("主机信任", "首次连接记录密钥；密钥变更时拒绝连接。", wrapped("known_hosts："+u.hosts.Path)),
		section("本地数据", "模板密码与私钥口令随模板保存在本地。", wrapped("历史与程序日志目录："+u.data)),
	)
	general := newVScroll(container.NewVBox(heading("常规设置", "管理任务限制、主机信任和本地数据。"), cards))
	appearance := newVScroll(container.NewVBox(heading("外观设置", "即时切换并保存；不会中断正在执行的任务。"), container.New(&settingsGrid{}, section("主题与显示", "选择主题、明暗模式并预览显示效果。", container.NewVBox(widget.NewForm(widget.NewFormItem("界面主题", choice)), dark, preview)))))
	u.settingsTabs = container.NewAppTabs(container.NewTabItem("常规设置", general), container.NewTabItem("外观设置", appearance), container.NewTabItem("Check 命令", themedRegion(u.checkSettings(), regionScanner)))
	return u.settingsTabs
}

func primaryPreviewButton() *actionButton {
	b := newActionButton("主要操作", func() {})
	b.Importance = widget.HighImportance
	return b
}

// Keep cards compact, using two columns only when each has enough room.
type settingsGrid struct{ columns int }

func (g *settingsGrid) MinSize(objects []fyne.CanvasObject) fyne.Size {
	columns := g.columns
	if columns < 1 {
		columns = 1
	}
	height := float32(0)
	for row := 0; row < len(objects); row += columns {
		rowHeight := float32(0)
		for col := 0; col < columns && row+col < len(objects); col++ {
			rowHeight = fyne.Max(rowHeight, objects[row+col].MinSize().Height)
		}
		if row > 0 {
			height += theme.Padding()
		}
		height += rowHeight
	}
	return fyne.NewSize(280, height)
}

func (g *settingsGrid) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	gap := theme.Padding()
	columns := 1
	if size.Width >= 620 {
		columns = 2
	}
	g.columns = columns
	width := (size.Width - float32(columns-1)*gap) / float32(columns)
	y := float32(0)
	for row := 0; row < len(objects); row += columns {
		height := float32(0)
		for col := 0; col < columns && row+col < len(objects); col++ {
			obj := objects[row+col]
			obj.Resize(fyne.NewSize(width, obj.MinSize().Height))
			height = fyne.Max(height, obj.MinSize().Height)
		}
		for col := 0; col < columns && row+col < len(objects); col++ {
			obj := objects[row+col]
			obj.Move(fyne.NewPos(float32(col)*(width+gap), y))
			obj.Resize(fyne.NewSize(width, height))
		}
		y += height + gap
	}
}
