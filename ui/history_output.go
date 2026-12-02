package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (u *application) showHistoryOutput() {
	if u.selectedHistoryID == "" {
		return
	}
	id := u.selectedHistoryID
	results, err := u.repo.ResultsSummary(id)
	if err != nil {
		u.err(err)
		return
	}
	if len(results) == 0 {
		return
	}
	viewer := newTerminalView()
	pageInfo := widget.NewLabel("")
	pageInfo.Alignment = fyne.TextAlignCenter
	byteInfo := widget.NewLabel("")
	byteInfo.Alignment = fyne.TextAlignTrailing
	pageInfo.Truncation = fyne.TextTruncateEllipsis
	byteInfo.Truncation = fyne.TextTruncateEllipsis
	offset, total := 0, 0
	const pageSize = 32 * 1024
	names := make([]string, len(results))
	for i, r := range results {
		names[i] = r.Address
	}
	choice := widget.NewSelect(names, nil)
	previous, next := newActionButton("上一页", nil), newActionButton("下一页", nil)
	load := func() {
		text, size, err := u.repo.LogPage(id, choice.Selected, offset, pageSize)
		if err != nil {
			u.err(err)
			return
		}
		total = size
		viewer.SetText(text)
		pageInfo.SetText(fmt.Sprintf("第 %d / %d 页", offset/pageSize+1, max(1, (total+pageSize-1)/pageSize)))
		byteInfo.SetText(fmt.Sprintf("%d–%d / %d 字节", min(offset+1, total), min(offset+pageSize, total), total))
		setButtonEnabled(previous, offset > 0)
		setButtonEnabled(next, offset+pageSize < total)
	}
	choice.OnChanged = func(address string) {
		viewer.source = address
		offset = 0
		load()
	}
	previous.OnTapped = func() { offset = max(0, offset-pageSize); load() }
	next.OnTapped = func() {
		if offset+pageSize < total {
			offset += pageSize
			load()
		}
	}
	choice.SetSelectedIndex(0)
	copy := newActionButton("复制完整输出", func() {
		address := choice.Selected
		go func() {
			text, err := u.repo.Log(id, address)
			fyne.Do(func() {
				if err != nil {
					u.err(err)
					return
				}
				u.win.Clipboard().SetContent(text)
			})
		}()
	})
	// Reserve stable slots so changing digit counts never move the toolbar.
	pageSlot := container.New(layout.NewGridWrapLayout(fyne.NewSize(112, pageInfo.MinSize().Height)), pageInfo)
	byteSlot := container.New(layout.NewGridWrapLayout(fyne.NewSize(320, byteInfo.MinSize().Height)), byteInfo)
	// Select's native minimum follows its placeholder rather than the addresses.
	// Fit the longest full address, including port, with room for the arrow.
	choiceWidth := float32(220)
	for _, address := range names {
		width := fyne.MeasureText(address, choice.Theme().Size(theme.SizeNameText), fyne.TextStyle{}).Width
		choiceWidth = max(choiceWidth, width+64)
	}
	choiceSlot := container.New(layout.NewGridWrapLayout(fyne.NewSize(choiceWidth, max(36, choice.MinSize().Height))), choice)
	header := container.NewCenter(container.NewHBox(widget.NewLabel("目标服务器"), choiceSlot))
	pagination := container.NewHBox(previous, pageSlot, next)
	actions := container.NewHBox(byteSlot, copy)
	footer := container.NewBorder(nil, nil, pagination, actions)
	var d *widget.PopUp
	close := container.NewCenter(newActionButton("关闭", func() { d.Hide() }))
	content := container.NewBorder(header, container.NewVBox(footer, close), nil, nil, viewer.log)
	d = widget.NewModalPopUp(themedRegion(inset(content, 12), regionJournal), u.win.Canvas())
	d.Resize(fyne.NewSize(820, 560))
	d.Show()
}
