package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestCardOverlayGuardrailCatchesForbiddenCallsAndAllowsDesignatedPlaces(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"internal/domain/story/story.go": `package story
func OverlayCards() {}
`,
		"internal/application/ports/ports.go": `package ports
type Store interface {
	Characters() []string
	Persona() string
}
`,
		"internal/application/prompt/assemble.go": `package prompt
import "example.com/m/internal/domain/story"
func resolveCards() { story.OverlayCards() }
`,
		"internal/application/jobsteps/cards.go": `package jobsteps
import (
	"example.com/m/internal/application/ports"
	"example.com/m/internal/domain/story"
)
func loadWorld(s ports.Store) []string { return s.Characters() }
func loadPersona(s ports.Store) string { return s.Persona() }
func overlayCards() { story.OverlayCards() }
`,
		"internal/application/jobsteps/rogue.go": `package jobsteps
import (
	"example.com/m/internal/application/ports"
	"example.com/m/internal/domain/story"
)
func rogue(s ports.Store) {
	_ = s.Characters()
	_ = s.Persona()
	story.OverlayCards()
}
`,
		"internal/application/views/other.go": `package views
import "example.com/m/internal/application/ports"
func ok(s ports.Store) { _ = s.Characters(); _ = s.Persona() }
`,
	})

	rules := []guardrails.CardOverlayRule{
		{Name: "story.OverlayCards", Pkg: "internal/domain/story", Method: "OverlayCards"},
		{Name: "ports.Store.Characters", Pkg: "internal/application/ports", Type: "Store", Method: "Characters", DirPrefix: "internal/application/jobsteps/"},
		{Name: "ports.Store.Persona", Pkg: "internal/application/ports", Type: "Store", Method: "Persona", DirPrefix: "internal/application/jobsteps/"},
	}
	places := []guardrails.CardOverlayPlace{
		{Target: "story.OverlayCards", File: "internal/application/prompt/assemble.go", Function: "resolveCards"},
		{Target: "story.OverlayCards", File: "internal/application/jobsteps/cards.go", Function: "overlayCards"},
		{Target: "ports.Store.Characters", File: "internal/application/jobsteps/cards.go", Function: "loadWorld"},
		{Target: "ports.Store.Persona", File: "internal/application/jobsteps/cards.go", Function: "loadPersona"},
	}

	problems, err := guardrails.CheckCardOverlay(root, rules, places)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 3 {
		t.Fatalf("got %d problems, want 3:\n%s", len(problems), strings.Join(problems, "\n"))
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{
		"rogue.go:7 (rogue): forbidden card read/overlay via ports.Store.Characters",
		"rogue.go:8 (rogue): forbidden card read/overlay via ports.Store.Persona",
		"rogue.go:9 (rogue): forbidden card read/overlay via story.OverlayCards",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
}

func TestCardOverlayGuardrailFailsWhenInterfaceMethodMissing(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"internal/application/ports/ports.go": `package ports
type Store interface {
	Characters() []string
}
`,
	})

	rules := []guardrails.CardOverlayRule{
		{Name: "ports.Store.MissingMethod", Pkg: "internal/application/ports", Type: "Store", Method: "MissingMethod"},
	}

	problems, err := guardrails.CheckCardOverlay(root, rules, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "the card-overlay guardrail cannot find ports.Store.MissingMethod (internal/application/ports.Store.MissingMethod)"
	if len(problems) != 1 || problems[0] != want {
		t.Fatalf("problems = %v, want [%q]", problems, want)
	}
}
