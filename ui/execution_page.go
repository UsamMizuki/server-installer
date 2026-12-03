package ui

import (
	"fmt"
	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/container"

	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"os"
	"reflect"
	"server-installer/internal/config"
	"server-installer/internal/task"
	"server-installer/internal/terminal"
)

func (u *application) initExecution() {
	u.logHint = widget.NewLabel("实时显示最近200行，完整输出保存在执行记录")
	u.logHint.Wrapping = fyne.TextWrapWord
	u.summary = widget.NewLabel("尚未开始任务")
	u.summary.Truncation = fyne.TextTruncateEllipsis
	u.detail = widget.NewLabel("")
	u.detail.Wrapping = fyne.TextWrapWord
	u.overallMini = newThinProgress(theme.ColorNameInputBackground, theme.ColorNamePrimary)
	u.uploadEmpty = widget.NewLabel("无附件")
	u.uploadList = newSpacedList(func() int { return len(u.uploadRows) }, func() fyne.CanvasObject {
		label := widget.NewLabel("")
		label.Truncation = fyne.TextTruncateEllipsis
		return container.NewVBox(label, newUploadProgress())
	}, func(i widget.ListItemID, o fyne.CanvasObject) {
		f := u.uploadRows[i]
		box := o.(*fyne.Container)
		box.Objects[0].(*widget.Label).SetText(f.Name)
		bar := box.Objects[1].(*uploadProgress)
		value := float64(0)
		if f.Total > 0 {
			value = float64(f.Done) / float64(f.Total)
		} else if f.Complete {
			value = 1
		}
		bar.TextFormatter = func() string {
			return fmt.Sprintf("%.2f/%.2f MB · %.0f%%", float64(f.Done)/1_000_000, float64(f.Total)/1_000_000, value*100)
		}
		bar.SetValue(value)
	})
	u.logs = newSpacedList(func() int { return len(u.logRows) }, func() fyne.CanvasObject { return newTerminalRow() }, func(i widget.ListItemID, o fyne.CanvasObject) { o.(*terminalRow).SetText(u.logRows[i]) })
	u.followLog = widget.NewCheck("跟随最新输出", func(follow bool) {
		if follow {
			u.logVersion = -1
			u.refreshSelected()
		}
	})
	u.followLog.SetChecked(true)
	u.servers = newSpacedList(func() int { return len(u.rows) }, func() fyne.CanvasObject {
		address := widget.NewLabel("服务器")
		address.Truncation = fyne.TextTruncateEllipsis
		state := newStatusLabel("状态")
		state.Truncation = fyne.TextTruncateEllipsis
		return container.NewVBox(address, state)
	}, func(i widget.ListItemID, o fyne.CanvasObject) {
		r := u.rows[i]
		box := o.(*fyne.Container)
		box.Objects[0].(*widget.Label).SetText(r.Address)
		status := string(r.State)
		if r.Terminal() {
			status += fmt.Sprintf(" · 退出码 %d", r.ExitCode)
		}
		state := box.Objects[1].(*statusLabel)
		state.state = string(r.State)
		state.SetText(status)
	})
	u.servers.OnSelected = func(id widget.ListItemID) {
		u.selected = id
		u.refreshSelected()
		if u.logView != nil {
			u.logView.Refresh()
		}
	}
}
func (u *application) executionPage() fyne.CanvasObject {
	copyLog := newActionButton("复制完整输出", func() {
		if u.selected < 0 || u.selected >= len(u.rows) {
			return
		}
		r := u.rows[u.selected]
		id := u.latestRecordID
		go func() {
			var text string
			var err error
			if r.LogPath != "" {
				var data []byte
				data, err = os.ReadFile(r.LogPath)
				text = string(data)
			}
			if (r.LogPath == "" || os.IsNotExist(err)) && id != "" {
				text, err = u.repo.Log(id, r.Address)
			}
			if os.IsNotExist(err) {
				err = nil
			}
			fyne.Do(func() {
				if err != nil {
					u.err(err)
					return
				}
				u.win.Clipboard().SetContent(text)
			})
		}()
	})
	outputHeader := container.NewVBox(container.NewBorder(nil, nil, widget.NewLabelWithStyle("脚本输出", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewHBox(u.followLog, copyLog), nil), u.detail, u.logHint)
	attachments := container.NewBorder(widget.NewLabelWithStyle("附件上传进度", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), u.uploadEmpty, nil, nil, u.uploadList)
	left := newVSplit(container.NewBorder(widget.NewLabelWithStyle("服务器", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), nil, nil, nil, u.servers), attachments)
	left.Offset = 0.6
	u.logView = newTerminalLog(u.logs, func() string {
		if u.selected >= 0 && u.selected < len(u.rows) {
			return u.rows[u.selected].Address
		}
		return ""
	}, func() string { return u.logText })
	split := newHSplit(surface(left), surface(container.NewBorder(outputHeader, nil, nil, nil, u.logView)))
	split.Offset = 0.25
	u.cancelAllButton = newActionButton("取消任务", u.manager.Cancel)
	u.cancelHostButton = newActionButton("取消此服务器", func() {
		if u.selected >= 0 && u.selected < len(u.rows) {
			u.manager.CancelTarget(u.rows[u.selected].Address)
		}
	})
	u.retryButton = newActionButton("重试此服务器", func() {
		if u.active || u.selected < 0 || u.selected >= len(u.rows) {
			return
		}
		r := u.rows[u.selected]
		if r.State != task.Failed && r.State != task.Canceled {
			return
		}
		j := u.last
		for _, t := range j.Targets {
			if t.Address == r.Address {
				j.Targets = []config.Target{t}
				j.Name += " · 重试"
				u.launch(j)
				return
			}
		}
	})
	u.retryButton.Importance = widget.HighImportance
	u.cancelAllButton.Disable()
	u.cancelHostButton.Disable()
	u.retryButton.Disable()
	actions := container.NewHBox(u.retryButton, u.cancelHostButton, u.cancelAllButton)
	status := container.NewBorder(nil, nil, widget.NewLabelWithStyle("执行进度", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewHBox(u.overallMini, actions), u.summary)
	return container.NewBorder(container.NewVBox(status, widget.NewSeparator()), nil, nil, nil, split)
}
func (u *application) refreshExecution() {
	previous := u.rows
	u.rows = u.manager.StatusSnapshot()
	success, failed, waiting, running, canceled := 0, 0, 0, 0, 0
	for _, r := range u.rows {
		switch r.State {
		case task.Success:
			success++
		case task.Failed:
			failed++
		case task.Waiting:
			waiting++
		case task.Canceled:
			canceled++
		default:
			running++
		}
	}
	u.summary.SetText(fmt.Sprintf("共%d · 成功%d · 失败%d · 进行%d · 等待%d · 取消%d", len(u.rows), success, failed, running, waiting, canceled))
	if len(u.rows) > 0 {
		u.overallMini.SetValue(float64(success+failed+canceled) / float64(len(u.rows)))
	}
	if u.cancelAllButton != nil {
		setButtonEnabled(u.cancelAllButton, u.active)
	}
	changed := len(previous) != len(u.rows)
	if !changed {
		for i := range u.rows {
			a, b := previous[i], u.rows[i]
			if a.Address != b.Address || a.State != b.State || a.ExitCode != b.ExitCode {
				changed = true
				break
			}
		}
	}
	if changed {
		u.servers.Refresh()
	}
	u.refreshSelected()
}
func (u *application) refreshSelected() {
	if u.selected < 0 || u.selected >= len(u.rows) {
		return
	}
	r := u.rows[u.selected]
	if u.cancelHostButton != nil {
		setButtonEnabled(u.cancelHostButton, u.active && !r.Terminal())
		setButtonEnabled(u.retryButton, !u.active && (r.State == task.Failed || r.State == task.Canceled))
	}
	detail := fmt.Sprintf("%s · %s", r.Address, r.State)
	if r.Terminal() {
		detail += fmt.Sprintf(" · 退出码 %d", r.ExitCode)
	}
	if r.Error != "" {
		detail += "\n" + r.Error
	}
	u.detail.SetText(detail)
	if !reflect.DeepEqual(u.uploadRows, r.Uploads) {
		u.uploadRows = r.Uploads
		u.uploadList.Refresh()
	}
	if len(r.Uploads) == 0 {
		if !u.uploadEmpty.Visible() {
			u.uploadEmpty.Show()
		}
	} else if u.uploadEmpty.Visible() {
		u.uploadEmpty.Hide()
	}
	if u.logHost != r.Address {
		u.logHost = r.Address
		u.logVersion = -1
	}
	if !u.followLog.Checked && u.logVersion >= 0 {
		return
	}
	preview, version := u.manager.Preview(u.selected, u.logVersion)
	if version != u.logVersion {
		u.logVersion = version
		u.logText = preview
		u.logRows = terminal.Lines(preview)
		u.logs.Refresh()
		u.logHint.SetText(fmt.Sprintf("最近200行 / 24KB · 累计输出 %.1f MB · 完整输出写入执行记录", float64(version)/(1024*1024)))
		if u.followLog.Checked {
			u.logs.ScrollToBottom()
		}
	}
}
func setButtonEnabled(button *actionButton, enabled bool) {
	if enabled && button.Disabled() {
		button.Enable()
	} else if !enabled && !button.Disabled() {
		button.Disable()
	}
}

func previewLine(text string) string {
	count := 0
	for position := range text {
		if count == 300 {
			return text[:position] + "…"
		}
		count++
	}
	return text
}
