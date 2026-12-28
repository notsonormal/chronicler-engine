// Package pages reads the files that make the dashboard, and their HTML, for the checks on
// them.
package pages

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Files are the first-party files of the dashboard, each as path from the repo root -> text.
type Files struct {
	Templates map[string]string
	// Shell is the static HTML of the dashboard.
	Shell   map[string]string
	Scripts map[string]string
	Styles  map[string]string
}

// Read reads the files of the checkout at root. It fails when a kind has no file, so that no
// check passes by reading nothing.
func Read(root string) (Files, error) {
	var f Files
	for _, kind := range []struct {
		into    *map[string]string
		pattern string
	}{
		{&f.Templates, "internal/adapters/http/render/templates/*.html"},
		{&f.Shell, "assets/*.html"},
		{&f.Scripts, "assets/*.js"},
		{&f.Styles, "assets/*.css"},
	} {
		names, err := fs.Glob(os.DirFS(root), kind.pattern)
		if err != nil {
			return Files{}, err
		}
		*kind.into = map[string]string{}
		for _, name := range names {
			if strings.HasSuffix(name, ".min.js") {
				continue
			}
			text, err := os.ReadFile(filepath.Join(root, name))
			if err != nil {
				return Files{}, err
			}
			(*kind.into)[name] = string(text)
		}
		if len(*kind.into) == 0 {
			return Files{}, fmt.Errorf("pages: no file matches %s", kind.pattern)
		}
	}
	return f, nil
}

var comment = regexp.MustCompile(`(?ms)^[ \t]*(?://[^\n]*|/\*.*?\*/)`)

// WithoutComments blanks the comments of a script that start their line, and keeps the line
// numbers. A comment marker further right may be part of a string.
func WithoutComments(script string) string {
	return comment.ReplaceAllStringFunc(script, blankLines)
}

func blankLines(found string) string { return strings.Repeat("\n", strings.Count(found, "\n")) }

// Line is the line of a byte offset, from 1.
func Line(text string, offset int) int { return 1 + strings.Count(text[:offset], "\n") }
