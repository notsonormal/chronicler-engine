package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/actions.md] SCENARIO: 28
func TestExecuteRetryExecuteProducesTwoInputsAndAtLeastTwoNarrations(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Retried narration."},
		mock.Reply{Text: "Second narration."},
	)
	a.Run("examine room")
	rows := a.Rows()
	last := rows[len(rows)-1]
	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(last.ID)}}); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	a.Run("look around")
	rows = a.Rows()
	var inputs, narrations int
	for _, r := range rows[1:] {
		if story.IsNarrationKind(r.Kind) {
			narrations++
		} else {
			inputs++
		}
	}
	if inputs != 2 || narrations < 2 {
		t.Fatalf("inputs=%d narrations=%d rows=%+v", inputs, narrations, rows)
	}
}

// [docs/specs/actions.md] SCENARIO: 29
func TestAsyncActionSequenceThenRetryCompletesWithTwoInputsPersisted(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First."},
		mock.Reply{Text: "Second."},
		mock.Reply{Text: "Retried."},
	)
	a.Run("hello")
	a.Run("examine room")
	rows := a.Rows()
	last := rows[len(rows)-1]
	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(last.ID)}}); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	rows = a.Rows()
	var inputs int
	for _, r := range rows[1:] {
		if !story.IsNarrationKind(r.Kind) {
			inputs++
		}
	}
	if inputs != 2 {
		t.Fatalf("inputs=%d rows=%+v", inputs, rows)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 31
func TestImpersonateDispatchesAsImpersonateAndWritesInputMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Hello there."})
	a.Run("/impersonate hello")
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageImpersonateInput)
	if rows[1].Kind != story.MessageImpersonateInput || rows[1].Text == "/impersonate hello" {
		t.Fatalf("impersonate row = %+v", rows[1])
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 32
func TestBareImpersonateWritesImpersonateInputWithoutDirection(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "I scan the room."},
		mock.Reply{Text: "I peer down the hall."},
	)
	a.Run("/impersonate")
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageImpersonateInput)
	if rows[1].Kind != story.MessageImpersonateInput {
		t.Fatalf("kind = %s", rows[1].Kind)
	}
	if log := a.Screen("story-log"); !strings.Contains(log, "I scan the room.") {
		t.Fatalf("story-log missing impersonate text: %s", log)
	}
	postExpectEmpty200(t, a, "/swipe/new", msgForm(rows[1].ID))
	a.Done()
	reqs := a.RequestTexts("narration")
	if len(reqs) != 2 || strings.Contains(reqs[1], "<PlayerInput>") {
		t.Fatalf("bare impersonate retry prompt unexpected: %+v", reqs)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 33
func TestGuideDispatchesAsGuidedGenerationWithNoInputMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "A cold breeze blows past."})
	a.Run("/guide look around")
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageNarration)
	if rows[1].Text != "A cold breeze blows past." {
		t.Fatalf("guided row = %+v", rows[1])
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 34
func TestBlankGuideAnswers400AndStartsNoGeneration(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, path := range []string{"/action", "/action/check"} {
		for _, cmd := range []string{"/guide", "/guide   "} {
			rec := a.Post(path, harness.Command(cmd))
			if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Enter a direction after /guide") {
				t.Fatalf("%s %q = %d %s", path, cmd, rec.Code, rec.Body)
			}
		}
	}
	if a.Get("/debug/is_busy").Body.String() != "false" {
		t.Fatal("game became busy")
	}
	if reqs := a.Model.Requests(); len(reqs) != 0 {
		t.Fatalf("model requests = %d", len(reqs))
	}
	requireKinds(t, a, story.MessageOpeningNarration)
}

// [docs/specs/actions.md] SCENARIO: 35
func TestGuideAndImpersonateExpandUserAndImpersonateFiltersOtherVariables(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.PersonaSeed("Julian", "A courier.")))
	a.Model.Queue("narration",
		mock.Reply{Text: "Guided."},
		mock.Reply{Text: "Guided retry."},
		mock.Reply{Text: "Impersonated."},
		mock.Reply{Text: "Impersonated retry."},
	)

	a.Run("/guide {{user}} notices the door.")
	reqs := a.RequestTexts("narration")
	if len(reqs) != 1 || !strings.Contains(reqs[0], "<Guide>") ||
		!strings.Contains(reqs[0], "Julian notices the door.") || strings.Contains(reqs[0], "{{user}}") {
		t.Fatalf("guide prompt = %s", reqs[0])
	}
	postExpectEmpty200(t, a, "/swipe/new", msgForm(a.Last().ID))
	a.Done()
	reqs = a.RequestTexts("narration")
	if len(reqs) != 2 || !strings.Contains(reqs[1], "<Guide>") ||
		!strings.Contains(reqs[1], "Julian notices the door.") || strings.Contains(reqs[1], "{{user}}") {
		t.Fatalf("guide retry prompt = %s", reqs[1])
	}

	a.Run("/impersonate {{user}} asks {{system}} to open.")
	reqs = a.RequestTexts("narration")
	if len(reqs) != 3 || !strings.Contains(reqs[2], "<PlayerInput>\nJulian asks [FILTERED] to open.\n</PlayerInput>") ||
		strings.Contains(reqs[2], "{{user}}") {
		t.Fatalf("impersonate prompt = %s", reqs[2])
	}
	postExpectEmpty200(t, a, "/swipe/new", msgForm(a.Last().ID))
	a.Done()
	reqs = a.RequestTexts("narration")
	if len(reqs) != 4 || !strings.Contains(reqs[3], "<PlayerInput>\nJulian asks [FILTERED] to open.\n</PlayerInput>") ||
		strings.Contains(reqs[3], "{{user}}") {
		t.Fatalf("impersonate retry prompt = %s", reqs[3])
	}
}

// [docs/specs/actions.md] SCENARIO: 30
func TestSaveGameSettingsRefusedBeforeSendFreesAndAcceptedOnceSendFrees(t *testing.T) {
	t.Parallel()
	r := newDashRig(t, func(s *ports.Shipped) {
		alwaysOnSeed(s)
		for i := range s.Presets {
			if s.Presets[i].ID == "system_default" {
				s.Presets[i].Role = "Initial System Prompt."
			}
		}
		s.Presets = append(s.Presets, preset.Preset{
			ID: "sys_second", Name: "Second System", Type: preset.System, Role: "Second System Prompt.",
			AllowedModes: []world.NarratorMode{world.ModeNovel},
		})
		s.Worlds[0].Triggers = []world.Trigger{{
			Key:       "alarm",
			Narration: &world.TriggerNarration{Name: "Alarm", Direction: "Alarm: Ring."},
		}}
	})
	ctx := context.Background()
	g, err := r.store.Game(ctx, r.game)
	if err != nil {
		t.Fatal(err)
	}
	narrHold := r.model.hold(jobspec.RoleNarrator)
	optHold := r.model.hold(jobspec.RoleOptions)
	t.Cleanup(func() {
		narrHold.closeRelease()
		optHold.closeRelease()
	})

	r.act("look")
	<-narrHold.started

	formHTML := r.get("/fragment/games/" + r.game.String() + "/settings")
	if formHTML.Code != 200 {
		t.Fatalf("GET settings form = %d %s", formHTML.Code, formHTML.Body)
	}
	formBody := formHTML.Body.String()
	if !strings.Contains(formBody, `<button type="submit" class="btn-primary" disabled aria-describedby="game-settings-held">Save</button>`) ||
		!strings.Contains(formBody, `<p class="game-settings-held" id="game-settings-held">A generation or an Autoplay run holds this Game. Stop it to save.</p>`) {
		t.Errorf("settings form while held = %s", formBody)
	}
	panel := r.screen("games")
	if !strings.Contains(panel, `id="game-row-`+r.game.String()+`" data-settings-held`) ||
		strings.Contains(panel, "run-badge") || strings.Contains(panel, "data-run-held") {
		t.Errorf("games panel while held = %s", panel)
	}

	saveForm := settingsFormValues(g)
	saveForm.Set("system_preset_id", "sys_second")
	refused := r.post("/games/"+r.game.String()+"/settings", saveForm)
	if refused.Code != 409 || !strings.Contains(refused.Body.String(), "Still thinking...") {
		t.Fatalf("save while held = %d %s", refused.Code, refused.Body)
	}

	narrHold.closeRelease()
	<-optHold.started

	formAfter := r.get("/fragment/games/" + r.game.String() + "/settings").Body.String()
	if !strings.Contains(formAfter, `<button type="submit" class="btn-primary">Save</button>`) ||
		!strings.Contains(formAfter, `<p class="game-settings-held" id="game-settings-held" hidden>`) {
		t.Errorf("settings form in tail = %s", formAfter)
	}
	panelAfter := r.screen("games")
	if strings.Contains(panelAfter, "data-settings-held") {
		t.Errorf("games panel in tail still holds data-settings-held: %s", panelAfter)
	}

	accepted := r.post("/games/"+r.game.String()+"/settings", saveForm)
	if accepted.Code != 200 {
		t.Fatalf("save in tail = %d %s", accepted.Code, accepted.Body)
	}

	optHold.closeRelease()
	r.obs.waitIdle(ctx, r.engine, r.jid)

	calls, err := r.store.ListAllLLMMessages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var evCall *story.LLMMessage
	for i := range calls {
		if calls[i].Kind == story.CallEvent && len(calls[i].RawRequest) > 0 {
			evCall = &calls[i]
			break
		}
	}
	if evCall == nil {
		t.Fatal("missing CallEvent LLMMessage")
	}
	sys, _ := decodeRecordedMessages(t, evCall.RawRequest)
	if !strings.Contains(sys, "Initial System Prompt.") || strings.Contains(sys, "Second System Prompt.") {
		t.Errorf("event narration system prompt = %q", sys)
	}
}
