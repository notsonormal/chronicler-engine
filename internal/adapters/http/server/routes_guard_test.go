package server_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browserstorage"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

type routeSeg struct {
	raw        string
	isParam    bool
	isWildcard bool
}

func parsePattern(pattern string) []routeSeg {
	if pattern == "/{$}" || pattern == "/" {
		return nil
	}
	trimmed := strings.TrimPrefix(pattern, "/")
	trailingSlash := strings.HasSuffix(trimmed, "/")
	trimmed = strings.TrimSuffix(trimmed, "/")
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, "/")
	segs := make([]routeSeg, 0, len(parts)+1)
	for _, p := range parts {
		isParam := strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}")
		isWildcard := isParam && strings.HasSuffix(p, "...}")
		segs = append(segs, routeSeg{raw: p, isParam: isParam, isWildcard: isWildcard})
	}
	if trailingSlash {
		segs = append(segs, routeSeg{raw: "{...}", isParam: true, isWildcard: true})
	}
	return segs
}

func hasWildcard(segs []routeSeg) bool {
	for _, s := range segs {
		if s.isWildcard {
			return true
		}
	}
	return false
}

type shadowPairKey struct {
	method       string
	fixedPattern string
	paramPattern string
}

type shadowAllowEntry struct {
	Method       string
	FixedPattern string
	ParamPattern string
	Reason       string
}

func checkRoutes(routes []server.RouteInfo, serverFiles map[string][]byte, allow []shadowAllowEntry) []string {
	var problems []string
	seen := map[string]bool{}
	for _, r := range routes {
		key := r.Method + " " + r.Pattern
		if seen[key] {
			problems = append(problems, fmt.Sprintf("duplicate route %s", key))
		}
		seen[key] = true
		switch r.Scope {
		case server.ScopeGameBound:
			if r.Words.Subject == "" || r.Words.Predicate == "" {
				problems = append(problems, fmt.Sprintf("GameBound route %s has empty Words", key))
			}
		case server.ScopeGlobal:
			if strings.TrimSpace(r.Reason) == "" {
				problems = append(problems, fmt.Sprintf("Global route %s has no reason", key))
			}
		default:
			problems = append(problems, fmt.Sprintf("route %s has unknown scope %q", key, r.Scope))
		}
	}
	problems = append(problems, checkRouteShadowing(routes, allow)...)
	problems = append(problems, checkServerMuxWiring(serverFiles)...)
	return problems
}

func checkRouteShadowing(routes []server.RouteInfo, allow []shadowAllowEntry) []string {
	var problems []string
	allowMap := map[shadowPairKey]shadowAllowEntry{}
	for _, a := range allow {
		if strings.TrimSpace(a.Reason) == "" {
			problems = append(problems, fmt.Sprintf("shadow allowlist entry for %s (%s vs %s) has no reason", a.Method, a.FixedPattern, a.ParamPattern))
			continue
		}
		allowMap[shadowPairKey{method: a.Method, fixedPattern: a.FixedPattern, paramPattern: a.ParamPattern}] = a
	}
	for i := range routes {
		for j := i + 1; j < len(routes); j++ {
			a, b := routes[i], routes[j]
			if a.Method != b.Method {
				continue
			}
			segsA, segsB := parsePattern(a.Pattern), parsePattern(b.Pattern)
			if len(segsA) != len(segsB) && !hasWildcard(segsA) && !hasWildcard(segsB) {
				continue
			}
			limit := min(len(segsA), len(segsB))
			for k := 0; k < limit; k++ {
				sa, sb := segsA[k], segsB[k]
				if sa.isParam != sb.isParam {
					fixedPattern, paramPattern := a.Pattern, b.Pattern
					if sa.isParam {
						fixedPattern, paramPattern = b.Pattern, a.Pattern
					}
					if a.Method == "GET" && paramPattern == "/{file...}" {
						break
					}
					if _, ok := allowMap[shadowPairKey{method: a.Method, fixedPattern: fixedPattern, paramPattern: paramPattern}]; ok {
						break
					}
					problems = append(problems, fmt.Sprintf(
						"%s %s and %s %s conflict at segment %d (%q vs %q)",
						a.Method, a.Pattern, b.Method, b.Pattern, k, sa.raw, sb.raw,
					))
					break
				}
				if !sa.isParam && sa.raw != sb.raw {
					break
				}
			}
		}
	}
	return problems
}

func checkServerMuxWiring(serverFiles map[string][]byte) []string {
	var problems []string
	fset := token.NewFileSet()
	sawGameBoundWrapper := false
	for path, src := range serverFiles {
		file, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: parse error: %v", path, err))
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				recv, isIdent := sel.X.(*ast.Ident)
				if isIdent && recv.Name == "mux" && (sel.Sel.Name == "Handle" || sel.Sel.Name == "HandleFunc") {
					if fn.Name.Name != "New" {
						problems = append(problems, fmt.Sprintf("%s:%d calls mux.%s outside server.New route table", path, fset.Position(call.Pos()).Line, sel.Sel.Name))
					}
				}
				if fn.Name.Name == "New" && isIdent && recv.Name == "httpkit" && sel.Sel.Name == "GameBound" {
					sawGameBoundWrapper = true
				}
				return true
			})
		}
	}
	if !sawGameBoundWrapper {
		problems = append(problems, "server.New does not wrap ScopeGameBound routes with httpkit.GameBound")
	}
	return problems
}

// routeShadowAllowlist lists real shadow pairs where a fixed segment intentionally takes
// ServeMux precedence over a parameterized sibling. The single GET /{file...} root static-file
// fallback is exempted by rule in checkRouteShadowing.
var routeShadowAllowlist = []shadowAllowEntry{
	{
		Method:       "POST",
		FixedPattern: "/history/delete",
		ParamPattern: "/history/{id}",
		Reason:       "POST /history/delete is a fixed action route that takes ServeMux precedence over POST /history/{id}",
	},
	{
		Method:       "POST",
		FixedPattern: "/worlds/import",
		ParamPattern: "/worlds/{key}",
		Reason:       "POST /worlds/import is a fixed action route that takes ServeMux precedence over POST /worlds/{key}",
	},
}

func failProblems(t *testing.T, problems []string) {
	t.Helper()
	for _, p := range problems {
		t.Error(p)
	}
}

func TestServerRoutesDeclareScopeAndHaveNoUnallowlistedShadowing(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		files["internal/adapters/http/server/"+name] = raw
	}
	failProblems(t, checkRoutes(server.New(server.Deps{}).Routes, files, routeShadowAllowlist))
}

func TestTheDocsNameOnlyRoutesOfTheServer(t *testing.T) {
	t.Parallel()
	repo, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	files, err := repo.RouteDocs()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no docs found: the check would read nothing")
	}
	var routes []string
	for _, r := range server.Routes(false) {
		routes = append(routes, r.Method+" "+r.Pattern)
	}
	for _, r := range browserstorage.Routes() {
		routes = append(routes, r.Method+" "+r.Pattern)
	}
	failProblems(t, guardrails.CheckDocRoutes(files, routes))
}

func TestCheckRouteShadowingRejectsFixedVsParamConflict(t *testing.T) {
	t.Parallel()
	routes := []server.RouteInfo{
		{Method: "GET", Pattern: "/worlds/{key}", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/worlds/new", Scope: server.ScopeGlobal, Reason: "test"},
	}
	problems := checkRouteShadowing(routes, nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "segment 1") {
		t.Fatalf("expected segment 1 conflict, got %v", problems)
	}

	wildcard := []server.RouteInfo{
		{Method: "GET", Pattern: "/worlds/{file...}", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/worlds/new/preview", Scope: server.ScopeGlobal, Reason: "test"},
	}
	if got := checkRouteShadowing(wildcard, nil); len(got) != 1 || !strings.Contains(got[0], "segment 1") {
		t.Fatalf("expected wildcard conflict, got %v", got)
	}

	diffLen := []server.RouteInfo{
		{Method: "GET", Pattern: "/worlds/{key}", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/worlds/new/preview", Scope: server.ScopeGlobal, Reason: "test"},
	}
	if got := checkRouteShadowing(diffLen, nil); len(got) != 0 {
		t.Fatalf("different segment counts without wildcard should not conflict: %v", got)
	}

	diffMethod := []server.RouteInfo{
		{Method: "POST", Pattern: "/worlds/{key}", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/worlds/new", Scope: server.ScopeGlobal, Reason: "test"},
	}
	if got := checkRouteShadowing(diffMethod, nil); len(got) != 0 {
		t.Fatalf("different methods should not conflict: %v", got)
	}

	rootFallback := []server.RouteInfo{
		{Method: "GET", Pattern: "/{file...}", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/screen", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/fragment/games/{id}/settings", Scope: server.ScopeGlobal, Reason: "test"},
	}
	if got := checkRouteShadowing(rootFallback, nil); len(got) != 0 {
		t.Fatalf("GET /{file...} fallback should be exempted by rule: %v", got)
	}

	postWildcard := []server.RouteInfo{
		{Method: "POST", Pattern: "/{file...}", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "POST", Pattern: "/screen", Scope: server.ScopeGlobal, Reason: "test"},
	}
	if got := checkRouteShadowing(postWildcard, nil); len(got) != 1 {
		t.Fatalf("POST /{file...} should not be exempted: %v", got)
	}
}

func TestCheckRouteShadowingAllowlistRequiresPairAndReason(t *testing.T) {
	t.Parallel()
	routes := []server.RouteInfo{
		{Method: "GET", Pattern: "/worlds/{key}", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/worlds/new", Scope: server.ScopeGlobal, Reason: "test"},
		{Method: "GET", Pattern: "/worlds/other", Scope: server.ScopeGlobal, Reason: "test"},
	}
	allow := []shadowAllowEntry{
		{Method: "GET", FixedPattern: "/worlds/new", ParamPattern: "/worlds/{key}", Reason: "explicitly ordered"},
	}
	got := checkRouteShadowing(routes, allow)
	if len(got) != 1 || !strings.Contains(got[0], "/worlds/other") {
		t.Fatalf("expected only /worlds/other conflict, got %v", got)
	}

	noReason := []shadowAllowEntry{
		{Method: "GET", FixedPattern: "/worlds/new", ParamPattern: "/worlds/{key}", Reason: "  "},
	}
	if probs := checkRouteShadowing(routes[:2], noReason); len(probs) != 2 {
		t.Fatalf("expected empty-reason error plus conflict, got %v", probs)
	}
}
