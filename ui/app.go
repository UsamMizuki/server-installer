package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"

	"fyne.io/fyne/v2/widget"
	"log/slog"
	"os"
	"path/filepath"
	"server-installer/assets"
	"server-installer/internal/check"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/history"
	"server-installer/internal/task"
	"sync/atomic"
	"time"
)

type application struct {
	logView                                                                                                                               *terminalLog
	logRows                                                                                                                               []string
	executionVisible                                                                                                                      bool
	logVersion                                                                                                                            int64
	logHost, latestRecordID                                                                                                               string
	logHint                                                                                                                               *widget.Label
	settingsTabs                                                                                                                          *container.AppTabs
	checkRunner                                                                                                                           check.Runner
	refreshCheck, refreshCheckCommands                                                                                                    func()
	checkVisible                                                                                                                          bool
	overallMini                                                                                                                           *thinProgress
	uploadList                                                                                                                            *widget.List
	uploadRows                                                                                                                            []task.UploadProgress
	uploadEmpty                                                                                                                           *widget.Label
	executionStats                                                                                                                        []*widget.Label
	editingTemplateID                                                                                                                     int64
	onTemplateSaved                                                                                                                       func()
	editorTabs                                                                                                                            *container.AppTabs
	logScroll                                                                                                                             *container.Scroll
	followLog                                                                                                                             *widget.Check
	logText                                                                                                                               string
	authSelection                                                                                                                         *widget.Select
	authFields                                                                                                                            *fyne.Container
	templateDraft                                                                                                                         *application
	templateMode                                                                                                                          bool
	owner                                                                                                                                 *application
	refreshHome                                                                                                                           func()
	refreshStorageUsage                                                                                                                   func()
	refreshInstallPlans                                                                                                                   func()
	authTabs                                                                                                                              *container.AppTabs
	taskSteps                                                                                                                             *widget.Select
	cancelAllButton, cancelHostButton, retryButton                                                                                        *actionButton
	navigate                                                                                                                              func(int)
	refreshHistoryFilter                                                                                                                  func()
	startButton                                                                                                                           *actionButton
	useKey                                                                                                                                bool
	historyTable                                                                                                                          *widget.Table
	singleFileProgress                                                                                                                    *widget.ProgressBar
	app                                                                                                                                   fyne.App
	win                                                                                                                                   fyne.Window
	pages                                                                                                                                 *fyne.Container
	repo                                                                                                                                  *history.Repository
	hosts                                                                                                                                 *connection.Hosts
	manager                                                                                                                               task.Manager
	data                                                                                                                                  string
	active                                                                                                                                bool
	last                                                                                                                                  config.Job
	selected                                                                                                                              int
	rows                                                                                                                                  []task.Result
	records                                                                                                                               []task.Record
	targets, name, user, password, key, passphrase, script, scriptDir, remote, concurrency, maxConcurrent, connectTimeout, executeTimeout *widget.Entry
	attachments                                                                                                                           []string
	files                                                                                                                                 *widget.Label
	verify                                                                                                                                *widget.Check
	overrides                                                                                                                             map[string]config.Auth
	summary, detail                                                                                                                       *widget.Label
	overall, fileProgress                                                                                                                 *widget.ProgressBar
	servers                                                                                                                               *widget.List
	logs                                                                                                                                  *widget.List
	historyList                                                                                                                           *widget.List
	historyDetail                                                                                                                         *widget.Entry
	stats                                                                                                                                 *widget.Label
	executionView                                                                                                                         fyne.CanvasObject
	selectedHistoryID                                                                                                                     string
}

func Run() {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	data := filepath.Join(filepath.Dir(exe), "data")
	if err = os.MkdirAll(data, 0700); err != nil {
		panic(err)
	}
	// Fyne's Windows preferences use UserHomeDir. Isolate this process's
	// preferences and caches alongside the portable executable.
	os.Setenv("USERPROFILE", filepath.Join(data, "runtime"))
	os.Setenv("LOCALAPPDATA", filepath.Join(data, "runtime", "AppData", "Local"))
	a := app.NewWithID("local.server-installer")
	a.SetIcon(fyne.NewStaticResource("icon.png", assets.Icon))
	a.Settings().SetTheme(newTheme())
	applyAppearance(a)
	w := a.NewWindow("Server Installer · Linux 批量安装")
	w.Resize(fyne.NewSize(960, 640))
	repo, err := history.OpenApplication(data)
	if err != nil {
		dialog.ShowError(err, w)
		w.ShowAndRun()
		return
	}
	defer repo.Close()
	logFile, err := os.OpenFile(filepath.Join(data, "application.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err == nil {
		defer logFile.Close()
		slog.SetDefault(slog.New(slog.NewJSONHandler(logFile, nil)))
	}
	u := &application{app: a, win: w, repo: repo, data: data, selected: -1, overrides: map[string]config.Auth{}}
	u.manager.LogDir = filepath.Join(data, "session-logs")
	u.hosts = &connection.Hosts{Path: filepath.Join(data, "known_hosts")}
	u.pages = container.New(&pageLayout{})
	u.initExecution()
	taskPage := u.taskPage()
	executionPage := u.executionPage()
	u.executionView = executionPage
	historyPage := u.historyPage()
	settingsPage := u.settingsPage()
	w.SetContent(u.shell(taskPage, executionPage, historyPage, settingsPage))
	w.SetCloseIntercept(func() {
		if u.active || u.checkRunner.Active() {
			dialog.ShowConfirm("退出", "取消安装任务和 Check 命令后退出？", func(ok bool) {
				if ok {
					u.manager.Cancel()
					u.checkRunner.Cancel()
					installDone, checkDone := u.manager.Done(), u.checkRunner.Done()
					go func() {
						if installDone != nil {
							<-installDone
						}
						if checkDone != nil {
							<-checkDone
						}
						fyne.Do(func() { w.SetCloseIntercept(nil); w.Close() })
					}()
				}
			}, w)
		} else {
			w.SetCloseIntercept(nil)
			w.Close()
		}
	})
	var refreshQueued atomic.Bool
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		ticker := time.NewTicker(50 * time.Millisecond)
		ticks := 0
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				if !refreshQueued.CompareAndSwap(false, true) {
					continue
				}
				fyne.Do(func() {
					defer refreshQueued.Store(false)
					updateIME(w)
					ticks++
					if ticks%3 != 0 {
						return
					}
					if u.active && u.executionVisible {
						u.refreshExecution()
					}
					if u.checkVisible && u.refreshCheck != nil {
						u.refreshCheck()
					}
				})
			}
		}
	}()
	w.Show()
	fyne.Do(fitNativeWindow)
	a.Run()
}
func entry(value string) *widget.Entry { e := widget.NewEntry(); e.SetText(value); return e }
func (u *application) err(err error) {
	if err != nil {
		dialog.ShowError(err, u.win)
	}
}
func (u *application) pick(title string, e *widget.Entry) {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil {
			u.err(err)
			return
		}
		if r != nil {
			e.SetText(r.URI().Path())
			r.Close()
		}
	}, u.win)
	d.SetTitleText(title)
	d.Resize(fyne.NewSize(850, 600))
	d.Show()
}
func (u *application) launch(j config.Job) {
	err := u.manager.Start(j, &task.SSHExecutor{Hosts: u.hosts}, func(rec task.Record) {
		err := u.repo.Save(rec)
		if err == nil {
			u.manager.ClearSpools()
		}
		go func() {
			<-u.manager.Done()
			fyne.Do(func() {
				u.active = false
				if err == nil {
					u.latestRecordID = rec.ID
					if rec.TemplateID != 0 && u.refreshInstallPlans != nil {
						u.refreshInstallPlans()
					}
				}
				if u.startButton != nil {
					u.startButton.Enable()
				}
				u.refreshExecution()
				if err != nil {
					u.err(fmt.Errorf("历史保存失败：%w", err))
				}
			})
		}()
	})
	if err != nil {
		u.err(err)
		return
	}
	u.last = j
	u.latestRecordID = ""
	u.logHost = ""
	u.logVersion = -1
	u.active = true
	if u.startButton != nil {
		u.startButton.Disable()
	}
	u.selected = 0
	if u.navigate != nil {
		u.navigate(3)
	} else {
		u.pages.Objects = []fyne.CanvasObject{u.executionView}
		u.pages.Refresh()
	}
	u.refreshExecution()
}
