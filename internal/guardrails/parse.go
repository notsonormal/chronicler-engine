package guardrails

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sync"
)

type sourceKey struct{ path, source string }

type parsedSource struct {
	fset *token.FileSet
	file *ast.File
	err  error
}

// Parsing is the largest part of the checks' time under the race detector, and a check only
// reads a tree, so the parallel tests share one parse of each file.
var (
	parsedMutex   sync.Mutex
	parsedSources = map[sourceKey]func() parsedSource{}
)

func parseSource(path string, source []byte) (*token.FileSet, *ast.File, error) {
	key := sourceKey{path, string(source)}
	parsedMutex.Lock()
	once, ok := parsedSources[key]
	if !ok {
		once = sync.OnceValue(func() parsedSource {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, source, parser.SkipObjectResolution)
			return parsedSource{fset: fset, file: file, err: err}
		})
		parsedSources[key] = once
	}
	parsedMutex.Unlock()
	parsed := once()
	return parsed.fset, parsed.file, parsed.err
}
