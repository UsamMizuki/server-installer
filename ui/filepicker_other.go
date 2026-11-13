//go:build !windows

package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// Fyne's FileOpen is single-select. Offer a virtualized checkbox list on
// platforms without the Windows native multi-select dialog, with no extra apps.
func showAttachmentPicker(parent fyne.Window, done func([]string, error)) {
	directory, err := os.UserHomeDir()
	if err != nil {
		done(nil, err)
		return
	}
	selected := map[string]bool{}
	var files []string
	location := widget.NewLabel(directory)
	location.Truncation = fyne.TextTruncateEllipsis
	count := widget.NewLabel("已选 0 个文件")
	list := widget.NewList(func() int { return len(files) }, func() fyne.CanvasObject {
		return widget.NewCheck("", nil)
	}, func(i widget.ListItemID, object fyne.CanvasObject) {
		p := files[i]
		check := object.(*widget.Check)
		check.OnChanged = nil
		check.SetText(filepath.Base(p))
		check.SetChecked(selected[p])
		check.OnChanged = func(value bool) {
			if value {
				selected[p] = true
			} else {
				delete(selected, p)
			}
			count.SetText(fmt.Sprintf("已选 %d 个文件", len(selected)))
		}
	})
	load := func(path string) error {
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		files = nil
		for _, entry := range entries {
			info, err := entry.Info()
			if err == nil && info.Mode().IsRegular() {
				files = append(files, filepath.Join(path, entry.Name()))
			}
		}
		directory = path
		location.SetText(directory)
		list.UnselectAll()
		list.Refresh()
		return nil
	}
	if err = load(directory); err != nil {
		done(nil, err)
		return
	}
	chooseDirectory := widget.NewButton("选择目录", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, parent)
				return
			}
			if uri != nil {
				if err := load(uri.Path()); err != nil {
					dialog.ShowError(err, parent)
				}
			}
		}, parent)
	})
	all := widget.NewButton("全选当前目录", func() {
		for _, p := range files {
			selected[p] = true
		}
		count.SetText(fmt.Sprintf("已选 %d 个文件", len(selected)))
		list.Refresh()
	})
	clearButton := widget.NewButton("清空选择", func() {
		clear(selected)
		count.SetText("已选 0 个文件")
		list.Refresh()
	})
	content := container.NewBorder(container.NewBorder(nil, nil, chooseDirectory, nil, location), container.NewHBox(all, clearButton, count), nil, nil, list)
	d := dialog.NewCustomConfirm("批量添加附件", "添加所选", "取消", content, func(ok bool) {
		var paths []string
		if ok {
			for p := range selected {
				paths = append(paths, p)
			}
			sort.Strings(paths)
		}
		done(paths, nil)
	}, parent)
	d.Resize(fyne.NewSize(760, 500))
	d.Show()
}
