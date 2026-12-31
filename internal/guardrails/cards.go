package guardrails

import (
	"fmt"
	"slices"
)

type CardOverlayRule struct {
	Name      string
	Pkg       string
	Type      string
	Method    string
	DirPrefix string
}

type CardOverlayPlace struct {
	Target   string
	File     string
	Function string
}

var cardOverlayRules = []CardOverlayRule{
	{Name: "story.OverlayCards", Pkg: "internal/domain/story", Method: "OverlayCards"},
	{Name: "ports.Store.Characters", Pkg: "internal/application/ports", Type: "Store", Method: "Characters", DirPrefix: "internal/application/jobsteps/"},
	{Name: "ports.Store.Character", Pkg: "internal/application/ports", Type: "Store", Method: "Character", DirPrefix: "internal/application/jobsteps/"},
	{Name: "ports.Store.Persona", Pkg: "internal/application/ports", Type: "Store", Method: "Persona", DirPrefix: "internal/application/jobsteps/"},
}

var cardOverlayPlaces = []CardOverlayPlace{
	{Target: "story.OverlayCards", File: "internal/application/prompt/assemble.go", Function: "resolveCards"},
	{Target: "story.OverlayCards", File: "internal/application/jobsteps/cards.go", Function: "overlayCards"},
	{Target: "story.OverlayCards", File: "internal/application/views/game_characters.go", Function: "overlayGameCards"},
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

func (p *product) cardOverlayProblems(rules []CardOverlayRule, places []CardOverlayPlace) []string {
	symbolRules := make([]symbolRule, len(rules))
	for i, r := range rules {
		symbolRules[i] = symbolRule{name: r.Name, pkg: r.Pkg, typ: r.Type, method: r.Method, dirPrefix: r.DirPrefix}
	}
	allowed := make([]allowedPlace, len(places))
	for i, pl := range places {
		allowed[i] = allowedPlace{target: pl.Target, file: pl.File, function: pl.Function}
	}
	return p.checkSymbolRules(symbolCheckConfig{
		guardrailName: "card-overlay",
		rules:         symbolRules,
		places:        allowed,
		forbiddenMsg: func(rel, fnName string, line int, target string) string {
			return fmt.Sprintf("%s:%d (%s): forbidden card read/overlay via %s", rel, line, fnNameOrTop(fnName), target)
		},
	})
}
