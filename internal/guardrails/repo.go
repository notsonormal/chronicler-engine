// Package guardrails holds the rules of the repo that a machine can check in the source, such as
// the imports of each layer.
package guardrails

import (
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Repo struct{ Root string }

func FindRepo() (Repo, error) {
	dir, err := os.Getwd()
	if err != nil {
		return Repo{}, err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return Repo{Root: dir}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Repo{}, os.ErrNotExist
		}
		dir = parent
	}
}

type GoFile struct {
	Path   string // from the root, with slashes
	Source []byte
}

func (f GoFile) IsTest() bool { return strings.HasSuffix(f.Path, "_test.go") }

// Lines counts as `wc -l`: the line feeds.
func (f GoFile) Lines() int { return strings.Count(string(f.Source), "\n") }

func (r Repo) GoFiles() ([]GoFile, error) {
	var out []GoFile
	for _, top := range []string{"internal", "cmd", "assets"} {
		err := filepath.WalkDir(filepath.Join(r.Root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(r.Root, path)
			out = append(out, GoFile{Path: filepath.ToSlash(rel), Source: source})
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return out, nil
}

func Imports(files []GoFile) ([]ImportFile, error) {
	fset := token.NewFileSet()
	out := make([]ImportFile, 0, len(files))
	for _, f := range files {
		parsed, err := parser.ParseFile(fset, f.Path, f.Source, parser.ImportsOnly)
		if err != nil {
			return nil, err
		}
		item := ImportFile{Path: f.Path, IsTest: f.IsTest()}
		for _, imp := range parsed.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return nil, err
			}
			item.Imports = append(item.Imports, path)
		}
		out = append(out, item)
	}
	return out, nil
}

func Sources(files []GoFile) []SourceFile {
	out := make([]SourceFile, len(files))
	for i, f := range files {
		out[i] = SourceFile{Path: f.Path, Lines: f.Lines(), IsTest: f.IsTest()}
	}
	return out
}

func (r Repo) Specs() (map[string]string, error) {
	files, err := filepath.Glob(filepath.Join(r.Root, "docs", "specs", "*.md"))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(r.Root, file)
		out[filepath.ToSlash(rel)] = string(text)
	}
	return out, nil
}

// localDirs hold what git does not track: tools and runs fill them.
var localDirs = []string{".git", "node_modules", "tmp", "logs", "db", "test-results", "playwright-report", "__pycache__"}

// Markdown reads every markdown file of the repo, without the private data whose name starts with
// an underscore.
func (r Repo) Markdown() (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(r.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(r.Root, path)
		rel = filepath.ToSlash(rel)
		private := strings.HasPrefix(rel, "data/") && strings.HasPrefix(d.Name(), "_")
		if d.IsDir() {
			if private || slices.Contains(localDirs, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if private || !d.Type().IsRegular() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[rel] = string(text)
		return nil
	})
	return out, err
}

// RouteDocs are the files whose HTTP routes must be real: the docs and the views of the diagrams.
func (r Repo) RouteDocs() (map[string]string, error) {
	out, err := r.Markdown()
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(out, func(path, _ string) bool { return !strings.HasPrefix(path, "docs/") })
	views, err := filepath.Glob(filepath.Join(r.Root, "models", "diagrams", "*.view.mjs"))
	if err != nil {
		return nil, err
	}
	for _, view := range views {
		text, err := os.ReadFile(view)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(r.Root, view)
		out[filepath.ToSlash(rel)] = string(text)
	}
	return out, nil
}

// Exists answers for a path from the root, with slashes.
func (r Repo) Exists(path string) bool {
	_, err := os.Stat(filepath.Join(r.Root, filepath.FromSlash(path)))
	return err == nil
}

func (r Repo) TestSources(goFiles []GoFile) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range goFiles {
		if f.IsTest() {
			out[f.Path] = string(f.Source)
		}
	}
	root := filepath.Join(r.Root, "tests", "browser")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".ts") || strings.Contains(path, "node_modules") {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(r.Root, path)
		out[filepath.ToSlash(rel)] = string(text)
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return out, nil
}
