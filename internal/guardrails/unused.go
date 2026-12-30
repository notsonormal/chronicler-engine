package guardrails

import (
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var testOnlyPackages = []string{"internal/guardrails", "internal/promptproof", "internal/scenarios", "internal/testkit"}

var KeptForTests = map[string]string{
	"internal/adapters/llm/mock.Model.Queued":   "the mock model is a double, and only the browser tests run it inside the product",
	"internal/adapters/llm/mock.Model.Requests": "the mock model is a double, and only the browser tests run it inside the product",
	"internal/adapters/llm/mock.Model.Started":  "the mock model is a double, and only the browser tests run it inside the product",

	// Temporary entries for Story history backend until HTTP/HTML routes wire views.Reader.StoryHistory.
	"internal/adapters/storage/sqlite.loadStoryOutline":         "Story history HTTP handlers are wired in a follow-up step",
	"internal/adapters/storage/sqlite.playStore.StoryOutline":   "Story history HTTP handlers are wired in a follow-up step",
	"internal/adapters/storage/sqlite.playStore.HistoryCuts":    "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/jobsteps.Steps.HistoryStartMessageID": "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.Reader.StoryHistory":            "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistory":                   "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryCardChange":         "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryCharacterTag":       "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryCutDetails":         "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryDroppedItem":        "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryEntry":              "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryEventMarker":        "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryMemoryEntry":        "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryMemoryMarker":       "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryMemoryWrite":        "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryRoomBand":           "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryStateHeader":        "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.StoryHistoryTimeline":           "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.buildMemoryWritesByMessage":     "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.buildStateHeader":               "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.buildStoryHistoryTimeline":      "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.characterTagColor":              "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.characterTagPalette":            "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.diffCharactersPresent":          "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.eventHeaderOf":                  "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.mergeHistoryCutDetails":         "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.newStoryHistoryLookups":         "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.resolveCharacterTag":            "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.resolveStoryRoom":               "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.resolvedStoryRoom":              "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.storyHistoryKindLabel":          "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.storyHistoryLookups":            "Story history HTTP handlers are wired in a follow-up step",
	"internal/application/views.storyHistorySpeaker":            "Story history HTTP handlers are wired in a follow-up step",
}

// A method of a reached type also counts as reached when it answers a reached method of an interface
// of this module, when it answers any interface of another module, when a generic function asks for
// it, or when a template that can hold its type names it.
func UnusedCode(root string) (map[string]string, error) {
	p, err := loadProduct(root)
	if err != nil {
		return nil, err
	}
	return p.unusedCode(), nil
}

func ProductProblems(root string, kept map[string]string) ([]string, error) {
	p, err := loadProduct(root)
	if err != nil {
		return nil, err
	}
	problems := CheckUnused(p.unusedCode(), kept)
	problems = append(problems, p.singleWriterProblems(storeRules, writePlaces)...)
	problems = append(problems, p.activeGameProblems(activeGameRules, activeGamePlaces)...)
	problems = append(problems, p.cardOverlayProblems(cardOverlayRules, cardOverlayPlaces)...)
	slices.Sort(problems)
	return problems, nil
}

func (p *product) unusedCode() map[string]string {
	calls := slices.Concat(p.interfaceCalls(), p.templateCalls())
	reached := p.reach(calls)

	unused := map[string]string{}
	for _, pkg := range p.packages {
		path := strings.TrimPrefix(pkg.Path(), p.module+"/")
		report := func(o types.Object, name string) {
			// A constant holds no behaviour.
			if _, isConst := o.(*types.Const); isConst || reached[o] {
				return
			}
			at := p.fset.Position(o.Pos())
			file, _ := filepath.Rel(p.root, at.Filename)
			unused[path+"."+name] = fmt.Sprintf("%s:%d", filepath.ToSlash(file), at.Line)
		}
		for _, name := range pkg.Scope().Names() {
			o := pkg.Scope().Lookup(name)
			if name != "main" || pkg.Name() != "main" {
				report(o, name)
			}
			if named := namedType(o); named != nil && reached[o] {
				for m := range named.Methods() {
					report(m, name+"."+m.Name())
				}
			}
		}
	}
	return unused
}

func CheckUnused(unused, kept map[string]string) []string {
	var problems []string
	for name, at := range unused {
		if kept[name] == "" {
			problems = append(problems, at+" "+name+": the product does not use it, even when a test does. Delete it, and test what the product runs. A helper for tests belongs in a test file or internal/testkit")
		}
	}
	for name := range kept {
		if unused[name] == "" {
			problems = append(problems, "KeptForTests names "+name+", which the product uses or which is gone")
		}
	}
	slices.Sort(problems)
	return problems
}

type product struct {
	root     string
	module   string
	fset     *token.FileSet
	info     types.Info
	packages []*types.Package
	files    map[*types.Package][]*ast.File
	dirs     map[*types.Package]string
}

// sourceFirst imports the packages loadProduct checked itself, so each object exists once.
type sourceFirst struct {
	checked map[string]*types.Package
	other   types.Importer
}

func (i sourceFirst) Import(path string) (*types.Package, error) {
	if pkg := i.checked[path]; pkg != nil {
		return pkg, nil
	}
	return i.other.Import(path)
}

func loadProduct(root string) (*product, error) {
	list := exec.Command("go", "list", "-export", "-deps", "-f", "{{.ImportPath}}\t{{.Export}}\t{{.Dir}}\t{{join .GoFiles \",\"}}\t{{with .Module}}{{if .Main}}{{.Path}}{{end}}{{end}}", "./...")
	list.Dir = root
	out, err := list.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("%w: %s", err, exit.Stderr)
		}
		return nil, fmt.Errorf("go list: %w", err)
	}
	p := &product{root: root, fset: token.NewFileSet(), files: map[*types.Package][]*ast.File{}, dirs: map[*types.Package]string{}, info: types.Info{
		Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}}
	exports := map[string]string{}
	imports := sourceFirst{checked: map[string]*types.Package{}, other: importer.ForCompiler(p.fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})}
	for line := range strings.Lines(string(out)) { // a package comes after the ones it imports
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		path, dir, names, module := f[0], f[2], f[3], f[4]
		exports[path] = f[1]
		if module == "" || names == "" || slices.ContainsFunc(testOnlyPackages, func(t string) bool { return strings.HasPrefix(path+"/", module+"/"+t+"/") }) {
			continue
		}
		p.module = module
		var files []*ast.File
		for _, name := range strings.Split(names, ",") {
			file, err := parser.ParseFile(p.fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				return nil, err
			}
			files = append(files, file)
		}
		pkg, err := (&types.Config{Importer: imports}).Check(path, p.fset, files, &p.info)
		if err != nil {
			return nil, err
		}
		imports.checked[path] = pkg
		p.packages, p.files[pkg], p.dirs[pkg] = append(p.packages, pkg), files, dir
	}
	return p, nil
}

// A nil through is a call that no product code shows.
type call struct {
	of      types.Object
	through types.Object
	method  types.Object
}

func (p *product) reach(calls []call) map[types.Object]bool {
	names := p.names()
	reached := map[types.Object]bool{}
	var visit func(types.Object)
	visit = func(o types.Object) {
		if o == nil || reached[o] {
			return
		}
		reached[o] = true
		for _, named := range names[o] {
			visit(named)
		}
		// The type of a value counts, although `x := f()` does not name it, and so does a receiver.
		t := o.Type()
		if f, ok := o.(*types.Func); ok && f.Signature().Recv() != nil {
			t = f.Signature().Recv().Type()
		}
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		if named, ok := t.(*types.Named); ok {
			visit(named.Origin().Obj())
		}
	}
	for _, o := range names[nil] {
		visit(o)
	}
	for size := -1; size != len(reached); {
		size = len(reached)
		for _, c := range calls {
			if reached[c.of] && (c.through == nil || reached[c.through]) {
				visit(c.method)
			}
		}
	}
	return reached
}

// The objects of the main and init functions and of a blank variable are under nil: they run
// without a caller.
func (p *product) names() map[types.Object][]types.Object {
	names := map[types.Object][]types.Object{}
	note := func(n ast.Node, by ...types.Object) {
		ast.Inspect(n, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || p.info.Uses[id] == nil {
				return true
			}
			for _, o := range by {
				names[o] = append(names[o], origin(p.info.Uses[id]))
				names[o] = append(names[o], p.constraintMethods(id)...)
			}
			return true
		})
	}
	for pkg, files := range p.files {
		for _, file := range files {
			for _, decl := range file.Decls {
				switch decl := decl.(type) {
				case *ast.FuncDecl:
					self := p.info.Defs[decl.Name]
					if decl.Recv == nil && (decl.Name.Name == "init" || decl.Name.Name == "main" && pkg.Name() == "main") {
						self = nil
					}
					note(decl, self)
				case *ast.GenDecl:
					for _, spec := range decl.Specs {
						switch spec := spec.(type) {
						case *ast.TypeSpec:
							note(spec, p.info.Defs[spec.Name])
						case *ast.ValueSpec:
							for _, name := range spec.Names {
								self := p.info.Defs[name]
								if name.Name == "_" {
									self = nil
								}
								note(spec, self)
							}
						}
					}
				}
			}
		}
	}
	return names
}

func (p *product) constraintMethods(id *ast.Ident) []types.Object {
	instance, ok := p.info.Instances[id]
	if !ok {
		return nil
	}
	var params *types.TypeParamList
	switch t := p.info.Uses[id].Type().(type) {
	case *types.Signature:
		params = t.TypeParams()
	case *types.Named:
		params = t.TypeParams()
	}
	var out []types.Object
	for i := range params.Len() {
		if constraint, ok := params.At(i).Constraint().Underlying().(*types.Interface); ok {
			for m := range constraint.Methods() {
				out = append(out, interfaceMethodOn(instance.TypeArgs.At(i), m))
			}
		}
	}
	return out
}

func (p *product) interfaceCalls() []call {
	interfaces := p.interfaces()
	var calls []call
	for _, pkg := range p.packages {
		for _, name := range pkg.Scope().Names() {
			o := pkg.Scope().Lookup(name)
			named := namedType(o)
			if named == nil || types.IsInterface(named) || named.TypeParams().Len() > 0 {
				continue
			}
			for m := range named.Methods() {
				// The errors package finds these by a type assertion of its own.
				if slices.Contains([]string{"As", "Is", "Unwrap"}, m.Name()) {
					calls = append(calls, call{of: o, method: m})
				}
			}
			for _, i := range interfaces {
				if i.NumMethods() == 0 || !types.Implements(types.NewPointer(named), i) {
					continue
				}
				for m := range i.Methods() {
					c := call{of: o, method: interfaceMethodOn(named, m)}
					if m.Pkg() != nil && strings.HasPrefix(m.Pkg().Path()+"/", p.module+"/") {
						c.through = origin(m)
					}
					calls = append(calls, c)
				}
			}
		}
	}
	return calls
}

func (p *product) interfaces() []*types.Interface {
	var out []*types.Interface
	declares := func(scope *types.Scope) {
		for _, name := range scope.Names() {
			if t, ok := scope.Lookup(name).(*types.TypeName); ok {
				if i, ok := t.Type().Underlying().(*types.Interface); ok {
					out = append(out, i)
				}
			}
		}
	}
	declares(types.Universe) // error
	for pkg := range importedTransitively(p.packages...) {
		declares(pkg.Scope())
	}
	for _, tv := range p.info.Types { // the ones without a name
		if i, ok := tv.Type.(*types.Interface); ok && tv.IsType() {
			out = append(out, i)
		}
	}
	return out
}

var templateName = regexp.MustCompile(`\.([A-Z]\w*)`)

// A template can hold the types of the package its file lies in and of the packages it imports.
func (p *product) templateCalls() []call {
	var calls []call
	for _, pkg := range p.packages {
		names := map[string]bool{}
		_ = filepath.WalkDir(p.dirs[pkg], func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".html" || strings.Contains(path, "testdata") {
				return err
			}
			source, err := os.ReadFile(path)
			for _, name := range templateName.FindAllSubmatch(source, -1) {
				names[string(name[1])] = true
			}
			return err
		})
		if len(names) == 0 {
			continue
		}
		for held := range importedTransitively(pkg) {
			for _, name := range held.Scope().Names() {
				o := held.Scope().Lookup(name)
				if named := namedType(o); named != nil {
					for m := range named.Methods() {
						if names[m.Name()] {
							calls = append(calls, call{of: o, method: m})
						}
					}
				}
			}
		}
	}
	return calls
}

func importedTransitively(packages ...*types.Package) map[*types.Package]bool {
	seen := map[*types.Package]bool{}
	var walk func(*types.Package)
	walk = func(pkg *types.Package) {
		if seen[pkg] {
			return
		}
		seen[pkg] = true
		for _, i := range pkg.Imports() {
			walk(i)
		}
	}
	for _, pkg := range packages {
		walk(pkg)
	}
	return seen
}

func namedType(o types.Object) *types.Named {
	if t, ok := o.(*types.TypeName); ok && !t.IsAlias() {
		if named, ok := t.Type().(*types.Named); ok {
			return named
		}
	}
	return nil
}

func interfaceMethodOn(t types.Type, m *types.Func) types.Object {
	if sel := types.NewMethodSet(types.NewPointer(t)).Lookup(m.Pkg(), m.Name()); sel != nil {
		return origin(sel.Obj())
	}
	return nil
}

func origin(o types.Object) types.Object {
	switch o := o.(type) {
	case *types.Func:
		return o.Origin()
	case *types.Var:
		return o.Origin()
	}
	return o
}
