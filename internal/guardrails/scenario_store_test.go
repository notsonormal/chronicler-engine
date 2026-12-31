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
	a.Store.SaveCharacter(nil, c)
	a.Store.SavePersona(nil, p)
	a.Store.SavePreset(nil, pr)
	a.Store.SaveSettings(nil, s)
	a.Store.UpdateWorld(nil, "w", nil)
	a.Store.DeleteCharacter(nil, "w", "c")
	a.Store.DeletePreset(nil, "p")
	a.Store.DeleteGame(nil, 1)
	a.Store.CreateGame(nil, g)
	a.Store.ResetGame(nil, 1, "n")
	a.Store.SetActiveGame(nil, 1)
	a.Store.PutImage(nil, img)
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
	problems, err := guardrails.CheckScenarioStoreReads(files, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

func TestScenarioStoreRejectsNewOrIncreasedReads(t *testing.T) {
	t.Parallel()
	files := []guardrails.GoFile{
		goFile("internal/scenarios/reads_test.go", `package scenarios_test
type hook struct{ Store any }
func (h *hook) Story() { _ = h.Store.Story() }
func TestNew() {
	_ = a.Store.Game()
}
func TestOverCap() {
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
	caps := []guardrails.ScenarioStoreCap{
		{File: "internal/scenarios/reads_test.go", Func: "(*hook).Story", Count: 1},
		{File: "internal/scenarios/reads_test.go", Func: "TestOverCap", Count: 1},
	}
	problems, err := guardrails.CheckScenarioStoreReads(files, caps)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(problems, "\n")
	if len(problems) != 3 {
		t.Fatalf("got %d problems, want 3:\n%s", len(problems), joined)
	}
	if !strings.Contains(joined, "internal/scenarios/reads_test.go (TestNew): 1 direct .Store read call(s) (Game)") {
		t.Errorf("missing new-read violation in:\n%s", joined)
	}
	if !strings.Contains(joined, "internal/scenarios/reads_test.go (TestOverCap): 2 direct .Store read call(s) exceeds grandfathered cap 1 (Story, Persona)") {
		t.Errorf("missing over-cap violation in:\n%s", joined)
	}
	if !strings.Contains(joined, "internal/scenarios/nested/sub_test.go (TestNestedRead): 1 direct .Store read call(s) (Game)") {
		t.Errorf("missing nested-file violation in:\n%s", joined)
	}
}

func TestScenarioStoreRejectsStaleOrInvalidCaps(t *testing.T) {
	t.Parallel()
	files := []guardrails.GoFile{
		goFile("internal/scenarios/reads_test.go", `package scenarios_test
func TestLower() {
	_ = a.Store.Game()
}
`),
	}
	caps := []guardrails.ScenarioStoreCap{
		{File: "internal/scenarios/reads_test.go", Func: "TestLower", Count: 2},
		{File: "internal/scenarios/reads_test.go", Func: "TestGone", Count: 1},
		{File: "internal/scenarios/reads_test.go", Func: "TestLower", Count: 2},
		{File: "internal/scenarios/reads_test.go", Func: "TestZero", Count: 0},
	}
	problems, err := guardrails.CheckScenarioStoreReads(files, caps)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{
		"duplicate scenario store allowlist entry for internal/scenarios/reads_test.go (TestLower)",
		"must have positive count, got 0",
		"internal/scenarios/reads_test.go (TestLower) has cap 2, actual 1: lower or remove the stale entry",
		"internal/scenarios/reads_test.go (TestGone) has cap 1, actual 0: lower or remove the stale entry",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
}
