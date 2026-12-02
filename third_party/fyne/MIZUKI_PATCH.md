# Local Fyne font-cache fix

The local menu layout also uses a shared row height (at least 44 logical pixels)
for all visible menu items, snapping row heights and gaps to the canvas pixel grid,
while preserving separator heights. Menu labels and shortcut text are vertically
centred. This prevents Chinese and Latin fallback-font metrics from producing
different hover/highlight heights in one dropdown. Regression coverage lives in
the application's `ui/select_field_test.go`.

Source: `fyne.io/fyne/v2 v2.8.2`, copied from the Go module cache.
The upstream `LICENSE`, font licenses, runtime sources and embedded assets are
preserved. Upstream tests, test fixtures, command-line tools and demo artwork are
omitted. This is a nested Go module selected by the root `go.mod` replace rule;
normal Go builds and both platform build scripts use it automatically.

The initial runtime source change is in `internal/painter/font.go`:
cache themed font faces by `(TextStyle, font resource)` instead of
`(TextStyle, theme scope ID)`. Fyne assigns a new scope ID when a ThemeOverride
refreshes, even when its font is unchanged. With large CJK fonts this retained
many copies of parsed font tables and glyph data. Colour and size overrides now
share the parsed faces, while different font resources and styles stay distinct.
Theme changes now use `ClearTextCache` in the GLFW/mobile and test drivers.
It invalidates layout and mutable faces while retaining the shared immutable
font data in `internal/painter/font_data.go`. It also resets Harfbuzz's separate
font LRU, which otherwise retains old parsed models after cache invalidation.
`ClearFontCache` remains the explicit full reset for initialization and tests.
This restores the previously verified theme-switch memory fix without changing
the application's original settings page, theme definitions or font loading.

`docs/patches/fyne-font-cache.patch` in the application repository contains the
initial scope-cache diff against the upstream module. Additional regression
tests for appearance invalidation and concurrent parsing are in
`internal/painter/font_data_test.go`.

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

`TestThemeSwitchMemoryProfile` in the application's UI tests exercises the
original settings dropdown for 40 switches. Set `MIZUKI_MEMORY_PROFILE=1` and
run this test alone in a fresh process. It checks that the post-GC heap stays
within 32 MiB of the warm font set. This supplements the idle-page profile and
does not assert a native process working-set size.
