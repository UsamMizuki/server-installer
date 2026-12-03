package ui

import "fyne.io/fyne/v2"

// Cards use additional columns on wider windows. Compact cards fill the shortest column first.
type templateGrid struct {
	columns int
	compact bool
}

const templateCardWidth float32 = 320
const templateCardGap float32 = 16
const compactCardMaxWidth float32 = 420

func (g *templateGrid) MinSize(objects []fyne.CanvasObject) fyne.Size {
	columns := max(1, g.columns)
	if g.compact {
		return fyne.NewSize(templateCardWidth, compactCardPositions(objects, columns, nil))
	}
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
	if g.compact {
		g.columns = min(3, g.columns)
	}
	width := (size.Width - float32(g.columns-1)*templateCardGap) / float32(g.columns)
	if g.compact {
		width = min(width, compactCardMaxWidth)
		compactCardPositions(objects, g.columns, func(card fyne.CanvasObject, column int, top, height float32) {
			card.Move(fyne.NewPos(float32(column)*(width+templateCardGap), top))
			card.Resize(fyne.NewSize(width, height))
		})
		return
	}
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

func compactCardPositions(objects []fyne.CanvasObject, columns int, place func(fyne.CanvasObject, int, float32, float32)) float32 {
	bottoms := make([]float32, columns)
	var height float32
	for _, card := range objects {
		column := 0
		for i := 1; i < len(bottoms); i++ {
			if bottoms[i] < bottoms[column] {
				column = i
			}
		}
		cardHeight := card.MinSize().Height
		if place != nil {
			place(card, column, bottoms[column], cardHeight)
		}
		bottom := bottoms[column] + cardHeight
		height = max(height, bottom)
		bottoms[column] = bottom + templateCardGap
	}
	return height
}
