package guardrails

import (
	"go/ast"
	"go/token"
	"sort"
	"strings"
)

// A Gate is an environment switch that turns a group of tests on. Plain `go test ./...` skips
// the tests behind a gate, because they are slow or break the test cache; `scripts/gate.py`
// runs each group in a step of its own.
type Gate string

const (
	GateTLC   Gate = "tlc"
	GateRapid Gate = "rapid"
)

// NoRaceTest is the one gated test that the gate runs without the race detector: the full
// on-disk SQLite rapid suite takes 32 s with it and 2 s without it (measured).
const NoRaceTest = "TestRapid"

const (
	// guardrailsDir holds the rules that name the gates as data (and fixtures that mimic
	// them), so the search does not read it.
	guardrailsDir = "internal/guardrails"
	gateDir       = "internal/testkit/gate"
	gatePkg       = Module + "/" + gateDir
)

var gateFuncs = map[string][]Gate{
	"TLC":            {GateTLC},
	"FullRapid":      {GateRapid},
	"FullRapidOrTLC": {GateTLC, GateRapid},
}

// Only package `gate` may write a switch in a string: other reads could hide a gated test.
var gateVariables = []string{"CHRONICLER_TLC", "CHRONICLER_FULL_RAPID"}

type GatedTest struct {
	Name string
	// Package is the package folder from the repo root, with slashes.
	Package string
}

// FindGated treats references to package `gate` inside top-level test bodies (calls or passed
// function values) as the sole way to gate a test; [CheckGateUse] rejects all other uses.
func FindGated(files []GoFile) (map[Gate][]GatedTest, error) {
	found := map[Gate]map[GatedTest]bool{GateTLC: {}, GateRapid: {}}
	err := eachGoFile(files, func(f GoFile, file *ast.File) {
		if !f.IsTest() {
			return
		}
		names := importNames(file)
		for _, fn := range testFuncs(file) {
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if name, ok := gateUse(names, n); ok {
					for _, gate := range gateFuncs[name] {
						found[gate][GatedTest{Name: fn.Name.Name, Package: dirOf(f.Path)}] = true
					}
				}
				return true
			})
		}
	})
	if err != nil {
		return nil, err
	}
	out := map[Gate][]GatedTest{}
	for gate, set := range found {
		for test := range set {
			out[gate] = append(out[gate], test)
		}
		sort.Slice(out[gate], func(i, j int) bool {
			a, b := out[gate][i], out[gate][j]
			return a.Name < b.Name || (a.Name == b.Name && a.Package < b.Package)
		})
	}
	return out, nil
}

func GatedNames(tests []GatedTest) []string {
	return distinct(tests, func(t GatedTest) string { return t.Name })
}

func GatedPackages(tests []GatedTest) []string {
	return distinct(tests, func(t GatedTest) string { return t.Package })
}

func WithoutNoRace(tests []GatedTest) []GatedTest { return filterTests(tests, false) }

func OnlyNoRace(tests []GatedTest) []GatedTest { return filterTests(tests, true) }

func filterTests(tests []GatedTest, keep bool) []GatedTest {
	var out []GatedTest
	for _, t := range tests {
		if (t.Name == NoRaceTest) == keep {
			out = append(out, t)
		}
	}
	return out
}

func distinct(tests []GatedTest, pick func(GatedTest) string) []string {
	set := map[string]bool{}
	for _, t := range tests {
		set[pick(t)] = true
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func CheckGateUse(files []GoFile) ([]string, error) {
	var out []string
	err := eachGoFile(files, func(f GoFile, file *ast.File) {
		names := importNames(file)
		for _, path := range names.dots {
			if path == gatePkg {
				out = append(out, f.Path+": dot-imports the package gate, so its uses cannot be found")
			}
		}
		allowed := map[ast.Node]bool{}
		if f.IsTest() {
			for _, fn := range testFuncs(file) {
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, ok := gateUse(names, n); ok {
						allowed[n] = true
					}
					return true
				})
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind == token.STRING {
					for _, variable := range gateVariables {
						if strings.Contains(n.Value, variable) {
							out = append(out, f.Path+": names the switch "+variable+", which only the package gate may read")
						}
					}
				}
			case *ast.SelectorExpr:
				if _, ok := gateUse(names, n); ok && !allowed[n] {
					out = append(out, f.Path+": uses gate."+n.Sel.Name+" outside the body of a top-level Test function, so scripts/gate.py cannot find the test")
				}
				if legacyHelper(names, n) {
					out = append(out, f.Path+": uses "+n.Sel.Name+", a read of a switch; a test names its gate with the package gate")
				}
			}
			return true
		})
	})
	return out, err
}

func legacyHelper(names importedNames, n *ast.SelectorExpr) bool {
	path := names.resolve(n)
	switch path {
	case Module + "/internal/testkit/tlc.Enabled", Module + "/internal/testkit/tlc.EnvEnable",
		Module + "/internal/testkit/memstore.FullRapidEnabled", Module + "/internal/testkit/memstore.EnvFullRapid":
		return true
	}
	return false
}

func gateUse(names importedNames, n ast.Node) (string, bool) {
	sel, ok := n.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	if path, ok := strings.CutPrefix(names.resolve(sel), gatePkg+"."); ok {
		return path, true
	}
	return "", false
}

func testFuncs(file *ast.File) []*ast.FuncDecl {
	var out []*ast.FuncDecl
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil && strings.HasPrefix(fn.Name.Name, "Test") {
			out = append(out, fn)
		}
	}
	return out
}

func eachGoFile(files []GoFile, fn func(GoFile, *ast.File)) error {
	for _, f := range files {
		dir := dirOf(f.Path)
		if isSubpkg(dir, guardrailsDir) || isSubpkg(dir, gateDir) {
			continue
		}
		_, file, err := parseSource(f.Path, f.Source)
		if err != nil {
			return err
		}
		fn(f, file)
	}
	return nil
}
