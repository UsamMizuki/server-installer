# Cyberpunk 2077 theme implementation

## Current architecture

The theme extension framework is documented in [THEME_FRAMEWORK.md](THEME_FRAMEWORK.md).
The following report preserves the original Cyberpunk implementation and validation history;
its old source filenames are historical. Current theme-specific definitions live in
`ui/theme_definition_cyberpunk.go`, with shared rendering in `ui/theme_frame.go`
and `ui/terminal_log.go`.

## Scope and preserved behavior

Local branch: `feature/cyberpunk-2077`. The default UI baseline is commit
`240bb33`. No changes to `internal/`, SQL schemas, template formats, SSH/SFTP,
worker scheduling, timeout/cancel/retry behavior, log spooling or CSV export.
The seven navigation destinations, form steps, template grid and split panels
are retained. The appearance setting and theme preview are new.

This is a resource-informed visual approximation, not a pixel-exact recreation.
Neither the game nor WolvenKit is installed. Original texture extraction and
game-in-engine comparison have therefore not been performed.

## Architecture

- `ui/theme_manager.go`: validates theme IDs, stores `appearance.theme`, and
  installs an immutable copy through Fyne `SetTheme` on the UI thread. It does
  not rebuild pages or interact with any running task. The existing
  `appearance.dark` preference is preserved when Cyberpunk forces a dark look.
- `ui/cyberpunk_tokens.go`: central tokens and regional scopes. Menu: yellow
  primary; configuration/terminal: cyan primary; scanner: cyan borders and
  active selection; archive: red primary and cyan active selection. Paragraphs
  remain readable off-white, rather than coloring every text block red/yellow.
- `ui/theme.go`: native inputs, selection controls, menus and dialogs share the
  palette, square geometry and CJK fallback. No extra GUI framework is used.
- `ui/panel_card.go`, `ui/cyber_frame.go`: native card layout is retained; in
  Cyberpunk only, shadows/radii give way to segmented lines, fixed-size cuts
  and local highlights. Defaults keep their original surface and soft shadow.
- `ui/action_button.go`: extends native Fyne Button behavior with a thin frame
  and local cut. Native focus, hover, tap, disabled and keyboard behavior remain
  available. Cancel/delete labels receive warning framing only in Cyberpunk.
- `ui/material_icons.go`, `ui/cyberpunk_resources.go`: existing resource objects
  resolve their glyph against the active theme, including already-open pages.
- `ui/cyber_log.go`: CyberLog decorates the existing virtual list, provides the
  actual selected source and preview-copy action, and distinguishes explicit
  timestamp/level/event fields without changing or inventing log content.
  Unstructured stdout remains unstructured. It owns no worker or refresh timer.
- `ui/terminal_row.go`: ASCII/CJK cell alignment, 300-character preview lines,
  bounded runs and list virtualization remain; explicit metadata gains colors.

## Page and dialog mapping

| Page | Reference vocabulary | Preserved structure |
| --- | --- | --- |
| Templates | Inventory item properties and menu actions | Responsive grid and actions |
| Custom installation | Configuration/equipment details | Four steps, fields, file picker |
| Template creation | Terminal configuration | Three tabs and save workflow |
| Execution | Task HUD, transfer and terminal | Batch bar, server/upload panes, log |
| Check | Scanner target and result data | Command toolbar, targets and output |
| History | Journal/archive | Filter/table, grouped details and full log |
| Settings | Game configuration | Existing settings plus appearance preview |

Native Fyne dialogs inherit the active global palette and input geometry.
Template forms and log views retain their component scopes. The app uses its
existing Fyne file picker; no system file picker replacement was introduced.

## Resource provenance

See `assets/themes/cyberpunk/README.md` for exact reference records and font
licenses. All SVGs are self-authored. No original game texture, font or UI
controller is claimed to be bundled. UI JSON/atlas definitions were examined
to distinguish state-driven red/cyan journal and scanner behavior from menu
yellow. The supplied desktop colors are SDR approximations, not direct HDR
color conversion.

## Visual review and tests

`TestThemeCapture` is opt-in through `MIZUKI_THEME_CAPTURE`. It creates only
temporary synthetic records and uses a mock Check executor; it never connects
to a server. Seven page screenshots use the same 1180x780 window and fixture
data. Captures are under `.build/cyberpunk-review/before` and `after`.

Tests cover preference persistence, returning to default colors/sizes/glyphs,
theme switching during simultaneously active mock installation and Check,
unmodified raw log text, bounded/virtual log previews and existing application
tests. Windows is the only build/verification target for this iteration, as
requested. No WSL, Linux cross-build or Ubuntu runtime validation is performed.

## Verification results

- Windows `build.ps1`: full tests and native GUI EXE build passed.
- `go test -race ./internal/...`: all internal packages passed.
- Active-task test: a mock installation and Check both continued across three
  theme switches and finished successfully. No live server was used.
- Default regression: the six non-settings pages have zero differing pixels
  against the pre-change 1180x780 captures. Settings intentionally adds theme UI.
- Metadata parsing benchmark: about 5.6 microseconds per representative line on
  the local i5-8250U. This is not a whole-application performance claim.
- Open-dialog theme update, keyboard/disabled button behavior, log preservation
  and palette readability tests passed.
- Review report: `.build/cyberpunk-review/index.html`, seven before/after pairs
  plus dialog and command-management captures. These use the Fyne software
  test driver; native GPU/desktop interaction is not certified by screenshots.
- Not verified: Ubuntu/Linux, real SSH server load, or an in-game pixel-exact
  comparison. These are not prerequisites to trying this local Windows build.

Additional visual checks: 960x640 templates/settings/execution/Check and
680x640 template grid. The upload HUD uses a percentage-only readout when
its original MB text does not fit; defaults retain the original formatter.

## Changed file inventory

- `assets/themes/cyberpunk/JetBrainsMono-OFL.txt`
- `assets/themes/cyberpunk/JetBrainsMono-Regular.ttf`
- `assets/themes/cyberpunk/README.md`
- `assets/themes/cyberpunk/Rajdhani-OFL.txt`
- `assets/themes/cyberpunk/Rajdhani-SemiBold.ttf`
- `assets/themes/cyberpunk/add.svg`
- `assets/themes/cyberpunk/close.svg`
- `assets/themes/cyberpunk/configuration.svg`
- `assets/themes/cyberpunk/confirm.svg`
- `assets/themes/cyberpunk/copy.svg`
- `assets/themes/cyberpunk/cut-bottom.svg`
- `assets/themes/cyberpunk/cut-top.svg`
- `assets/themes/cyberpunk/delete.svg`
- `assets/themes/cyberpunk/download.svg`
- `assets/themes/cyberpunk/execute.svg`
- `assets/themes/cyberpunk/folder.svg`
- `assets/themes/cyberpunk/inventory.svg`
- `assets/themes/cyberpunk/journal.svg`
- `assets/themes/cyberpunk/retry.svg`
- `assets/themes/cyberpunk/scanner.svg`
- `assets/themes/cyberpunk/settings.svg`
- `assets/themes/cyberpunk/upload.svg`
- `assets/themes/embed.go`
- `build.ps1`
- `docs/CYBERPUNK_THEME.md`
- `ui/action_button.go`
- `ui/app.go`
- `ui/appearance_test.go`
- `ui/auth_fields.go`
- `ui/check_page.go`
- `ui/check_settings.go`
- `ui/cyber_frame.go`
- `ui/cyber_log.go`
- `ui/cyber_log_test.go`
- `ui/cyberpunk_resources.go`
- `ui/cyberpunk_tokens.go`
- `ui/execution_page.go`
- `ui/history_output.go`
- `ui/history_page.go`
- `ui/material.go`
- `ui/material_icons.go`
- `ui/navigation_theme.go`
- `ui/palette_test.go`
- `ui/panel_card.go`
- `ui/settings_page.go`
- `ui/status_label.go`
- `ui/task_page.go`
- `ui/template_pages.go`
- `ui/terminal_row.go`
- `ui/theme.go`
- `ui/theme_capture_test.go`
- `ui/theme_manager.go`
- `ui/theme_manager_test.go`
- `ui/theme_sample_title.go`
- `ui/upload_progress.go`
