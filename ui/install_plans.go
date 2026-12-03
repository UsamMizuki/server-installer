package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"server-installer/internal/history"
	"server-installer/internal/templates"
)

func (u *application) installPlansPage() (fyne.CanvasObject, func()) {
	current := container.NewVBox()
	currentTab := container.NewTabItem("当前安装计划", newVScroll(current))
	management, refreshManagement := u.installPlanManagement()
	historyTab := container.NewTabItem("历史安装计划", management)
	tabs := container.NewAppTabs(currentTab, historyTab)
	var animation *fyne.Animation
	refresh := func() {
		if animation != nil {
			animation.Stop()
			animation = nil
		}
		if tabs.Selected() == currentTab {
			animation = u.refreshCurrentInstallPlans(current)
		} else {
			refreshManagement()
		}
	}
	tabs.OnSelected = func(*container.TabItem) { refresh() }
	return tabs, refresh
}

func (u *application) refreshCurrentInstallPlans(list *fyne.Container) *fyne.Animation {
	plans, err := u.repo.InstallPlans()
	if err != nil {
		u.err(err)
		return nil
	}
	today := time.Now().Format(time.DateOnly)
	table := container.NewVBox()
	type progressTarget struct {
		bar      *thinProgress
		percent  *widget.Label
		fraction float64
	}
	var progress []progressTarget
	for _, plan := range plans {
		if planPeriod(plan, today) != currentPlan {
			continue
		}
		counts, err := u.repo.InstalledCounts(plan, time.Local)
		if err != nil {
			u.err(err)
			return nil
		}
		title := widget.NewLabelWithStyle(plan.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		title.Wrapping = fyne.TextWrapWord
		dates := widget.NewLabel(plan.StartDate + " 至 " + plan.EndDate)
		dates.Importance = widget.LowImportance
		if len(table.Objects) > 0 {
			table.Add(widget.NewSeparator())
		}
		table.Add(container.NewBorder(nil, nil, nil, dates, title))
		progressHeader := widget.NewLabelWithStyle("完成进度", fyne.TextAlignCenter, fyne.TextStyle{})
		table.Add(installProgressRow("安装模板", progressHeader, "目标台数", "已安装", "剩余台数"))
		for _, target := range plan.Targets {
			installed := counts[target.TemplateID]
			remaining := max(0, target.Count-installed)
			bar := newThinProgress(colorPanelBorder, colorActivity)
			bar.plan = true
			percent := widget.NewLabelWithStyle("100%", fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
			percentSize := percent.MinSize()
			percent.SetText("0%")
			indicator := container.NewBorder(nil, nil, nil, container.NewGridWrap(percentSize, percent), bar)
			fraction := float64(min(installed, target.Count)) / float64(target.Count)
			progress = append(progress, progressTarget{bar, percent, fraction})
			table.Add(installProgressRow(installTargetName(target), indicator,
				fmt.Sprint(target.Count), fmt.Sprint(installed), fmt.Sprint(remaining)))
		}
	}
	list.RemoveAll()
	if len(table.Objects) == 0 {
		list.Add(surface(widget.NewLabel("今天没有生效的安装计划")))
		return nil
	}
	list.Add(surface(inset(table, 8)))
	animation := fyne.NewAnimation(850*time.Millisecond, func(frame float32) {
		for _, target := range progress {
			value := target.fraction * float64(frame)
			target.bar.setFrame(value, frame)
			number := int(math.Round(value * 100))
			if value < 1 {
				number = min(99, number)
			}
			text := fmt.Sprintf("%d%%", number)
			if target.percent.Text != text {
				target.percent.SetText(text)
			}
		}
	})
	animation.Curve = fyne.AnimationEaseOut
	animation.Start()
	return animation
}

func installProgressRow(name string, progress fyne.CanvasObject, target, installed, remaining string) fyne.CanvasObject {
	label := widget.NewLabel(name)
	label.Wrapping = fyne.TextWrapWord
	goal := widget.NewLabelWithStyle(target, fyne.TextAlignCenter, fyne.TextStyle{})
	done := widget.NewLabelWithStyle(installed, fyne.TextAlignCenter, fyne.TextStyle{})
	left := widget.NewLabelWithStyle(remaining, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	return container.NewGridWithColumns(2, container.NewGridWithColumns(2, label, progress),
		container.NewGridWithColumns(3, goal, done, left))
}

type installPlanPeriod int

const (
	currentPlan installPlanPeriod = iota
	pastPlan
	futurePlan
)

func planPeriod(plan history.InstallPlan, today string) installPlanPeriod {
	if today < plan.StartDate {
		return futurePlan
	}
	if today > plan.EndDate {
		return pastPlan
	}
	return currentPlan
}

func (u *application) installPlanManagement() (fyne.CanvasObject, func()) {
	list := container.NewVBox()
	scroll := newVScroll(list)
	search := entry("")
	search.SetPlaceHolder("搜索计划名称或模板名称")
	var plans []history.InstallPlan
	var refreshPlans func()
	render := func(query string) {
		query = strings.ToLower(strings.TrimSpace(query))
		list.RemoveAll()
		today := time.Now().Format(time.DateOnly)
		groups := [3][]fyne.CanvasObject{}
		for _, plan := range plans {
			if !matchesInstallPlan(plan, query) {
				continue
			}
			edit := newActionButton("编辑", func() { u.installPlanForm(plan, refreshPlans) })
			remove := newActionButton("删除", func() {
				newDeleteDialog(u.win, "删除安装计划", "删除「"+plan.Name+"」及其目标台数？", func() {
					if err := u.repo.DeleteInstallPlan(plan.ID); err != nil {
						u.err(err)
						return
					}
					refreshPlans()
				}).Show()
			})
			remove.Importance = widget.DangerImportance
			title := widget.NewLabelWithStyle(plan.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			title.Truncation = fyne.TextTruncateEllipsis
			dates := widget.NewRichText(&widget.TextSegment{
				Text:  plan.StartDate + " 至 " + plan.EndDate,
				Style: widget.RichTextStyle{SizeName: theme.SizeNameCaptionText, ColorName: theme.ColorNameDisabled, Inline: true},
			})
			titleBlock := container.New(layout.NewCustomPaddedVBoxLayout(0), title, dates)
			cardHeader := container.NewBorder(nil, nil, nil, container.NewCenter(container.NewHBox(edit, remove)), titleBlock)
			period := planPeriod(plan, today)
			card := surface(container.New(layout.NewCustomPaddedVBoxLayout(2), cardHeader, widget.NewSeparator(), installPlanTargets(plan)))
			groups[period] = append(groups[period], card)
		}
		for period, title := range []string{"本期安装计划", "历史安装计划", "未开始的安装计划"} {
			cards := groups[period]
			if len(cards) == 0 {
				continue
			}
			list.Add(widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
			list.Add(container.New(&templateGrid{compact: true}, cards...))
		}
		if len(list.Objects) == 0 {
			message := "暂无安装计划"
			if query != "" {
				message = "没有匹配的安装计划"
			}
			list.Add(surface(widget.NewLabel(message)))
		}
		scroll.ScrollToTop()
	}
	refreshPlans = func() {
		fresh, err := u.repo.InstallPlans()
		if err != nil {
			u.err(err)
			return
		}
		plans = fresh
		render(search.Text)
	}
	search.OnChanged = render
	create := newActionButtonWithIcon("新建计划", theme.ContentAddIcon(), func() { u.installPlanForm(history.InstallPlan{}, refreshPlans) })
	create.Importance = widget.HighImportance
	header := container.NewBorder(nil, nil, nil, create, search)
	return container.NewBorder(header, nil, nil, nil, scroll), refreshPlans
}

func matchesInstallPlan(plan history.InstallPlan, query string) bool {
	if strings.Contains(strings.ToLower(plan.Name), query) {
		return true
	}
	for _, target := range plan.Targets {
		if strings.Contains(strings.ToLower(target.TemplateName), query) {
			return true
		}
	}
	return false
}

func installPlanTargets(plan history.InstallPlan) fyne.CanvasObject {
	targets := container.New(layout.NewCustomPaddedVBoxLayout(0))
	for _, target := range plan.Targets {
		name := widget.NewLabel(installTargetName(target))
		name.Truncation = fyne.TextTruncateEllipsis
		count := widget.NewLabel(fmt.Sprintf("%d 台", target.Count))
		targets.Add(container.NewBorder(nil, nil, nil, count, name))
	}
	return targets
}

func installTargetName(target history.InstallTarget) string {
	if target.Archived {
		return target.TemplateName + "（已删除）"
	}
	return target.TemplateName
}

func (u *application) installPlanForm(plan history.InstallPlan, refresh func()) {
	all, err := u.repo.Templates()
	if err != nil {
		u.err(err)
		return
	}
	if len(all) == 0 && plan.ID == 0 {
		dialog.ShowInformation("新建计划", "请先创建至少一个安装模板。", u.win)
		return
	}
	title := "编辑安装计划"
	savePlan := u.repo.UpdateInstallPlan
	if plan.ID == 0 {
		title = "新建安装计划"
		savePlan = u.repo.CreateInstallPlan
		today := time.Now().Format(time.DateOnly)
		plan.StartDate, plan.EndDate = today, today
	}
	name := entry(plan.Name)
	start, end := entry(plan.StartDate), entry(plan.EndDate)
	start.SetPlaceHolder("YYYY-MM-DD")
	end.SetPlaceHolder("YYYY-MM-DD")
	nameField := widget.NewForm(widget.NewFormItem("计划名称", name))
	dates := container.NewGridWithColumns(2,
		container.NewBorder(nil, nil, widget.NewLabel("开始日期"), nil, start),
		container.NewBorder(nil, nil, widget.NewLabel("结束日期"), nil, end))

	type targetField struct {
		id    int64
		check *widget.Check
		count *widget.Entry
	}
	var targetFields []targetField
	rows := container.NewVBox()
	selected := make(map[int64]int64, len(plan.Targets))
	active := make(map[int64]bool, len(all))
	for _, t := range all {
		active[t.ID] = true
	}
	for _, target := range plan.Targets {
		selected[target.TemplateID] = target.Count
		if !active[target.TemplateID] {
			target.Archived = true
			all = append(all, templates.Template{ID: target.TemplateID, Name: installTargetName(target)})
		}
	}
	for _, t := range all {
		count := entry("")
		count.SetPlaceHolder("目标台数")
		count.Disable()
		check := widget.NewCheck(t.Name, func(selected bool) {
			if selected {
				count.Enable()
			} else {
				count.Disable()
			}
		})
		if value, ok := selected[t.ID]; ok {
			count.SetText(strconv.FormatInt(value, 10))
			check.SetChecked(true)
		}
		targetFields = append(targetFields, targetField{id: t.ID, check: check, count: count})
		rows.Add(container.NewBorder(nil, nil, nil, container.NewGridWrap(fyne.NewSize(100, count.MinSize().Height), count), check))
	}
	feedback := newRoleLabel("", theme.ColorNameError)
	feedback.Wrapping = fyne.TextWrapWord
	header := container.NewVBox(nameField, dates, widget.NewSeparator(), widget.NewLabel("选择安装模板并填写目标台数"))
	content := container.NewBorder(header, feedback, nil, nil, newVScroll(rows))
	form := dialog.NewCustomWithoutButtons(title, content, u.win)
	save := newActionButton("保存计划", func() {
		updated := history.InstallPlan{
			ID:   plan.ID,
			Name: name.Text, StartDate: strings.TrimSpace(start.Text), EndDate: strings.TrimSpace(end.Text),
		}
		for _, field := range targetFields {
			if !field.check.Checked {
				continue
			}
			count, err := strconv.ParseInt(strings.TrimSpace(field.count.Text), 10, 64)
			if err != nil || count <= 0 {
				feedback.SetText(fmt.Sprintf("请为「%s」填写正整数台数", field.check.Text))
				content.Refresh()
				return
			}
			updated.Targets = append(updated.Targets, history.InstallTarget{TemplateID: field.id, Count: count})
		}
		if err := savePlan(updated); err != nil {
			feedback.SetText(err.Error())
			content.Refresh()
			return
		}
		form.Hide()
		refresh()
	})
	save.Importance = widget.HighImportance
	form.SetButtons([]fyne.CanvasObject{newActionButton("取消", form.Hide), save})
	form.Resize(fyne.NewSize(installDialogWidth, installDialogHeight))
	form.Show()
}
