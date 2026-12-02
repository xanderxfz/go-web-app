// Package assets embeds the web assets (static files and HTML templates)
// into the binary, so the application runs without a working directory.
package assets

import "embed"

// Static contains the files under static/.
//
//go:embed static
var Static embed.FS

// Templates contains the files under internal/templates/.
//
//go:embed internal/templates
var Templates embed.FS
