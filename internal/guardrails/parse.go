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

// parsedSources holds one parse of each file. Several checks read the syntax tree of every file
// of the repo, and parsing is the largest part of their time under the race detector. A check
// only reads a tree, so the parallel tests share it.
var (
	parsedMutex   sync.Mutex
	parsedSources = map[sourceKey]func() parsedSource{}
)

// parseSource is the whole syntax tree of a file, without comments and object resolution.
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
