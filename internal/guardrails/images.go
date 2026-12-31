package guardrails

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

type imageStorePlace struct {
	file     string
	function string
}

// New image bytes must pass catalogue.IntakeImage before they are stored. Only these places call
// PutImage: card uploads after the intake, and undo restoring images the engine already holds.
var imageStorePlaces = []imageStorePlace{
	{file: "internal/application/catalogue/images.go", function: "verifyAndStorePortraits"},
	{file: "internal/application/catalogue/undo.go", function: "Undo"},
}

func CheckImageIntake(files []GoFile) ([]string, error) {
	var problems []string
	for _, file := range files {
		if file.IsTest() || strings.HasPrefix(file.Path, "internal/testkit/") {
			continue
		}
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, file.Path, file.Source, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range parsed.Decls {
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
				if !ok || sel.Sel.Name != "PutImage" {
					return true
				}
				for _, place := range imageStorePlaces {
					if place.file == file.Path && place.function == fn.Name.Name {
						return true
					}
				}
				position := fset.Position(sel.Pos())
				problems = append(problems, fmt.Sprintf(
					"%s:%d: %s calls PutImage outside the image intake: new image bytes must pass catalogue.IntakeImage first",
					file.Path, position.Line, fn.Name.Name,
				))
				return true
			})
		}
	}
	return problems, nil
}

// World and Game imports store through ports.WorldImport.Images without calling PutImage directly, so CheckImageIntake alone cannot see them.
func CheckImageImportIntake(root string) ([]string, error) {
	p, err := loadProduct(root)
	if err != nil {
		return nil, err
	}
	return p.imageImportIntakeProblems(), nil
}

func (p *product) imageImportIntakeProblems() []string {
	intakeObj := p.findIntakeImage()
	reaches := p.functionsReaching(intakeObj)
	var problems []string
	for _, files := range p.files {
		for _, file := range files {
			rel := p.relFile(p.fset.Position(file.Pos()).Filename)
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				fnObj := p.info.Defs[fn.Name]
				top := fn.Name.Name
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					switch node := n.(type) {
					case *ast.AssignStmt:
						for i, lhs := range node.Lhs {
							sel, ok := lhs.(*ast.SelectorExpr)
							if !ok || i >= len(node.Rhs) || !p.isImportImageSelector(sel) {
								continue
							}
							if !isTrustedImportImages(node.Rhs[i], reaches[fnObj], p) {
								fileLabel := p.fset.Position(sel.Pos())
								owner := p.importTypeName(sel)
								problems = append(problems, fmt.Sprintf(
									"%s:%d: %s fills %s.%s outside the image intake: import images must come from catalogue.IntakeImage or copy an existing import image list",
									rel, fileLabel.Line, top, owner, sel.Sel.Name,
								))
							}
						}
					case *ast.CompositeLit:
						if !p.isImportStructLit(node) {
							return true
						}
						fieldType := p.info.Types[node].Type
						named := namedStruct(fieldType)
						if named == nil {
							return true
						}
						fields := structImageFields(named)
						for i, elt := range node.Elts {
							var key string
							var value ast.Expr
							switch e := elt.(type) {
							case *ast.KeyValueExpr:
								if id, ok := e.Key.(*ast.Ident); ok {
									key = id.Name
								}
								value = e.Value
							default:
								if i < len(fields) {
									key = fields[i]
								}
								value = e
							}
							if key == "" || !slices.Contains(fields, key) {
								continue
							}
							if !isTrustedImportImages(value, reaches[fnObj], p) {
								pos := p.fset.Position(node.Pos())
								problems = append(problems, fmt.Sprintf(
									"%s:%d: %s fills %s.%s outside the image intake: import images must come from catalogue.IntakeImage or copy an existing import image list",
									rel, pos.Line, top, named.Obj().Name(), key,
								))
							}
						}
					}
					return true
				})
			}
		}
	}
	slices.Sort(problems)
	return problems
}

func (p *product) findIntakeImage() types.Object {
	for _, pkg := range p.packages {
		if pkg.Path() != p.module+"/internal/application/catalogue" {
			continue
		}
		if obj := pkg.Scope().Lookup("IntakeImage"); obj != nil {
			return obj
		}
	}
	return nil
}

func (p *product) functionsReaching(intake types.Object) map[types.Object]bool {
	edges := map[types.Object][]types.Object{}
	direct := map[types.Object]bool{}
	for _, files := range p.files {
		for _, file := range files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				caller := p.info.Defs[fn.Name]
				if caller == nil {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					sel, ok := n.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					selection := p.info.Selections[sel]
					if selection == nil {
						return true
					}
					callee, ok := selection.Obj().(*types.Func)
					if !ok {
						return true
					}
					if callee == intake {
						direct[caller] = true
					}
					edges[caller] = append(edges[caller], callee)
					return true
				})
			}
		}
	}
	if intake != nil {
		// A direct call of an imported function is a Uses entry, not a method Selection.
		for obj := range p.objectsUsingIntake(intake) {
			direct[obj] = true
		}
	}
	reaches := map[types.Object]bool{}
	visiting := map[types.Object]bool{}
	var visit func(types.Object) bool
	visit = func(obj types.Object) bool {
		if obj == nil {
			return false
		}
		if reaches[obj] {
			return true
		}
		if visiting[obj] {
			return false
		}
		visiting[obj] = true
		found := direct[obj]
		for _, next := range edges[obj] {
			if visit(next) {
				found = true
			}
		}
		delete(visiting, obj)
		reaches[obj] = found
		return found
	}
	callers := make([]types.Object, 0, len(edges)+len(direct))
	for obj := range edges {
		callers = append(callers, obj)
	}
	for obj := range direct {
		callers = append(callers, obj)
	}
	for _, obj := range callers {
		visit(obj)
	}
	return reaches
}

func (p *product) objectsUsingIntake(intake types.Object) map[types.Object]bool {
	out := map[types.Object]bool{}
	for _, files := range p.files {
		for _, file := range files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				caller := p.info.Defs[fn.Name]
				if caller == nil {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					ident, ok := n.(*ast.Ident)
					if !ok || p.info.Uses[ident] != intake {
						return true
					}
					out[caller] = true
					return true
				})
			}
		}
	}
	return out
}

func (p *product) isImportImageSelector(sel *ast.SelectorExpr) bool {
	selection := p.info.Selections[sel]
	if selection == nil {
		return false
	}
	field, ok := selection.Obj().(*types.Var)
	if !ok || !isImageSlice(field.Type()) {
		return false
	}
	return p.isImportType(selection.Recv())
}

func (p *product) isImportStructLit(lit *ast.CompositeLit) bool {
	if lit == nil {
		return false
	}
	named := namedStruct(p.info.Types[lit].Type)
	if named == nil {
		return false
	}
	obj := named.Obj()
	if obj.Pkg() == nil || obj.Pkg().Path() != p.module+"/internal/application/ports" {
		return false
	}
	return obj.Name() == "WorldImport" || obj.Name() == "GameImport"
}

func (p *product) importTypeName(sel *ast.SelectorExpr) string {
	selection := p.info.Selections[sel]
	if selection != nil {
		if named := namedStruct(selection.Recv()); named != nil {
			return named.Obj().Name()
		}
	}
	return "WorldImport"
}

func (p *product) isImportType(t types.Type) bool {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj.Pkg() == nil || obj.Pkg().Path() != p.module+"/internal/application/ports" {
		return false
	}
	return obj.Name() == "WorldImport" || obj.Name() == "GameImport"
}

func namedStruct(t types.Type) *types.Named {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return nil
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return nil
	}
	return named
}

func structImageFields(named *types.Named) []string {
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	var fields []string
	for i := range st.NumFields() {
		f := st.Field(i)
		if isImageSlice(f.Type()) {
			fields = append(fields, f.Name())
		}
	}
	return fields
}

func isImageSlice(t types.Type) bool {
	slice, ok := t.(*types.Slice)
	if !ok {
		return false
	}
	named, ok := slice.Elem().(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() != "" && obj.Pkg().Name() == "world" && obj.Name() == "Image"
}

func isTrustedImportImages(expr ast.Expr, reachesIntake bool, p *product) bool {
	if reachesIntake {
		return true
	}
	return p.copiesImportImages(expr)
}

func (p *product) copiesImportImages(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return p.copiesImportImages(e.X)
	case *ast.SelectorExpr:
		if selection := p.info.Selections[e]; selection != nil {
			if field, ok := selection.Obj().(*types.Var); ok && isImageSlice(field.Type()) {
				return true
			}
		}
	case *ast.CallExpr:
		callee := p.calledFunction(e.Fun)
		if callee == nil || p.functionHasImageLiteral(callee) {
			return false
		}
		for _, arg := range e.Args {
			if p.copiesImportImages(arg) {
				return true
			}
		}
	}
	return false
}

func (p *product) calledFunction(expr ast.Expr) *types.Func {
	switch fn := expr.(type) {
	case *ast.Ident:
		obj, _ := p.info.Uses[fn].(*types.Func)
		return obj
	case *ast.SelectorExpr:
		if selection := p.info.Selections[fn]; selection != nil {
			obj, _ := selection.Obj().(*types.Func)
			return obj
		}
		obj, _ := p.info.Uses[fn.Sel].(*types.Func)
		return obj
	default:
		return nil
	}
}

func (p *product) functionHasImageLiteral(fn *types.Func) bool {
	for _, files := range p.files {
		for _, file := range files {
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.FuncDecl)
				if !ok || p.info.Defs[d.Name] != fn || d.Body == nil {
					continue
				}
				found := false
				ast.Inspect(d.Body, func(n ast.Node) bool {
					lit, ok := n.(*ast.CompositeLit)
					if !ok {
						return true
					}
					t := p.info.Types[lit].Type
					if isImageValueOrSlice(t) {
						found = true
						return false
					}
					return true
				})
				return found
			}
		}
	}
	return false
}

func isImageValueOrSlice(t types.Type) bool {
	if named, ok := t.(*types.Named); ok {
		obj := named.Obj()
		if obj.Pkg() != nil && obj.Pkg().Name() == "world" && obj.Name() == "Image" {
			return true
		}
	}
	if slice, ok := t.(*types.Slice); ok {
		if named, ok := slice.Elem().(*types.Named); ok {
			obj := named.Obj()
			return obj.Pkg() != nil && obj.Pkg().Name() == "world" && obj.Name() == "Image"
		}
	}
	return false
}
