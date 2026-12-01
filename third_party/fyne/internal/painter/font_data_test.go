package painter

import (
	"sync"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/go-text/typesetting/font"
)

type countedFont struct {
	fyne.Resource
	reads atomic.Int32
}

func (r *countedFont) Content() []byte {
	r.reads.Add(1)
	return r.Resource.Content()
}

func TestFontCacheSharesDataAcrossFacesAndAppearanceChanges(t *testing.T) {
	ClearFontCache()
	defer ClearFontCache()
	resource := &countedFont{Resource: theme.DefaultTextFont()}
	first := loadMeasureFont(resource)
	second := loadMeasureFont(resource)
	if first == second || first.Font != second.Font {
		t.Fatal("share immutable data while retaining independent font faces")
	}
	first.SetPpem(12, 18)
	if x, y := second.Ppem(); x != 0 || y != 0 {
		t.Fatal("font face settings were coupled")
	}
	for i := 0; i < 40; i++ {
		oldShaper := shaper
		ClearTextCache()
		if shaper == oldShaper {
			t.Fatal("old shaper font LRU was retained")
		}
		if loadMeasureFont(resource).Font != first.Font {
			t.Fatal("appearance change reparsed the same font")
		}
		for _, style := range []fyne.TextStyle{{}, {Bold: true}, {Italic: true}} {
			if CachedFontFace(style, resource, nil).Fonts.ResolveFace('A').Font != first.Font {
				t.Fatal("explicit font sources duplicated parsed data")
			}
		}
	}
	if resource.reads.Load() != 1 {
		t.Fatalf("font parsed %d times", resource.reads.Load())
	}
	if loadMeasureFont(theme.DefaultTextBoldFont()).Font == first.Font {
		t.Fatal("different font files must remain distinct")
	}
	ClearFontCache()
	if loadMeasureFont(resource).Font == first.Font || resource.reads.Load() != 2 {
		t.Fatal("explicit full reset did not invalidate parsed data")
	}
}

func TestFontCacheConcurrentParseOnce(t *testing.T) {
	ClearFontCache()
	defer ClearFontCache()
	resource := &countedFont{Resource: theme.DefaultTextFont()}
	var faces [8]*font.Face
	var wg sync.WaitGroup
	for i := range faces {
		wg.Add(1)
		go func() { defer wg.Done(); faces[i] = loadMeasureFont(resource) }()
	}
	wg.Wait()
	for i := 1; i < len(faces); i++ {
		if faces[i] == faces[0] || faces[i].Font != faces[0].Font {
			t.Fatal("concurrent callers did not share data with independent faces")
		}
	}
	if resource.reads.Load() != 1 {
		t.Fatal("concurrent loading parsed the font more than once")
	}
}
