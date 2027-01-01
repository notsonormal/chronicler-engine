package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestScenarioStoreAllowsWritesAndNonScenarioFiles(t *testing.T) {
	t.Parallel()
	files := []guardrails.GoFile{
		goFile("internal/scenarios/good_test.go", `package scenarios_test
func TestGood() {
	a.Store.Update(nil, 0, nil)
	a.Store.RecordCall(nil, msg)
	a.Store.SavePersona(nil, p)
	a.Store.SavePreset(nil, pr)
	a.Store.SaveSettings(nil, s)
	a.Store.UpdateWorld(nil, "w", nil)
	a.Store.DeletePreset(nil, "p")
	a.Store.DeleteGame(nil, 1)
	a.Store.CreateGame(nil, g)
	a.Store.ResetGame(nil, 1, "n")
	a.Store.SetInitialGame(nil, 1)
	a.Store.PruneLLMMessages(nil, 1)
	a.Store.PurgeLLMPrompts(nil, nil)
	a.Store.ImportWorld(nil, w)
	a.Store.ImportGame(nil, g)
}
`),
		goFile("internal/bootstrap/other_test.go", `package bootstrap_test
func TestBootstrapCanRead() {
	_, _ = a.Store.Game(nil, 1)
}
`),
	}
	problems, err := guardrails.CheckScenarioStoreReads(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

func TestScenarioStoreRejectsAllReads(t *testing.T) {
	t.Parallel()
	files := []guardrails.GoFile{
		goFile("internal/scenarios/reads_test.go", `package scenarios_test
type hook struct{ Store any }
func (h *hook) Story() { _ = h.Store.Story() }
func TestNew() {
	_ = a.Store.Game()
}
func TestMultiple() {
	_ = a.Store.Story()
	_ = (a.Store).Persona()
}
`),
		goFile("internal/scenarios/nested/sub_test.go", `package nested_test
func TestNestedRead() {
	_ = a.Store.Game()
}
`),
	}
	problems, err := guardrails.CheckScenarioStoreReads(files)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(problems, "\n")
	if len(problems) != 4 {
		t.Fatalf("got %d problems, want 4:\n%s", len(problems), joined)
	}
	for _, want := range []string{
		"internal/scenarios/reads_test.go ((*hook).Story): 1 direct .Store read call(s) (Story)",
		"internal/scenarios/reads_test.go (TestNew): 1 direct .Store read call(s) (Game)",
		"internal/scenarios/reads_test.go (TestMultiple): 2 direct .Store read call(s) (Story, Persona)",
		"internal/scenarios/nested/sub_test.go (TestNestedRead): 1 direct .Store read call(s) (Game)",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
}
