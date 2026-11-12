package ui

import "math"

// Fyne logical coordinates to native client pixels, including custom DPI scales.
func imePixelPosition(x, y, height, canvasW, canvasH float32, clientW, clientH int) (int32, int32, int32) {
	if canvasW <= 0 || canvasH <= 0 {
		return 0, 0, 1
	}
	sx := float32(clientW) / canvasW
	sy := float32(clientH) / canvasH
	return int32(math.Round(float64(max(0, min(float32(clientW-1), x*sx))))), int32(math.Round(float64(max(0, min(float32(clientH-1), y*sy))))), int32(max(1, float32(math.Round(float64(height*sy)))))
}
