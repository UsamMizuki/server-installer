package ui

import (
	"context"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"strconv"
	"strings"
	"time"
)

func (u *application) taskPage() fyne.CanvasObject {
	u.name = entry("临时安装任务")
	if u.templateMode {
		u.name.SetText("新安装模板")
	} else {
		u.name.SetText("自定义安装任务")
	}
	u.targets = widget.NewMultiLineEntry()
	u.targets.SetPlaceHolder("192.168.1.10\n192.168.1.11:2222\n一行一个 IP，直接编辑或删除行")
	u.targets.SetMinRowsVisible(4)
	u.user = entry("root")
	u.password = widget.NewPasswordEntry()
	u.key = entry("")
	u.passphrase = widget.NewPasswordEntry()
	u.script = entry("")
	u.scriptDir = entry("")
	u.scriptDir.SetPlaceHolder("留空使用主目录；相对路径以主目录为基准，不存在时创建")
	u.remote = entry("")
	u.remote.SetPlaceHolder("留空使用登录用户主目录；也可填写 /opt/packages 等目录")
	u.concurrency = entry("5")
	u.maxConcurrent = entry("32")
	u.connectTimeout = entry("30")
	u.executeTimeout = entry("1800")
	u.verify = widget.NewCheck("上传后 SHA256 校验", nil)
	u.verify.SetChecked(true)
	u.files = widget.NewLabel("无附件（可直接执行脚本）")
	u.files.Wrapping = fyne.TextWrapWord
	add := newActionButton("浏览附件", func() {
		d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
			if err != nil {
				u.err(err)
				return
			}
			if r == nil {
				return
			}
			p := r.URI().Path()
			r.Close()
			for _, old := range u.attachments {
				if old == p {
					return
				}
			}
			u.attachments = append(u.attachments, p)
			u.files.SetText(strings.Join(u.attachments, "\n"))
		}, u.win)
		d.SetTitleText("选择上传附件（可继续添加多个文件）")
		d.Resize(fyne.NewSize(850, 600))
		d.Show()
	})
	targetHint := widget.NewLabel("每行一个 IP，可直接编辑或删除；默认端口 22")
	targetHint.Wrapping = fyne.TextWrapWord
	u.targets.OnChanged = func(text string) {
		ts, err := config.ParseTargets(text)
		if strings.TrimSpace(text) == "" {
			targetHint.SetText("每行一个 IP，可直接编辑或删除；默认端口 22")
		} else if err != nil {
			targetHint.SetText(err.Error())
		} else {
			targetHint.SetText(fmt.Sprintf("已识别 %d 台服务器", len(ts)))
		}
	}
	form := container.NewBorder(widget.NewForm(widget.NewFormItem("任务名称", u.name)), targetHint, nil, nil, u.targets)
	passwordForm := widget.NewForm(widget.NewFormItem("SSH 密码", u.password))
	keyForm := widget.NewForm(widget.NewFormItem("私钥文件", container.NewBorder(nil, nil, nil, newActionButton("浏览", func() { u.pick("选择 SSH 私钥", u.key) }), u.key)), widget.NewFormItem("私钥口令", u.passphrase))
	authTabs := container.NewAppTabs(container.NewTabItem("密码认证", passwordForm), container.NewTabItem("私钥认证", keyForm))
	u.authTabs = authTabs
	authTabs.OnSelected = func(tab *container.TabItem) { u.useKey = tab.Text == "私钥认证" }
	auth := container.NewVBox(widget.NewForm(widget.NewFormItem("用户名", u.user)), u.authenticationFields(), container.NewHBox(newActionButton("单机认证覆盖", u.editOverride), newActionButton("测试首台连接", u.testConnection)))
	var attachmentList fyne.CanvasObject = newVScroll(u.files)
	if u.templateMode {
		attachmentList = newAttachmentViewport(u.files)
	}
	files := container.NewBorder(container.NewVBox(widget.NewForm(widget.NewFormItem("附件上传目录", u.remote)), container.NewHBox(add, newActionButton("清空", func() { u.attachments = nil; u.files.SetText("无附件（可直接执行脚本）") }))), nil, nil, nil, attachmentList)
	scriptForm := widget.NewForm(widget.NewFormItem("Shell 脚本", container.NewBorder(nil, nil, nil, newActionButton("浏览 .sh", func() { u.pick("选择 Shell 脚本", u.script) }), u.script)), widget.NewFormItem("脚本运行目录", u.scriptDir))
	parameters := widget.NewForm(widget.NewFormItem("并发数", u.concurrency), widget.NewFormItem("连接超时 / 秒", u.connectTimeout), widget.NewFormItem("执行超时 / 秒", u.executeTimeout))
	advanced := container.NewVBox(parameters, u.verify)
	u.startButton = newActionButton("开始安装  →", func() {
		j, err := u.job()
		if err != nil {
			u.err(err)
			return
		}
		u.launch(j)
	})
	u.startButton.Importance = widget.HighImportance
	if u.templateMode {
		return u.templateEditor(scriptForm, files, advanced)
	}
	pages := []fyne.CanvasObject{
		surface(container.NewBorder(heading("目标服务器", "填写任务名称和本次安装的 IP 列表"), nil, nil, nil, form)),
		surface(container.NewBorder(heading("连接认证", "选择统一认证方式，或为个别服务器覆盖配置"), nil, nil, nil, newVScroll(auth))),
		surface(container.NewBorder(container.NewVBox(heading("脚本与附件", "脚本上传到运行目录并在其中执行；附件目录独立配置"), scriptForm), nil, nil, nil, files)),
		surface(container.NewBorder(heading("执行选项", "只负责上传与执行，安装和清理由脚本控制"), nil, nil, nil, newVScroll(advanced))),
	}
	stage := container.New(&pageLayout{}, pages[0])
	previous := newActionButton("上一步", nil)
	next := newActionButton("下一步", nil)
	next.Importance = widget.HighImportance
	hint := widget.NewLabel("步骤 1 / 4")
	current := 0
	steps := widget.NewSelect([]string{"1  目标服务器", "2  连接认证", "3  脚本与附件", "4  执行选项"}, nil)
	u.taskSteps = steps
	stepButtons := make([]*actionButton, 4)
	stepBar := container.NewGridWithColumns(4)
	for i, title := range []string{"01  服务器", "02  认证", "03  安装内容", "04  执行选项"} {
		index := i
		stepButtons[i] = newActionButton(title, func() { steps.SetSelectedIndex(index) })
		stepBar.Add(stepButtons[i])
	}
	show := func(index int) {
		current = index
		for i, b := range stepButtons {
			b.Importance = widget.LowImportance
			if i == index {
				b.Importance = widget.HighImportance
			}
			b.Refresh()
		}
		stage.Objects = []fyne.CanvasObject{pages[index]}
		stage.Refresh()
		hint.SetText(fmt.Sprintf("步骤 %d / 4", index+1))
		previous.Enable()
		if index == 0 {
			previous.Disable()
		}
		next.Show()
		u.startButton.Hide()
		if index == 3 {
			next.Hide()
			u.startButton.Show()
		}
	}
	steps.OnChanged = func(value string) {
		for i, option := range steps.Options {
			if value == option {
				show(i)
				break
			}
		}
	}
	previous.OnTapped = func() {
		if current > 0 {
			steps.SetSelectedIndex(current - 1)
		}
	}
	next.OnTapped = func() {
		if current == 0 {
			if _, err := config.ParseTargets(u.targets.Text); err != nil {
				u.err(err)
				return
			}
		}
		if current < 3 {
			steps.SetSelectedIndex(current + 1)
		}
	}
	steps.SetSelectedIndex(0)
	footer := container.NewBorder(nil, nil, hint, container.NewHBox(previous, next, u.startButton), nil)
	return container.NewBorder(container.NewVBox(heading("自定义安装", "为当前任务临时选择脚本和执行参数"), stepBar), inset(footer, 8), nil, nil, stage)

}

func (u *application) auth() config.Auth {
	a := config.Auth{User: u.user.Text}
	if u.useKey {
		a.KeyPath = u.key.Text
		a.Passphrase = u.passphrase.Text
	} else {
		a.Password = u.password.Text
	}
	return a
}
func (u *application) targetList() ([]config.Target, error) {
	ts, err := config.ParseTargets(u.targets.Text)
	if err != nil {
		return nil, err
	}
	for i := range ts {
		ts[i].Auth = u.auth()
		if a, ok := u.overrides[ts[i].Address]; ok {
			ts[i].Auth = a
		}
	}
	return ts, nil
}
func (u *application) job() (config.Job, error) {
	ts, err := u.targetList()
	if err != nil {
		return config.Job{}, err
	}
	values := []*widget.Entry{u.concurrency, u.maxConcurrent, u.connectTimeout, u.executeTimeout}
	nums := make([]int, 4)
	for i, e := range values {
		nums[i], err = strconv.Atoi(e.Text)
		if err != nil || nums[i] < 1 || nums[i] > 86400 {
			return config.Job{}, fmt.Errorf("并发和超时参数必须为正整数，最大 86400")
		}
	}
	return config.Job{Name: u.name.Text, Targets: ts, Files: append([]string{}, u.attachments...), Script: u.script.Text, ScriptDir: u.scriptDir.Text, RemoteBase: u.remote.Text, Concurrency: nums[0], MaxConcurrency: nums[1], ConnectTimeout: time.Duration(nums[2]) * time.Second, ExecuteTimeout: time.Duration(nums[3]) * time.Second, Verify: u.verify.Checked}, nil
}
func (u *application) editOverride() {
	ts, err := config.ParseTargets(u.targets.Text)
	if err != nil {
		u.err(err)
		return
	}
	addresses := make([]string, len(ts))
	for i, t := range ts {
		addresses[i] = t.Address
	}
	choice := widget.NewSelect(addresses, nil)
	user := entry("root")
	password := widget.NewPasswordEntry()
	key := entry("")
	pass := widget.NewPasswordEntry()
	uniform := widget.NewCheck("恢复统一认证（保存后生效）", nil)
	choice.OnChanged = func(s string) {
		uniform.SetChecked(false)
		a, ok := u.overrides[s]
		if !ok {
			a = u.auth()
		}
		user.SetText(a.User)
		password.SetText(a.Password)
		key.SetText(a.KeyPath)
		pass.SetText(a.Passphrase)
	}
	choice.SetSelectedIndex(0)
	form := widget.NewForm(widget.NewFormItem("服务器", choice), widget.NewFormItem("用户名", user), widget.NewFormItem("密码", password), widget.NewFormItem("私钥路径", key), widget.NewFormItem("私钥口令", pass))
	dialog.ShowCustomConfirm("单机认证覆盖（仅内存）", "保存", "取消", container.NewVBox(form, uniform), func(ok bool) {
		if ok {
			if uniform.Checked {
				delete(u.overrides, choice.Selected)
			} else {
				u.overrides[choice.Selected] = config.Auth{User: user.Text, Password: password.Text, KeyPath: key.Text, Passphrase: pass.Text}
			}
		}
	}, u.win)
}
func (u *application) testConnection() {
	ts, err := u.targetList()
	if err != nil {
		u.err(err)
		return
	}
	timeout, err := strconv.Atoi(u.connectTimeout.Text)
	if err != nil || timeout < 1 || timeout > 86400 {
		u.err(fmt.Errorf("连接超时无效"))
		return
	}
	t := ts[0]
	ctx, cancel := context.WithCancel(context.Background())
	progress := dialog.NewCustom("连接测试", "取消", widget.NewLabel("正在连接 "+t.Address), u.win)
	progress.SetOnClosed(cancel)
	progress.Show()
	go func() {
		c, err := connection.Dial(ctx, t, time.Duration(timeout)*time.Second, u.hosts, nil)
		if c != nil {
			c.Close()
		}
		fyne.Do(func() {
			progress.Hide()
			if err != nil {
				u.err(err)
			} else {
				dialog.ShowInformation("连接成功", t.Address+" SSH 认证成功", u.win)
			}
		})
	}()
}
