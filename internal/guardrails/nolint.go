package guardrails

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

// CheckNolint returns each comment of a Go file that hides the vet analyzers. golangci-lint is
// the only step of the gate that runs them, so no other step would report the finding.
//
// It reads a comment as golangci-lint does: the slashes and spaces at its start do not count,
// and the names of the linters take any case. A `nolint` with no list is left to nolintlint.
func CheckNolint(path string, source []byte) ([]string, error) {
	fset := token.NewFileSet()
	// The shared parse of the other checks reads no comments.
	file, err := parser.ParseFile(fset, path, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, group := range file.Comments {
		for _, comment := range group.List {
			list, ok := strings.CutPrefix(strings.TrimLeft(comment.Text, "/ "), "nolint:")
			if !ok {
				continue
			}
			list, _, _ = strings.Cut(list, "//")
			names := strings.Split(list, ",")
			if slices.ContainsFunc(names, func(name string) bool {
				name = strings.ToLower(strings.TrimSpace(name))
				return name == "govet" || name == "all"
			}) {
				out = append(out, fmt.Sprintf("%s: %q hides the vet analyzers: fix the finding", fset.Position(comment.Pos()), comment.Text))
			}
		}
	}
	return out, nil
}
