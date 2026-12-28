// Package assets holds the dashboard files that the server sends: the shell page, the
// scripts and the styles. `go:embed` cannot reach a parent folder, so this package sits
// beside the files.
package assets

import "embed"

// Files holds `index.html`, the scripts, the styles and the licences.
//
//go:embed *.html *.js *.css LICENSE-*.txt
var Files embed.FS
