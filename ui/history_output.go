package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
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
	detail := widget.NewLabel("")
	detail.Wrapping = fyne.TextWrapWord
	pageInfo := widget.NewLabel("")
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
		pageInfo.SetText(fmt.Sprintf("%d–%d / %d 字节", min(offset+1, total), min(offset+pageSize, total), total))
		setButtonEnabled(previous, offset > 0)
		setButtonEnabled(next, offset+pageSize < total)
	}
	choice.OnChanged = func(address string) {
		viewer.source = address
		offset = 0
		for _, r := range results {
			if r.Address == address {
				detail.SetText(fmt.Sprintf("%s · 退出码 %d · %.2f 秒\n%s", r.State, r.ExitCode, r.End.Sub(r.Start).Seconds(), r.Error))
				break
			}
		}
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
	d := dialog.NewCustom("执行记录 · 分页查看完整脚本输出", "关闭", themedRegion(container.NewBorder(container.NewVBox(choice, detail), container.NewHBox(previous, next, pageInfo, copy), nil, nil, viewer.log), regionJournal), u.win)
	d.Resize(fyne.NewSize(820, 560))
	d.Show()
}
