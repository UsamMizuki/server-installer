package ui

import "fyne.io/fyne/v2"

// Cards expand to fill the row, with additional columns on wider windows.
type templateGrid struct{ columns int }

const templateCardWidth float32 = 320
const templateCardGap float32 = 16

func (g *templateGrid) MinSize(objects []fyne.CanvasObject) fyne.Size {
	columns := max(1, g.columns)
	var height float32
	for row := 0; row < len(objects); row += columns {
		var rowHeight float32
		for col := row; col < min(row+columns, len(objects)); col++ {
			rowHeight = fyne.Max(rowHeight, objects[col].MinSize().Height)
		}
		if row > 0 {
			height += templateCardGap
		}
		height += rowHeight
	}
	return fyne.NewSize(templateCardWidth, height)
}

func (g *templateGrid) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	g.columns = max(1, int((size.Width+templateCardGap)/(templateCardWidth+templateCardGap)))
	g.columns = min(g.columns, max(1, len(objects)))
	width := (size.Width - float32(g.columns-1)*templateCardGap) / float32(g.columns)
	var y float32
	for row := 0; row < len(objects); row += g.columns {
		var height float32
		for col := row; col < min(row+g.columns, len(objects)); col++ {
			objects[col].Resize(fyne.NewSize(width, objects[col].MinSize().Height))
			height = fyne.Max(height, objects[col].MinSize().Height)
		}
		for col := row; col < min(row+g.columns, len(objects)); col++ {
			objects[col].Move(fyne.NewPos(float32(col-row)*(width+templateCardGap), y))
			objects[col].Resize(fyne.NewSize(width, height))
		}
		y += height + templateCardGap
	}
}
