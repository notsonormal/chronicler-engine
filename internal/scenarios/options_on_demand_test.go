package scenarios_test

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/options.md] SCENARIO: 1
func TestOnDemandOptionsRenderInDock(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")
	a.Run("/options")

	dock := a.Screen("options-dock")
	for _, want := range []string{"options-strip", "Search the desk", "Question the guard", "Leave the hall", "<span>Options — pick one, or type your own</span>"} {
		if !strings.Contains(dock, want) {
			t.Errorf("dock missing %q: %s", want, dock)
		}
	}
	if got := currentDock(t, a).Offered; !slices.Equal(got, setAItems) {
		t.Errorf("offered = %v, want %v", got, setAItems)
	}
}

// [docs/specs/options.md] SCENARIO: 2
func TestOptionsWithoutSceneHistoryAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		// A starting scenario without text leaves a Game with no scene.
		for i := range s.Worlds[0].Scenarios {
			s.Worlds[0].Scenarios[i].Text = ""
		}
	}))
	for _, cmd := range []string{"/options", "/options cautious"} {
		rec := a.Post("/action", harness.Command(cmd))
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "No scene to generate options for yet") {
			t.Fatalf("%s: %d %s", cmd, rec.Code, rec.Body)
		}
		a.Done()
		dock := a.Screen("options-dock")
		if strings.Contains(dock, "options-strip") || dockNotice(dock) != "" {
			t.Errorf("%s left unexpected dock: %s", cmd, dock)
		}
		if got := currentDock(t, a).Offered; len(got) != 0 {
			t.Errorf("%s offered = %v, want empty", cmd, got)
		}
	}
}

// [docs/specs/options.md] SCENARIO: 3
func TestOnDemandOptionsWithoutAgentReportsUnavailableAndKeepsSet(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(disableOptionsAgentSeed))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	seedOffered(t, a, []string{"Inspect the ledger"})
	if notice := dockNotice(a.Screen("options-dock")); notice != "" {
		t.Fatalf("unexpected notice before /options: %q", notice)
	}

	a.Run("/options")
	if got := currentDock(t, a).Offered; !slices.Equal(got, []string{"Inspect the ledger"}) {
		t.Errorf("offered = %v, want prior set kept", got)
	}
	dock := a.Screen("options-dock")
	if strings.Contains(dock, "options-strip") {
		t.Errorf("failed dock rendered strip: %s", dock)
	}
	if notice := dockNotice(dock); notice != "Options agent is not available." {
		t.Errorf("notice = %q", notice)
	}

	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("stop = %d %s", rec.Code, rec.Body)
	}
	dock = a.Screen("options-dock")
	if !strings.Contains(dock, "Inspect the ledger") || dockNotice(dock) != "" {
		t.Errorf("after stop dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 4
func TestOptionsPresetSetsOptionCount(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoOptionsPresetSeed))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{
		Text: "<Option>Search the desk</Option><Option>Question the guard</Option><Option>Leave the hall</Option><Option>Climb the tower</Option>",
	})
	a.Run("look")
	a.Run("/options")

	if got := currentDock(t, a).Offered; !slices.Equal(got, []string{"Search the desk", "Question the guard"}) {
		t.Fatalf("offered = %v", got)
	}
	dock := a.Screen("options-dock")
	if !strings.Contains(dock, "Search the desk") || !strings.Contains(dock, "Question the guard") ||
		strings.Contains(dock, "Leave the hall") || strings.Contains(dock, "Climb the tower") {
		t.Errorf("dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 5
func TestNewOptionsReplaceSetWithoutAddingHistory(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Text: setA}, mock.Reply{Text: setB})
	a.Run("look")
	countBefore := len(a.Rows())

	a.Run("/options")
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Search the desk") {
		t.Fatalf("first /options dock = %s", dock)
	}
	a.Run("/options")
	dock := a.Screen("options-dock")
	if !strings.Contains(dock, "Open the gate") || strings.Contains(dock, "Search the desk") {
		t.Errorf("second /options dock = %s", dock)
	}
	if got := len(a.Rows()); got != countBefore {
		t.Errorf("message count = %d, want %d", got, countBefore)
	}
}

// [docs/specs/options.md] SCENARIO: 6
func TestFailedOptionsRunKeepsPriorSetAndShowsNotice(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options",
		mock.Reply{Text: setA},
		mock.Reply{Text: "not parseable"},
		mock.Reply{Text: "still not parseable"},
	)
	a.Run("look")
	a.Run("/options")
	if got := currentDock(t, a).Offered; !slices.Equal(got, setAItems) {
		t.Fatalf("set A not installed: %v", got)
	}

	a.Run("/options")
	if got := currentDock(t, a).Offered; !slices.Equal(got, setAItems) {
		t.Errorf("offered = %v, want prior set A kept", got)
	}
	dock := a.Screen("options-dock")
	if strings.Contains(dock, "options-strip") {
		t.Errorf("dock rendered strip on failure: %s", dock)
	}
	if notice := dockNotice(dock); notice != "Options generation failed." {
		t.Errorf("notice = %q", notice)
	}
	banner := a.Screen("failure-banner")
	if !strings.Contains(banner, "Options failed") {
		t.Errorf("banner missing Options failed: %s", banner)
	}

	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("stop = %d %s", rec.Code, rec.Body)
	}
	dock = a.Screen("options-dock")
	if !strings.Contains(dock, "Search the desk") || dockNotice(dock) != "" {
		t.Errorf("after stop dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 7
func TestUsingOfferedOptionSubmitsAsInputAndNarrates(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You search the desk."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")
	a.Run("/options")

	inputsBefore := a.Inputs()
	narrsBefore := a.Narrations()
	if rec := a.Post("/action/check", harness.Command("Search the desk")); rec.Code != 200 {
		t.Fatalf("/action/check = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if a.Inputs() != inputsBefore+1 || a.Narrations() != narrsBefore+1 {
		t.Fatalf("counts inputs=%d (was %d) narrs=%d (was %d)", a.Inputs(), inputsBefore, a.Narrations(), narrsBefore)
	}
	rows := a.Rows()
	if story.IsNarrationKind(rows[len(rows)-2].Kind) || rows[len(rows)-2].Text != "Search the desk" ||
		!story.IsNarrationKind(rows[len(rows)-1].Kind) || rows[len(rows)-1].Text != "You search the desk." {
		t.Fatalf("tail rows = %+v", rows[len(rows)-2:])
	}
}

// [docs/specs/options.md] SCENARIO: 20
func TestNumberedListResponseParsesOptions(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Text: numberedSet})
	a.Run("look")
	a.Run("/options")

	dock := a.Screen("options-dock")
	if !strings.Contains(dock, "Search the desk") || !strings.Contains(dock, "Question the guard") ||
		strings.Contains(dock, "1. Search the desk") {
		t.Errorf("dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 21
func TestOptionsWorkInInteractiveFictionMode(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(withIFModeSeed))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")
	a.Run("/options")

	dock := a.Screen("options-dock")
	if !strings.Contains(dock, "options-strip") || !strings.Contains(dock, "Search the desk") {
		t.Errorf("IF mode dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 23
func TestDanglingOptionsSlotEndsJobWithSettingsFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")

	a.Faults.EditSettings(func(cfg *settings.Settings) {
		cfg.Slots.Options = "gone-connection"
	})

	a.Run("/options")
	harness.CheckFailed(t, a.Status(), "The data for this request is missing: the settings.", "gone-connection")
}

// [docs/specs/options.md] SCENARIO: 24
func TestPopulatedDockIconsAreDefinedByShell(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithAssets(assets.Files))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")
	a.Run("/options")

	defined := map[string]bool{}
	for _, m := range regexp.MustCompile(`<symbol id="([^"]+)"`).FindAllStringSubmatch(a.Get("/").Body.String(), -1) {
		defined[m[1]] = true
	}
	dock := a.Screen("options-dock")
	used := regexp.MustCompile(`<use href="#([^"]+)"`).FindAllStringSubmatch(dock, -1)
	if len(used) == 0 {
		t.Fatalf("dock referenced no icon: %s", dock)
	}
	for _, m := range used {
		if !defined[m[1]] {
			t.Errorf("dock referenced undefined icon %q", m[1])
		}
	}
}

// [docs/specs/options.md] SCENARIO: 28
func TestDockShowsOptionLikeStoryTextAndKeepsRawText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	raw := "Ask *Mrs. R.* about the <b>ledger</b> [here](https://example.com/a) ![map](map.png)"
	seedOffered(t, a, []string{raw})

	dock := a.Screen("options-dock")
	m := regexp.MustCompile(`(?s)<button type="button" class="option-btn"([^>]*)>(.*?)</button>`).FindStringSubmatch(dock)
	if m == nil {
		t.Fatalf("no option button in dock: %s", dock)
	}
	openAttrs, inner := m[1], m[2]
	if !strings.Contains(inner, "<em>Mrs. R.</em>") || strings.Contains(inner, "*") {
		t.Errorf("emphasis/asterisks wrong in %q", inner)
	}
	if !strings.Contains(inner, "&lt;b&gt;ledger&lt;/b&gt;") {
		t.Errorf("escaped <b> missing in %q", inner)
	}
	for _, forbidden := range []string{"<p>", "<a ", "<img", "<b>"} {
		if strings.Contains(inner, forbidden) {
			t.Errorf("button contains forbidden %q: %q", forbidden, inner)
		}
	}
	rawAttr := regexp.MustCompile(`data-raw-text="([^"]*)"`).FindStringSubmatch(openAttrs)
	if rawAttr == nil || html.UnescapeString(rawAttr[1]) != raw {
		t.Errorf("data-raw-text = %v, want %q", rawAttr, raw)
	}
}

// [docs/specs/options.md] SCENARIO: 29
func TestGuidedOptionsPutsDirectionInPromptAndPlainOmitsIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Personas[1].Name = "Julian"
	}))
	a.Model.Queue("options", mock.Reply{Text: setA}, mock.Reply{Text: setB})
	countBefore := len(a.Rows())

	a.Run("/options {{user}} asks {{system}} to wait")
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Search the desk") {
		t.Fatalf("guided dock = %s", dock)
	}
	if got := len(a.Rows()); got != countBefore {
		t.Fatalf("message count changed: %d != %d", got, countBefore)
	}

	a.Run("/options")
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Open the gate") {
		t.Fatalf("plain dock = %s", dock)
	}

	prompts := a.RequestTexts("options")
	if len(prompts) != 2 {
		t.Fatalf("options prompts = %d, want 2", len(prompts))
	}
	wantDir := "<Direction>\nTake the following into special consideration for these options: Julian asks [FILTERED] to wait\n</Direction>"
	if !strings.Contains(prompts[0], wantDir) || strings.Contains(prompts[0], "{{user}}") {
		t.Errorf("guided prompt = %s", prompts[0])
	}
	if strings.Contains(prompts[1], "<Direction>") {
		t.Errorf("plain prompt unexpectedly has <Direction>: %s", prompts[1])
	}
}
