package guardrails

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

type symbolRule struct {
	name      string
	pkg       string
	typ       string
	method    string
	dirPrefix string
}

type allowedPlace struct {
	target   string
	file     string
	function string
}

type resolvedRule struct {
	rule  symbolRule
	iface *types.Interface
	fn    *types.Func
}

type symbolCheckConfig struct {
	guardrailName  string
	rules          []symbolRule
	places         []allowedPlace
	forbiddenMsg   func(rel, fnName string, line int, target string) string
	extraNodeCheck func(p *product, rel, fnName string, n ast.Node, allow func(target string) bool, problems *[]string)
}

func (p *product) checkSymbolRules(cfg symbolCheckConfig) []string {
	specs, problems := p.resolveSymbolRules(cfg.guardrailName, cfg.rules)
	used := make(map[int]bool, len(cfg.places))
	for _, pkg := range p.packages {
		for _, file := range p.files[pkg] {
			rel := p.relFile(p.fset.Position(file.Pos()).Filename)
			if strings.HasPrefix(rel, "internal/testkit/") {
				continue
			}
			problems = append(problems, p.checkSymbolFile(rel, file, specs, cfg, used)...)
		}
	}
	problems = append(problems, staleSymbolPlaces(cfg.guardrailName, cfg.places, used)...)
	slices.Sort(problems)
	return problems
}

func (p *product) resolveSymbolRules(guardrailName string, rules []symbolRule) ([]resolvedRule, []string) {
	var specs []resolvedRule
	var problems []string
	for _, rule := range rules {
		spec, ok := p.resolveSymbolRule(rule)
		if !ok {
			problems = append(problems, fmt.Sprintf("the %s guardrail cannot find %s (%s.%s.%s)", guardrailName, rule.name, rule.pkg, rule.typ, rule.method))
			continue
		}
		specs = append(specs, spec)
	}
	return specs, problems
}

func (p *product) resolveSymbolRule(rule symbolRule) (resolvedRule, bool) {
	wantPkg := p.module + "/" + rule.pkg
	for _, pkg := range p.packages {
		if pkg.Path() != wantPkg {
			continue
		}
		if rule.typ == "" {
			fn, ok := pkg.Scope().Lookup(rule.method).(*types.Func)
			if !ok {
				return resolvedRule{}, false
			}
			return resolvedRule{rule: rule, fn: fn}, true
		}
		tn, ok := pkg.Scope().Lookup(rule.typ).(*types.TypeName)
		if !ok {
			return resolvedRule{}, false
		}
		if iface, isIface := tn.Type().Underlying().(*types.Interface); isIface {
			iface.Complete()
			obj, _, _ := types.LookupFieldOrMethod(iface, false, pkg, rule.method)
			if _, ok := obj.(*types.Func); !ok {
				return resolvedRule{}, false
			}
			return resolvedRule{rule: rule, iface: iface}, true
		}
		obj, _, _ := types.LookupFieldOrMethod(tn.Type(), true, pkg, rule.method)
		fn, ok := obj.(*types.Func)
		if !ok {
			return resolvedRule{}, false
		}
		return resolvedRule{rule: rule, fn: fn}, true
	}
	return resolvedRule{}, false
}

func (p *product) relFile(filename string) string {
	rel, err := filepath.Rel(p.root, filename)
	if err != nil {
		return filepath.ToSlash(filename)
	}
	return filepath.ToSlash(rel)
}

func (p *product) checkSymbolFile(
	rel string,
	file *ast.File,
	specs []resolvedRule,
	cfg symbolCheckConfig,
	used map[int]bool,
) []string {
	var problems []string
	seenSelIdents := map[*ast.Ident]bool{}
	inspect := func(fnName string, root ast.Node) {
		allow := func(target string) bool {
			return allowSymbolPlace(rel, fnName, target, cfg.places, used)
		}
		reportOrAllow := func(line int, target string) {
			if allow(target) {
				return
			}
			problems = append(problems, cfg.forbiddenMsg(rel, fnName, line, target))
		}
		ast.Inspect(root, func(n ast.Node) bool {
			if _, isField := n.(*ast.Field); isField {
				return false
			}
			switch node := n.(type) {
			case *ast.SelectorExpr:
				seenSelIdents[node.Sel] = true
				if sel := p.info.Selections[node]; sel != nil {
					if method, ok := sel.Obj().(*types.Func); ok {
						for _, spec := range specs {
							if spec.appliesTo(rel) && spec.matchesMethod(sel.Recv(), method) {
								reportOrAllow(p.fset.Position(node.Pos()).Line, spec.rule.name)
							}
						}
					}
					return true
				}
				if fn, ok := p.info.Uses[node.Sel].(*types.Func); ok {
					for _, spec := range specs {
						if spec.appliesTo(rel) && spec.matchesFunc(fn) {
							reportOrAllow(p.fset.Position(node.Pos()).Line, spec.rule.name)
						}
					}
				}
			case *ast.Ident:
				if seenSelIdents[node] {
					return true
				}
				if fn, ok := p.info.Uses[node].(*types.Func); ok {
					for _, spec := range specs {
						if spec.appliesTo(rel) && spec.matchesFunc(fn) {
							reportOrAllow(p.fset.Position(node.Pos()).Line, spec.rule.name)
						}
					}
				}
			default:
				if cfg.extraNodeCheck != nil {
					cfg.extraNodeCheck(p, rel, fnName, n, allow, &problems)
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

func (s resolvedRule) appliesTo(rel string) bool {
	return s.rule.dirPrefix == "" || strings.HasPrefix(rel, s.rule.dirPrefix)
}

func (s resolvedRule) matchesMethod(recv types.Type, method *types.Func) bool {
	if s.rule.method != method.Name() {
		return false
	}
	if s.iface != nil {
		return callsStore(recv, method, s.iface)
	}
	return s.fn != nil && method == s.fn
}

func (s resolvedRule) matchesFunc(fn *types.Func) bool {
	return s.iface == nil && s.rule.typ == "" && s.fn != nil && fn == s.fn
}

func allowSymbolPlace(rel, fnName, target string, places []allowedPlace, used map[int]bool) bool {
	allowed := false
	for i, place := range places {
		if place.target != target || place.file != rel {
			continue
		}
		if place.function != "" && place.function != fnName {
			continue
		}
		allowed = true
		used[i] = true
	}
	return allowed
}

func staleSymbolPlaces(guardrailName string, places []allowedPlace, used map[int]bool) []string {
	var problems []string
	for i, place := range places {
		if used[i] {
			continue
		}
		label := place.target + " in " + place.file
		if place.function != "" {
			label += " " + place.function
		}
		problems = append(problems, fmt.Sprintf("the allowed %s place %s matches nothing: remove the stale entry", guardrailName, label))
	}
	return problems
}

func fnNameOrTop(fnName string) string {
	if fnName == "" {
		return "<top>"
	}
	return fnName
}
