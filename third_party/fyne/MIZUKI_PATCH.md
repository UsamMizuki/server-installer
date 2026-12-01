# Local Fyne font-cache fix

Source: `fyne.io/fyne/v2 v2.8.2`, copied from the Go module cache.
The upstream `LICENSE`, font licenses, runtime sources and embedded assets are
preserved. Upstream tests, test fixtures, command-line tools and demo artwork are
omitted. This is a nested Go module selected by the root `go.mod` replace rule;
normal Go builds and both platform build scripts use it automatically.

The only runtime source change is in `internal/painter/font.go`:
cache themed font faces by `(TextStyle, font resource)` instead of
`(TextStyle, theme scope ID)`. Fyne assigns a new scope ID when a ThemeOverride
refreshes, even when its font is unchanged. With large CJK fonts this retained
many copies of parsed font tables and glyph data. Colour and size overrides now
share the parsed faces, while different font resources and styles stay distinct.
Existing theme-change cache invalidation is preserved.

`docs/patches/fyne-font-cache.patch` in the application repository contains the
runtime diff against the upstream module. The new regression tests are in
`internal/painter/font_cache_resource_test.go`.

Run from the application root:

```text
go test fyne.io/fyne/v2/internal/painter -run TestFontCache -count=1
go test ./...
```

For the opt-in empty-database memory profile, set `MIZUKI_MEMORY_PROFILE=1` and
`MIZUKI_MEMORY_ROUNDS=3`, then run:

```text
go test ./ui -run ^TestIdleMemoryProfile$ -count=1 -v -memprofile .build/idle-fixed.pprof
```

On Windows with Microsoft YaHei, the software-renderer test's post-GC heap fell
from 1,157 MiB to about 202 MiB after visiting all seven pages, and stayed near
202 MiB over three rounds. These are Go heap measurements, not native GUI
process working-set measurements.

When upgrading Fyne, first check whether upstream fixes this cache identity,
then re-run the regression and memory tests before removing this local copy.
