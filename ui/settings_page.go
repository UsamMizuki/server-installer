package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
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
	choice := newOutlinedSelect(names, nil)
	selectedName := func() string {
		if current := currentInstallerTheme(); current != nil {
			return current.prepared.Definition.Name
		}
		return ""
	}
	choice.SetSelected(selectedName())
	dark := widget.NewCheck("暗色模式", nil)
	dark.SetChecked(u.app.Preferences().Bool(darkModePreference))
	themeName := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	themeDescription := widget.NewLabel("")
	themeDescription.Wrapping = fyne.TextWrapWord
	modeInfo := widget.NewLabel("")
	modeInfo.Wrapping = fyne.TextWrapWord
	modeHint := widget.NewLabel("")
	modeHint.Wrapping = fyne.TextWrapWord
	modeHint.Importance = widget.LowImportance
	updateDarkControl := func() {
		current := currentInstallerTheme()
		if current == nil {
			return
		}
		definition := current.prepared.Definition
		themeName.SetText(definition.Name)
		description := definition.Description
		if description == "" {
			description = "使用下方预览查看当前主题的文字、按钮与状态样式。"
		}
		themeDescription.SetText(description)
		if definition.DarkOnly {
			dark.Disable()
			modeInfo.SetText("显示模式 · 固定暗色")
			modeHint.SetText("当前主题使用固定暗色；切回其他主题后恢复你的明暗偏好。")
		} else {
			dark.Enable()
			mode := "明亮"
			if u.app.Preferences().Bool(darkModePreference) {
				mode = "暗色"
			}
			modeInfo.SetText("显示模式 · " + mode + " · 支持明暗切换")
			modeHint.SetText("选择适合当前环境的明暗模式。")
		}
	}
	dark.OnChanged = func(enabled bool) {
		u.app.Preferences().SetBool(darkModePreference, enabled)
		applyAppearance(u.app)
		updateDarkControl()
	}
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
	preview := container.NewVBox(newThemeSampleTitle(),
		widget.NewLabel("正文与辅助信息"), container.NewHBox(newActionButton("普通操作", func() {}), primaryPreviewButton()),
		container.NewHBox(newStatusLabel("运行中"), newStatusLabel("成功"), newStatusLabel("失败")))
	wrapped := func(text string) *widget.Label {
		label := widget.NewLabel(text)
		label.Wrapping = fyne.TextWrapBreak
		return label
	}
	cards := container.New(&settingsGrid{},
		section("执行限制", "对下一次任务生效，最大支持 128 并发。", widget.NewForm(widget.NewFormItem("最大并发数", u.maxConcurrent))),
		section("主机信任", "首次连接记录密钥；密钥变更时拒绝连接。", wrapped("known_hosts："+u.hosts.Path)),
		section("本地数据", "模板密码与私钥口令随模板保存在本地。", wrapped("历史与程序日志目录："+u.data)),
		u.storageUsageCard(),
	)
	general := newVScroll(container.NewVBox(heading("常规设置", "管理任务限制、主机信任和本地数据。"), cards))
	choiceField := container.New(layout.NewCustomPaddedLayout(0, 0, 8, 0), choice)
	controls := container.NewVBox(
		newRoleLabel("显示设置", theme.ColorNamePrimary),
		widget.NewLabel("界面主题"), choiceField, dark, modeHint,
	)
	information := container.NewVBox(
		newRoleLabel("当前主题", theme.ColorNamePrimary),
		themeName, themeDescription, modeInfo, widget.NewSeparator(), preview,
	)
	appearance := newVScroll(container.NewVBox(
		heading("外观设置", "即时切换并保存；不会中断正在执行的任务。"),
		container.New(&appearanceColumns{}, controls, information),
	))
	u.settingsTabs = container.NewAppTabs(container.NewTabItem("常规设置", general), container.NewTabItem("外观设置", appearance), container.NewTabItem("Check 命令", themedRegion(u.checkSettings(), regionScanner)))
	u.settingsTabs.OnSelected = func(tab *container.TabItem) {
		if tab.Content == general {
			u.refreshStorageUsage()
		}
	}
	return u.settingsTabs
}

func (u *application) storageUsageCard() fyne.CanvasObject {
	database := widget.NewLabel("—")
	logs := widget.NewLabel("—")
	row := func(name string, value *widget.Label) fyne.CanvasObject {
		return container.NewBorder(nil, nil, nil, value, widget.NewLabel(name))
	}
	u.refreshStorageUsage = func() {
		if u.repo == nil {
			return
		}
		usage, err := u.repo.StorageUsage()
		if err != nil {
			database.SetText("读取失败")
			logs.SetText("读取失败")
			return
		}
		database.SetText(storageSize(usage.DatabaseBytes))
		logs.SetText(storageSize(usage.ExecutionLogBytes))
	}
	metrics := container.NewVBox(row("数据库总占用", database), row("执行日志占用", logs))
	return section("存储占用", "数据库总量含执行日志和 SQLite 辅助文件。", metrics)
}

func storageSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	size, unit := float64(bytes)/1024, 0
	for size >= 1024 && unit < len(units)-1 {
		size /= 1024
		unit++
	}
	return fmt.Sprintf("%.2f %s", size, units[unit])
}

// Keep display controls compact and give theme information the remaining space.
// Stack the columns on narrow windows without increasing the window minimum.
type appearanceColumns struct{ stacked bool }

func (l *appearanceColumns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := max(objects[0].MinSize().Height, objects[1].MinSize().Height)
	if l.stacked {
		height = objects[0].MinSize().Height + objects[1].MinSize().Height + 32
	}
	return fyne.NewSize(280, height)
}

func (l *appearanceColumns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	l.stacked = size.Width < 620
	if l.stacked {
		y := float32(0)
		for _, object := range objects {
			object.Resize(fyne.NewSize(size.Width, object.MinSize().Height))
			object.Move(fyne.NewPos(0, y))
			y += object.MinSize().Height + 32
		}
		return
	}
	const leftWidth, gap = float32(248), float32(64)
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(leftWidth, objects[0].MinSize().Height))
	objects[1].Move(fyne.NewPos(leftWidth+gap, 0))
	objects[1].Resize(fyne.NewSize(size.Width-leftWidth-gap, objects[1].MinSize().Height))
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
