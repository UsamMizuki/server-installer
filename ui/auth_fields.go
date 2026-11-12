package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (u *application) authenticationFields() fyne.CanvasObject {
	initialKey := u.useKey
	password := widget.NewForm(widget.NewFormItem("SSH 密码", u.password))
	key := widget.NewForm(widget.NewFormItem("私钥文件", container.NewBorder(nil, nil, nil, widget.NewButton("浏览", func() { u.pick("选择 SSH 私钥", u.key) }), u.key)), widget.NewFormItem("私钥口令", u.passphrase))
	body := container.NewStack(password)
	mode := widget.NewSelect([]string{"密码认证", "私钥认证"}, nil)
	render := func(useKey bool) {
		u.useKey = useKey
		body.Objects = []fyne.CanvasObject{password}
		if useKey {
			body.Objects = []fyne.CanvasObject{key}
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
	return container.NewVBox(widget.NewForm(widget.NewFormItem("认证方式", mode)), body)
}
