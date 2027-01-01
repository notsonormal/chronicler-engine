package guardrails

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"
)

var scenarioStoreAllowedWrites = map[string]bool{
	"Close":            true,
	"Update":           true,
	"CreateWorld":      true,
	"UpdateWorld":      true,
	"RevertWorld":      true,
	"ImportWorld":      true,
	"DeleteWorld":      true,
	"SavePersona":      true,
	"DeletePersona":    true,
	"SavePreset":       true,
	"DeletePreset":     true,
	"SaveSettings":     true,
	"DeleteConnection": true,
	"SetModeDefault":   true,
	"SetInitialGame":   true,
	"CreateGame":       true,
	"ResetGame":        true,
	"DeleteGame":       true,
	"RecordCall":       true,
	"PruneLLMMessages": true,
	"PurgeLLMPrompts":  true,
	"ImportGame":       true,
}

type scenarioStoreKey struct {
	file string
	fn   string
}

type scenarioReadSite struct {
	counts  int
	methods []string
}

func CheckScenarioStoreReads(files []GoFile) ([]string, error) {
	actual := map[scenarioStoreKey]*scenarioReadSite{}
	for _, f := range files {
		if !isScenarioTestFile(f.Path) {
			continue
		}
		_, parsed, err := parseSource(f.Path, f.Source)
		if err != nil {
			return nil, err
		}
		for _, decl := range parsed.Decls {
			fnName := "<top>"
			var root ast.Node = decl
			if fn, ok := decl.(*ast.FuncDecl); ok {
				if fn.Body == nil {
					continue
				}
				fnName = scenarioFuncName(fn)
				root = fn.Body
			}
			ast.Inspect(root, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				outer, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok {
					return true
				}
				inner, ok := ast.Unparen(outer.X).(*ast.SelectorExpr)
				if !ok || inner.Sel.Name != "Store" {
					return true
				}
				method := outer.Sel.Name
				if scenarioStoreAllowedWrites[method] {
					return true
				}
				key := scenarioStoreKey{file: f.Path, fn: fnName}
				site := actual[key]
				if site == nil {
					site = &scenarioReadSite{}
					actual[key] = site
				}
				site.counts++
				if !slices.Contains(site.methods, method) {
					site.methods = append(site.methods, method)
				}
				return true
			})
		}
	}

	keys := make([]scenarioStoreKey, 0, len(actual))
	for key := range actual {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b scenarioStoreKey) int {
		if a.file != b.file {
			return strings.Compare(a.file, b.file)
		}
		return strings.Compare(a.fn, b.fn)
	})
	var problems []string
	for _, key := range keys {
		site := actual[key]
		problems = append(problems, fmt.Sprintf("%s (%s): %d direct .Store read call(s) (%s): assert on HTTP responses, a.Reader, or a.Model.Requests() instead",
			key.file, key.fn, site.counts, strings.Join(site.methods, ", ")))
	}

	slices.Sort(problems)
	return problems, nil
}

func isScenarioTestFile(path string) bool {
	return strings.HasPrefix(path, scenariosDir) && strings.HasSuffix(path, "_test.go")
}

func scenarioFuncName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	return exprString(fn.Recv.List[0].Type) + "." + fn.Name.Name
}

func exprString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return "(*" + exprString(t.X) + ")"
	case *ast.Ident:
		return t.Name
	default:
		return "<recv>"
	}
}
