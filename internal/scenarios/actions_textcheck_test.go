package scenarios_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/textcheck/harper"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	sharedHarperOnce sync.Once
	sharedHarper     *harper.Checker
	sharedHarperErr  error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if sharedHarper != nil {
		_ = sharedHarper.Close()
	}
	os.Exit(code)
}

func realHarperChecker(t *testing.T) *harper.Checker {
	t.Helper()
	sharedHarperOnce.Do(func() {
		c := harper.New(harper.Config{})
		if err := c.WarmUp(context.Background()); err != nil {
			_ = c.Close()
			sharedHarperErr = err
			return
		}
		sharedHarper = c
	})
	if sharedHarperErr != nil {
		t.Fatalf("harper-ls 3.4.0 helper unavailable: %v", sharedHarperErr)
	}
	return sharedHarper
}

func previewIssuesHTML(t *testing.T, body string) string {
	t.Helper()
	_, rest, ok := strings.Cut(body, `<div class="preview-issues">`)
	if !ok {
		t.Fatalf("preview missing .preview-issues: %s", body)
	}
	issues, _, ok := strings.Cut(rest, `</div>`)
	if !ok {
		t.Fatalf("preview .preview-issues not closed: %s", body)
	}
	return strings.TrimSpace(issues)
}

func spellSeed(s *ports.Shipped) {
	s.DefaultSettings.TextCheck = settings.TextCheck{Mode: settings.TextCheckSpell, IgnoredWords: []string{}}
}

// [docs/specs/actions.md] SCENARIO: 36
func TestRecognizedEngineCommandsBypassTextCheck(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(spellSeed), harness.WithTextChecker(realHarperChecker(t)))
	a.Model.Queue("narration", mock.Reply{Text: "You look at the castle."})
	a.Model.Queue("options",
		mock.Reply{Text: "<Option>Step closer</Option>"},
		mock.Reply{Text: "<Option>Listen</Option>"},
	)

	rec := a.Post("/action/check", harness.Command("/guide look at the casle"))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("/guide check = %d %q", rec.Code, rec.Body)
	}
	a.Done()
	requireKinds(t, a, story.MessageOpeningNarration, story.MessageNarration)

	for _, cmd := range []string{"/options", "/options look at the casle"} {
		rec = a.Post("/action/check", harness.Command(cmd))
		if rec.Code != 200 || rec.Body.Len() != 0 {
			t.Fatalf("%s check = %d %q", cmd, rec.Code, rec.Body)
		}
		a.Done()
	}

	for _, cmd := range []string{"look at the casle", "/unknown look at the casle"} {
		rec = a.Post("/action/check", harness.Command(cmd))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "text-check-preview") {
			t.Fatalf("%q = %d %s", cmd, rec.Code, rec.Body)
		}
	}
}

// [docs/specs/actions.md] SCENARIO: 37
func TestTextCheckPreviewListsEachIssueWithItsKind(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(spellSeed), harness.WithTextChecker(realHarperChecker(t)))
	rec := a.Post("/action/check", harness.Command("look at the casle"))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "text-check-preview") {
		t.Fatalf("check = %d %s", rec.Code, rec.Body)
	}
	issues := previewIssuesHTML(t, rec.Body.String())
	if !strings.HasPrefix(issues, `<span class="issue-tag spell">`) ||
		!strings.HasSuffix(issues, `</span>`) ||
		strings.Count(issues, "<span") != 1 ||
		!strings.Contains(issues, "casle") {
		t.Fatalf("preview issues = %q", issues)
	}
}

// [docs/specs/actions.md] SCENARIO: 38
func TestTextCheckIgnoresActiveGameNames(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithTextChecker(realHarperChecker(t)), harness.WithSeed(func(s *ports.Shipped) {
		for i := range s.Worlds {
			if s.Worlds[i].Key == "tower" {
				s.Worlds[i].Name = "Vexmoor Reach"
				s.Worlds[i].Characters = []world.Character{
					{WorldKey: "tower", ID: "character_1", CardSheet: world.CardSheet{Name: "Qorvath Ilsen"}},
				}
				if len(s.Worlds[i].Map.Regions) > 0 && len(s.Worlds[i].Map.Regions[0].Rooms) > 0 {
					s.Worlds[i].Map.Regions[0].Rooms[0].Name = "Brindlemark Hall"
				}
			}
		}
		for i := range s.Personas {
			if s.Personas[i].Key == "amy" {
				s.Personas[i].Name = "Thrandil"
			}
		}
	}))

	a.Model.Queue("narration",
		mock.Reply{Text: "You wander into a hollow."},
		mock.Reply{Text: "Qorvath nods."},
		mock.Reply{Text: "Qorvath nods again."},
	)
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"Glimmerfell Hollow","description":"A quiet hollow."}}`})
	a.Run("wander on")

	cmd := "Ask Qorvath Ilsen and Thrandil about Vexmoor Reach, Brindlemark Hall and Glimmerfell Hollow."
	for _, mode := range []string{"spell", "spell_grammar"} {
		if saved := a.Post("/settings/text-check", map[string][]string{"check_mode": {mode}}); saved.Code != 200 {
			t.Fatalf("save mode %s = %d %s", mode, saved.Code, saved.Body)
		}
		rec := a.Post("/action/check", harness.Command(cmd))
		if rec.Code != 200 || rec.Body.Len() != 0 {
			t.Fatalf("mode %s check = %d %q", mode, rec.Code, rec.Body)
		}
		a.Done()
	}

	cfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.TextCheck.IgnoredWords) != 0 {
		t.Fatalf("game names leaked into stored ignored words: %v", cfg.TextCheck.IgnoredWords)
	}

	rec := a.Post("/action/check", harness.Command("Ask Qorvath about the casle."))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "text-check-preview") {
		t.Fatalf("typo check = %d %s", rec.Code, rec.Body)
	}
	issues := previewIssuesHTML(t, rec.Body.String())
	if strings.Count(issues, "<span") != 1 || !strings.Contains(issues, "casle") {
		t.Fatalf("expected single issue for casle, got %q", issues)
	}
}

// [docs/specs/actions.md] SCENARIO: 39
func TestTextCheckReplacesUserPlaceholderBeforeChecking(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithTextChecker(realHarperChecker(t)), harness.WithSeed(func(s *ports.Shipped) {
		spellSeed(s)
		harness.PersonaSeed("Thrandil", "A ranger.")(s)
	}))
	a.Model.Queue("narration", mock.Reply{Text: "Thrandil glances around."})

	rec := a.Post("/action/check", harness.Command("{{user}} looks at the casle."))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "text-check-preview") {
		t.Fatalf("typo check = %d %s", rec.Code, body)
	}
	if !strings.Contains(body, "Thrandil looks at the casle.") || strings.Contains(body, "{{user}}") {
		t.Fatalf("preview did not substitute {{user}}: %s", body)
	}
	_, rest, ok := strings.Cut(body, `id="corrected-textarea">`)
	if !ok {
		t.Fatalf("preview missing corrected textarea: %s", body)
	}
	suggested, _, ok := strings.Cut(rest, `</textarea>`)
	if !ok || !strings.HasPrefix(suggested, "Thrandil ") {
		t.Fatalf("suggested text = %q, want prefix Thrandil ", suggested)
	}
	issues := previewIssuesHTML(t, body)
	if strings.Count(issues, "<span") != 1 || !strings.Contains(issues, "casle") {
		t.Fatalf("expected single issue for casle, got %q", issues)
	}

	rec = a.Post("/action/check", harness.Command("{{user}} looks around."))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("clean check = %d %q", rec.Code, rec.Body)
	}
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[1].Text != "Thrandil looks around." {
		t.Fatalf("saved Input = %q, want %q", rows[1].Text, "Thrandil looks around.")
	}
}

// [docs/specs/actions.md] SCENARIO: 40
func TestCheckedActionIsSentAsTypedSoPersonaNameCannotBeEngineCommand(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithTextChecker(realHarperChecker(t)), harness.WithSeed(func(s *ports.Shipped) {
		spellSeed(s)
		harness.PersonaSeed("/guide", "A courier.")(s)
	}))
	a.Model.Queue("narration", mock.Reply{Text: "The guard nods back."})

	rec := a.Post("/action/check", harness.Command("{{user}} waves."))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("check = %d %q", rec.Code, rec.Body)
	}
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[1].Kind != story.MessageTypedInput || rows[1].Text != "/guide waves." {
		t.Fatalf("saved Input = %+v, want typed Input %q", rows[1], "/guide waves.")
	}
}

type failingChecker struct{ err error }

func (c failingChecker) Check(context.Context, string, settings.TextCheckMode, []string) (ports.TextCheckResult, error) {
	return ports.TextCheckResult{}, c.err
}

// [docs/specs/actions.md] SCENARIO: 46
func TestAFailedTextCheckRefusesTheActionAndSaysHowToGoOn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(spellSeed), harness.WithTextChecker(failingChecker{err: errors.New("harper-ls helper not found: missing")}))
	rec := a.Post("/action/check", harness.Command("look at the casle"))
	body := rec.Body.String()
	if rec.Code != http.StatusInternalServerError ||
		!strings.Contains(body, "The Action was not sent.") ||
		!strings.Contains(body, "harper-ls helper not found: missing") ||
		!strings.Contains(body, "turn off Text Check in Settings") {
		t.Fatalf("failed check = %d %s", rec.Code, body)
	}
	requireKinds(t, a, story.MessageOpeningNarration)
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 43
func TestConfirmingPreviewDispatchesCommandAndAnswersNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(spellSeed), harness.WithTextChecker(realHarperChecker(t)))
	a.Model.Queue("narration", mock.Reply{Text: "You inspect the castle."})

	preview := a.Post("/action/check", harness.Command("look at the casle"))
	if preview.Code != 200 || !strings.Contains(preview.Body.String(), "text-check-preview") {
		t.Fatalf("preview = %d %s", preview.Code, preview.Body)
	}

	confirm := a.Post("/action", harness.Command("look at the casle"))
	if confirm.Code != 200 || confirm.Body.Len() != 0 {
		t.Fatalf("confirm = %d %q", confirm.Code, confirm.Body)
	}
	for _, hdr := range []string{"HX-Retarget", "HX-Reswap", "HX-Refresh"} {
		if got := confirm.Header().Get(hdr); got != "" {
			t.Fatalf("confirm carried %s: %q", hdr, got)
		}
	}
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[1].Kind != story.MessageTypedInput || rows[1].Text != "look at the casle" {
		t.Fatalf("saved Input = %+v, want typed Input %q", rows[1], "look at the casle")
	}
	requireIdle(t, a)
}
