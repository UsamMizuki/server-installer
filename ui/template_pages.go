package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"os"
	"path/filepath"
	"server-installer/internal/config"
	"server-installer/internal/task"
	"server-installer/internal/templates"
	"strconv"
	"strings"
)

func (u *application) applyTemplate(t templates.Template) {
	u.name.SetText(t.Name)
	u.script.SetText(t.Script)
	u.scriptDir.SetText(t.ScriptDir)
	u.remote.SetText(t.AttachmentDir)
	u.user.SetText(t.User)
	u.key.SetText(t.KeyPath)
	u.password.SetText(t.Password)
	u.passphrase.SetText(t.Passphrase)
	u.overrides = map[string]config.Auth{}
	u.attachments = append([]string(nil), t.Files...)
	u.files.SetText(strings.Join(t.Files, "\n"))
	if len(t.Files) == 0 {
		u.files.SetText("无附件（可直接执行脚本）")
	}
	for i, e := range []*widget.Entry{u.concurrency, u.maxConcurrent, u.connectTimeout, u.executeTimeout} {
		e.SetText(strconv.Itoa([]int{t.Concurrency, t.MaxConcurrency, t.ConnectSeconds, t.ExecuteSeconds}[i]))
	}
	u.verify.SetChecked(t.Verify)
	u.authTabs.SelectIndex(0)
	if t.UseKey {
		u.authTabs.SelectIndex(1)
	}
	u.useKey = t.UseKey
}
func (u *application) templateFromForm() (templates.Template, error) {
	var values [4]int
	for i, e := range []*widget.Entry{u.concurrency, u.maxConcurrent, u.connectTimeout, u.executeTimeout} {
		n, err := strconv.Atoi(e.Text)
		if err != nil || n < 1 || n > 86400 {
			return templates.Template{}, fmt.Errorf("执行参数必须为正整数")
		}
		values[i] = n
	}
	if values[0] > values[1] || values[1] > 128 {
		return templates.Template{}, fmt.Errorf("并发数不能超过最大并发（最多128）")
	}
	if strings.TrimSpace(u.name.Text) == "" {
		return templates.Template{}, fmt.Errorf("请输入模板名称")
	}
	if !strings.EqualFold(filepath.Ext(u.script.Text), ".sh") {
		return templates.Template{}, fmt.Errorf("请选择 .sh 脚本")
	}
	for _, p := range append(append([]string{}, u.attachments...), u.script.Text) {
		st, err := os.Stat(p)
		if err != nil {
			return templates.Template{}, err
		}
		if !st.Mode().IsRegular() {
			return templates.Template{}, fmt.Errorf("不是普通文件：%s", p)
		}
	}
	return templates.Template{Name: strings.TrimSpace(u.name.Text), Password: u.password.Text, Passphrase: u.passphrase.Text, Script: u.script.Text, ScriptDir: u.scriptDir.Text, AttachmentDir: u.remote.Text, User: u.user.Text, KeyPath: u.key.Text, Files: append([]string(nil), u.attachments...), UseKey: u.useKey, Verify: u.verify.Checked, Concurrency: values[0], MaxConcurrency: values[1], ConnectSeconds: values[2], ExecuteSeconds: values[3]}, nil
}
func (u *application) templateEditor(script, files, advanced fyne.CanvasObject) fyne.CanvasObject {
	form := container.NewVBox(u.authenticationFormRows([]*widget.FormItem{widget.NewFormItem("模板名称", u.name), widget.NewFormItem("默认用户名", u.user)}), widget.NewLabel("密码与私钥口令随模板保存到本地，执行时自动填入。"))
	save := newActionButton("保存安装模板", func() {
		t, err := u.templateFromForm()
		if err != nil {
			u.err(err)
			return
		}
		persist := func() {
			file := filepath.Join(u.data, "templates.json")
			var err error
			if u.editingName != "" {
				err = templates.Replace(file, u.editingName, t)
			} else {
				err = templates.Save(file, t)
			}
			if err != nil {
				u.err(err)
				return
			}
			u.resetTemplateForm()
			if u.onTemplateSaved != nil {
				u.onTemplateSaved()
			} else {
				u.owner.navigate(0)
			}
		}
		if u.editingName != "" {
			persist()
			return
		}

		all, err := templates.List(filepath.Join(u.data, "templates.json"))
		if err != nil {
			u.err(err)
			return
		}
		for _, old := range all {
			if old.Name == t.Name {
				dialog.ShowConfirm("更新模板", "已存在同名模板，是否更新？", func(ok bool) {
					if ok {
						persist()
					}
				}, u.win)
				return
			}
		}
		persist()
	})
	save.Importance = widget.HighImportance
	if u.editingName != "" {
		save.SetText("保存修改")
	}
	content := container.NewAppTabs(container.NewTabItem("基本信息", surface(form)), container.NewTabItem("脚本与附件", surface(container.NewBorder(script, nil, nil, nil, files))), container.NewTabItem("执行参数", surface(advanced)))
	u.editorTabs = content
	title := "创建安装模板"
	if u.editingName != "" {
		return container.NewVScroll(inset(container.NewVBox(content, save), scrollContentGutter))
	}
	return container.NewBorder(heading(title, "保存脚本、附件、认证及执行参数；不执行任务"), nil, nil, nil, container.NewVScroll(inset(container.NewVBox(content, save), scrollContentGutter)))
}
func (u *application) templateHome() fyne.CanvasObject {
	list := container.New(&templateGrid{})
	count := widget.NewLabel("")
	count.Importance = widget.LowImportance
	u.refreshHome = func() {
		list.Objects = nil
		all, err := templates.List(filepath.Join(u.data, "templates.json"))
		if err != nil {
			u.err(err)
			return
		}
		count.SetText(fmt.Sprintf("%d 个模板", len(all)))
		if len(all) == 0 {
			empty := widget.NewLabel("将常用脚本、附件和执行参数保存为模板，下次安装直接选择。")
			empty.Wrapping = fyne.TextWrapWord
			empty.Importance = widget.LowImportance
			create := newActionButtonWithIcon("创建第一个模板", theme.ContentAddIcon(), func() { u.navigate(2) })
			create.Importance = widget.HighImportance
			list.Add(surface(inset(container.NewVBox(widget.NewLabelWithStyle("从一个模板开始", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), empty, container.NewHBox(create)), 12)))
		}
		for _, item := range all {
			t := item
			run := newActionButtonWithIcon("执行", theme.MediaPlayIcon(), func() { u.runTemplate(t) })
			run.Importance = widget.HighImportance
			remove := newActionButtonWithIcon("删除", theme.DeleteIcon(), func() {
				dialog.ShowConfirm("删除模板", "删除“"+t.Name+"”？脚本文件不会被删除。", func(ok bool) {
					if ok {
						if err := templates.Delete(filepath.Join(u.data, "templates.json"), t.Name); err != nil {
							u.err(err)
							return
						}
						u.refreshHome()
					}
				}, u.win)
			})
			remove.Importance = widget.LowImportance
			title := newRoleLabel(t.Name, theme.ColorNamePrimary)
			title.TextStyle.Bold = true
			title.Truncation = fyne.TextTruncateEllipsis
			dir := t.ScriptDir
			if dir == "" {
				dir = "登录用户主目录"
			}
			edit := newActionButtonWithIcon("编辑", theme.DocumentCreateIcon(), func() { u.editTemplate(t) })
			edit.Importance = widget.LowImportance
			actions := container.NewBorder(nil, nil, run, container.NewHBox(edit, remove))
			info := widget.NewRichText(&widget.TextSegment{Text: fmt.Sprintf("脚本：%s\n运行目录：%s\n附件 %d 个   ·   并发 %d", filepath.Base(t.Script), dir, len(t.Files), t.Concurrency), Style: widget.RichTextStyle{ColorName: theme.ColorNameDisabled}})
			info.Truncation = fyne.TextTruncateEllipsis
			list.Add(surface(container.NewVBox(title, info, actions)))
		}
		list.Refresh()
	}
	u.refreshHome()
	create := newActionButtonWithIcon("创建模板", theme.ContentAddIcon(), func() { u.navigate(2) })
	create.Importance = widget.HighImportance
	header := container.NewBorder(nil, nil, nil, container.NewCenter(create), container.NewVBox(heading("安装模板", "复用部署配置，快速开始一次安装。"), count))
	return container.NewBorder(header, nil, nil, nil, newVScroll(list))
}
func (u *application) runTemplate(t templates.Template) {
	if u.active {
		u.err(fmt.Errorf("已有任务运行中，请等待完成或先取消"))
		return
	}
	r := &application{win: u.win, data: u.data, overrides: map[string]config.Auth{}}
	r.taskPage()
	r.applyTemplate(t)

	var d *dialog.CustomDialog
	run := newActionButton("开始执行", func() {
		j, err := r.job()
		if err == nil {
			err = task.Validate(j)
		}
		if err != nil {
			u.err(err)
			return
		}
		if u.active {
			u.err(fmt.Errorf("已有任务运行中"))
			return
		}
		d.Hide()
		u.launch(j)
	})
	run.Importance = widget.HighImportance
	content := container.NewVBox(r.targets, r.authenticationForm(true), newActionButton("单机认证覆盖", r.editOverride), run)
	// Symmetric padding keeps the entire form centered; keep both actions in
	// the same flow so a growing viewport cannot separate them vertically.
	d = dialog.NewCustom("执行安装模板 · "+t.Name, "取消", container.NewVScroll(inset(content, scrollContentGutter)), u.win)
	d.Resize(fyne.NewSize(660, 480))
	d.Show()
}

func (u *application) resetTemplateForm() {
	u.applyTemplate(templates.Template{Name: "新安装模板", User: "root", Concurrency: 5, MaxConcurrency: 32, ConnectSeconds: 30, ExecuteSeconds: 1800, Verify: true})
	u.editingName = ""
	if u.editorTabs != nil {
		u.editorTabs.SelectIndex(0)
	}
}
func (u *application) editTemplate(t templates.Template) {
	draft := &application{win: u.win, data: u.data, owner: u, templateMode: true, editingName: t.Name, overrides: map[string]config.Auth{}}
	view := themedRegion(draft.taskPage(), regionConfig)
	draft.applyTemplate(t)
	d := dialog.NewCustom("编辑模板 · "+t.Name, "取消", view, u.win)
	draft.onTemplateSaved = func() { d.Hide(); u.refreshHome() }
	d.Resize(fyne.NewSize(820, 560))
	d.Show()
}
