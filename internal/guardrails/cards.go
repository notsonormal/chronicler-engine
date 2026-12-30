package guardrails

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// CardOverlayRule names either a function (Type empty) or an interface/type method whose calls
// are restricted, optionally scoped to files under DirPrefix.
type CardOverlayRule struct {
	Name      string
	Pkg       string
	Type      string
	Method    string
	DirPrefix string
	Optional  bool
}

type CardOverlayPlace struct {
	Target   string
	File     string
	Function string
}

var cardOverlayRules = []CardOverlayRule{
	{Name: "story.OverlayCards", Pkg: "internal/domain/story", Method: "OverlayCards"},
	{Name: "ports.Store.Characters", Pkg: "internal/application/ports", Type: "Store", Method: "Characters", DirPrefix: "internal/application/jobsteps/"},
	{Name: "ports.Store.Character", Pkg: "internal/application/ports", Type: "Store", Method: "Character", DirPrefix: "internal/application/jobsteps/", Optional: true},
	{Name: "ports.Store.Persona", Pkg: "internal/application/ports", Type: "Store", Method: "Persona", DirPrefix: "internal/application/jobsteps/"},
}

var cardOverlayPlaces = []CardOverlayPlace{
	{Target: "story.OverlayCards", File: "internal/application/prompt/assemble.go", Function: "resolveCards"},
	{Target: "story.OverlayCards", File: "internal/application/jobsteps/cards.go", Function: "overlayCards"},
	{Target: "story.OverlayCards", File: "internal/application/views/game_characters.go", Function: "overlayGameCards"},
	{Target: "ports.Store.Characters", File: "internal/application/jobsteps/cards.go", Function: "loadWorld"},
	{Target: "ports.Store.Persona", File: "internal/application/jobsteps/cards.go", Function: "loadPersona"},
}

func CheckCardOverlay(root string, rules []CardOverlayRule, places []CardOverlayPlace) ([]string, error) {
	p, err := loadProduct(root)
	if err != nil {
		return nil, err
	}
	problems := p.cardOverlayProblems(rules, places)
	slices.Sort(problems)
	return problems, nil
}

type resolvedCardRule struct {
	rule CardOverlayRule
	spec activeRuleSpec
}

func (p *product) cardOverlayProblems(rules []CardOverlayRule, places []CardOverlayPlace) []string {
	var specs []resolvedCardRule
	var problems []string
	for _, r := range rules {
		spec, ok := p.resolveActiveRule(ActiveReadRule{
			Name: r.Name, Pkg: r.Pkg, Type: r.Type, Method: r.Method,
		})
		if !ok {
			if !r.Optional {
				problems = append(problems, fmt.Sprintf("the card-overlay guardrail cannot find %s (%s.%s.%s)", r.Name, r.Pkg, r.Type, r.Method))
			}
			continue
		}
		specs = append(specs, resolvedCardRule{rule: r, spec: spec})
	}

	used := make(map[int]bool, len(places))
	for _, pkg := range p.packages {
		for _, file := range p.files[pkg] {
			rel := p.relFile(p.fset.Position(file.Pos()).Filename)
			if strings.HasPrefix(rel, "internal/testkit/") {
				continue
			}
			problems = append(problems, p.checkCardOverlayFile(rel, file, specs, places, used)...)
		}
	}
	for i, place := range places {
		if used[i] {
			continue
		}
		label := place.Target + " in " + place.File
		if place.Function != "" {
			label += " " + place.Function
		}
		problems = append(problems, fmt.Sprintf("the allowed card-overlay place %s matches nothing: remove the stale entry", label))
	}
	return problems
}

func (p *product) checkCardOverlayFile(
	rel string,
	file *ast.File,
	specs []resolvedCardRule,
	places []CardOverlayPlace,
	used map[int]bool,
) []string {
	var problems []string
	seenSelIdents := map[*ast.Ident]bool{}
	inspect := func(fnName string, root ast.Node) {
		ast.Inspect(root, func(n ast.Node) bool {
			if _, isField := n.(*ast.Field); isField {
				return false
			}
			switch node := n.(type) {
			case *ast.SelectorExpr:
				seenSelIdents[node.Sel] = true
				if sel := p.info.Selections[node]; sel != nil {
					method, ok := sel.Obj().(*types.Func)
					if !ok {
						return true
					}
					for _, s := range specs {
						if (s.rule.DirPrefix == "" || strings.HasPrefix(rel, s.rule.DirPrefix)) && s.spec.matchesMethod(sel.Recv(), method) {
							reportOrAllowCardPlace(rel, fnName, p.fset.Position(node.Pos()).Line, s.rule.Name, places, used, &problems)
						}
					}
					return true
				}
				if fn, ok := p.info.Uses[node.Sel].(*types.Func); ok {
					for _, s := range specs {
						if (s.rule.DirPrefix == "" || strings.HasPrefix(rel, s.rule.DirPrefix)) && s.spec.matchesFunc(fn) {
							reportOrAllowCardPlace(rel, fnName, p.fset.Position(node.Pos()).Line, s.rule.Name, places, used, &problems)
						}
					}
				}
			case *ast.Ident:
				if seenSelIdents[node] {
					return true
				}
				if fn, ok := p.info.Uses[node].(*types.Func); ok {
					for _, s := range specs {
						if (s.rule.DirPrefix == "" || strings.HasPrefix(rel, s.rule.DirPrefix)) && s.spec.matchesFunc(fn) {
							reportOrAllowCardPlace(rel, fnName, p.fset.Position(node.Pos()).Line, s.rule.Name, places, used, &problems)
						}
					}
				}
			}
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

func reportOrAllowCardPlace(rel, fnName string, line int, target string, places []CardOverlayPlace, used map[int]bool, problems *[]string) {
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
	if !allowed {
		*problems = append(*problems, fmt.Sprintf("%s:%d (%s): forbidden card read/overlay via %s", rel, line, fnNameOrTop(fnName), target))
	}
}
