package themes

import (
	"errors"
	"image/color"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func register(t *testing.T, r *Registry, d Definition) {
	t.Helper()
	if err := r.Register(d); err != nil {
		t.Fatal(err)
	}
}

func TestLazyRegistrationSharesFontResourcesAcrossManyThemes(t *testing.T) {
	r := NewRegistry("default")
	register(t, r, Definition{ID: "default", Name: "Default", Style: Style{TitleSize: 18}})
	var reads atomic.Int32
	font := Source{Key: "shared-font", Load: func() (fyne.Resource, error) { reads.Add(1); return theme.DefaultTextFont(), nil }}
	for _, id := range []ID{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel", "india", "juliet", "kilo", "lima"} {
		register(t, r, Definition{ID: id, Name: string(id), Fonts: map[FontRole]Source{Body: font, Bold: font}})
	}
	if len(r.List()) != 13 || reads.Load() != 0 {
		t.Fatal("discovery loaded unselected fonts")
	}
	if _, err := r.Prepare("default"); err != nil {
		t.Fatal(err)
	}
	if reads.Load() != 0 {
		t.Fatal("default loaded another theme's fonts")
	}
	first, err := r.Prepare("alpha")
	if err != nil {
		t.Fatal(err)
	}
	if again, err := r.Prepare("alpha"); err != nil || again != first {
		t.Fatal("prepared immutable theme was rebuilt on repeated selection")
	}
	var wg sync.WaitGroup
	for i := 0; i < 48; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := r.Prepare("bravo")
			if err != nil {
				t.Error(err)
				return
			}
			if p.Fonts[Body] != first.Fonts[Body] || p.Fonts[Bold] != first.Fonts[Body] {
				t.Error("font handles were duplicated")
			}
		}()
	}
	wg.Wait()
	if reads.Load() != 1 {
		t.Fatalf("shared font was read %d times", reads.Load())
	}
}

func TestFailedPreparationDoesNotCommitPartialResources(t *testing.T) {
	r := NewRegistry("default")
	register(t, r, Definition{ID: "default", Name: "Default"})
	var reads atomic.Int32
	font := Source{Key: "valid", Load: func() (fyne.Resource, error) { reads.Add(1); return theme.DefaultTextFont(), nil }}
	register(t, r, Definition{ID: "broken", Name: "Broken", Fonts: map[FontRole]Source{Body: font}, Textures: map[TextureRole]Source{CornerTop: File(fstest.MapFS{}, "missing.svg", "missing")}})
	if _, err := r.Prepare("broken"); err == nil {
		t.Fatal("missing resource accepted")
	}
	if len(r.resources) != 0 {
		t.Fatal("partially loaded resources retained after failure")
	}
	register(t, r, Definition{ID: "valid", Name: "Valid", Fonts: map[FontRole]Source{Body: font}})
	if _, err := r.Prepare("valid"); err != nil {
		t.Fatal(err)
	}
	if reads.Load() != 2 {
		t.Fatal("failed transaction contaminated the byte cache")
	}
}

func TestInvalidSourcesAndDefinitionsAreRejected(t *testing.T) {
	r := NewRegistry("default")
	register(t, r, Definition{ID: "default", Name: "Default"})
	for _, d := range []Definition{{ID: "default", Name: "Duplicate"}, {ID: "another", Name: "Default"}, {ID: "../bad", Name: "Bad"}, {ID: "nameless"}, {ID: "framed", Name: "Framed", Style: Style{PanelFrame: true}}} {
		if err := r.Register(d); err == nil {
			t.Fatalf("invalid definition accepted: %+v", d)
		}
	}
	for _, tc := range []struct {
		name   string
		source Source
	}{
		{"nil", Source{Key: "nil", Load: func() (fyne.Resource, error) { return nil, nil }}},
		{"error", Source{Key: "error", Load: func() (fyne.Resource, error) { return nil, errors.New("unavailable") }}},
		{"panic", Source{Key: "panic", Load: func() (fyne.Resource, error) { panic("loader") }}},
		{"corrupt", Source{Key: "corrupt", Load: func() (fyne.Resource, error) { return fyne.NewStaticResource("invalid.ttf", []byte("not a font")), nil }}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			register(t, r, Definition{ID: ID(tc.name), Name: tc.name, Fonts: map[FontRole]Source{Body: tc.source}})
			if _, err := r.Prepare(ID(tc.name)); err == nil {
				t.Fatal("invalid font source accepted")
			}
		})
	}
	if len(r.resources) != 0 {
		t.Fatal("invalid resources retained")
	}
}

func TestDefinitionsAreCopiedAndInheritDefaultVariants(t *testing.T) {
	r := NewRegistry("default")
	background := color.NRGBA{R: 20, A: 255}
	primary := color.NRGBA{B: 100, A: 255}
	register(t, r, Definition{ID: "default", Name: "Default", Style: Style{TitleSize: 18}, Light: Variant{Colors: map[fyne.ThemeColorName]color.Color{theme.ColorNameBackground: background}}, Dark: Variant{Sizes: map[fyne.ThemeSizeName]float32{theme.SizeNamePadding: 9}}})
	d := Definition{ID: "ocean", Name: "Ocean", Light: Variant{Colors: map[fyne.ThemeColorName]color.Color{theme.ColorNamePrimary: primary}}}
	register(t, r, d)
	d.Light.Colors[theme.ColorNamePrimary] = color.Black
	listing := r.List()
	listing[1].Light.Colors[theme.ColorNamePrimary] = color.White
	p, err := r.Prepare("ocean")
	if err != nil {
		t.Fatal(err)
	}
	if p.Definition.Light.Colors[theme.ColorNamePrimary] != primary || p.Definition.Light.Colors[theme.ColorNameBackground] != background || p.Definition.Dark.Sizes[theme.SizeNamePadding] != 9 || p.Definition.Style.TitleSize != 18 {
		t.Fatal("definition mutation or inheritance changed the registered appearance")
	}
}

func TestDifferentThemeFilesWithSameBasenameDoNotCollide(t *testing.T) {
	r := NewRegistry("default")
	register(t, r, Definition{ID: "default", Name: "Default"})
	for _, id := range []ID{"first", "second"} {
		key := string(id) + "/icon.svg"
		register(t, r, Definition{ID: id, Name: string(id), Icons: map[fyne.ThemeIconName]Source{theme.IconNameHome: {Key: key, Load: func() (fyne.Resource, error) { return fyne.NewStaticResource("icon.svg", []byte(key)), nil }}}})
	}
	a, err := r.Prepare("first")
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.Prepare("second")
	if err != nil {
		t.Fatal(err)
	}
	if a.Icons[theme.IconNameHome].Name() == b.Icons[theme.IconNameHome].Name() {
		t.Fatal("different themes share an ambiguous Fyne cache name")
	}
}
