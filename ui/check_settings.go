package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"path/filepath"
	"server-installer/internal/check"
	"strconv"
)

func (u *application) checkSettings() fyne.CanvasObject {
	file := filepath.Join(u.data, "check_commands.json")
	var commands []check.Command
	original := ""
	name := entry("")
	body := widget.NewMultiLineEntry()
	body.SetMinRowsVisible(5)
	body.SetPlaceHolder("例如：systemctl status nginx --no-pager\n支持多行 bash 命令，使用当前登录用户权限执行")
	timeout := entry("60")
	var list *widget.List
	refresh := func() {
		var err error
		commands, err = check.Load(file)
		if err != nil {
			u.err(err)
			return
		}
		if list != nil {
			list.Refresh()
		}
		if u.refreshCheckCommands != nil {
			u.refreshCheckCommands()
		}
	}
	list = widget.NewList(func() int { return len(commands) }, func() fyne.CanvasObject { return widget.NewLabel("命令名称") }, func(i widget.ListItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(commands[i].Name) })
	list.OnSelected = func(i widget.ListItemID) {
		c := commands[i]
		original = c.Name
		name.SetText(c.Name)
		body.SetText(c.Body)
		timeout.SetText(strconv.Itoa(c.TimeoutSeconds))
	}
	clear := func() { original = ""; name.SetText(""); body.SetText(""); timeout.SetText("60"); list.UnselectAll() }
	save := widget.NewButton("保存命令", func() {
		seconds, _ := strconv.Atoi(timeout.Text)
		c := check.Command{Name: name.Text, Body: body.Text, TimeoutSeconds: seconds}
		if err := check.Save(file, original, c); err != nil {
			u.err(err)
			return
		}
		clear()
		refresh()
	})
	save.Importance = widget.HighImportance
	remove := widget.NewButton("删除", func() {
		if original == "" {
			return
		}
		target := original
		dialog.ShowConfirm("删除 Check 命令", "删除“"+target+"”？", func(ok bool) {
			if ok {
				if err := check.Delete(file, target); err != nil {
					u.err(err)
					return
				}
				clear()
				refresh()
			}
		}, u.win)
	})
	editor := container.NewBorder(widget.NewForm(widget.NewFormItem("名称", name), widget.NewFormItem("超时 / 秒", timeout)), container.NewHBox(save, widget.NewButton("新建 / 清空", clear), remove), nil, nil, body)
	refresh()
	split := container.NewHSplit(list, editor)
	split.Offset = 0.25
	return container.NewBorder(widget.NewLabel("在此新增、编辑和删除 Check 命令；命令配置保存在本地。"), nil, nil, nil, split)
}
