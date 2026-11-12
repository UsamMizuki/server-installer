package ui

func fitBounds(width, height, left, top, right, bottom int) (x, y, w, h int) {
	margin := 16
	w = min(width, max(1, right-left-2*margin))
	h = min(height, max(1, bottom-top-2*margin))
	return left + (right-left-w)/2, top + (bottom-top-h)/2, w, h
}
