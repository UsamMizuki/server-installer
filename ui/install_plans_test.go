package ui

import (
	"image/color"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"server-installer/internal/history"
	"server-installer/internal/task"
	"server-installer/internal/templates"
)

func TestCompactPlanCardsUseShortestColumn(t *testing.T) {
	grid := &templateGrid{compact: true}
	var cards []fyne.CanvasObject
	for _, height := range []float32{160, 80, 110, 55, 45} {
		card := canvas.NewRectangle(color.Transparent)
		card.SetMinSize(fyne.NewSize(100, height))
		cards = append(cards, card)
	}
	grid.Layout(cards, fyne.NewSize(1600, 600))
	stride := compactCardMaxWidth + templateCardGap
	if cards[3].Position() != fyne.NewPos(stride, 96) || cards[4].Position() != fyne.NewPos(2*stride, 126) {
		t.Fatalf("cards did not fill the shortest columns: %v, %v", cards[3].Position(), cards[4].Position())
	}
	if height := grid.MinSize(cards).Height; height != 171 {
		t.Fatalf("grid height = %v", height)
	}
}

func TestInstallPlanForm(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(newTheme())
	defer app.Quit()
	w := test.NewWindow(container.NewStack())
	defer w.Close()
	w.Resize(fyne.NewSize(960, 640))
	repo, err := history.Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	for _, name := range []string{"签名服务器", "部署服务器"} {
		if err := repo.SaveTemplate(0, templates.Template{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	u := &application{win: w, repo: repo}
	page, refresh := u.installPlansPage()
	w.SetContent(page)
	refresh()
	tabs := page.(*container.AppTabs)
	tabs.SelectIndex(1)

	var find func(fyne.CanvasObject, func(fyne.CanvasObject) bool) bool
	find = func(object fyne.CanvasObject, match func(fyne.CanvasObject) bool) bool {
		if object == nil || !object.Visible() {
			return false
		}
		if match(object) {
			return true
		}
		var children []fyne.CanvasObject
		switch obj := object.(type) {
		case *fyne.Container:
			children = obj.Objects
		case fyne.Widget:
			children = test.WidgetRenderer(obj).Objects()
		}
		for _, child := range children {
			if find(child, match) {
				return true
			}
		}
		return false
	}
	button := func(root fyne.CanvasObject, text string) *actionButton {
		t.Helper()
		var found *actionButton
		if !find(root, func(obj fyne.CanvasObject) bool {
			b, ok := obj.(*actionButton)
			if ok && b.Text == text {
				found = b
			}
			return found != nil
		}) {
			t.Fatalf("button %q not found", text)
		}
		return found
	}
	test.Tap(button(page, "新建计划"))
	popup := w.Canvas().Overlays().Top()
	var fields *widget.Form
	if !find(popup, func(obj fyne.CanvasObject) bool {
		fields, _ = obj.(*widget.Form)
		return fields != nil
	}) {
		t.Fatal("plan form not visible")
	}
	fields.Items[0].Widget.(*widget.Entry).SetText("首批安装")
	today := time.Now()
	var checkboxes []*widget.Check
	var counts []*widget.Entry
	var dates []*widget.Entry
	find(popup, func(obj fyne.CanvasObject) bool {
		switch item := obj.(type) {
		case *widget.Check:
			checkboxes = append(checkboxes, item)
		case *widget.Entry:
			if item.PlaceHolder == "目标台数" {
				counts = append(counts, item)
			}
			if item.PlaceHolder == "YYYY-MM-DD" {
				dates = append(dates, item)
			}
		}
		return false
	})
	if len(dates) != 2 {
		t.Fatalf("expected two date inputs, found %d", len(dates))
	}
	startPos := app.Driver().AbsolutePositionForObject(dates[0])
	endPos := app.Driver().AbsolutePositionForObject(dates[1])
	if startPos.Y != endPos.Y || startPos.X >= endPos.X {
		t.Fatalf("date inputs are not side by side: %v and %v", startPos, endPos)
	}
	for _, date := range dates {
		date.SetText(today.Format(time.DateOnly))
	}
	if len(checkboxes) != 2 || len(counts) != 2 {
		t.Fatalf("expected two template rows, found %d checks and %d counts", len(checkboxes), len(counts))
	}
	save := button(popup, "保存计划")
	test.Tap(save)
	if w.Canvas().Overlays().Top() != popup {
		t.Fatal("empty plan closed the form")
	}
	for _, check := range checkboxes {
		test.TapAt(check, fyne.NewPos(6, check.Size().Height/2))
	}
	for i, count := range counts {
		count.SetText([]string{"20", "5"}[i])
	}
	test.Tap(save)
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("valid plan did not close the form")
	}
	plans, err := repo.InstallPlans()
	if err != nil || len(plans) != 1 || len(plans[0].Targets) != 2 {
		t.Fatalf("read saved plan: %+v, err %v", plans, err)
	}
	if err := repo.Save(task.Record{ID: "test-template-run", TemplateID: plans[0].Targets[0].TemplateID, Start: today, End: today,
		Results: []task.Result{{Address: "127.0.0.1:22", State: task.Success, End: today}}}); err != nil {
		t.Fatal(err)
	}
	tabs.SelectIndex(0)
	for _, text := range []string{"首批安装", today.Format(time.DateOnly) + " 至 " + today.Format(time.DateOnly), "安装模板", "完成进度", "目标台数", "已安装", "剩余台数", "19", "5%", "0%"} {
		if !find(tabs.Selected().Content, func(obj fyne.CanvasObject) bool {
			item, ok := obj.(*widget.Label)
			return ok && item.Text == text
		}) {
			t.Fatalf("current plan is missing %q", text)
		}
	}
	planTitleCount := 0
	var titleY, statsY float32
	var progress []*thinProgress
	find(tabs.Selected().Content, func(obj fyne.CanvasObject) bool {
		if bar, ok := obj.(*thinProgress); ok {
			progress = append(progress, bar)
		}
		if label, ok := obj.(*widget.Label); ok {
			switch label.Text {
			case "首批安装":
				planTitleCount++
				titleY = app.Driver().AbsolutePositionForObject(label).Y
			case "目标台数":
				statsY = app.Driver().AbsolutePositionForObject(label).Y
			}
		}
		return false
	})
	if planTitleCount != 1 {
		t.Fatalf("plan name should appear once, found %d", planTitleCount)
	}
	if titleY >= statsY {
		t.Fatal("plan title should appear above the statistics")
	}
	if len(progress) != 2 || progress[0].value != 0.05 || progress[1].value != 0 {
		t.Fatalf("expected one of twenty completed for the first template and zero for the second")
	}
	renderer := test.WidgetRenderer(progress[0]).(*thinProgressRenderer)
	if renderer.segments.Visible() || !renderer.fill.Visible() {
		t.Fatal("default theme should use the rounded progress bar")
	}
	if err := (themeManager{app}).Select(cyberpunkThemeID); err != nil {
		t.Fatal(err)
	}
	renderer.Refresh()
	if !renderer.segments.Visible() || renderer.fill.Visible() {
		t.Fatal("Cyberpunk theme did not switch to the segmented progress bar")
	}
	frame := renderer.segments.Generator(120, 12)
	_, _, _, cornerAlpha := frame.At(0, 0).RGBA()
	if cornerAlpha != 0 || frame.At(3, 5) != rgb(0xFCEE0A) || frame.At(12, 5) != rgb(0x0B1015) || frame.At(40, 5) != rgb(0x25313B) {
		t.Fatal("Cyberpunk progress is missing the cut corner or requested colors")
	}
	progress[0].setFrame(0.6, 0.5)
	frame = renderer.segments.Generator(120, 12)
	if frame.At(36, 5) != rgb(0x42D9E8) {
		t.Fatal("Cyberpunk progress is missing the cyan scan highlight")
	}
	if err := (themeManager{app}).Select(defaultThemeID); err != nil {
		t.Fatal(err)
	}
	if find(tabs.Selected().Content, func(obj fyne.CanvasObject) bool {
		_, ok := obj.(*actionButton)
		return ok
	}) {
		t.Fatal("current plans page contains actions")
	}
	tabs.SelectIndex(1)
	if !find(tabs.Selected().Content, func(obj fyne.CanvasObject) bool {
		card, ok := obj.(*panelCard)
		return ok && card.Size().Width <= compactCardMaxWidth && card.Size().Height == card.MinSize().Height
	}) {
		t.Fatal("history plan card should keep its compact width and natural height")
	}
	for _, label := range []string{"首批安装", "签名服务器", "部署服务器", "20 台", "5 台"} {
		if !find(page, func(obj fyne.CanvasObject) bool {
			item, ok := obj.(*widget.Label)
			if ok && item.Text == label && (label == "签名服务器" || label == "部署服务器") && item.Truncation != fyne.TextTruncateEllipsis {
				t.Errorf("template name %q should stay on a single line", label)
			}
			return ok && item.Text == label
		}) {
			t.Errorf("missing plan detail %q", label)
		}
	}
	if find(page, func(obj fyne.CanvasObject) bool {
		b, ok := obj.(*actionButton)
		return ok && b.Text == "查看详情"
	}) {
		t.Fatal("plan card still has a separate details action")
	}
	findButton := func(root fyne.CanvasObject, text string) bool {
		return find(root, func(obj fyne.CanvasObject) bool {
			b, ok := obj.(*widget.Button)
			if ok && b.Text == text {
				test.Tap(b)
				return true
			}
			return false
		})
	}
	var search *widget.Entry
	if !find(page, func(obj fyne.CanvasObject) bool {
		search, _ = obj.(*widget.Entry)
		return search != nil && search.PlaceHolder == "搜索计划名称或模板名称"
	}) {
		t.Fatal("plan search is missing")
	}
	search.SetText("找不到的计划")
	if !find(page, func(obj fyne.CanvasObject) bool {
		label, ok := obj.(*widget.Label)
		return ok && label.Text == "没有匹配的安装计划"
	}) {
		t.Fatal("search did not hide unmatched plans")
	}
	search.SetText("签名服务器")
	test.Tap(button(page, "编辑"))
	popup = w.Canvas().Overlays().Top()
	if !find(popup, func(obj fyne.CanvasObject) bool {
		fields, _ = obj.(*widget.Form)
		return fields != nil
	}) {
		t.Fatal("edit form did not open")
	}
	name := fields.Items[0].Widget.(*widget.Entry)
	if name.Text != "首批安装" {
		t.Fatalf("edit form did not load saved values: %q", name.Text)
	}
	name.SetText("第二批安装")
	test.Tap(button(popup, "保存计划"))
	plans, err = repo.InstallPlans()
	if err != nil || len(plans) != 1 || plans[0].Name != "第二批安装" || len(plans[0].Targets) != 2 {
		t.Fatalf("edited plan was not saved: %+v, err %v", plans, err)
	}
	test.Tap(button(page, "删除"))
	if !findButton(w.Canvas().Overlays().Top(), "取消") {
		t.Fatal("delete confirmation did not open")
	}
	test.Tap(button(page, "删除"))
	if !findButton(w.Canvas().Overlays().Top(), "确认删除") {
		t.Fatal("delete confirmation did not open again")
	}
	plans, err = repo.InstallPlans()
	if err != nil || len(plans) != 0 {
		t.Fatalf("plan not deleted: %+v, err %v", plans, err)
	}
}
