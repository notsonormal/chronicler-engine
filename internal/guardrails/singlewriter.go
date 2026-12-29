package guardrails

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

// StoreRule names a port interface whose Game writes only allowed places may call. Every method
// of the interface is named in Writes (it writes a saved Game) or in Other (it does not).
type StoreRule struct {
	Name   string
	Pkg    string // from the module root, with slashes
	Type   string
	Writes []string
	Other  []string
}

// WritePlace is a place allowed to call the Game writes named in Methods of the store named in
// Store. File is a repo-relative file, or a directory ending in "/". A non-empty Function limits
// the place to that function or method name.
type WritePlace struct {
	Store    string
	File     string
	Function string
	Methods  []string
}

var storeRules = []StoreRule{
	{
		Name: "ports.Store", Pkg: "internal/application/ports", Type: "Store",
		Writes: []string{"Update", "SetActiveGame", "CreateGame", "ResetGame", "DeleteGame"},
		Other: []string{
			"Close", "Worlds", "World", "CreateWorld", "SaveWorld", "SaveTriggers", "ImportWorld", "DeleteWorld",
			"Characters", "Character", "SaveCharacter", "DeleteCharacter",
			"Personas", "Persona", "SavePersona", "DeletePersona",
			"Presets", "Preset", "SavePreset", "DeletePreset",
			"Settings", "SaveSettings", "DeleteConnection", "SetModeDefault",
			"ActiveGame", "Game", "ListSavedGames", "ListAllGameIDs",
			"Story", "Dock", "RewriteChats", "MemoryEntries", "CardChanges",
			"RecordCall", "LLMMessage", "ListLLMMessages", "ListAllLLMMessages", "NewestPerRole", "PruneLLMMessages", "PurgeLLMPrompts",
			"PutImage", "Image", "DeleteImage", "ListImageHashes",
			"GameRecords",
		},
	},
	{
		Name: "jobspec.Store", Pkg: "internal/application/jobspec", Type: "Store",
		Writes: []string{"Update", "SetRoom", "SaveSettings", "SetActive", "Reset", "Delete"},
		Other:  []string{"Game", "Settings", "Story", "Dock", "Read", "RecordCall", "Exists", "Initial", "StoryHasText", "CheckStartState", "CheckActiveRoom"},
	},
}

var writePlaces = []WritePlace{
	{Store: "ports.Store", File: "internal/application/jobsteps/store.go",
		Methods: []string{"Update", "SetActiveGame", "ResetGame", "DeleteGame"}}, // it is the engine's way to the store
	{Store: "ports.Store", File: "internal/application/games/games.go", Function: "Create",
		Methods: []string{"CreateGame"}}, // it runs inside HoldGameCreate, under the lock of the engine
	{Store: "ports.Store", File: "internal/application/games/games.go", Function: "Boot",
		Methods: []string{"SetActiveGame"}}, // it runs before the server answers requests
	{Store: "jobspec.Store", File: "internal/application/jobs/",
		Methods: []string{"Update", "SetRoom", "SaveSettings", "SetActive", "Reset", "Delete"}}, // the Job engine is the only writer of a saved Game
}

type storeSpec struct {
	name   string
	iface  *types.Interface
	writes []string
}

type placeMethod struct {
	place  int
	method string
}

// CheckSingleWriter returns the problems of the product code in root with the single writer
// principle: no call of a Game write of a store outside the allowed places, every method of each
// store marked as a Game write or as something else, and no stale allowed place.
func CheckSingleWriter(root string, rules []StoreRule, places []WritePlace) ([]string, error) {
	p, err := loadProduct(root)
	if err != nil {
		return nil, err
	}
	problems := p.singleWriterProblems(rules, places)
	slices.Sort(problems)
	return problems, nil
}

func (p *product) singleWriterProblems(rules []StoreRule, places []WritePlace) []string {
	specs, problems := p.storeSpecs(rules)
	writesByName := map[string][]*storeSpec{}
	for _, spec := range specs {
		for _, name := range spec.writes {
			writesByName[name] = append(writesByName[name], spec)
		}
	}
	scan := &writeScan{product: p, writesByName: writesByName, places: places, used: map[placeMethod]bool{}}
	for _, files := range p.files {
		for _, file := range files {
			scan.file(file)
		}
	}
	return slices.Concat(problems, scan.problems, stalePlaces(places, scan.used))
}

func (p *product) storeSpecs(rules []StoreRule) ([]*storeSpec, []string) {
	var specs []*storeSpec
	var problems []string
	for _, rule := range rules {
		iface, ok := p.storeInterface(rule)
		if !ok {
			problems = append(problems, fmt.Sprintf("the single-writer check cannot find the interface %s (%s.%s)", rule.Name, rule.Pkg, rule.Type))
			continue
		}
		writes, found := classifyMethods(rule, iface)
		problems = append(problems, found...)
		specs = append(specs, &storeSpec{name: rule.Name, iface: iface, writes: writes})
	}
	return specs, problems
}

func (p *product) storeInterface(rule StoreRule) (*types.Interface, bool) {
	for _, pkg := range p.packages {
		if pkg.Path() != p.module+"/"+rule.Pkg {
			continue
		}
		tn, ok := pkg.Scope().Lookup(rule.Type).(*types.TypeName)
		if !ok {
			return nil, false
		}
		iface, ok := tn.Type().Underlying().(*types.Interface)
		if !ok {
			return nil, false
		}
		iface.Complete()
		return iface, true
	}
	return nil, false
}

func classifyMethods(rule StoreRule, iface *types.Interface) (writes []string, problems []string) {
	actual := map[string]bool{}
	for i := range iface.NumMethods() {
		actual[iface.Method(i).Name()] = true
	}
	write := map[string]bool{}
	marked := map[string]bool{}
	for _, name := range rule.Writes {
		write[name], marked[name] = true, true
	}
	for _, name := range rule.Other {
		marked[name] = true
	}
	for name := range marked {
		if !actual[name] {
			problems = append(problems, fmt.Sprintf("the single-writer check marks %s.%s, which the interface does not have", rule.Name, name))
		}
	}
	for name := range actual {
		if !marked[name] {
			problems = append(problems, fmt.Sprintf("%s.%s is not marked as a Game write or as something else: the single-writer check cannot tell whether it writes a saved Game", rule.Name, name))
		} else if write[name] {
			writes = append(writes, name)
		}
	}
	return writes, problems
}

type writeScan struct {
	product      *product
	writesByName map[string][]*storeSpec
	places       []WritePlace
	used         map[placeMethod]bool
	problems     []string
}

func (s *writeScan) file(file *ast.File) {
	rel := s.product.fset.Position(file.Pos()).Filename
	if r, err := filepath.Rel(s.product.root, rel); err == nil {
		rel = r
	}
	rel = filepath.ToSlash(rel)
	for _, decl := range file.Decls {
		fnName := ""
		var node ast.Node = decl
		if fn, ok := decl.(*ast.FuncDecl); ok {
			fnName = fn.Name.Name
			node = fn.Body
		}
		ast.Inspect(node, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				s.call(rel, fnName, sel)
			}
			return true
		})
	}
}

func (s *writeScan) call(rel, fnName string, sel *ast.SelectorExpr) {
	selection := s.product.info.Selections[sel]
	if selection == nil {
		return
	}
	method, ok := selection.Obj().(*types.Func)
	if !ok {
		return
	}
	var matched []*storeSpec
	for _, spec := range s.writesByName[method.Name()] {
		if callsStore(selection.Recv(), method, spec.iface) {
			matched = append(matched, spec)
		}
	}
	if len(matched) == 0 {
		return
	}
	allowed := false
	for _, spec := range matched {
		for i, place := range s.places {
			if place.Store != spec.name || !slices.Contains(place.Methods, method.Name()) || !placeMatches(place, rel, fnName) {
				continue
			}
			allowed = true
			s.used[placeMethod{place: i, method: method.Name()}] = true
		}
	}
	if allowed {
		return
	}
	labels := make([]string, 0, len(matched))
	for _, spec := range matched {
		labels = append(labels, spec.name+"."+method.Name())
	}
	slices.Sort(labels)
	labels = slices.Compact(labels)
	who := fnName
	if who == "" {
		who = "the package"
	}
	line := s.product.fset.Position(sel.Pos()).Line
	s.problems = append(s.problems, fmt.Sprintf("%s:%d: %s calls %s, which writes a saved Game; the single writer principle does not allow this call", rel, line, who, strings.Join(labels, ", ")))
}

// callsStore says whether method, called on recv, can be the store's method of the same name. A
// concrete type is one only when it has every method of the store. An interface can hide a store
// behind any set of methods, so an equal signature is enough.
func callsStore(recv types.Type, method *types.Func, store *types.Interface) bool {
	if types.Implements(recv, store) || types.Implements(types.NewPointer(recv), store) {
		return true
	}
	if !types.IsInterface(method.Signature().Recv().Type()) {
		return false
	}
	write, _, _ := types.LookupFieldOrMethod(store, false, method.Pkg(), method.Name())
	return write != nil && types.Identical(method.Type(), write.Type())
}

func stalePlaces(places []WritePlace, used map[placeMethod]bool) []string {
	var problems []string
	for i, place := range places {
		label := place.Store + " in " + place.File
		if place.Function != "" {
			label += " " + place.Function
		}
		for _, method := range place.Methods {
			if !used[placeMethod{place: i, method: method}] {
				problems = append(problems, fmt.Sprintf("the allowed place %s names %s, but no call matches: remove the stale entry", label, method))
			}
		}
	}
	return problems
}

func placeMatches(place WritePlace, rel, fnName string) bool {
	if strings.HasSuffix(place.File, "/") {
		return strings.HasPrefix(rel, place.File) && (place.Function == "" || place.Function == fnName)
	}
	return rel == place.File && (place.Function == "" || place.Function == fnName)
}
