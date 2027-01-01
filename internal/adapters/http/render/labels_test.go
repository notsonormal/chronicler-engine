package render

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// A quoted name in a text of the check or of a page sends the author to a field, so a page must
// have that field. A quoted sentence is an example and ends with a stop.
func TestEveryFieldThatATextNamesExists(t *testing.T) {
	t.Parallel()
	named := regexp.MustCompile(`“([A-Z][^”“%{}"+]*[^”“%{}"+.!?])”`)
	element := regexp.MustCompile(`>([^<>{}]+)<`)
	labels := map[string]bool{}
	quoted := map[string]string{}
	for _, dir := range []string{".", "../../../domain/worldcheck"} {
		err := fs.WalkDir(os.DirFS(dir), ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || strings.HasSuffix(name, "_test.go") {
				return err
			}
			path := filepath.Join(dir, name)
			var texts []string
			switch filepath.Ext(name) {
			case ".go":
				file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
				if err != nil {
					return err
				}
				ast.Inspect(file, func(n ast.Node) bool {
					if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						text, _ := strconv.Unquote(lit.Value)
						labels[text] = true
						texts = append(texts, text)
					}
					return true
				})
			case ".html":
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				texts = []string{string(data)}
				for _, m := range element.FindAllStringSubmatch(string(data), -1) {
					labels[strings.TrimSpace(m[1])] = true
				}
			}
			for _, text := range texts {
				for _, m := range named.FindAllStringSubmatch(text, -1) {
					quoted[m[1]] = path
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(quoted) == 0 {
		t.Fatal("no text names a field, so the search is broken")
	}
	for name, path := range quoted {
		if !labels[name] {
			t.Errorf("%s names “%s”, which no field or heading is called", path, name)
		}
	}
}
