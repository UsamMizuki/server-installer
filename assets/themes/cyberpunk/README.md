# Cyberpunk 2077 theme resources

These SVGs are **self-authored approximations**, not extracted game artwork.
There are no original game textures, proprietary fonts, game code or logos in
this directory. Each icon uses a 24px grid; panel cut masks are fixed-size.
The line drawings use filled geometry so Fyne can recolor disabled, active and
hover states consistently. No dynamic textures or raster shaders are generated.

Reference records inspected in `spuddeh/cp2077-ink-archive`:

- `base/gameplay/gui/common/main_colors.inkstyle`: named color roles; HDR values
  are reference data, not copied verbatim to desktop SDR colors.
- `base/gameplay/gui/fullscreen/quest_log/journal_style.inkstyle`: QuestItem
  Default/Hover/Active, red framing and cyan active details.
- `base/gameplay/gui/widgets/scanning/atlas_scanner.inkatlas`: arrow, bar,
  corner_bar_text, corner_bar_widget, diamond.
- `base/gameplay/gui/fullscreen/game_notifications/game_notifications.inkatlas`:
  border_flex, fill_flex and bracket components.
- `base/gameplay/gui/widgets/notifications/quest_update.inkatlas`: quest_icon,
  frame_01, frame_02 and line.
- `base/gameplay/gui/world/terminals/terminal.inkstyle`: menu/window button states.

Sources:

- https://github.com/spuddeh/cp2077-ink-archive
- https://github.com/CDPR-Modding-Documentation/Cyberpunk-Modding-Docs/blob/main/modding-guides/hud-painter-resource.md
- https://wiki.redmodding.org/wolvenkit/wolvenkit-app/usage/import-export/textures
- https://github.com/WolvenKit/WolvenKit/blob/main/WolvenKit.Modkit/RED4/Uncook.cs

Fonts bundled under SIL OFL 1.1 (license files alongside the fonts):

- Rajdhani SemiBold: https://github.com/google/fonts/tree/main/ofl/rajdhani
  Used for the Latin theme preview title; Chinese interface text retains the
  existing system CJK font and its established fallback paths.
- JetBrains Mono Regular: https://github.com/JetBrains/JetBrainsMono
  Used for terminal ASCII runs. Chinese terminal runs still use the CJK font.

Future WolvenKit-extracted resources should have their own manifest recording
game version, archive/depot path, texture part, crop, export settings and source.
Do not label these approximations as original game assets. Resource lookup and
state coloring are centralized in `ui/cyberpunk_resources.go` so glyphs can be
replaced without changing pages or SSH/log/history code.
