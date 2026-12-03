package ui

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2/theme"
	"server-installer/ui/themes"
)

func (p *thinProgress) drawPlanSegments(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	background := color.NRGBAModel.Convert(theme.ColorForWidget(themes.PlanProgressBackground, p)).(color.NRGBA)
	track := color.NRGBAModel.Convert(theme.ColorForWidget(themes.PlanProgressTrack, p)).(color.NRGBA)
	fill := color.NRGBAModel.Convert(theme.ColorForWidget(themes.PlanProgressFill, p)).(color.NRGBA)
	highlight := color.NRGBAModel.Convert(theme.ColorForWidget(themes.PlanProgressHighlight, p)).(color.NRGBA)
	border := mixProgressColor(highlight, background, 0.45)

	unit := max(1, h/12)
	padding, cut, segment := 2*unit, 4*unit, 11*unit
	innerWidth := max(0, w-2*padding)
	filled := padding + int(math.Round(p.value*float64(innerWidth)))
	scanning := p.phase > 0 && p.phase < 1
	scan := padding + int(float32(filled-padding)*p.phase)
	if scanning {
		pulse := math.Sin(float64(p.phase) * math.Pi * 5)
		fill = mixProgressColor(fill, background, (pulse*pulse)*0.13*(1-float64(p.phase)))
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			corner := min(x+y, w+h-2-x-y)
			if corner < cut {
				continue
			}
			ink := background
			switch {
			case x < unit || y < unit || x >= w-unit || y >= h-unit || corner < cut+unit:
				ink = border
			case x >= padding && x < w-padding && y >= padding && y < h-padding &&
				(x-padding)%segment < segment-unit:
				ink = track
				if x < filled {
					ink = fill
					if scanning && x >= scan-3*unit && x < scan+unit {
						ink = highlight
					}
				}
			}
			img.SetNRGBA(x, y, ink)
		}
	}
	return img
}

func mixProgressColor(a, b color.NRGBA, amount float64) color.NRGBA {
	return color.NRGBA{
		R: uint8(float64(a.R)*(1-amount) + float64(b.R)*amount),
		G: uint8(float64(a.G)*(1-amount) + float64(b.G)*amount),
		B: uint8(float64(a.B)*(1-amount) + float64(b.B)*amount),
		A: 255,
	}
}
