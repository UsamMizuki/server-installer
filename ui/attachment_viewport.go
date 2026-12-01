package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Give attachments useful space even when empty, grow with the wrapped list,
// then scroll within the list instead of continually stretching the editor.
type attachmentViewport struct {
	widget.BaseWidget
	label  *widget.Label
	scroll *container.Scroll
}

func newAttachmentViewport(label *widget.Label) *attachmentViewport {
	v := &attachmentViewport{label: label, scroll: newVScroll(label)}
	v.ExtendBaseWidget(v)
	return v
}
func (v *attachmentViewport) CreateRenderer() fyne.WidgetRenderer {
	return &attachmentViewportRenderer{view: v}
}

type attachmentViewportRenderer struct{ view *attachmentViewport }

func (r *attachmentViewportRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.view.scroll}
}
func (r *attachmentViewportRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, fyne.Min(220, fyne.Max(96, r.view.label.MinSize().Height)))
}
func (r *attachmentViewportRenderer) Layout(s fyne.Size) { r.view.scroll.Resize(s) }
func (r *attachmentViewportRenderer) Refresh()           { r.view.scroll.Refresh(); r.Layout(r.view.Size()) }
func (r *attachmentViewportRenderer) Destroy()           {}
