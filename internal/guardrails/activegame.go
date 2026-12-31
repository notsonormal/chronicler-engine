package guardrails

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const activeGameSQLTarget = "sql.active_game"

// When Type is empty, Method names a package-level function.
type ActiveReadRule struct {
	Name   string
	Pkg    string
	Type   string
	Method string
}

// ActiveReadPlace allows Target (an ActiveReadRule.Name or activeGameSQLTarget) in File (optionally
// limited to Function).
type ActiveReadPlace struct {
	Target   string
	File     string
	Function string
}

var activeGameRules = []ActiveReadRule{
	{Name: "ports.Store.ActiveGame", Pkg: "internal/application/ports", Type: "Store", Method: "ActiveGame"},
	{Name: "ports.InitialGame", Pkg: "internal/application/ports", Method: "InitialGame"},
	{Name: "jobspec.Store.Initial", Pkg: "internal/application/jobspec", Type: "Store", Method: "Initial"},
	{Name: "jobs.Engine.initialGame", Pkg: "internal/application/jobs", Type: "Engine", Method: "initialGame"},
	{Name: "httpkit.GameLookup.Initial", Pkg: "internal/adapters/http/httpkit", Type: "GameLookup", Method: "Initial"},
	{Name: "httpkit.ResolveGame", Pkg: "internal/adapters/http/httpkit", Method: "ResolveGame"},
}

var activeGamePlaces = []ActiveReadPlace{
	{Target: "ports.Store.ActiveGame", File: "internal/application/ports/store.go", Function: "InitialGame"},
	{Target: "ports.Store.ActiveGame", File: "internal/application/games/games.go", Function: "activeGame"},
	{Target: "ports.Store.ActiveGame", File: "internal/bootstrap/export.go", Function: "Export"},
	{Target: "ports.InitialGame", File: "internal/application/games/games.go", Function: "Initial"},
	{Target: "ports.InitialGame", File: "internal/application/jobsteps/store.go", Function: "Initial"},
	{Target: "jobspec.Store.Initial", File: "internal/application/jobs/requests.go", Function: "initialGame"},
	// jobspec.Store also satisfies httpkit.GameLookup, so each of the two reads matches both rules.
	{Target: "httpkit.GameLookup.Initial", File: "internal/application/jobs/requests.go", Function: "initialGame"},
	{Target: "jobspec.Store.Initial", File: "internal/adapters/http/httpkit/httpkit.go", Function: "ResolveGame"},
	{Target: "jobs.Engine.initialGame", File: "internal/application/jobs/requests.go", Function: "begin"},
	{Target: "httpkit.GameLookup.Initial", File: "internal/adapters/http/httpkit/httpkit.go", Function: "ResolveGame"},
	{Target: "httpkit.ResolveGame", File: "internal/adapters/http/httpkit/httpkit.go", Function: "GameBound"},
	{Target: "httpkit.ResolveGame", File: "internal/adapters/http/server/server.go", Function: "screen"},
	{Target: "httpkit.ResolveGame", File: "internal/adapters/http/server/games.go", Function: "newGameForm"},
	{Target: activeGameSQLTarget, File: "internal/adapters/storage/sqlite/sql.go"},
	{Target: activeGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "activeID"},
	{Target: activeGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "setActive"},
	{Target: activeGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "ResetGame"},
	{Target: activeGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "DeleteGame"},
}

type activeRuleSpec struct {
	rule  ActiveReadRule
	iface *types.Interface
	fn    *types.Func
}

func ActiveGameProblems(root string) ([]string, error) {
	return CheckActiveGame(root, activeGameRules, activeGamePlaces)
}

func CheckActiveGame(root string, rules []ActiveReadRule, places []ActiveReadPlace) ([]string, error) {
	p, err := loadProduct(root)
	if err != nil {
		return nil, err
	}
	problems := p.activeGameProblems(rules, places)
	slices.Sort(problems)
	return problems, nil
}

func (p *product) activeGameProblems(rules []ActiveReadRule, places []ActiveReadPlace) []string {
	specs, problems := p.activeRuleSpecs(rules)
	used := make(map[int]bool, len(places))
	for _, pkg := range p.packages {
		for _, file := range p.files[pkg] {
			rel := p.relFile(p.fset.Position(file.Pos()).Filename)
			if strings.HasPrefix(rel, "internal/testkit/") {
				continue
			}
			problems = append(problems, p.checkActiveGameFile(rel, file, specs, places, used)...)
		}
	}
	return append(problems, staleActivePlaces(places, used)...)
}

func (p *product) activeRuleSpecs(rules []ActiveReadRule) ([]activeRuleSpec, []string) {
	var specs []activeRuleSpec
	var problems []string
	for _, rule := range rules {
		spec, ok := p.resolveActiveRule(rule)
		if !ok {
			problems = append(problems, fmt.Sprintf("the active-Game guardrail cannot find %s (%s.%s.%s)", rule.Name, rule.Pkg, rule.Type, rule.Method))
			continue
		}
		specs = append(specs, spec)
	}
	return specs, problems
}

func (p *product) resolveActiveRule(rule ActiveReadRule) (activeRuleSpec, bool) {
	wantPkg := p.module + "/" + rule.Pkg
	for _, pkg := range p.packages {
		if pkg.Path() != wantPkg {
			continue
		}
		if rule.Type == "" {
			fn, ok := pkg.Scope().Lookup(rule.Method).(*types.Func)
			if !ok {
				return activeRuleSpec{}, false
			}
			return activeRuleSpec{rule: rule, fn: fn}, true
		}
		tn, ok := pkg.Scope().Lookup(rule.Type).(*types.TypeName)
		if !ok {
			return activeRuleSpec{}, false
		}
		if iface, isIface := tn.Type().Underlying().(*types.Interface); isIface {
			iface.Complete()
			obj, _, _ := types.LookupFieldOrMethod(iface, false, pkg, rule.Method)
			if _, ok := obj.(*types.Func); !ok {
				return activeRuleSpec{}, false
			}
			return activeRuleSpec{rule: rule, iface: iface}, true
		}
		obj, _, _ := types.LookupFieldOrMethod(tn.Type(), true, pkg, rule.Method)
		fn, ok := obj.(*types.Func)
		if !ok {
			return activeRuleSpec{}, false
		}
		return activeRuleSpec{rule: rule, fn: fn}, true
	}
	return activeRuleSpec{}, false
}

func (p *product) relFile(filename string) string {
	rel, err := filepath.Rel(p.root, filename)
	if err != nil {
		return filepath.ToSlash(filename)
	}
	return filepath.ToSlash(rel)
}

func (p *product) checkActiveGameFile(rel string, file *ast.File, specs []activeRuleSpec, places []ActiveReadPlace, used map[int]bool) []string {
	var problems []string
	seenSelIdents := map[*ast.Ident]bool{}
	inspect := func(fnName string, root ast.Node) {
		ast.Inspect(root, func(n ast.Node) bool {
			if _, isField := n.(*ast.Field); isField {
				return false
			}
			p.checkActiveGameNode(rel, fnName, n, seenSelIdents, specs, places, used, &problems)
			return true
		})
	}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if fn.Body != nil {
				inspect(fn.Name.Name, fn.Body)
			}
			continue
		}
		inspect("", decl)
	}
	return problems
}

func (p *product) checkActiveGameNode(
	rel, fnName string,
	n ast.Node,
	seenSelIdents map[*ast.Ident]bool,
	specs []activeRuleSpec,
	places []ActiveReadPlace,
	used map[int]bool,
	problems *[]string,
) {
	switch node := n.(type) {
	case *ast.SelectorExpr:
		seenSelIdents[node.Sel] = true
		if sel := p.info.Selections[node]; sel != nil {
			method, ok := sel.Obj().(*types.Func)
			if !ok {
				return
			}
			for _, spec := range specs {
				if spec.matchesMethod(sel.Recv(), method) {
					reportOrAllowActiveRead(rel, fnName, p.fset.Position(node.Pos()).Line, spec.rule.Name, places, used, problems)
				}
			}
			return
		}
		if fn, ok := p.info.Uses[node.Sel].(*types.Func); ok {
			for _, spec := range specs {
				if spec.matchesFunc(fn) {
					reportOrAllowActiveRead(rel, fnName, p.fset.Position(node.Pos()).Line, spec.rule.Name, places, used, problems)
				}
			}
		}
	case *ast.Ident:
		if seenSelIdents[node] {
			return
		}
		if fn, ok := p.info.Uses[node].(*types.Func); ok {
			for _, spec := range specs {
				if spec.matchesFunc(fn) {
					reportOrAllowActiveRead(rel, fnName, p.fset.Position(node.Pos()).Line, spec.rule.Name, places, used, problems)
				}
			}
		}
	case *ast.BasicLit:
		if node.Kind != token.STRING {
			return
		}
		text, err := strconv.Unquote(node.Value)
		if err != nil || !strings.Contains(text, "active_game") {
			return
		}
		if allowActivePlace(rel, fnName, activeGameSQLTarget, places, used) {
			return
		}
		pos := p.fset.Position(node.Pos())
		*problems = append(*problems, fmt.Sprintf("%s:%d (%s): forbidden reference to SQL table active_game", rel, pos.Line, fnNameOrTop(fnName)))
	}
}

func (s activeRuleSpec) matchesMethod(recv types.Type, method *types.Func) bool {
	if s.rule.Method != method.Name() {
		return false
	}
	if s.iface != nil {
		return callsStore(recv, method, s.iface)
	}
	return s.fn != nil && method == s.fn
}

func (s activeRuleSpec) matchesFunc(fn *types.Func) bool {
	return s.iface == nil && s.rule.Type == "" && s.fn != nil && fn == s.fn
}

func reportOrAllowActiveRead(rel, fnName string, line int, target string, places []ActiveReadPlace, used map[int]bool, problems *[]string) {
	if allowActivePlace(rel, fnName, target, places, used) {
		return
	}
	*problems = append(*problems, fmt.Sprintf("%s:%d (%s): forbidden read of stored active Game via %s", rel, line, fnNameOrTop(fnName), target))
}

func allowActivePlace(rel, fnName, target string, places []ActiveReadPlace, used map[int]bool) bool {
	allowed := false
	for i, place := range places {
		if place.Target != target || place.File != rel {
			continue
		}
		if place.Function != "" && place.Function != fnName {
			continue
		}
		allowed = true
		used[i] = true
	}
	return allowed
}

func staleActivePlaces(places []ActiveReadPlace, used map[int]bool) []string {
	var problems []string
	for i, place := range places {
		if used[i] {
			continue
		}
		label := place.Target + " in " + place.File
		if place.Function != "" {
			label += " " + place.Function
		}
		problems = append(problems, fmt.Sprintf("the allowed active-Game place %s matches nothing: remove the stale entry", label))
	}
	return problems
}

func fnNameOrTop(fnName string) string {
	if fnName == "" {
		return "<top>"
	}
	return fnName
}
