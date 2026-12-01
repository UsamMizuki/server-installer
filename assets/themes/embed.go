package themes

import "embed"

// Resources contains only self-authored vectors and OFL-licensed fonts.
// No extracted game textures or proprietary game fonts are bundled.
//
//go:embed */*
var Resources embed.FS
