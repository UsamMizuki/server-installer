package assets

import "embed"

//go:embed icon.png
var Icon []byte

// Material Symbols Rounded, distributed under Apache-2.0.
//
//go:embed material-symbols/*.svg material-symbols/LICENSE
var MaterialSymbols embed.FS
