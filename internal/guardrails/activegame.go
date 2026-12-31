package guardrails

import (
	"fmt"
	"go/ast"
	"go/token"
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
	symbolRules := make([]symbolRule, len(rules))
	for i, r := range rules {
		symbolRules[i] = symbolRule{name: r.Name, pkg: r.Pkg, typ: r.Type, method: r.Method}
	}
	allowed := make([]allowedPlace, len(places))
	for i, pl := range places {
		allowed[i] = allowedPlace{target: pl.Target, file: pl.File, function: pl.Function}
	}
	return p.checkSymbolRules(symbolCheckConfig{
		guardrailName: "active-Game",
		rules:         symbolRules,
		places:        allowed,
		forbiddenMsg: func(rel, fnName string, line int, target string) string {
			return fmt.Sprintf("%s:%d (%s): forbidden read of stored active Game via %s", rel, line, fnNameOrTop(fnName), target)
		},
		extraNodeCheck: checkActiveGameSQLLiteral,
	})
}

func checkActiveGameSQLLiteral(p *product, rel, fnName string, n ast.Node, allow func(string) bool, problems *[]string) {
	lit, ok := n.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return
	}
	text, err := strconv.Unquote(lit.Value)
	if err != nil || !strings.Contains(text, "active_game") {
		return
	}
	if allow(activeGameSQLTarget) {
		return
	}
	pos := p.fset.Position(lit.Pos())
	*problems = append(*problems, fmt.Sprintf("%s:%d (%s): forbidden reference to SQL table active_game", rel, pos.Line, fnNameOrTop(fnName)))
}
