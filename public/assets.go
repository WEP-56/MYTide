// Package assets embeds the shared MYTide brand assets for native clients.
package assets

import _ "embed"

// Icon is the original 1024×1024 PNG used by the desktop app and packaging.
// Android can reuse this source when its native target is added.
//
//go:embed icon.png
var Icon []byte
