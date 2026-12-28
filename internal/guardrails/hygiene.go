package guardrails

import (
	"fmt"
	"go/ast"
	"strconv"
	"strings"
)

// timers are the `time` functions that wait on the wall clock. A test or a test helper does
// not use them outside `synctest.Test`, where the clock is fake.
var timers = []string{"Sleep", "After", "AfterFunc", "NewTimer", "NewTicker", "Tick"}

const synctestPackage = "testing/synctest"

// CheckHygiene reads one Go file and returns what it breaks of the test rules:
//   - a test and a helper of `testkit` do not wait on a timer: they wait on a channel or run
//     under `synctest.Test`, and only code inside the call of `synctest.Test` may use
//     `time.Sleep`, `After`, `AfterFunc`, `NewTimer`, `NewTicker` or `Tick`;
//   - each top-level test calls `t.Parallel()` first, so the tests of a package run together;
//     a test function that calls `synctest.Test` is exempt, because a bubble cannot be
//     parallel (the rule reads the function, not the file);
//   - `domain` and `application` read no environment variable;
//   - production files under `domain` do not read the clock (`time.Now`).
//
// An import under another name (`import clock "time"`) is resolved. A dot import of `time`,
// `os` or `testing/synctest` is a violation, because it hides the package name from the rules.
// `path` is the path from the repo root.
func CheckHygiene(path string, source []byte) ([]string, error) {
	fset, file, err := parseSource(path, source)
	if err != nil {
		return nil, err
	}
	isTest := strings.HasSuffix(path, "_test.go")
	waitsAreChecked := isTest || strings.HasPrefix(path, "internal/testkit/")
	layer := layerOf(dirOf(path))
	names := importNames(file)
	var out []string
	for _, dot := range names.dots {
		if dot == "time" || dot == "os" || dot == synctestPackage {
			out = append(out, fmt.Sprintf("%s: a dot import of %s hides the package from the rules", path, dot))
		}
	}
	var visit func(n ast.Node, inBubble bool)
	visit = func(n ast.Node, inBubble bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if names.resolve(n.Fun) == synctestPackage+".Test" && !inBubble {
					for _, arg := range n.Args {
						visit(arg, true)
					}
					return false
				}
			case *ast.SelectorExpr:
				target := names.resolve(n)
				if waitsAreChecked && !inBubble && isTimer(target) {
					out = append(out, fmt.Sprintf("%s: %s outside synctest.Test: wait on a channel", fset.Position(n.Pos()), target))
				}
				if (layer == layerDomain || layer == layerApplication) && isEnvironment(target) {
					out = append(out, fmt.Sprintf("%s: %s in domain or application: configuration comes in through bootstrap", fset.Position(n.Pos()), target))
				}
				if layer == layerDomain && !isTest && target == "time.Now" {
					out = append(out, fmt.Sprintf("%s: time.Now in domain: pass the time in as an argument", fset.Position(n.Pos())))
				}
			}
			return true
		})
	}
	visit(file, false)
	if isTest {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !isTopLevelTest(fn) {
				continue
			}
			if !callsSynctest(fn, names) && !startsWithParallel(fn) {
				out = append(out, fmt.Sprintf("%s: %s does not call t.Parallel() first", fset.Position(fn.Pos()), fn.Name.Name))
			}
		}
	}
	return out, nil
}

func isTimer(target string) bool {
	for _, name := range timers {
		if target == "time."+name {
			return true
		}
	}
	return false
}

func isEnvironment(target string) bool {
	return target == "os.Getenv" || target == "os.LookupEnv" || target == "os.Environ"
}

// importedNames maps the name that a file gives each import to its path.
type importedNames struct {
	byName map[string]string
	dots   []string // paths imported with a dot
}

func importNames(file *ast.File) importedNames {
	n := importedNames{byName: map[string]string{}}
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		switch {
		case imp.Name == nil:
			n.byName[defaultName(path)] = path
		case imp.Name.Name == ".":
			n.dots = append(n.dots, path)
		case imp.Name.Name != "_":
			n.byName[imp.Name.Name] = path
		}
	}
	return n
}

// defaultName is the name of a package that is imported without one: the last element, or the
// one before it for a major version (`math/rand/v2`).
func defaultName(path string) string {
	elems := strings.Split(path, "/")
	last := elems[len(elems)-1]
	if len(elems) > 1 && len(last) > 1 && last[0] == 'v' && strings.Trim(last[1:], "0123456789") == "" {
		return elems[len(elems)-2]
	}
	return last
}

// resolve gives `<import path>.<name>` for `pkg.Name` of an imported package, whatever name
// the file gives the import, and "" for anything else.
func (n importedNames) resolve(expr ast.Expr) string {
	if e, ok := expr.(*ast.SelectorExpr); ok {
		if pkg, ok := e.X.(*ast.Ident); ok {
			if path, ok := n.byName[pkg.Name]; ok {
				return path + "." + e.Sel.Name
			}
		}
	}
	return ""
}

func callsSynctest(fn *ast.FuncDecl, names importedNames) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && names.resolve(call.Fun) == synctestPackage+".Test" {
			found = true
		}
		return !found
	})
	return found
}

func isTopLevelTest(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Name.Name == "TestMain" {
		return false
	}
	params := fn.Type.Params.List
	if len(params) != 1 {
		return false
	}
	star, ok := params[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, isIdent := sel.X.(*ast.Ident)
	return isIdent && pkg.Name == "testing" && sel.Sel.Name == "T"
}

func startsWithParallel(fn *ast.FuncDecl) bool {
	if fn.Body == nil || len(fn.Body.List) == 0 || len(fn.Type.Params.List[0].Names) == 0 {
		return false
	}
	stmt, ok := fn.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Parallel" {
		return false
	}
	recv, ok := sel.X.(*ast.Ident)
	return ok && recv.Name == fn.Type.Params.List[0].Names[0].Name
}
