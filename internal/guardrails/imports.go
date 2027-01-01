package guardrails

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

const Module = "github.com/notsonormal/chronicler-engine"

type ImportFile struct {
	Path    string
	Imports []string
	IsTest  bool
}

var thirdParty = map[string][]string{
	"modernc.org/sqlite": {
		"internal/adapters/storage/sqlite",
		"internal/testkit/storesuite",
	},
	"golang.org/x/net/html":    {"internal/guardrails", "internal/testkit/pages"},
	"github.com/yuin/goldmark": {"internal/adapters/http/markdown"},
	// The image check decodes WebP and scales pictures with the Go team's image package.
	"golang.org/x/image": {"internal/application/catalogue"},
	// Find in a World takes accents off its letters with the Go team's Unicode forms.
	"golang.org/x/text": {"internal/application/worldeditor"},
}

var testFixtureAdapters = []string{"internal/adapters/datafiles", "internal/adapters/llm/mock", "internal/adapters/storage/memstore"}

func CheckImports(files []ImportFile) []string {
	var out []string
	for _, f := range files {
		from := layerOf(dirOf(f.Path))
		for _, imp := range f.Imports {
			if problem := checkImport(f, from, imp); problem != "" {
				out = append(out, fmt.Sprintf("%s imports %s: %s", f.Path, imp, problem))
			}
		}
	}
	out = append(out, checkSQLiteReachability(files)...)
	return out
}

type layer int

const (
	layerOther layer = iota
	layerDomain
	layerApplication
	layerAdapters
	layerWiring
	layerBootstrap
	layerCmd
	layerAssets
)

func dirOf(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[:i]
	}
	return "."
}

func layerOf(dir string) layer {
	switch {
	case dir == "internal/domain" || strings.HasPrefix(dir, "internal/domain/"):
		return layerDomain
	case strings.HasPrefix(dir, "internal/application"):
		return layerApplication
	case strings.HasPrefix(dir, "internal/adapters"):
		return layerAdapters
	case dir == "internal/wiring":
		return layerWiring
	case dir == "internal/bootstrap":
		return layerBootstrap
	case strings.HasPrefix(dir, "cmd/"):
		return layerCmd
	case dir == "assets":
		return layerAssets
	}
	return layerOther
}

func isStdlib(imp string) bool {
	first, _, _ := strings.Cut(imp, "/")
	return !strings.Contains(first, ".")
}

func checkImport(f ImportFile, from layer, imp string) string {
	dir := dirOf(f.Path)
	if isStdlib(imp) {
		return stdlibProblem(from, imp)
	}
	target, inModule := strings.CutPrefix(imp, Module+"/")
	if !inModule {
		return thirdPartyProblem(f, dir, imp)
	}
	targetDir := target
	if problem := specialImportProblem(dir, targetDir); problem != "" {
		return problem
	}
	// Guardrails may not import the adapter that holds the routes, so its test calls CheckDocRoutes.
	if targetDir == "internal/guardrails" && f.IsTest && dir == "internal/adapters/http/server" {
		return ""
	}
	to := layerOf(targetDir)
	if strings.HasPrefix(targetDir, "internal/testkit") {
		switch {
		case from == layerOther:
			return ""
		case !f.IsTest:
			return "only a test file imports testkit"
		case from == layerDomain:
			return "domain tests are pure: they need no testkit"
		}
		return ""
	}
	switch {
	case from == layerOther:
		return ""
	case to == layerOther:
		return "a package outside the layers"
	}
	switch from {
	case layerOther:
	case layerDomain:
		if to != layerDomain {
			return "domain imports only domain"
		}
	case layerApplication:
		if f.IsTest && contains(testFixtureAdapters, targetDir) {
			return ""
		}
		if to != layerDomain && to != layerApplication {
			return "application imports only domain and application"
		}
	case layerAdapters:
		return adapterProblem(f, dir, targetDir, to)
	case layerWiring:
		if to == layerCmd || to == layerBootstrap {
			return "wiring does not import bootstrap or cmd"
		}
		if isSubpkg(targetDir, "internal/adapters/storage/sqlite") {
			return "wiring does not import sqlite"
		}
	case layerBootstrap:
		if to == layerCmd {
			return "bootstrap does not import cmd"
		}
	case layerCmd:
		if targetDir != "internal/bootstrap" {
			return "cmd imports only bootstrap"
		}
	case layerAssets:
		return "assets imports nothing of the module"
	}
	return ""
}

func adapterProblem(f ImportFile, dir, targetDir string, to layer) string {
	switch to {
	case layerDomain:
		return ""
	case layerApplication:
		if !f.IsTest && isSubpkg(dir, "internal/adapters/http") && isSubpkg(targetDir, "internal/application/ports") {
			return "HTTP adapters may not import internal/application/ports in production code"
		}
		return ""
	case layerAdapters:
		sameHTTP := strings.HasPrefix(dir, "internal/adapters/http/") && strings.HasPrefix(targetDir, "internal/adapters/http/")
		fixture := f.IsTest && contains(testFixtureAdapters, targetDir)
		if dir == targetDir || sameHTTP || fixture {
			return ""
		}
		return "an adapter may only import domain, application, sibling packages under internal/adapters/http/, or (in test files) test-fixture adapters (" + strings.Join(testFixtureAdapters, ", ") + ")"
	case layerBootstrap, layerWiring:
		return "an adapter does not import wiring or bootstrap"
	case layerOther, layerCmd, layerAssets:
	}
	return "an adapter may only import domain, application, sibling packages under internal/adapters/http/, or (in test files) test-fixture adapters (" + strings.Join(testFixtureAdapters, ", ") + ")"
}

var ioPackages = []string{"os", "io/fs", "io/ioutil", "net", "syscall", "database", "plugin", "log/syslog", "path/filepath"}

func stdlibProblem(from layer, imp string) string {
	if from != layerDomain && from != layerApplication {
		return ""
	}
	for _, pkg := range ioPackages {
		if imp == pkg || strings.HasPrefix(imp, pkg+"/") {
			return "domain and application do no I/O: it belongs in an adapter"
		}
	}
	return ""
}

func thirdPartyProblem(f ImportFile, dir, imp string) string {
	if isSubpkg(imp, "pgregory.net/rapid") {
		if f.IsTest || isSubpkg(dir, "internal/testkit") {
			return ""
		}
		return "only test files (*_test.go) and internal/testkit may import pgregory.net/rapid"
	}
	for library, packages := range thirdParty {
		if isSubpkg(imp, library) {
			if contains(packages, dir) {
				return ""
			}
			return "only " + strings.Join(packages, ", ") + " may import " + library
		}
	}
	return "a library that is not in guardrails.thirdParty: add it there with its reason"
}

func isSubpkg(dir, pkg string) bool {
	return dir == pkg || strings.HasPrefix(dir, pkg+"/")
}

// Only these packages link SQLite, so the fast test binaries do not pay its link time.
var sqliteAllowlist = []string{
	"internal/adapters/storage/sqlite",
	"internal/testkit/storesuite",
	"internal/bootstrap",
	"cmd/chronicler",
}

func isSQLiteTarget(imp string) bool {
	if isSubpkg(imp, "modernc.org/sqlite") {
		return true
	}
	target, inModule := strings.CutPrefix(imp, Module+"/")
	return inModule && isSubpkg(target, "internal/adapters/storage/sqlite")
}

func checkSQLiteReachability(files []ImportFile) []string {
	pkgs := map[string]bool{}
	prodDeps := map[string][]string{}
	testDeps := map[string][]string{}
	prodDirect := map[string]string{}
	testDirect := map[string]string{}

	for _, f := range files {
		pkg := dirOf(f.Path)
		pkgs[pkg] = true
		for _, imp := range f.Imports {
			if isSQLiteTarget(imp) {
				if f.IsTest {
					if testDirect[pkg] == "" {
						testDirect[pkg] = imp
					}
				} else if prodDirect[pkg] == "" {
					prodDirect[pkg] = imp
				}
			}
			target, inModule := strings.CutPrefix(imp, Module+"/")
			if !inModule {
				continue
			}
			if f.IsTest {
				testDeps[pkg] = append(testDeps[pkg], target)
			} else {
				prodDeps[pkg] = append(prodDeps[pkg], target)
			}
		}
	}

	var sortedPkgs []string
	for pkg := range pkgs {
		sortedPkgs = append(sortedPkgs, pkg)
	}
	sort.Strings(sortedPkgs)

	var out []string
	for _, pkg := range sortedPkgs {
		if contains(sqliteAllowlist, pkg) {
			continue
		}
		if chain := sqliteChain(pkg, false, prodDeps, testDeps, prodDirect, testDirect); len(chain) > 0 {
			out = append(out, fmt.Sprintf("%s production closure reaches SQLite (%s): only %s may link SQLite",
				pkg, strings.Join(chain, " -> "), strings.Join(sqliteAllowlist, ", ")))
			continue
		}
		if chain := sqliteChain(pkg, true, prodDeps, testDeps, prodDirect, testDirect); len(chain) > 0 {
			out = append(out, fmt.Sprintf("%s test closure reaches SQLite (%s): only %s may link SQLite",
				pkg, strings.Join(chain, " -> "), strings.Join(sqliteAllowlist, ", ")))
		}
	}
	return out
}

func sqliteChain(start string, includeTests bool, prodDeps, testDeps map[string][]string, prodDirect, testDirect map[string]string) []string {
	if target := prodDirect[start]; target != "" {
		return []string{start, target}
	}
	if includeTests {
		if target := testDirect[start]; target != "" {
			return []string{start + " (test)", target}
		}
	}
	type node struct {
		pkg  string
		path []string
	}
	visited := map[string]bool{start: true}
	var queue []node
	enqueue := func(prefix []string, deps []string) {
		for _, dep := range deps {
			if isSubpkg(dep, "internal/adapters/storage/sqlite") {
				continue
			}
			if !visited[dep] {
				visited[dep] = true
				p := append(slices.Clone(prefix), dep)
				queue = append(queue, node{pkg: dep, path: p})
			}
		}
	}
	enqueue([]string{start}, prodDeps[start])
	if includeTests {
		enqueue([]string{start + " (test)"}, testDeps[start])
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if target := prodDirect[cur.pkg]; target != "" {
			return append(cur.path, target)
		}
		enqueue(cur.path, prodDeps[cur.pkg])
	}
	return nil
}

func specialImportProblem(dir, targetDir string) string {
	if isSubpkg(targetDir, "internal/testkit/harness") &&
		dir != "internal/adapters/http/server" &&
		dir != "internal/scenarios" &&
		dir != "internal/testkit/harness" {
		return "only adapters/http/server and scenarios may import testkit/harness"
	}
	if isSubpkg(dir, "internal/guardrails") && isSubpkg(targetDir, "internal/adapters") {
		return "guardrails must not import adapters"
	}
	if isSubpkg(dir, "internal/testkit/tlc") &&
		(isSubpkg(targetDir, "internal/guardrails") || isSubpkg(targetDir, "internal/adapters/http")) {
		return "testkit/tlc must not import guardrails or adapters/http"
	}
	return ""
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
