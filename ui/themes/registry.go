package themes

import (
	"fmt"
	"image/color"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"golang.org/x/image/font/sfnt"
)

// Registry retains definitions and shared resource bytes. It does not eagerly
// load registered themes or own UI widgets, font faces, or native textures.
type Registry struct {
	mu          sync.Mutex
	fallback    ID
	definitions map[ID]Definition
	resources   map[string]fyne.Resource
	prepared    map[ID]*Prepared
}

func NewRegistry(fallback ID) *Registry {
	return &Registry{fallback: fallback, definitions: make(map[ID]Definition), resources: make(map[string]fyne.Resource), prepared: make(map[ID]*Prepared)}
}

var validID = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

func (r *Registry) Register(d Definition) error {
	if !validID.MatchString(string(d.ID)) || strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("theme requires a valid ID and display name")
	}
	for _, v := range []Variant{d.Light, d.Dark} {
		for name, c := range v.Colors {
			if c == nil {
				return fmt.Errorf("theme %s has nil color %s", d.ID, name)
			}
		}
		for region, colors := range v.Regions {
			for name, c := range colors {
				if c == nil {
					return fmt.Errorf("theme %s has nil color %s in region %s", d.ID, name, region)
				}
			}
		}
		for name, size := range v.Sizes {
			if size < 0 || math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
				return fmt.Errorf("theme %s has invalid size %s", d.ID, name)
			}
		}
	}
	if d.Style.TitleSize < 0 || math.IsNaN(float64(d.Style.TitleSize)) || math.IsInf(float64(d.Style.TitleSize), 0) {
		return fmt.Errorf("theme %s has invalid title size", d.ID)
	}
	for _, s := range sources(d) {
		if s.Key == "" || s.Load == nil {
			return fmt.Errorf("theme %s has invalid resource source", d.ID)
		}
	}
	if (d.Style.PanelFrame && (d.Textures[CornerTop].Load == nil || d.Textures[CornerBottom].Load == nil)) || (d.Style.ButtonOutline && d.Textures[CornerBottom].Load == nil) {
		return fmt.Errorf("theme %s is missing decoration textures", d.ID)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.definitions[d.ID]; exists {
		return fmt.Errorf("theme %s is already registered", d.ID)
	}
	for _, other := range r.definitions {
		if other.Name == d.Name {
			return fmt.Errorf("theme name %q is already registered", d.Name)
		}
	}
	r.definitions[d.ID] = clone(d)
	return nil
}

func (r *Registry) Lookup(id ID) (Definition, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.definitions[id]
	return clone(d), ok
}
func (r *Registry) List() []Definition {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Definition, 0, len(r.definitions))
	for _, d := range r.definitions {
		out = append(out, clone(d))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID == r.fallback {
			return true
		}
		if out[j].ID == r.fallback {
			return false
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (r *Registry) Prepare(id ID) (*Prepared, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if prepared := r.prepared[id]; prepared != nil {
		return prepared, nil
	}
	d, ok := r.definitions[id]
	if !ok {
		return nil, fmt.Errorf("unknown theme %q", id)
	}
	base, ok := r.definitions[r.fallback]
	if !ok {
		return nil, fmt.Errorf("fallback theme %q is missing", r.fallback)
	}
	d = merge(base, d)
	// Commit the byte cache only after every source succeeds. A failed load
	// cannot retain a partially loaded set or change the active UI theme.
	pending := make(map[string]fyne.Resource)
	load := func(s Source) (fyne.Resource, error) {
		if resource := r.resources[s.Key]; resource != nil {
			return resource, nil
		}
		if resource := pending[s.Key]; resource != nil {
			return resource, nil
		}
		resource, err := loadSource(s)
		if err != nil {
			return nil, err
		}
		pending[s.Key] = resource
		return resource, nil
	}
	p := &Prepared{Definition: d, Fonts: make(map[FontRole]fyne.Resource), Icons: make(map[fyne.ThemeIconName]fyne.Resource), Textures: make(map[TextureRole]fyne.Resource)}
	for role, s := range d.Fonts {
		v, err := load(s)
		if err != nil {
			return nil, fmt.Errorf("theme %s font %s: %w", id, role, err)
		}
		if f, err := sfnt.Parse(v.Content()); err != nil || f.NumGlyphs() == 0 {
			return nil, fmt.Errorf("theme %s font %s is not a valid SFNT font", id, role)
		}
		p.Fonts[role] = v
	}
	for role, s := range d.Icons {
		v, err := load(s)
		if err != nil {
			return nil, fmt.Errorf("theme %s icon %s: %w", id, role, err)
		}
		p.Icons[role] = v
	}
	for role, s := range d.Textures {
		v, err := load(s)
		if err != nil {
			return nil, fmt.Errorf("theme %s texture %s: %w", id, role, err)
		}
		p.Textures[role] = v
	}
	for key, v := range pending {
		r.resources[key] = v
	}
	r.prepared[id] = p
	return p, nil
}

func loadSource(s Source) (resource fyne.Resource, err error) {
	defer func() {
		if value := recover(); value != nil {
			resource = nil
			err = fmt.Errorf("resource %s panicked: %v", s.Key, value)
		}
	}()
	resource, err = s.Load()
	if err != nil {
		return nil, err
	}
	if resource == nil || resource.Name() == "" {
		return nil, fmt.Errorf("resource %s is empty", s.Key)
	}
	data := resource.Content()
	if len(data) == 0 {
		return nil, fmt.Errorf("resource %s is empty", s.Key)
	}
	// Fyne's metrics and SVG caches also use Resource.Name. Namespace custom
	// loaders by the same key as the byte cache to avoid cross-theme collisions.
	if resource.Name() != s.Key {
		resource = fyne.NewStaticResource(s.Key, data)
	}
	return resource, nil
}

func sources(d Definition) []Source {
	var out []Source
	for _, s := range d.Fonts {
		out = append(out, s)
	}
	for _, s := range d.Icons {
		out = append(out, s)
	}
	for _, s := range d.Textures {
		out = append(out, s)
	}
	return out
}
func copyMap[K comparable, V any](m map[K]V) map[K]V {
	out := make(map[K]V, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
func cloneVariant(v Variant) Variant {
	v.Colors = copyMap(v.Colors)
	v.Sizes = copyMap(v.Sizes)
	v.Regions = copyMap(v.Regions)
	for key, m := range v.Regions {
		v.Regions[key] = copyMap(m)
	}
	return v
}
func clone(d Definition) Definition {
	d.Light = cloneVariant(d.Light)
	d.Dark = cloneVariant(d.Dark)
	d.Fonts = copyMap(d.Fonts)
	d.Icons = copyMap(d.Icons)
	d.Textures = copyMap(d.Textures)
	return d
}
func mergeMap[K comparable, V any](base, override map[K]V) map[K]V {
	out := copyMap(base)
	for k, v := range override {
		out[k] = v
	}
	return out
}
func mergeVariant(base, v Variant) Variant {
	out := Variant{Colors: mergeMap(base.Colors, v.Colors), Sizes: mergeMap(base.Sizes, v.Sizes), Regions: make(map[Region]map[fyne.ThemeColorName]color.Color)}
	for region, colors := range base.Regions {
		out.Regions[region] = copyMap(colors)
	}
	for region, colors := range v.Regions {
		out.Regions[region] = mergeMap(out.Regions[region], colors)
	}
	return out
}
func merge(base, d Definition) Definition {
	d.Light = mergeVariant(base.Light, d.Light)
	d.Dark = mergeVariant(base.Dark, d.Dark)
	d.Fonts = mergeMap(base.Fonts, d.Fonts)
	d.Icons = mergeMap(base.Icons, d.Icons)
	d.Textures = mergeMap(base.Textures, d.Textures)
	if d.PreviewText == "" {
		d.PreviewText = d.Name
	}
	if d.Style.TitleSize == 0 {
		d.Style.TitleSize = base.Style.TitleSize
	}
	return d
}
