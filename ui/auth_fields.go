package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (u *application) authenticationFields() fyne.CanvasObject {
	return u.authenticationForm(false)
}

// A single form shares the label column across all login fields in the run dialog.
func (u *application) authenticationForm(includeUser bool) fyne.CanvasObject {
	var rows []*widget.FormItem
	if includeUser {
		rows = []*widget.FormItem{widget.NewFormItem("登录用户名", u.user)}
	}
	return u.authenticationFormRows(rows)
}

func (u *application) authenticationFormRows(rows []*widget.FormItem) fyne.CanvasObject {
	initialKey := u.useKey
	password := widget.NewForm(widget.NewFormItem("SSH 密码", u.password))
	key := widget.NewForm(widget.NewFormItem("私钥文件", container.NewBorder(nil, nil, nil, newActionButton("浏览", func() { u.pick("选择 SSH 私钥", u.key) }), u.key)), widget.NewFormItem("私钥口令", u.passphrase))
	body := container.NewStack(password)
	mode := widget.NewSelect([]string{"密码认证", "私钥认证"}, nil)
	login := widget.NewForm()
	render := func(useKey bool) {
		u.useKey = useKey
		body.Objects = []fyne.CanvasObject{password}
		if useKey {
			body.Objects = []fyne.CanvasObject{key}
		}
		if len(rows) > 0 {
			credentials := password.Items
			if useKey {
				credentials = key.Items
			}
			login.Items = append(append(append([]*widget.FormItem{}, rows...), widget.NewFormItem("认证方式", mode)), credentials...)
			login.Refresh()
		}
		body.Refresh()
	}
	mode.OnChanged = func(s string) {
		useKey := s == "私钥认证"
		render(useKey)
		index := 0
		if useKey {
			index = 1
		}
		if u.authTabs.SelectedIndex() != index {
			u.authTabs.SelectIndex(index)
		}
	}
	u.authTabs.OnSelected = func(tab *container.TabItem) {
		value := "密码认证"
		if tab.Text == "私钥认证" {
			value = "私钥认证"
		}
		if mode.Selected != value {
			mode.SetSelected(value)
		} else {
			render(value == "私钥认证")
		}
	}
	mode.SetSelectedIndex(0)
	if initialKey {
		mode.SetSelectedIndex(1)
	}
	u.authSelection = mode
	u.authFields = body
	if len(rows) > 0 {
		return login
	}
	return container.NewVBox(widget.NewForm(widget.NewFormItem("认证方式", mode)), body)
}
