// Package assets sits beside the dashboard files because `go:embed` cannot reach a parent folder.
package assets

import "embed"

//go:embed *.html *.js *.css LICENSE-*.txt
var Files embed.FS
