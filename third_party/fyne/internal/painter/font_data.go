package painter

import (
	"bytes"
	"sync"

	"fyne.io/fyne/v2"
	"github.com/go-text/typesetting/font"
)

var fontDataCache = struct {
	sync.Mutex
	models map[fyne.Resource]*font.Font
}{models: make(map[fyne.Resource]*font.Font)}

func loadMeasureFont(resource fyne.Resource) *font.Face {
	fontDataCache.Lock()
	defer fontDataCache.Unlock()
	if model := fontDataCache.models[resource]; model != nil {
		// Parsed tables are immutable; face settings and glyph caches are not.
		return font.NewFace(model)
	}
	face, err := font.ParseTTF(bytes.NewReader(resource.Content()))
	if err != nil {
		fyne.LogError("font load error", err)
		return nil
	}
	fontDataCache.models[resource] = face.Font
	return face
}

func clearFontData() {
	fontDataCache.Lock()
	clear(fontDataCache.models)
	fontDataCache.Unlock()
}
