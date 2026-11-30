package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// A cool neutral canvas and ink text carry the content. Indigo actions and
// mint secondary containers provide restrained, game-inspired accents.
type materialPalette struct {
	background, surface, surfaceContainer, input         color.NRGBA
	onSurface, onSurfaceVariant, outline, outlineVariant color.NRGBA
	primary, onPrimary, primaryContainer                 color.NRGBA
	focus, hover, scrollbar, shadow                      color.NRGBA
	error, success, warning, onStatus                    color.NRGBA
}

func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

var sakuraLight = materialPalette{
	background: rgb(0xE9ECF3), surface: rgb(0xFFFFFF),
	surfaceContainer: rgb(0xD7F4EF), input: rgb(0xF1F4F9),
	onSurface: rgb(0x35374F), onSurfaceVariant: rgb(0x636A82),
	outline: rgb(0x7C89A3), outlineVariant: rgb(0xD6DEEC),
	primary: rgb(0x4B59D3), onPrimary: rgb(0xFFFFFF), primaryContainer: rgb(0xE2E8FF),
	focus:     color.NRGBA{R: 75, G: 89, B: 211, A: 40},
	hover:     color.NRGBA{R: 75, G: 89, B: 211, A: 18},
	scrollbar: rgb(0x9CAACA), shadow: color.NRGBA{R: 49, G: 65, B: 106, A: 20},
	error: rgb(0xB3261E), success: rgb(0x286346), warning: rgb(0x805600), onStatus: rgb(0xFFFFFF),
}

var sakuraDark = materialPalette{
	background: rgb(0x171B29), surface: rgb(0x272D40),
	surfaceContainer: rgb(0x284C51), input: rgb(0x1D2435),
	onSurface: rgb(0xEAF0FF), onSurfaceVariant: rgb(0xB8C3DB),
	outline: rgb(0x8B9AB6), outlineVariant: rgb(0x44516B),
	primary: rgb(0xB2BDFF), onPrimary: rgb(0x222F77), primaryContainer: rgb(0x37446E),
	focus:     color.NRGBA{R: 178, G: 189, B: 255, A: 40},
	hover:     color.NRGBA{R: 234, G: 240, B: 255, A: 18},
	scrollbar: rgb(0x7F91B5), shadow: color.NRGBA{A: 55},
	error: rgb(0xFFB4AB), success: rgb(0x9DD5AF), warning: rgb(0xF3C66D), onStatus: rgb(0x1D2435),
}

func paletteFor(variant fyne.ThemeVariant) *materialPalette {
	if variant == theme.VariantDark {
		return &sakuraDark
	}
	return &sakuraLight
}
