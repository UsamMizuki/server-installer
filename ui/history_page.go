package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"server-installer/internal/history"
	"server-installer/internal/task"
	"strings"
	"time"
)

func (u *application) historyPage() fyne.CanvasObject {
	u.stats = widget.NewLabel("")
	u.historyDetail = widget.NewMultiLineEntry()
	u.historyDetail.Wrapping = fyne.TextWrapOff
	u.historyTable = widget.NewTable(func() (int, int) { return len(u.records) + 1, 5 }, func() fyne.CanvasObject { return newRoleLabel("", "") }, func(id widget.TableCellID, o fyne.CanvasObject) {
		label := o.(*statusLabel)
		label.role = ""
		if id.Row == 0 {
			label.role = theme.ColorNamePrimary
			label.TextStyle = fyne.TextStyle{Bold: true}
			label.SetText([]string{"任务名称", "开始时间", "Shell 脚本", "成功", "失败"}[id.Col])
			return
		}
		label.TextStyle = fyne.TextStyle{}
		r := u.records[id.Row-1]
		s, f := 0, 0
		for _, v := range r.Results {
			if v.State == task.Success {
				s++
			}
			if v.State == task.Failed {
				f++
			}
		}
		label.SetText([]string{r.Name, r.Start.Local().Format("2006-01-02 15:04"), r.Script, fmt.Sprint(s), fmt.Sprint(f)}[id.Col])
	})
	for col, width := range []float32{220, 180, 200, 70, 70} {
		u.historyTable.SetColumnWidth(col, width)
	}
	u.historyTable.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 {
			return
		}
		u.selectedHistoryID = u.records[id.Row-1].ID
		r := u.records[id.Row-1]
		var b strings.Builder
		fmt.Fprintf(&b, "任务：%s\n开始：%s\n结束：%s\n脚本：%s\n附件：%s\n", r.Name, r.Start.Local().Format(time.DateTime), r.End.Local().Format(time.DateTime), r.Script, strings.Join(r.Files, ", "))
		for _, s := range r.Results {
			fmt.Fprintf(&b, "\n===== %s · %s · 退出码 %d · %.2f 秒 =====\n%s\n%s\n", s.Address, s.State, s.ExitCode, s.End.Sub(s.Start).Seconds(), s.Error, s.Log)
		}
		u.historyDetail.SetText(b.String())
	}
	from, to := entry(""), entry("")
	from.SetPlaceHolder("开始 YYYY-MM-DD")
	to.SetPlaceHolder("结束 YYYY-MM-DD（含当天）")
	state := widget.NewSelect([]string{"全部", "成功", "失败", "已取消"}, nil)
	state.SetSelected("全部")
	filter := func() {
		f := history.Filter{}
		var err error
		if from.Text != "" {
			f.From, err = time.ParseInLocation("2006-01-02", from.Text, time.Local)
			if err != nil {
				u.err(err)
				return
			}
		}
		if to.Text != "" {
			f.To, err = time.ParseInLocation("2006-01-02", to.Text, time.Local)
			if err != nil {
				u.err(err)
				return
			}
			f.To = f.To.AddDate(0, 0, 1)
		}
		if state.Selected != "全部" {
			f.State = task.State(state.Selected)
		}
		u.selectedHistoryID = ""
		u.historyDetail.SetText("")
		u.refreshHistory(f)
	}
	u.refreshHistoryFilter = filter
	export := func() {
		d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
			if err != nil {
				u.err(err)
				return
			}
			if w != nil {
				err = u.repo.Export(w, u.records)
				closeErr := w.Close()
				if err == nil {
					err = closeErr
				}
				u.err(err)
			}
		}, u.win)
		d.SetFileName("安装历史.csv")
		d.Show()
	}
	split := newVSplit(u.historyTable, u.historyDetail)
	split.Offset = 0.35
	return container.NewBorder(container.NewVBox(u.stats, container.NewGridWithColumns(4, from, to, state, newActionButton("筛选 / 刷新", filter))), container.NewHBox(newActionButton("查看完整脚本输出", u.showHistoryOutput), newActionButton("导出当前筛选 CSV", export), newActionButton("删除所选任务", func() {
		if u.selectedHistoryID == "" {
			return
		}
		id := u.selectedHistoryID
		dialog.ShowConfirm("删除历史", "永久删除所选任务及日志？", func(ok bool) {
			if ok {
				u.err(u.repo.Delete(id))
				filter()
			}
		}, u.win)
	})), nil, nil, split)
}
func (u *application) refreshHistory(f history.Filter) {
	records, err := u.repo.ListSummary(f)
	if err != nil {
		u.err(err)
		return
	}
	u.records = records
	u.selectedHistoryID = ""
	count, err := u.repo.SuccessCount()
	if err != nil {
		u.err(err)
		return
	}
	u.stats.SetText(fmt.Sprintf("累计安装成功：%d 台次  ·  当前筛选任务：%d", count, len(records)))
	u.historyTable.UnselectAll()
	u.historyTable.Refresh()
}
