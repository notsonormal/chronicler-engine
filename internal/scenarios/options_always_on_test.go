package scenarios_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/options.md] SCENARIO: 8
func TestAlwaysOnToggleGeneratesOptionsAfterNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithSeed(alwaysOnSeed))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Text: setA})

	if rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy")); rec.Code != 200 {
		t.Fatalf("POST /games = %d %s", rec.Code, rec.Body)
	}
	id, ok, _ := a.Games.Initial(context.Background())
	if !ok {
		t.Fatal("no Initial Game after create")
	}
	a.Game = id

	a.Run("look")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Fatalf("offered = %v (err=%v), want %v", dockView.Options, err, setAItems)
	}
	dock := a.Screen("options-dock")
	if !strings.Contains(dock, "options-strip") || !strings.Contains(dock, "Search the desk") {
		t.Errorf("dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 11
func TestImpersonateLeavesOfferedSetUnchanged(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You say hello."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Fatalf("setup offered = %v (err=%v)", dockView.Options, err)
	}

	a.Run("/impersonate hello")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Errorf("offered after impersonate = %v (err=%v), want %v", dockView.Options, err, setAItems)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Search the desk") {
		t.Errorf("dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 12
func TestNarrationWithToggleOffClearsOfferedSet(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You look around again."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")
	a.Run("/options")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Fatalf("setup offered = %v (err=%v)", dockView.Options, err)
	}

	a.Run("look")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || len(dockView.Options) != 0 {
		t.Errorf("offered after narration = %v (err=%v), want empty", dockView.Options, err)
	}
	if dock := a.Screen("options-dock"); strings.Contains(dock, "options-strip") {
		t.Errorf("dock still shows strip: %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 13
func TestNarrationWithToggleOffClearsOptionsFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You look around again."})
	a.Model.Queue("options",
		mock.Reply{Text: setA},
		mock.Reply{Text: "unparseable"},
		mock.Reply{Text: "still unparseable"},
	)
	a.Run("look")
	a.Run("/options")
	a.Run("/options")
	if notice := dockNotice(a.Screen("options-dock")); notice != "Options generation failed." {
		t.Fatalf("setup notice = %q", notice)
	}

	a.Run("look")
	dock := a.Screen("options-dock")
	if dockNotice(dock) != "" || strings.Contains(dock, "options-strip") {
		t.Errorf("dock after narration = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 14
func TestJobFailingBeforeNarrationKeepsOptionsFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Err: errors.New("narrator down")})
	a.Model.Queue("options",
		mock.Reply{Text: setA},
		mock.Reply{Text: "unparseable"},
		mock.Reply{Text: "still unparseable"},
	)
	a.Run("look")
	a.Run("/options")
	a.Run("/options")
	if notice := dockNotice(a.Screen("options-dock")); notice != "Options generation failed." {
		t.Fatalf("setup notice = %q", notice)
	}
	narrsBefore := a.Narrations()

	a.Run("look")
	if notice := dockNotice(a.Screen("options-dock")); notice != "Options generation failed." {
		t.Errorf("notice after failed narration = %q", notice)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) {
		t.Errorf("status = %s", st)
	}
	if a.Narrations() != narrsBefore {
		t.Errorf("narrations = %d, want %d", a.Narrations(), narrsBefore)
	}
}

// [docs/specs/options.md] SCENARIO: 15
func TestFailedAlwaysOnOptionsRunEmptiesSetAndReportsInDockAndBannerOnly(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You look around again."})
	a.Model.Queue("options",
		mock.Reply{Text: setA},
		mock.Reply{Text: "unparseable"},
		mock.Reply{Text: "still unparseable"},
	)
	a.Run("look")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Fatalf("first narration offered = %v (err=%v)", dockView.Options, err)
	}

	a.Run("look")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || len(dockView.Options) != 0 {
		t.Errorf("offered after failed options = %v (err=%v), want empty", dockView.Options, err)
	}
	dock := a.Screen("options-dock")
	if strings.Contains(dock, "options-strip") {
		t.Errorf("dock rendered strip: %s", dock)
	}
	if notice := dockNotice(dock); notice != "Options generation failed." {
		t.Errorf("notice = %q", notice)
	}
	if banner := a.Screen("failure-banner"); !strings.Contains(banner, "Options failed") {
		t.Errorf("banner = %s", banner)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || strings.Contains(st, "error-disclosure") {
		t.Errorf("status = %s", st)
	}
	rows := a.Rows()
	if story.IsNarrationKind(rows[len(rows)-2].Kind) || rows[len(rows)-2].Text != "look" ||
		!story.IsNarrationKind(rows[len(rows)-1].Kind) || rows[len(rows)-1].Text != "You look around again." {
		t.Errorf("tail rows = %+v", rows[len(rows)-2:])
	}
}

// [docs/specs/options.md] SCENARIO: 16
func TestAlwaysOnWithoutAgentEmptiesSetAndReportsUnavailable(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		alwaysOnSeed(s)
		disableOptionsAgentSeed(s)
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	seedOffered(t, a, []string{"Inspect the ledger"})

	a.Run("look")
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || len(dockView.Options) != 0 {
		t.Errorf("offered = %v (err=%v), want empty", dockView.Options, err)
	}
	dock := a.Screen("options-dock")
	if strings.Contains(dock, "options-strip") {
		t.Errorf("dock rendered strip: %s", dock)
	}
	if notice := dockNotice(dock); notice != "Options agent is not available." {
		t.Errorf("notice = %q", notice)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || strings.Contains(st, "error-disclosure") {
		t.Errorf("status = %s", st)
	}
	rows := a.Rows()
	if story.IsNarrationKind(rows[len(rows)-2].Kind) || rows[len(rows)-2].Text != "look" ||
		!story.IsNarrationKind(rows[len(rows)-1].Kind) || rows[len(rows)-1].Text != "You look around." {
		t.Errorf("tail rows = %+v", rows[len(rows)-2:])
	}
}

// [docs/specs/options.md] SCENARIO: 18
func TestOptionsFollowsFailedStateUpdateAndKeepsSendHeldUntilItEnds(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	a.Faults.Fail("SaveSwipeState", errors.New("state write failed"))
	optGate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Gate: optGate, Text: setA})

	a.Act("look")
	waitOptionsCalls(a, 1)

	refused := a.Post("/action", harness.Command("second"))
	if refused.Code != 409 || !strings.Contains(refused.Body.String(), "Still thinking...") {
		t.Fatalf("second POST /action during failed Job Options = %d %s", refused.Code, refused.Body)
	}

	close(optGate)
	a.Done()

	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Errorf("offered = %v (err=%v), want %v", dockView.Options, err, setAItems)
	}
	if notice := dockNotice(a.Screen("options-dock")); notice != "" {
		t.Errorf("unexpected notice = %q", notice)
	}
	harness.CheckFailed(t, a.Status(), "The text was saved, but the game state could not be updated.", "state write failed")
	if calls := a.CallsOf(failure.StoryMemory); len(calls) != 0 {
		t.Errorf("story memory calls = %+v, want 0", calls)
	}
}

// [docs/specs/options.md] SCENARIO: 9
func TestTurningOnAlwaysOnInGameSettingsGeneratesOptionsAfterNextNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	form := a.GameSettingsFormValues(a.Game)
	form.Set("options_always_on", "true")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
	}

	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")

	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Fatalf("offered = %v (err=%v), want %v", dockView.Options, err, setAItems)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "options-strip") || !strings.Contains(dock, "Search the desk") {
		t.Errorf("dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 10
func TestTurningOffAlwaysOnInGameSettingsStopsOptionsCallAfterNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	form := a.GameSettingsFormValues(a.Game)
	form.Del("options_always_on")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
	}

	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")

	if optReqs := a.RequestTexts("options"); len(optReqs) != 0 {
		t.Errorf("unexpected options calls: %d", len(optReqs))
	}
	if dock := a.Screen("options-dock"); strings.Contains(dock, "options-strip") {
		t.Errorf("dock rendered options strip: %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 22
func TestSaveSwitchingNarratorModeLeavesOfferedSetAlone(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Presets = append(s.Presets,
			preset.Preset{ID: "sys_if", Name: "IF Sys", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		)
		s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = settings.ModePresetBundle{
			System: "sys_if", Quantifier: "quantifier_default", Impersonate: "impersonate_default", Options: "options_default",
		}
	}))
	seedOffered(t, a, setAItems)
	a.Model.Queue("options", mock.Reply{Text: setB, MayStay: true})

	form := a.GameSettingsFormValues(a.Game)
	form.Set("narrator_mode", "interactive_fiction")
	form.Set("narrative_perspective", "third")
	form.Set("narrative_tense", "past")
	form.Set("system_preset_id", "sys_if")
	form.Set("quantifier_preset_id", "quantifier_default")
	form.Set("impersonate_preset_id", "impersonate_default")
	form.Set("options_preset_id", "options_default")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
	}

	a.Done()
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, setAItems) {
		t.Fatalf("offered = %v (err=%v), want %v", dockView.Options, err, setAItems)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Search the desk") {
		t.Errorf("dock = %s", dock)
	}
}

// [docs/specs/options.md] SCENARIO: 34
func TestAnOptionsSetThatCannotBeSavedShowsTheOptionsFailure(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		command string
		offered []string
	}{
		"after a Narration":   {"look", nil},
		"an /options request": {"/options", setAItems},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t, harness.WithSeed(alwaysOnSeed))
			a.Model.Queue("options", mock.Reply{Text: setA})
			a.Run("look")
			gate, started := make(chan struct{}), make(chan struct{})
			a.Model.Queue("options", mock.Reply{Text: setB, Gate: gate, Started: started})
			a.Act(tc.command)
			<-started
			a.Faults.FailOnceAfter("SetDock", 0, errors.New("the disk is full"))
			close(gate)
			a.Done()
			if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, tc.offered) {
				t.Errorf("offered = %v (err=%v), want %v", dockView.Options, err, tc.offered)
			}
			dock := a.Screen("options-dock")
			if notice := dockNotice(dock); notice != "Options generation failed." || !strings.Contains(dock, "the disk is full") {
				t.Errorf("dock = %s", dock)
			}
			if status := a.Status(); !strings.Contains(status, `data-status="idle"`) {
				t.Errorf("status = %s", status)
			}
		})
	}
}
