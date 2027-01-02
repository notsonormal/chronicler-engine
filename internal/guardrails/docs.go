package guardrails

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	inlineLink      = regexp.MustCompile(`\]\(\s*<?([^)\s]+)`)
	linkDefinition  = regexp.MustCompile(`^\s*\[[^\]]+\]:\s*(\S+)`)
	referencesTitle = regexp.MustCompile(`^##\s+Document References\s*$`)
	docPath         = regexp.MustCompile(`^[\w./-]+\.md(#[\w-]*)?$`)
	sectionOfDoc    = regexp.MustCompile(`\.md\b.*§`)
	repoPath        = regexp.MustCompile(`(?:^|[^\w/.-])(?:\./)?((?:internal|cmd|scripts|docs|data|models|tests|assets)/[A-Za-z0-9_][A-Za-z0-9_./-]*)`)
	knownFile       = regexp.MustCompile(`\.(?:go|mod|sum|py|sh|js|mjs|ts|json|toml|yaml|yml|html|css|md|txt|tla|cfg|png|jpg|webp|svg|zip|sqlite)$`)
	lineCitation    = regexp.MustCompile("`[^`\\s]*\\.(?:go|py|js|mjs|ts|html|css|toml|json):[0-9][0-9,:-]*`")
	headingLine     = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*$`)
	whyHeading      = regexp.MustCompile(`^Why\b`)
)

func CheckDocs(files map[string]string, exists func(string) bool) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		dir := path.Dir(name)
		explanation := dir == "docs/explanation"
		standing := explanation || dir == "docs/reference"
		inBody := true
		lines, unclosed := markdownLines(files[name])
		if unclosed != 0 {
			out = append(out, fmt.Sprintf("%s:%d: no line closes the code block, so no rule reads the rest", name, unclosed))
		}
		for _, line := range lines {
			if line.kind != mdProse {
				continue
			}
			problem := func(format string, args ...any) {
				out = append(out, fmt.Sprintf("%s:%d: ", name, line.n)+fmt.Sprintf(format, args...))
			}
			spans, rest := splitCode(line.text)
			links := docLinks(rest)
			if referencesTitle.MatchString(line.text) {
				inBody = false
			}
			for _, link := range links {
				target := path.Join(dir, link)
				if strings.HasPrefix(link, "/") {
					target = path.Clean(strings.TrimPrefix(link, "/"))
				}
				if !isPattern(link) && !inRepo(target, exists) {
					problem("the link to %s is dead", link)
				}
			}
			for _, span := range spans {
				for _, missing := range deadPaths(span, dir, exists) {
					problem("`%s` does not exist", missing)
				}
			}
			if standing && inBody {
				found := false
				for _, link := range links {
					found = true
					problem("the link to %s belongs under ## Document References", link)
				}
				for _, span := range spans {
					if docPath.MatchString(span) && !isPattern(span) {
						found = true
						problem("`%s` belongs under ## Document References", span)
					}
				}
				if !found && sectionOfDoc.MatchString(line.text) {
					problem("a §Section mention of a doc belongs under ## Document References")
				}
			}
			if standing || dir == "." {
				for _, cited := range lineCitation.FindAllString(line.text, -1) {
					problem("%s cites a line number, which goes stale: name the symbol", cited)
				}
			}
			if standing {
				for _, cited := range scenarioMention.FindAllString(line.text, -1) {
					problem("%q cites a scenario number, which goes stale: state the behaviour", cited)
				}
			}
			if m := headingLine.FindStringSubmatch(line.text); explanation && m != nil &&
				(whyHeading.MatchString(m[1]) || strings.HasSuffix(m[1], "?")) {
				problem("the heading %q is a defence: name what the section explains", m[1])
			}
		}
	}
	return out
}

func docLinks(line string) []string {
	found := inlineLink.FindAllStringSubmatch(line, -1)
	if m := linkDefinition.FindStringSubmatch(line); m != nil {
		found = append(found, m)
	}
	var out []string
	for _, m := range found {
		target, _, _ := strings.Cut(strings.TrimSuffix(m[1], ">"), "#")
		if strings.HasSuffix(target, ".md") && !strings.Contains(target, "://") && !strings.HasPrefix(target, "mailto:") {
			out = append(out, target)
		}
	}
	return out
}

func isPattern(word string) bool {
	return strings.ContainsAny(word, "*<>{}…") || strings.Contains(word, "...")
}

func inRepo(target string, exists func(string) bool) bool {
	return target != ".." && !strings.HasPrefix(target, "../") && exists(target)
}

func deadPaths(span, dir string, exists func(string) bool) []string {
	found := func(target string) bool {
		return inRepo(path.Clean(target), exists) || inRepo(path.Join(dir, target), exists)
	}
	var out []string
	for word := range strings.FieldsSeq(span) {
		// A family of packages ends in ..., so the trim comes after.
		if isPattern(word) || strings.Contains(strings.TrimRight(word, ":"), ":") {
			continue
		}
		word = strings.TrimRight(word, ".,;:)")
		for _, m := range repoPath.FindAllStringSubmatch(word, -1) {
			target := strings.TrimRight(m[1], ".")
			// A trailing _ or - is the start of a name.
			if strings.HasSuffix(target, "_") || strings.HasSuffix(target, "-") {
				continue
			}
			folder, last := path.Split(target)
			pkg, _, symbol := strings.Cut(last, ".")
			if !found(target) && (!symbol || knownFile.MatchString(last) || !found(folder+pkg)) {
				out = append(out, target)
			}
		}
	}
	return out
}

var (
	verbRoute = regexp.MustCompile("\\b(GET|HEAD|POST|PUT|PATCH|DELETE)\\s+[`\"']?(/[^\\s`\"'|]*)")
	bareRoute = regexp.MustCompile("(?:^|[\\s(`])(/[^\\s`\"'|]*)")
)

type docRoute struct {
	method string
	parts  []string
}

// Code blocks count, because specs and diagrams name routes in them.
func CheckDocRoutes(files map[string]string, routes []string) []string {
	var table []docRoute
	firsts := map[string]bool{}
	for _, route := range routes {
		method, pattern, _ := strings.Cut(route, " ")
		parts := strings.Split(strings.TrimPrefix(pattern, "/"), "/")
		table = append(table, docRoute{method, parts})
		if first := parts[0]; first != "" && !strings.HasPrefix(first, "{") {
			firsts[first] = true
		}
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		for i, line := range strings.Split(files[name], "\n") {
			verbAt := map[int]bool{}
			check := func(method string, from int) {
				route, ok := routeLiteral(line[from:])
				if !ok {
					return
				}
				parts := strings.Split(route[1:], "/")
				if method == "" && !firsts[parts[0]] {
					return
				}
				if !slices.ContainsFunc(table, func(r docRoute) bool { return r.matches(method, parts) }) {
					out = append(out, fmt.Sprintf("%s:%d: the server has no route %s",
						name, i+1, strings.TrimSpace(method+" "+route)))
				}
			}
			for _, m := range verbRoute.FindAllStringSubmatchIndex(line, -1) {
				verbAt[m[4]] = true
				check(line[m[2]:m[3]], m[4])
			}
			for _, m := range bareRoute.FindAllStringSubmatchIndex(line, -1) {
				if !verbAt[m[2]] {
					check("", m[2])
				}
			}
		}
	}
	return out
}

func routeLiteral(text string) (string, bool) {
	if end := strings.IndexAny(text, " \t\r`\"'|"); end >= 0 {
		text = text[:end]
	}
	text, _, query := strings.Cut(text, "?")
	text, _, _ = strings.Cut(text, "#")
	if !query {
		if trimmed := strings.TrimRight(text, ".,;:)]!"); !strings.HasPrefix(text[len(trimmed):], "...") {
			text = trimmed
		}
	}
	// A space cuts a {name} in half, which leaves its braces unequal.
	family := strings.ContainsAny(text, "*<…") || strings.Contains(text, "...") ||
		text != "/" && strings.HasSuffix(text, "/") || strings.Count(text, "{") != strings.Count(text, "}")
	return text, !family && text != ""
}

func (r docRoute) matches(method string, parts []string) bool {
	if method == "HEAD" {
		method = "GET"
	}
	if method != "" && method != r.method {
		return false
	}
	for i, want := range r.parts {
		switch {
		case want == "{$}":
			return i == len(parts)-1 && parts[i] == ""
		case want == "" && i == len(r.parts)-1:
			return i < len(parts)
		case strings.HasSuffix(want, "...}"):
			// The root wildcard serves the static files, so it covers a file name only.
			if i == 0 {
				return len(parts) == 1 && strings.Contains(parts[0], ".")
			}
			return i < len(parts)
		case i >= len(parts) || parts[i] == "":
			return false
		case !strings.HasPrefix(want, "{") && want != parts[i]:
			return false
		}
	}
	return len(parts) == len(r.parts)
}

var routeSourcePaths = []string{
	"internal/adapters/http/server/static.go",
	"internal/adapters/http/server/routes.go",
	"internal/adapters/http/browserstorage/browserstorage.go",
}

func ExtractRoutes(files map[string][]byte) ([]string, error) {
	fset := token.NewFileSet()
	parse := func(rel string) (*ast.File, error) {
		src, ok := files[rel]
		if !ok {
			return nil, fmt.Errorf("missing route source %s", rel)
		}
		return parser.ParseFile(fset, rel, src, 0)
	}
	staticFile, err := parse(routeSourcePaths[0])
	if err != nil {
		return nil, err
	}
	routesFile, err := parse(routeSourcePaths[1])
	if err != nil {
		return nil, err
	}
	browserFile, err := parse(routeSourcePaths[2])
	if err != nil {
		return nil, err
	}

	var out []string
	staticRoutes, err := extractReturnedCompositeRoutes(staticFile, "assetServer", "routes", "RouteInfo", routeSourcePaths[0])
	if err != nil {
		return nil, err
	}
	out = append(out, staticRoutes...)

	serverRoutes, err := extractServerRouteTable(routesFile, routeSourcePaths[1])
	if err != nil {
		return nil, err
	}
	out = append(out, serverRoutes...)

	browserRoutes, err := extractReturnedCompositeRoutes(browserFile, "handler", "routeTable", "Route", routeSourcePaths[2])
	if err != nil {
		return nil, err
	}
	out = append(out, browserRoutes...)
	if len(out) == 0 {
		return nil, fmt.Errorf("no routes extracted")
	}
	return out, nil
}

func findMethodDecl(file *ast.File, recvType, name string) (*ast.FuncDecl, error) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != name || fn.Recv == nil || len(fn.Recv.List) != 1 {
			continue
		}
		recv := fn.Recv.List[0].Type
		if star, ok := recv.(*ast.StarExpr); ok {
			recv = star.X
		}
		if id, ok := recv.(*ast.Ident); ok && id.Name == recvType {
			return fn, nil
		}
	}
	return nil, fmt.Errorf("method (*%s).%s not found", recvType, name)
}

func extractReturnedCompositeRoutes(file *ast.File, recvType, methodName, innerField, path string) ([]string, error) {
	fn, err := findMethodDecl(file, recvType, methodName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return nil, fmt.Errorf("%s: (*%s).%s must contain a single return statement", path, recvType, methodName)
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, fmt.Errorf("%s: (*%s).%s must return a slice literal", path, recvType, methodName)
	}
	lit, ok := ret.Results[0].(*ast.CompositeLit)
	if !ok {
		return nil, fmt.Errorf("%s: (*%s).%s return value is not a composite literal", path, recvType, methodName)
	}
	var routes []string
	for _, elt := range lit.Elts {
		entry, ok := elt.(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("%s: route entry is not a composite literal", path)
		}
		infoExpr, ok := keyedField(entry, innerField)
		if !ok {
			return nil, fmt.Errorf("%s: route entry missing %s field", path, innerField)
		}
		infoLit, ok := infoExpr.(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("%s: %s field is not a composite literal", path, innerField)
		}
		methodExpr, ok := keyedField(infoLit, "Method")
		if !ok {
			return nil, fmt.Errorf("%s: %s missing Method field", path, innerField)
		}
		patternExpr, ok := keyedField(infoLit, "Pattern")
		if !ok {
			return nil, fmt.Errorf("%s: %s missing Pattern field", path, innerField)
		}
		method, err := routeMethodLit(methodExpr)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		pattern, err := routeStringLit(patternExpr)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		routes = append(routes, method+" "+pattern)
	}
	return routes, nil
}

func extractServerRouteTable(file *ast.File, path string) ([]string, error) {
	fn, err := findMethodDecl(file, "server", "routeTable")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if fn.Body == nil {
		return nil, fmt.Errorf("%s: routeTable has no body", path)
	}
	helpers := map[string]bool{"gameRoute": true, "globalFunc": true, "dialogFunc": true}
	var routes []string
	sawStatic := false

	var walkStmts func([]ast.Stmt, bool) error
	walkStmts = func(stmts []ast.Stmt, inIf bool) error {
		for _, stmt := range stmts {
			switch s := stmt.(type) {
			case *ast.AssignStmt:
				if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
					return fmt.Errorf("%s: unsupported assignment in routeTable", path)
				}
				lhs, ok := s.Lhs[0].(*ast.Ident)
				if !ok {
					return fmt.Errorf("%s: unsupported assignment target in routeTable", path)
				}
				if s.Tok == token.DEFINE && helpers[lhs.Name] {
					if _, ok := s.Rhs[0].(*ast.FuncLit); ok {
						continue
					}
					return fmt.Errorf("%s: helper %s is not a function literal", path, lhs.Name)
				}
				if lhs.Name != "routes" {
					return fmt.Errorf("%s: unexpected variable %s in routeTable", path, lhs.Name)
				}
				call, ok := s.Rhs[0].(*ast.CallExpr)
				if !ok {
					return fmt.Errorf("%s: routes assignment is not append(...)", path)
				}
				fun, ok := call.Fun.(*ast.Ident)
				if !ok || fun.Name != "append" || len(call.Args) < 2 {
					return fmt.Errorf("%s: routes assignment is not append(...)", path)
				}
				if s.Tok == token.DEFINE {
					if inIf || sawStatic || len(call.Args) != 2 || !isEmptySliceOrNil(call.Args[0]) || !isStaticRoutesExpr(call.Args[1]) || !call.Ellipsis.IsValid() {
						return fmt.Errorf("%s: unsupported routes initialization in routeTable", path)
					}
					sawStatic = true
					continue
				}
				if s.Tok != token.ASSIGN || !isIdent(call.Args[0], "routes") {
					return fmt.Errorf("%s: unsupported append target in routeTable", path)
				}
				for _, arg := range call.Args[1:] {
					route, err := extractHelperRoute(arg, helpers)
					if err != nil {
						return fmt.Errorf("%s: %w", path, err)
					}
					routes = append(routes, route)
				}
			case *ast.IfStmt:
				if inIf || s.Init != nil || s.Else != nil || !isNotDemoMode(s.Cond) {
					return fmt.Errorf("%s: unsupported if statement in routeTable", path)
				}
				if err := walkStmts(s.Body.List, true); err != nil {
					return err
				}
			case *ast.ReturnStmt:
				if inIf || len(s.Results) != 1 || !isIdent(s.Results[0], "routes") {
					return fmt.Errorf("%s: unexpected return in routeTable", path)
				}
			default:
				return fmt.Errorf("%s: unsupported statement %T in routeTable", path, stmt)
			}
		}
		return nil
	}

	if err := walkStmts(fn.Body.List, false); err != nil {
		return nil, err
	}
	if !sawStatic {
		return nil, fmt.Errorf("%s: routeTable does not include s.assets.routes()", path)
	}
	return routes, nil
}

func isEmptySliceOrNil(expr ast.Expr) bool {
	if isIdent(expr, "nil") {
		return true
	}
	lit, ok := expr.(*ast.CompositeLit)
	return ok && len(lit.Elts) == 0
}

func isNotDemoMode(expr ast.Expr) bool {
	unary, ok := expr.(*ast.UnaryExpr)
	if !ok || unary.Op != token.NOT {
		return false
	}
	return isSelectorChain(unary.X, "s", "Policy", "Demo", "Enabled")
}

func isSelectorChain(expr ast.Expr, names ...string) bool {
	if len(names) == 0 {
		return false
	}
	for i := len(names) - 1; i >= 1; i-- {
		sel, ok := expr.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != names[i] {
			return false
		}
		expr = sel.X
	}
	return isIdent(expr, names[0])
}

func extractHelperRoute(expr ast.Expr, helpers map[string]bool) (string, error) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return "", fmt.Errorf("route entry %T is not a helper call", expr)
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok || !helpers[id.Name] || len(call.Args) < 2 {
		return "", fmt.Errorf("unrecognized route helper call in routeTable")
	}
	method, err := routeMethodLit(call.Args[0])
	if err != nil {
		return "", err
	}
	pattern, err := routeStringLit(call.Args[1])
	if err != nil {
		return "", err
	}
	return method + " " + pattern, nil
}

func isStaticRoutesExpr(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "routes" {
		return false
	}
	inner, ok := sel.X.(*ast.SelectorExpr)
	return ok && isIdent(inner.X, "s") && inner.Sel.Name == "assets"
}

func isIdent(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == name
}

func keyedField(lit *ast.CompositeLit, name string) (ast.Expr, bool) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if ok && isIdent(kv.Key, name) {
			return kv.Value, true
		}
	}
	return nil, false
}

var httpMethods = map[string]string{
	"MethodGet":    "GET",
	"MethodHead":   "HEAD",
	"MethodPost":   "POST",
	"MethodPut":    "PUT",
	"MethodPatch":  "PATCH",
	"MethodDelete": "DELETE",
}

func routeMethodLit(expr ast.Expr) (string, error) {
	if s, err := routeStringLit(expr); err == nil {
		return s, nil
	}
	if sel, ok := expr.(*ast.SelectorExpr); ok && isIdent(sel.X, "http") {
		if m, ok := httpMethods[sel.Sel.Name]; ok {
			return m, nil
		}
	}
	return "", fmt.Errorf("route method %T is not a string literal or http.Method* constant", expr)
}

func routeStringLit(expr ast.Expr) (string, error) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", fmt.Errorf("route field %T is not a string literal", expr)
	}
	return strconv.Unquote(lit.Value)
}
