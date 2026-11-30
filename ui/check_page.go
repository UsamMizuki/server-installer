package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"path/filepath"
	"server-installer/internal/check"
	"server-installer/internal/config"
	"server-installer/internal/logstore"

	"strconv"

	"time"
)

func (u *application) checkPage() fyne.CanvasObject {
	selected := -1
	var targets []config.Target
	var commands []check.Command
	var currentResults []check.Result
	status := widget.NewLabel("请从左侧选择当前安装批次的机器")
	status.Wrapping = fyne.TextWrapWord
	viewer := newTerminalView()
	output := viewer.list
	scroll := output
	lastOutput := ""
	follow := widget.NewCheck("跟随输出", nil)
	follow.SetChecked(true)
	body := newGrowingCommand()
	body.SetPlaceHolder("先在设置中添加命令，或在这里输入临时命令")
	timeout := entry("60")
	choice := widget.NewSelect(nil, nil)
	choice.PlaceHolder = "选择命令"
	choice.OnChanged = func(name string) {
		for _, c := range commands {
			if c.Name == name {
				body.SetText(c.Body)
				timeout.SetText(strconv.Itoa(c.TimeoutSeconds))
				return
			}
		}
	}
	u.refreshCheckCommands = func() {
		var err error
		commands, err = check.Load(filepath.Join(u.data, "check_commands.json"))
		if err != nil {
			u.err(err)
			return
		}
		names := make([]string, len(commands))
		for i, c := range commands {
			names[i] = c.Name
		}
		choice.Options = names
		choice.Refresh()
	}
	machines := newSpacedList(func() int { return len(targets) }, func() fyne.CanvasObject {
		l := newStatusLabel("等待中")
		l.prefixState = true
		l.Truncation = fyne.TextTruncateEllipsis
		return l
	}, func(i widget.ListItemID, o fyne.CanvasObject) {
		label := o.(*statusLabel)
		previousState := label.state
		label.state = "等待中"
		for _, r := range currentResults {
			if r.Address == targets[i].Address {
				label.state = r.State
				break
			}
		}
		label.SetText(targets[i].Address)
		if previousState != label.state {
			label.Refresh()
		}
	})
	var runSelected, runAll, cancel *actionButton
	refresh := func() {
		currentResults = u.checkRunner.Snapshot()
		active := u.checkRunner.Active()
		if !active {
			targets = append([]config.Target(nil), u.last.Targets...)
		}
		machines.Refresh()
		if selected >= len(targets) {
			selected = -1
		}
		if selected < 0 && len(targets) > 0 {
			selected = 0
			machines.Select(0)
		}
		if runSelected != nil {
			runSelected.Disable()
			runAll.Disable()
			cancel.Disable()
			if active {
				cancel.Enable()
			} else if len(targets) > 0 {
				runAll.Enable()
				if selected >= 0 {
					runSelected.Enable()
				}
			}
		}
		if selected < 0 {
			status.SetText("尚无当前安装目标，请先运行一次模板或自定义安装")
			return
		}
		address := targets[selected].Address
		viewer.source = address
		for _, r := range u.checkRunner.Snapshot() {
			if r.Address == address {
				status.SetText(fmt.Sprintf("%s · %s · 退出码 %d\n%s", address, r.State, r.ExitCode, r.Error))
				if lastOutput != r.Output {
					lastOutput = r.Output
					viewer.SetText(logstore.TailLines(r.Output[max(0, len(r.Output)-24*1024):], 200))
					if follow.Checked {
						scroll.ScrollToBottom()
					}
				}
				return
			}
		}
		status.SetText(address + " · 尚未执行 Check 命令")
		lastOutput = ""
		viewer.SetText("")
	}
	u.refreshCheck = refresh
	machines.OnSelected = func(id widget.ListItemID) { selected = id; lastOutput = "\x00"; refresh() }
	start := func(all bool) {
		seconds, err := strconv.Atoi(timeout.Text)
		if err != nil {
			u.err(fmt.Errorf("超时必须为整数秒"))
			return
		}
		name := choice.Selected
		if name == "" {
			name = "临时命令"
		}
		command := check.Command{Name: name, Body: body.Text, TimeoutSeconds: seconds}
		batch := append([]config.Target(nil), targets...)
		if !all {
			if selected < 0 || selected >= len(targets) {
				return
			}
			batch = []config.Target{targets[selected]}
		}
		limit := u.last.Concurrency
		if limit < 1 {
			limit = 5
		}
		connectionTimeout := u.last.ConnectTimeout
		if connectionTimeout <= 0 {
			connectionTimeout = 30 * time.Second
		}
		if err = u.checkRunner.Start(batch, command, limit, check.SSH(u.hosts, connectionTimeout)); err != nil {
			u.err(err)
			return
		}
		refresh()
	}
	scope := widget.NewSelect([]string{"所选机器", "全部机器"}, nil)
	scope.SetSelectedIndex(0)
	runSelected = newActionButton("执行", func() { start(scope.Selected == "全部机器") })
	runSelected.Importance = widget.HighImportance
	runAll = newActionButton("对全部机器执行", func() { start(true) })
	cancel = newActionButton("取消", u.checkRunner.Cancel)
	settings := newActionButton("配置命令", func() {
		if u.settingsTabs != nil {
			u.settingsTabs.SelectIndex(1)
		}
		u.navigate(6)
	})
	toolbar := container.NewBorder(nil, nil, nil, container.NewHBox(settings, widget.NewLabel("超时/秒"), container.New(layout.NewGridWrapLayout(fyne.NewSize(64, timeout.MinSize().Height)), timeout), scope, runSelected, cancel), choice)
	split := newHSplit(surface(container.NewBorder(widget.NewLabelWithStyle("机器列表", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), nil, nil, nil, machines)), surface(container.NewBorder(container.NewVBox(body, status), follow, nil, nil, viewer.log)))
	split.Offset = 0.25
	u.refreshCheckCommands()
	refresh()
	return container.NewBorder(toolbar, nil, nil, nil, split)
}
