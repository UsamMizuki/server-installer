package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (u *application) settingsPage() fyne.CanvasObject {
	general := container.NewVBox(widget.NewCard("执行限制", "最大并发最多 128；本设置对下一次任务生效", widget.NewForm(widget.NewFormItem("最大并发数", u.maxConcurrent))), widget.NewCard("主机信任", "首次连接自动记录密钥，后续密钥变更拒绝连接", widget.NewLabel("known_hosts："+u.hosts.Path)), widget.NewCard("本地数据", "模板密码与私钥口令随模板保存在本地", widget.NewLabel("历史与程序日志目录："+u.data)))
	u.settingsTabs = container.NewAppTabs(container.NewTabItem("常规设置", container.NewVScroll(general)), container.NewTabItem("Check 命令", u.checkSettings()))
	return u.settingsTabs
}
