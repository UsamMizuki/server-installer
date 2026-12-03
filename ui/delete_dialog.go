package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func newDeleteDialog(parent fyne.Window, title, message string, onDelete func()) *dialog.CustomDialog {
	icon := widget.NewIcon(theme.NewErrorThemedResource(theme.DeleteIcon()))
	mark := container.NewVBox(container.New(layout.NewCustomPaddedLayout(4, 0, 0, 0),
		container.NewGridWrap(fyne.NewSquareSize(28), icon)))
	text := widget.NewLabel(message)
	text.Wrapping = fyne.TextWrapWord
	content := container.NewBorder(nil, nil, mark, nil, text)
	body := newVScroll(content)
	body.SetMinSize(fyne.NewSize(0, 56))
	prompt := dialog.NewCustomWithoutButtons(title, body, parent)
	cancel := widget.NewButton("取消", prompt.Hide)
	remove := widget.NewButton("确认删除", func() {
		prompt.Hide()
		onDelete()
	})
	remove.Importance = widget.DangerImportance
	prompt.SetButtons([]fyne.CanvasObject{cancel, remove})
	prompt.Resize(fyne.NewSize(440, prompt.MinSize().Height))
	return prompt
}
