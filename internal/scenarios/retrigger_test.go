package scenarios_test

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func triggerSeed(tr world.Trigger, lore ...world.LoreEntry) func(*ports.Shipped) {
	return func(s *ports.Shipped) {
		s.Worlds[0].Triggers = append(s.Worlds[0].Triggers, tr)
		s.Worlds[0].Lorebook.Entries = append(s.Worlds[0].Lorebook.Entries, lore...)
	}
}

func putLastEventRecord(t *testing.T, a *harness.App, rec *story.EventRecord) story.Row {
	t.Helper()
	last := a.Last()
	st := last.State
	st.EventRecord = story.CloneEventRecord(rec)
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(last.ID, st)
	}); err != nil {
		t.Fatal(err)
	}
	return a.Last()
}

func appendMessageWithEvent(t *testing.T, a *harness.App, kind story.MessageKind, text string, rec *story.EventRecord) story.Row {
	t.Helper()
	st := story.CloneSwipeState(a.Last().State)
	st.EventRecord = story.CloneEventRecord(rec)
	var swipeEv *story.EventRecord
	if kind == story.MessageEventNarration {
		swipeEv = story.CloneEventRecord(rec)
	}
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:      kind,
			Timestamp: harness.Now,
			Swipe:     story.NewSwipe{Text: text, EventRecord: swipeEv, State: st},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return a.Last()
}

func failInitialEvent(t *testing.T, a *harness.App) story.Row {
	t.Helper()
	a.Model.Queue("narration",
		mock.Reply{Text: "Main scene text."},
		mock.Reply{Err: errors.New("event backend down")},
	).Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	a.Run("look around")
	last := a.Last()
	if last.Kind != story.MessageNarration || last.State.EventRecord == nil {
		t.Fatalf("expected non-event Narration with pending EventRecord, got kind=%v event=%+v", last.Kind, last.State.EventRecord)
	}
	if !strings.Contains(a.Status(), "The event narration failed.") {
		t.Fatalf("expected failed event status, got %s", a.Status())
	}
	if !strings.Contains(a.Screen("story-log"), "retrigger-btn") {
		t.Fatalf("expected .retrigger-btn after failed event narration")
	}
	return last
}

// [docs/specs/retrigger.md] SCENARIO: 1
func TestRetriggerAppendsEventNarrationWithoutRollback(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:       "omen",
		Narration: &world.TriggerNarration{Name: "Omen", Direction: "A bell tolls."},
	}
	a := harness.New(t, harness.WithSeed(triggerSeed(tr)))
	last := failInitialEvent(t, a)
	before := a.Rows()

	a.Model.Queue("narration", mock.Reply{Text: "The bell echoes across the stone."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	rec := a.Post("/retrigger", msgForm(last.ID))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST /retrigger = %d %q", rec.Code, rec.Body)
	}
	a.Done()

	after := a.Rows()
	if len(after) != len(before)+1 {
		t.Fatalf("story length = %d, want %d", len(after), len(before)+1)
	}
	if !reflect.DeepEqual(after[:len(before)], before) {
		t.Fatalf("an earlier Message changed:\nbefore %+v\nafter  %+v", before, after[:len(before)])
	}
	ev := after[len(after)-1]
	if ev.Kind != story.MessageEventNarration || ev.EventHeader != "Omen" {
		t.Fatalf("new Message = kind=%v header=%q", ev.Kind, ev.EventHeader)
	}
	if !strings.Contains(a.Status(), `data-status="idle"`) {
		t.Fatalf("expected Idle status, got %s", a.Status())
	}
}

// [docs/specs/retrigger.md] SCENARIO: 2
func TestRetriggerAppliesMovementOfEventNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.PutState(func(s *story.SwipeState) { s.CurrentRoomID = "room2" })
	last := putLastEventRecord(t, a, &story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "A shadow moves."})

	a.Model.Queue("narration", mock.Reply{Text: "The shadow pauses."}).
		Queue("quantifier", harness.QuantifierResult("room_1", ""))
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if got := a.Last().State.CurrentRoomID; got != "room_1" {
		t.Fatalf("current room after retrigger = %q, want room_1", got)
	}
}

// [docs/specs/retrigger.md] SCENARIO: 3
func TestRetriggerSendsRenderedDirectionToModel(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:       "raven",
		Narration: &world.TriggerNarration{Name: "Raven", Direction: "A raven calls to {{user}}."},
	}
	a := harness.New(t,
		harness.WithSeed(harness.PersonaSeed("Julian", "")),
		harness.WithSeed(triggerSeed(tr)),
	)
	last := failInitialEvent(t, a)
	beforeReqs := len(a.RequestTexts("narration"))

	a.Model.Queue("narration", mock.Reply{Text: "The raven tilts its head."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	reqs := a.RequestTexts("narration")
	if len(reqs) != beforeReqs+1 {
		t.Fatalf("narration calls = %d, want %d", len(reqs), beforeReqs+1)
	}
	got := reqs[len(reqs)-1]
	if !strings.Contains(got, "A raven calls to Julian.") || strings.Contains(got, "{{user}}") {
		t.Fatalf("retrigger prompt missing rendered direction or leaked {{user}}:\n%s", got)
	}
}

// [docs/specs/retrigger.md] SCENARIO: 4
func TestRetriggerOnImpersonateInputAppendsEventNarration(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:       "omen",
		Narration: &world.TriggerNarration{Name: "Omen", Direction: "Footsteps approach."},
	}
	a := harness.New(t, harness.WithSeed(triggerSeed(tr)))
	a.Model.Queue("narration",
		mock.Reply{Text: "I hold my breath."},
		mock.Reply{Err: errors.New("event failed")},
	).Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	a.Run("/impersonate")

	last := a.Last()
	if last.Kind != story.MessageImpersonateInput || last.State.EventRecord == nil {
		t.Fatalf("expected Impersonate Input with EventRecord, got kind=%v event=%+v", last.Kind, last.State.EventRecord)
	}
	beforeCount := len(a.Rows())
	a.Model.Queue("narration", mock.Reply{Text: "Boots stop outside the door."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	after := a.Rows()
	if len(after) != beforeCount+1 || after[len(after)-1].Kind != story.MessageEventNarration {
		t.Fatalf("expected +1 event Narration, got %d -> %d (last %v)", beforeCount, len(after), after[len(after)-1].Kind)
	}
	if !strings.Contains(a.Status(), `data-status="idle"`) {
		t.Fatalf("expected Idle status, got %s", a.Status())
	}
}

// [docs/specs/retrigger.md] SCENARIO: 5
func TestRetriggerRunsFromStoredEventRecordAfterTriggerRemoved(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	last := putLastEventRecord(t, a, &story.EventRecord{
		TriggerKey: "removed_trigger",
		Name:       "Lingering Echo",
		Direction:  "The vanished clock chimes once.",
	})
	beforeCount := len(a.Rows())

	a.Model.Queue("narration", mock.Reply{Text: "A single chime fades."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	after := a.Rows()
	if len(after) != beforeCount+1 {
		t.Fatalf("story length = %d, want %d", len(after), beforeCount+1)
	}
	ev := after[len(after)-1]
	if ev.Kind != story.MessageEventNarration || ev.EventHeader != "Lingering Echo" {
		t.Fatalf("new Message = kind=%v header=%q", ev.Kind, ev.EventHeader)
	}
	reqs := a.RequestTexts("narration")
	if len(reqs) == 0 || !strings.Contains(reqs[len(reqs)-1], "The vanished clock chimes once.") {
		t.Fatalf("retrigger prompt missing stored direction: %v", reqs)
	}
	if !strings.Contains(a.Status(), `data-status="idle"`) {
		t.Fatalf("expected Idle status, got %s", a.Status())
	}
}

// [docs/specs/retrigger.md] SCENARIO: 6
func TestRetriggerWithNoEventRecordReturns400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	last := a.Last()
	rec := a.Post("/retrigger", msgForm(last.ID))
	if rec.Code != 400 {
		t.Fatalf("POST /retrigger without EventRecord = %d %s", rec.Code, rec.Body)
	}
	if len(a.Model.Requests()) != 0 || a.Get("/debug/is_busy").Body.String() != "false" {
		t.Fatalf("expected no generation started, calls=%d busy=%s", len(a.Model.Requests()), a.Get("/debug/is_busy").Body)
	}
}

// [docs/specs/retrigger.md] SCENARIO: 7
func TestRetriggerWhenLastMessageIsTypedInputReturns400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	last := appendMessageWithEvent(t, a, story.MessageTypedInput, "step inside", &story.EventRecord{
		TriggerKey: "omen", Name: "Omen", Direction: "Cold wind.",
	})
	rec := a.Post("/retrigger", msgForm(last.ID))
	if rec.Code != 400 {
		t.Fatalf("POST /retrigger on typed Input = %d %s", rec.Code, rec.Body)
	}
	if len(a.Model.Requests()) != 0 {
		t.Fatalf("expected no model calls, got %d", len(a.Model.Requests()))
	}
	if strings.Contains(a.Screen("story-log"), "retrigger-btn") {
		t.Fatalf("story-log must not offer .retrigger-btn on typed Input")
	}
}

// [docs/specs/retrigger.md] SCENARIO: 8
func TestRetriggerWhenLastMessageIsEventNarrationReturns400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	last := appendMessageWithEvent(t, a, story.MessageEventNarration, "The door slams.", &story.EventRecord{
		TriggerKey: "omen", Name: "Omen", Direction: "The door slams.",
	})
	rec := a.Post("/retrigger", msgForm(last.ID))
	if rec.Code != 400 {
		t.Fatalf("POST /retrigger on event Narration = %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(a.Screen("story-log"), "retrigger-btn") {
		t.Fatalf("story-log must not offer .retrigger-btn on event Narration")
	}
}

// [docs/specs/retrigger.md] SCENARIO: 9
func TestRetriggerEventNarrationFailureSetsFailedAndKeepsControl(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	last := putLastEventRecord(t, a, &story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "A warning."})
	beforeCount := len(a.Rows())

	a.Model.Queue("narration", mock.Reply{Err: errors.New("provider error")})
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if !strings.Contains(a.Status(), "The event narration failed.") {
		t.Fatalf("expected event failure status, got %s", a.Status())
	}
	after := a.Rows()
	if len(after) != beforeCount || after[len(after)-1].ID != last.ID {
		t.Fatalf("failed retrigger changed story: before=%d after=%d last=%v", beforeCount, len(after), after[len(after)-1].ID)
	}
	if !strings.Contains(a.Screen("story-log"), "retrigger-btn") {
		t.Fatalf("expected .retrigger-btn to remain available after failure")
	}

	a.Model.Queue("narration", mock.Reply{Text: "The warning sounds."})
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("second POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	if recovered := a.Rows(); len(recovered) != beforeCount+1 || recovered[len(recovered)-1].Kind != story.MessageEventNarration {
		t.Fatalf("recovery Retrigger: %+v", recovered)
	}
	requireIdle(t, a)
}

// [docs/specs/retrigger.md] SCENARIO: 11
func TestRetriggerThatCannotReadTheStoryAnswers500AndShowsFailureLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	last := putLastEventRecord(t, a, &story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "A warning."})
	before := len(a.Rows())

	a.Faults.Fail("Story", errors.New("story read failed"))
	rec := a.Post("/retrigger", msgForm(last.ID))
	a.Faults.Heal("Story")

	const line = "The data for this request is missing: the start state."
	if lines := errorLines(t, rec.Body.String()); rec.Code != 500 || len(lines) != 2 || lines[1] != line {
		t.Fatalf("POST /retrigger = %d %q", rec.Code, lines)
	}
	harness.CheckFailed(t, a.Status(), line, "story read failed")
	if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
		t.Errorf("is_busy = %q", got)
	}
	if got := len(a.Rows()); got != before {
		t.Errorf("story length = %d, want %d", got, before)
	}
}

// [docs/specs/actions.md] SCENARIO: 11
func TestTriggerLoadsEnterEventNarrationPromptAndHoldAcrossRetrigger(t *testing.T) {
	t.Parallel()
	lore := world.LoreEntry{
		Key:  "bell_lore",
		Name: "Bronze Bell",
		Text: "The bronze bell wakes the dungeon.",
		Mode: world.LoadKeyed,
		Keys: []string{"bell"},
	}
	tr := world.Trigger{
		Key:       "first_omen",
		Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}},
		Narration: &world.TriggerNarration{Name: "Omen", Direction: "The bell rings."},
	}
	a := harness.New(t, harness.WithSeed(triggerSeed(tr, lore)))
	last := failInitialEvent(t, a)

	firstReqs := a.RequestTexts("narration")
	if len(firstReqs) < 2 {
		t.Fatalf("expected main + failed event calls, got %d", len(firstReqs))
	}
	firstEventPrompt := firstReqs[1]
	if !strings.Contains(firstEventPrompt, "<LoadedLore>") || !strings.Contains(firstEventPrompt, "The bronze bell wakes the dungeon.") {
		t.Fatalf("first event prompt missing Trigger-loaded lore inside <LoadedLore>:\n%s", firstEventPrompt)
	}

	a.Model.Queue("narration", mock.Reply{Text: "The dungeon stirs."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	reqs := a.RequestTexts("narration")
	retriggerPrompt := reqs[len(reqs)-1]
	if !strings.Contains(retriggerPrompt, "<LoadedLore>") || !strings.Contains(retriggerPrompt, "The bronze bell wakes the dungeon.") {
		t.Fatalf("retrigger prompt missing Trigger-loaded lore inside <LoadedLore>:\n%s", retriggerPrompt)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 12
func TestEventRetryAfterRetriggerAddsSwipeToRetriggeredEvent(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:       "omen",
		Narration: &world.TriggerNarration{Name: "Omen", Direction: "A gong sounds."},
	}
	a := harness.New(t, harness.WithSeed(triggerSeed(tr)))
	last := failInitialEvent(t, a)

	a.Model.Queue("narration", mock.Reply{Text: "First gong."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	ev := a.Last()
	if ev.Kind != story.MessageEventNarration {
		t.Fatalf("expected event Narration after retrigger, got %v", ev.Kind)
	}

	a.Model.Queue("narration", mock.Reply{Text: "Second gong."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rec := a.Post("/swipe/new", msgForm(ev.ID)); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	updated := a.Last()
	if updated.ID != ev.ID || updated.SwipeCount != 2 || updated.ActiveSwipeIndex != 1 || updated.Text != "Second gong." {
		t.Fatalf("unexpected retriggered event after retry: %+v", updated)
	}
	if !strings.Contains(a.Status(), `data-status="idle"`) {
		t.Fatalf("expected Idle status, got %s", a.Status())
	}
}

// [docs/specs/story_log.md] SCENARIO: 13
func TestStoryLogOffersRetriggerOnImpersonateInput(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	appendMessageWithEvent(t, a, story.MessageNarration, "Earlier narration.", &story.EventRecord{
		TriggerKey: "omen", Name: "Omen", Direction: "A whisper.",
	})
	appendMessageWithEvent(t, a, story.MessageImpersonateInput, "I listen closely.", &story.EventRecord{
		TriggerKey: "omen", Name: "Omen", Direction: "A whisper.",
	})

	all := entries(a.Screen("story-log"))
	if len(all) < 2 {
		t.Fatalf("expected at least 2 entries, got %d", len(all))
	}
	for i, entry := range all[:len(all)-1] {
		if strings.Contains(entry, "retrigger-btn") {
			t.Errorf("earlier entry %d unexpectedly carries .retrigger-btn", i)
		}
	}
	if !strings.Contains(all[len(all)-1], "retrigger-btn") {
		t.Fatalf("last Impersonate Input entry missing .retrigger-btn: %s", all[len(all)-1])
	}
}

// [docs/specs/retrigger.md] SCENARIO: 10
func TestRetriggerRunsQuantifierThatMovesPlayerThenOptions(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)), harness.WithSeed(alwaysOnSeed))
	last := putLastEventRecord(t, a, &story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "A gate opens."})
	seedOffered(t, a, setAItems)

	a.Model.Queue("narration", mock.Reply{Text: "Iron hinges groan wide."}).
		Queue("quantifier", harness.QuantifierResult("room2", "")).
		Queue("options", mock.Reply{Text: setB})
	if rec := a.Post("/retrigger", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger (on) = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	qReqs := a.RequestTexts("quantifier")
	if len(qReqs) == 0 || !strings.Contains(qReqs[len(qReqs)-1], "Iron hinges groan wide.") {
		t.Fatalf("quantifier prompt did not read new event Narration:\n%v", qReqs)
	}
	if got := a.Last().State.CurrentRoomID; got != "room2" {
		t.Fatalf("player stands in %q after the retrigger, want room2", got)
	}
	dockOn := a.Screen("options-dock")
	for _, item := range setBItems {
		if !strings.Contains(dockOn, item) {
			t.Errorf("dock missing set B item %q: %s", item, dockOn)
		}
	}

	b := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	bLast := putLastEventRecord(t, b, &story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "A gate opens."})
	seedOffered(t, b, setAItems)

	b.Model.Queue("narration", mock.Reply{Text: "Iron hinges groan wide."}).
		Queue("quantifier", harness.QuantifierResult("room2", ""))
	if rec := b.Post("/retrigger", msgForm(bLast.ID)); rec.Code != 200 {
		t.Fatalf("POST /retrigger (off) = %d %s", rec.Code, rec.Body)
	}
	b.Done()

	if optCalls := b.RequestTexts("options"); len(optCalls) != 0 {
		t.Fatalf("expected no Options call with toggle off, got %d", len(optCalls))
	}
	if dockOff := b.Screen("options-dock"); strings.Contains(dockOff, "options-strip") {
		t.Fatalf("expected no options strip with toggle off, got %s", dockOff)
	}
}

// [docs/specs/screen.md] SCENARIO: 19
func TestRequestNamingNoLastMessageIsInvalid(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Run("look")
	before := len(a.Rows())
	for _, tc := range []struct {
		uri   string
		form  url.Values
		line1 string
	}{
		{"/history/delete", nil, "The Message was not deleted: The request names no Message."},
		{"/swipe/new", nil, "The Retry was not started: The request names no Message."},
		{"/retrigger", nil, "The Retrigger was not started: The request names no Message."},
		{"/rewrite", nil, "The Draft was not started: The request names no Message."},
		{"/rewrite/new-draft", nil, "The Draft was not started: The request names no Message."},
		{"/rewrite/show", nil, "The Draft was not shown: The request names no Message."},
		{"/rewrite/use", nil, "The Draft was not used: The request names no Message."},
		{"/rewrite/remove", url.Values{"request": {"1"}}, "The request was not removed: The request names no Message."},
	} {
		if tc.form == nil {
			tc.form = url.Values{}
		}
		rec := a.Post(tc.uri, tc.form)
		if rec.Code != 400 {
			t.Errorf("POST %s = %d, want 400: %s", tc.uri, rec.Code, rec.Body)
			continue
		}
		lines := errorLines(t, rec.Body.String())
		if len(lines) != 1 || lines[0] != tc.line1 {
			t.Errorf("POST %s lines = %q, want [%q]", tc.uri, lines, tc.line1)
		}
	}
	if len(a.Rows()) != before {
		t.Fatalf("story log changed: %d -> %d", before, len(a.Rows()))
	}
}
