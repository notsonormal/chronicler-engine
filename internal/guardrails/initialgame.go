package guardrails

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

const initialGameSQLTarget = "sql.active_game"

// When Type is empty, Method names a package-level function.
type InitialGameReadRule struct {
	Name   string
	Pkg    string
	Type   string
	Method string
}

type InitialGameReadPlace struct {
	Target   string
	File     string
	Function string
}

var initialGameRules = []InitialGameReadRule{
	{Name: "ports.Store.InitialGame", Pkg: "internal/application/ports", Type: "Store", Method: "InitialGame"},
	{Name: "ports.ResolveInitialGame", Pkg: "internal/application/ports", Method: "ResolveInitialGame"},
	{Name: "jobspec.Store.Initial", Pkg: "internal/application/jobspec", Type: "Store", Method: "Initial"},
	{Name: "jobs.Engine.initialGame", Pkg: "internal/application/jobs", Type: "Engine", Method: "initialGame"},
	{Name: "httpkit.GameLookup.Initial", Pkg: "internal/adapters/http/httpkit", Type: "GameLookup", Method: "Initial"},
	{Name: "httpkit.ResolveGame", Pkg: "internal/adapters/http/httpkit", Method: "ResolveGame"},
}

var initialGamePlaces = []InitialGameReadPlace{
	{Target: "ports.Store.InitialGame", File: "internal/application/ports/store.go", Function: "ResolveInitialGame"},
	{Target: "ports.Store.InitialGame", File: "internal/application/games/games.go", Function: "initialGame"},
	{Target: "ports.Store.InitialGame", File: "internal/bootstrap/export.go", Function: "Export"},
	{Target: "ports.ResolveInitialGame", File: "internal/application/games/games.go", Function: "Initial"},
	{Target: "ports.ResolveInitialGame", File: "internal/application/jobsteps/store.go", Function: "Initial"},
	{Target: "jobspec.Store.Initial", File: "internal/application/jobs/requests.go", Function: "initialGame"},
	// jobspec.Store also satisfies httpkit.GameLookup, so each of the two reads matches both rules.
	{Target: "httpkit.GameLookup.Initial", File: "internal/application/jobs/requests.go", Function: "initialGame"},
	{Target: "jobspec.Store.Initial", File: "internal/adapters/http/httpkit/httpkit.go", Function: "ResolveGame"},
	{Target: "jobs.Engine.initialGame", File: "internal/application/jobs/requests.go", Function: "begin"},
	{Target: "httpkit.GameLookup.Initial", File: "internal/adapters/http/httpkit/httpkit.go", Function: "ResolveGame"},
	{Target: "httpkit.ResolveGame", File: "internal/adapters/http/httpkit/httpkit.go", Function: "GameBound"},
	{Target: "httpkit.ResolveGame", File: "internal/adapters/http/server/server.go", Function: "screen"},
	{Target: "httpkit.ResolveGame", File: "internal/adapters/http/server/games.go", Function: "newGameForm"},
	{Target: initialGameSQLTarget, File: "internal/adapters/storage/sqlite/sql.go"},
	{Target: initialGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "initialID"},
	{Target: initialGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "setInitial"},
	{Target: initialGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "ResetGame"},
	{Target: initialGameSQLTarget, File: "internal/adapters/storage/sqlite/play.go", Function: "DeleteGame"},
}

func InitialGameProblems(root string) ([]string, error) {
	return CheckInitialGame(root, initialGameRules, initialGamePlaces)
}

func CheckInitialGame(root string, rules []InitialGameReadRule, places []InitialGameReadPlace) ([]string, error) {
	p, err := loadProduct(root)
	if err != nil {
		return nil, err
	}
	problems := p.initialGameProblems(rules, places)
	return problems, nil
}

func (p *product) initialGameProblems(rules []InitialGameReadRule, places []InitialGameReadPlace) []string {
	symbolRules := make([]symbolRule, len(rules))
	for i, r := range rules {
		symbolRules[i] = symbolRule{name: r.Name, pkg: r.Pkg, typ: r.Type, method: r.Method}
	}
	allowed := make([]allowedPlace, len(places))
	for i, pl := range places {
		allowed[i] = allowedPlace{target: pl.Target, file: pl.File, function: pl.Function}
	}
	return p.checkSymbolRules(symbolCheckConfig{
		guardrailName: "initial-Game",
		rules:         symbolRules,
		places:        allowed,
		forbiddenMsg: func(rel, fnName string, line int, target string) string {
			return fmt.Sprintf("%s:%d (%s): forbidden read of stored initial Game via %s", rel, line, fnNameOrTop(fnName), target)
		},
		extraNodeCheck: checkInitialGameSQLLiteral,
	})
}

func checkInitialGameSQLLiteral(p *product, rel, fnName string, n ast.Node, allow func(string) bool, problems *[]string) {
	lit, ok := n.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return
	}
	text, err := strconv.Unquote(lit.Value)
	if err != nil || !strings.Contains(text, "active_game") {
		return
	}
	if allow(initialGameSQLTarget) {
		return
	}
	pos := p.fset.Position(lit.Pos())
	*problems = append(*problems, fmt.Sprintf("%s:%d (%s): forbidden reference to SQL table active_game", rel, pos.Line, fnNameOrTop(fnName)))
}
