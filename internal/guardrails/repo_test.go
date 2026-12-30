package guardrails_test

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func repoFiles(t *testing.T) (guardrails.Repo, []guardrails.GoFile) {
	t.Helper()
	repo, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	files, err := repo.GoFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no Go files found: the guardrails would check nothing")
	}
	return repo, files
}

func fail(t *testing.T, problems []string) {
	t.Helper()
	if len(problems) > 0 {
		t.Fatalf("%d problem(s):\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
}

func TestTheImportsFollowTheLayers(t *testing.T) {
	t.Parallel()
	_, files := repoFiles(t)
	imports, err := guardrails.Imports(files)
	if err != nil {
		t.Fatal(err)
	}
	fail(t, guardrails.CheckImports(imports))
}

func TestNoFileIsOverItsLineBudget(t *testing.T) {
	t.Parallel()
	_, files := repoFiles(t)
	sources := guardrails.Sources(files)
	t.Logf("lines per package:\n%s", guardrails.Sizes(sources))
	fail(t, guardrails.CheckBudget(sources))
}

func TestTheTestsFollowTheHygieneRules(t *testing.T) {
	t.Parallel()
	_, files := repoFiles(t)
	var problems []string
	for _, f := range files {
		found, err := guardrails.CheckHygiene(f.Path, f.Source)
		if err != nil {
			t.Fatal(err)
		}
		problems = append(problems, found...)
	}
	fail(t, problems)
}

func TestDomainAndApplicationHaveNoDBStructTags(t *testing.T) {
	t.Parallel()
	_, files := repoFiles(t)
	var problems []string
	for _, f := range files {
		found, err := guardrails.CheckStructTags(f.Path, f.Source)
		if err != nil {
			t.Fatal(err)
		}
		problems = append(problems, found...)
	}
	fail(t, problems)
}

func TestNoCommentHidesAVetFinding(t *testing.T) {
	t.Parallel()
	_, files := repoFiles(t)
	var problems []string
	for _, f := range files {
		found, err := guardrails.CheckNolint(f.Path, f.Source)
		if err != nil {
			t.Fatal(err)
		}
		problems = append(problems, found...)
	}
	fail(t, problems)
}

func TestEverySpecScenarioIsCoveredOrSkippedWithAReason(t *testing.T) {
	t.Parallel()
	repo, files := repoFiles(t)
	specs, err := repo.Specs()
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) == 0 {
		t.Fatal("no spec files: docs/specs is empty or missing")
	}
	var names []string
	for name := range specs {
		names = append(names, name)
	}
	sort.Strings(names)
	tests, err := repo.TestSources(files)
	if err != nil {
		t.Fatal(err)
	}
	coverage := guardrails.CheckCoverage(guardrails.CoverageInput{
		Specs: specs, Tests: tests, Skips: guardrails.AllSkips(),
	})
	t.Log(coverage.Summary())

	references := map[string]string{}
	for name, text := range specs {
		references[name] = text
	}
	for path, text := range tests {
		if !strings.HasPrefix(path, "internal/guardrails/") {
			references[path] = text
		}
	}
	fail(t, slices.Concat(coverage.Problems, guardrails.CheckReferences(references, names)))
}

func TestTheDocsFollowTheRules(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	docs, err := repo.Markdown()
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) == 0 {
		t.Fatal("no markdown files: the rules would check nothing")
	}
	fail(t, guardrails.CheckDocs(docs, repo.Exists))
}

// uncleanSpecs are the specs that do not hold to the grammar yet. The list only shrinks: a file
// that becomes clean leaves it, and no file joins it. Delete it when it is empty.
var uncleanSpecs = []string{
	"docs/specs/actions.md",
	"docs/specs/autoplay.md",
	"docs/specs/browser_autoplay.md",
	"docs/specs/browser_context.md",
	"docs/specs/browser_dashboard.md",
	"docs/specs/browser_game_characters.md",
	"docs/specs/browser_llm_messages.md",
	"docs/specs/browser_rewrite.md",
	"docs/specs/browser_room.md",
	"docs/specs/browser_screen.md",
	"docs/specs/browser_storage.md",
	"docs/specs/browser_story_history.md",
	"docs/specs/browser_story_log.md",
	"docs/specs/browser_visual_sidebar.md",
	"docs/specs/changes.md",
	"docs/specs/characters.md",
	"docs/specs/context.md",
	"docs/specs/context_sent.md",
	"docs/specs/dashboard.md",
	"docs/specs/failure_display.md",
	"docs/specs/game_characters.md",
	"docs/specs/games.md",
	"docs/specs/llm_messages.md",
	"docs/specs/objectives.md",
	"docs/specs/options.md",
	"docs/specs/personas.md",
	"docs/specs/prompt_presets.md",
	"docs/specs/reset.md",
	"docs/specs/retrigger.md",
	"docs/specs/rewrite.md",
	"docs/specs/room.md",
	"docs/specs/screen.md",
	"docs/specs/settings.md",
	"docs/specs/story_editor.md",
	"docs/specs/story_history.md",
	"docs/specs/story_log.md",
	"docs/specs/story_memory.md",
	"docs/specs/swipe_new.md",
	"docs/specs/swipe_switch.md",
	"docs/specs/triggers.md",
	"docs/specs/visitor_storage.md",
	"docs/specs/visitors.md",
	"docs/specs/worlds.md",
}

func TestTheSpecsHoldScenariosAlone(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	specs, err := repo.Specs()
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) == 0 {
		t.Fatal("no spec files: docs/specs is empty or missing")
	}
	fail(t, guardrails.CheckSpecs(specs, uncleanSpecs))
}

func TestABrowserTestThatReadsLayoutRunsOnChromium(t *testing.T) {
	t.Parallel()
	repo, files := repoFiles(t)
	sources, err := repo.TestSources(files)
	if err != nil {
		t.Fatal(err)
	}
	fail(t, guardrails.CheckLayoutTags(sources))
}
