package ui

import (
	"image/color"
	"math"
	"testing"
)

func paletteContrast(a, b color.NRGBA) float64 {
	luminance := func(c color.NRGBA) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}

func TestPaletteReadabilityAndSurfaceSeparation(t *testing.T) {
	for name, p := range map[string]*materialPalette{"light": &sakuraLight, "dark": &sakuraDark, "cyberpunk": &cyberpunkPalette} {
		t.Run(name, func(t *testing.T) {
			separationFG, separationBG, separationMinimum := p.surface, p.background, 1.15
			// Default cards separate by tone; Cyberpunk panels use visible frames.
			if name == "cyberpunk" {
				separationFG, separationBG, separationMinimum = p.outlineVariant, p.surface, 1.5
			}
			for _, pair := range []struct {
				name    string
				fg, bg  color.NRGBA
				minimum float64
			}{
				{"body on card", p.onSurface, p.surface, 4.5},
				{"secondary on card", p.onSurfaceVariant, p.surface, 4.5},
				{"secondary on workspace", p.onSurfaceVariant, p.background, 4.5},
				{"primary action", p.onPrimary, p.primary, 4.5},
				{"secondary action", p.onSurface, p.surfaceContainer, 4.5},
				{"navigation selection", p.onSurface, p.primaryContainer, 4.5},
				{"input text", p.onSurface, p.input, 4.5},
				{"input boundary", p.outline, p.input, 3},
				{"success", p.onStatus, p.success, 4.5},
				{"warning", p.onStatus, p.warning, 4.5},
				{"error", p.onStatus, p.error, 4.5},
				// An internal regression threshold for visibly distinct surfaces.
				{"panel separation", separationFG, separationBG, separationMinimum},
			} {
				if ratio := paletteContrast(pair.fg, pair.bg); ratio < pair.minimum {
					t.Errorf("%s: contrast %.2f < %.2f", pair.name, ratio, pair.minimum)
				}
			}
		})
	}
}
