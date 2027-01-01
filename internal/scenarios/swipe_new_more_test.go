package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func seedEventNarration(t *testing.T, a *harness.App, evState story.SwipeState, evRecord story.EventRecord) ident.MessageID {
	t.Helper()
	var evID ident.MessageID
	err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		id, err := tx.AddEvent(story.NewMessage{
			Kind:      story.MessageEventNarration,
			Timestamp: harness.Now,
			Swipe: story.NewSwipe{
				Text:        "Initial event.",
				EventRecord: &evRecord,
				State:       evState,
			},
		})
		evID = id
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return evID
}

// [docs/specs/swipe_new.md] SCENARIO: 10
func TestEventRetryReplacesEventNarrationWithNewSwipe(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Main."}, mock.Reply{Text: "Retried event."})
	a.Run("look")
	mainState := a.Last().State
	evID := seedEventNarration(t, a, mainState, story.EventRecord{TriggerKey: "bell", Name: "Bell", Direction: "Ring."})

	retryLast(t, a)
	rows := a.Rows()
	var narrations int
	for _, r := range rows {
		if story.IsNarrationKind(r.Kind) {
			narrations++
		}
	}
	if narrations != 3 {
		t.Fatalf("narrations = %d, want 3", narrations)
	}
	last := a.Last()
	if last.Kind != story.MessageEventNarration || last.SwipeCount != 2 || last.ActiveSwipeIndex != 1 || last.Text != "Retried event." {
		t.Fatalf("last = %+v", last)
	}
	switchSwipe(t, a, last.ID, 0)
	if got := a.Last().Text; got != "Initial event." {
		t.Fatalf("first swipe text = %q, want %q", got, "Initial event.")
	}
	if slice := entrySlice(a.Screen("story-log"), evID); !strings.Contains(slice, "Initial event.") {
		t.Fatalf("story-log swipe 0 = %s", slice)
	}
	requireIdle(t, a)
}

// [docs/specs/swipe_new.md] SCENARIO: 13
func TestEventRetryStartsFromStateOfSwipeBeforeEvent(t *testing.T) {
	t.Parallel()
	t.Run("resets encounter state", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].Characters = append(s.Worlds[0].Characters, world.Character{
				ID:        "gabriella",
				CardSheet: world.CardSheet{Name: "Gabriella", Inventory: []string{}},
			})
			s.Worlds[0].Scenarios[0].Characters = nil
		}))
		a.Model.Queue("narration", mock.Reply{Text: "Main."}, mock.Reply{Text: "Retried event."})
		a.Model.Queue("quantifier", harness.QuantifierResult("", ""), harness.QuantifierResult("", ""))
		a.Run("look")
		evState := story.CloneSwipeState(a.Last().State)
		evState.CharactersPresent = []ident.CharacterID{"gabriella"}
		evState.Encounters["gabriella"] = story.Encounter{TimesMet: 1}
		seedEventNarration(t, a, evState, story.EventRecord{TriggerKey: "meet", Name: "Meeting", Direction: "Gabriella enters."})

		retryLast(t, a)
		last := a.Last()
		if last.SwipeCount != 2 || len(last.State.CharactersPresent) != 0 || last.State.Encounters["gabriella"].TimesMet != 0 {
			t.Fatalf("event retry carried encounter: %+v", last.State)
		}
	})

	t.Run("keeps room chosen by hand", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t,
			harness.WithSeed(harness.TwoRoomsSeed(false)),
			harness.WithSeed(triggerSeed(world.Trigger{
				Key: "omen", Narration: &world.TriggerNarration{Name: "Omen", Direction: "A bell tolls."},
			})),
		)
		choose := func(msg ident.MessageID, room string) {
			t.Helper()
			postExpectEmpty200(t, a, fmt.Sprintf("/message/%d/room", msg), url.Values{"room_id": {room}})
		}
		retryStandsIn := func(want ident.RoomID) {
			t.Helper()
			a.Model.Queue("narration", mock.Reply{Text: "The bell again."}).Queue("quantifier", harness.QuantifierResult("", ""))
			retryLast(t, a)
			if got := readDebugState(t, a).CurrentRoomID; got != string(want) {
				t.Errorf("after the Retry the player stands in %q, want %q", got, want)
			}
		}
		choose(a.Last().ID, "room2")
		a.Model.Queue("narration", mock.Reply{Text: "You wait."}, mock.Reply{Text: "The bell draws you back."}).
			Queue("quantifier", harness.QuantifierResult("", ""), harness.QuantifierResult("room_1", ""))
		a.Run("wait")

		retryStandsIn("room2")

		choose(a.Last().ID, "room_1")
		retryStandsIn("room_1")
	})
}

// [docs/specs/swipe_new.md] SCENARIO: 15
func TestPriorSwipeSwitchDoesNotChangeWhatEventRetryStartsFrom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Characters = append(s.Worlds[0].Characters, world.Character{
			ID:        "gabriella",
			CardSheet: world.CardSheet{Name: "Gabriella", Inventory: []string{}},
		})
		s.Worlds[0].Scenarios[0].Characters = nil
	}))
	a.Model.Queue("narration", mock.Reply{Text: "Main."}, mock.Reply{Text: "Retried event."})
	a.Model.Queue("quantifier", harness.QuantifierResult("", ""), harness.QuantifierResult("", ""))
	a.Run("look")
	evState := story.CloneSwipeState(a.Last().State)
	evState.CharactersPresent = []ident.CharacterID{"gabriella"}
	evState.Encounters["gabriella"] = story.Encounter{TimesMet: 1}
	evID := seedEventNarration(t, a, evState, story.EventRecord{TriggerKey: "meet", Name: "Meeting", Direction: "Gabriella enters."})
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.AddSwipe(evID, story.NewSwipe{Text: "Second.", State: evState, EventRecord: &story.EventRecord{TriggerKey: "meet", Name: "Meeting", Direction: "Gabriella enters."}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	switchSwipe(t, a, evID, 0)
	retryLast(t, a)
	last := a.Last()
	if len(last.State.CharactersPresent) != 0 || last.State.Encounters["gabriella"].TimesMet != 0 {
		t.Fatalf("event retry state = %+v", last.State)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 16
func TestEventRetryKeepsRoomNameOffEventSwipe(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "Entered room2."}, mock.Reply{Text: "Retried event."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"), harness.QuantifierResult("", "", "ann"))
	a.Run("walk north")
	mainRow := a.Last()
	evID := seedEventNarration(t, a, story.CloneSwipeState(mainRow.State), story.EventRecord{TriggerKey: "t1", Name: "Event", Direction: "Go."})

	log := a.Screen("story-log")
	if !strings.Contains(entrySlice(log, mainRow.ID), "Room room2") || strings.Contains(entrySlice(log, evID), "location-header") {
		t.Fatalf("before retry log = %s", log)
	}
	retryLast(t, a)
	log = a.Screen("story-log")
	if strings.Contains(entrySlice(log, evID), "location-header") {
		t.Errorf("event retry showed location header: %s", log)
	}
	switchSwipe(t, a, evID, 0)
	log = a.Screen("story-log")
	if strings.Contains(entrySlice(log, evID), "location-header") {
		t.Errorf("first event swipe showed location header: %s", log)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 17
func TestEventRetryRunsFromStoredEventRecordAfterTriggerRemoved(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Main."}, mock.Reply{Text: "Event from stored record."})
	a.Run("look")
	seedEventNarration(t, a, story.CloneSwipeState(a.Last().State), story.EventRecord{TriggerKey: "removed_trig", Name: "Bell", Direction: "Ring once."})
	retryLast(t, a)
	last := a.Last()
	if last.SwipeCount != 2 || last.Text != "Event from stored record." || last.EventHeader != "Bell" {
		t.Fatalf("last = %+v", last)
	}
	requireIdle(t, a)
}

// [docs/specs/swipe_new.md] SCENARIO: 18
func TestRetryLLMFailureSetsFailed(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Err: fmt.Errorf("down")})
	a.Run("look")
	last := a.Last()
	seeded := story.CloneSwipeState(last.State)
	seeded.Encounters["ann"] = story.Encounter{TimesMet: 1}
	seeded.FiredTriggers = []ident.TriggerKey{"omen"}
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(last.ID, seeded)
	}); err != nil {
		t.Fatal(err)
	}
	before := a.Last().State
	retryLast(t, a)
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) {
		t.Fatalf("status = %s", st)
	}
	if last := a.Last(); last.SwipeCount != 1 || last.Text != "First." {
		t.Fatalf("swipes changed = %+v", last)
	}
	if after := a.Last().State; !reflect.DeepEqual(after, before) {
		t.Fatalf("a failed Retry changed the state:\nbefore %+v\nafter  %+v", before, after)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 19
func TestRetryEmptyNarrationSetsFailed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		empty := mock.Reply{Text: "   "}
		a.Model.Queue("narration", mock.Reply{Text: "First."}, empty, empty, empty, empty)
		a.Run("look")
		retryLast(t, a)
		if st := a.Status(); !strings.Contains(st, `data-status="failed"`) || !strings.Contains(strings.ToLower(st), "empty") {
			t.Fatalf("status = %s", st)
		}
		if last := a.Last(); last.SwipeCount != 1 {
			t.Fatalf("swipes changed = %+v", last)
		}
	})
}

// [docs/specs/swipe_new.md] SCENARIO: 20
func TestRetryRoomNotFoundSetsFailed(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.PutState(func(s *story.SwipeState) { s.CurrentRoomID = "nowhere" })
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration, Timestamp: harness.Now,
			Swipe: story.NewSwipe{Text: "First.", State: story.SwipeState{CurrentRoomID: "roof"}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	retryLast(t, a)
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) || !strings.Contains(st, "nowhere") {
		t.Fatalf("status = %s", st)
	}
	if last := a.Last(); last.SwipeCount != 1 {
		t.Fatalf("swipes changed = %+v", last)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 22
func TestFailedRetryDoesNotRollMovementBack(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "Moved."}, mock.Reply{Err: fmt.Errorf("down")})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	a.Run("walk north")
	retryLast(t, a)
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) {
		t.Fatalf("status = %s", st)
	}
	if got := a.Last().State.CurrentRoomID; got != "room2" {
		t.Fatalf("room rolled back to %q", got)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 24
func TestReImpersonateRetryRunsAnalysisOverNewInputSwipe(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "First imp."}, mock.Reply{Text: "I look around cautiously."})
	a.Model.Queue("quantifier", harness.QuantifierResult("", "", "ann"), harness.QuantifierResult("room2", "", "ann"))
	a.Run("/impersonate I look around.")
	impID := a.Last().ID
	retryLast(t, a)

	rows := a.Rows()
	if len(rows) != 2 || rows[1].ID != impID || rows[1].SwipeCount != 2 ||
		rows[1].Text != "I look around cautiously." || rows[1].State.CurrentRoomID != "room2" {
		t.Fatalf("rows = %+v", rows)
	}
	requireSwipeTexts(t, a, impID, "First imp.", "I look around cautiously.")
	requireIdle(t, a)
}

// [docs/specs/swipe_new.md] SCENARIO: 25
func TestTypedInputHasNoRetry(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.AppendInput("hello")
	last := a.Last()
	if entry := entrySlice(a.Screen("story-log"), last.ID); strings.Contains(entry, "swipe-btn") || strings.Contains(entry, "swipe-counter") || strings.Contains(entry, "/swipe/new") {
		t.Errorf("typed input shows retry controls: %s", entry)
	}
	rec := a.Post("/swipe/new", msgForm(last.ID))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The Retry was not started: Only a Message that the model wrote has a Retry.") {
		t.Fatalf("retry typed input = %d %s", rec.Code, rec.Body)
	}
	if len(a.Rows()) != 2 {
		t.Fatalf("story changed: %+v", a.Rows())
	}
	requireIdle(t, a)
}

// [docs/specs/swipe_new.md] SCENARIO: 26
func TestOlderTypedInputWithTwoSwipesKeepsSwipeControlsAndNoRetry(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.AppendInput("first")
	last := a.Last()
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.AddSwipe(last.ID, story.NewSwipe{Text: "second", State: last.State})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	entry := entrySlice(a.Screen("story-log"), last.ID)
	if !strings.Contains(entry, "swipe-controls") || !strings.Contains(entry, `<span class="swipe-counter">2 / 2</span>`) ||
		strings.Contains(entry, "/swipe/new") || !strings.Contains(entry, `disabled title="Next swipe"`) {
		t.Fatalf("typed input 2-swipe entry = %s", entry)
	}
	switchSwipe(t, a, last.ID, 0)
	if got := a.Last(); got.ActiveSwipeIndex != 0 || got.Text != "first" {
		t.Fatalf("after previous switch = %+v", got)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 27
func TestReImpersonateRetryPreservesStoredInputs(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("/impersonate Sneak past the guard.")
	retryLast(t, a)
	last := a.Last()
	if last.Kind != story.MessageImpersonateInput || last.SwipeCount != 2 || last.Text != "Second." {
		t.Fatalf("last = %+v", last)
	}
	reqs := a.RequestTexts("narration")
	if len(reqs) != 2 || !strings.Contains(reqs[1], "<PlayerInput>\nSneak past the guard.\n</PlayerInput>") {
		t.Fatalf("retry prompt did not preserve impersonate direction: %+v", reqs)
	}
	if log := a.Screen("story-log"); !strings.Contains(log, "Second.") {
		t.Fatalf("story-log = %s", log)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 28
func TestReImpersonateRedoUsesImpersonatePresetCurrentContent(t *testing.T) {
	t.Parallel()
	const customID = ident.PresetID("custom_imp")
	a := harness.New(t)
	ctx := context.Background()
	p := preset.Preset{
		ID:           customID,
		Name:         "Custom Imp",
		Type:         preset.Impersonate,
		Role:         "Write as {{user}}.",
		Instructions: "Original impersonate rule.",
		AllowedModes: []world.NarratorMode{world.ModeNovel},
	}
	if err := a.Store.SavePreset(ctx, p); err != nil {
		t.Fatal(err)
	}
	form := a.GameSettingsFormValues(a.Game)
	form.Set("impersonate_preset_id", string(customID))
	postExpectEmpty200(t, a, "/games/"+a.Game.String()+"/settings", form)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "I look around cautiously."})
	a.Run("/impersonate Look around.")
	p.Instructions = "Updated impersonate rule."
	if err := a.Store.SavePreset(ctx, p); err != nil {
		t.Fatal(err)
	}
	retryLast(t, a)
	reqs := a.RequestTexts("narration")
	if len(reqs) != 2 || !strings.Contains(reqs[1], "Updated impersonate rule.") {
		t.Fatalf("retry prompt = %s", reqs[1])
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 29
func TestGuidedRetryShowsRoomItsRedoArrivesIn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "Moved."}, mock.Reply{Text: "Guided stayed."}, mock.Reply{Text: "Guided returned."})
	a.Model.Queue("quantifier",
		harness.QuantifierResult("room2", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("room_1", "", "ann"),
	)
	a.Run("go north")
	a.Run("/guide look for the key")
	guidedID := a.Last().ID
	if strings.Contains(entrySlice(a.Screen("story-log"), guidedID), "location-header") {
		t.Fatalf("guided narration showed room")
	}
	retryLast(t, a)
	if a.Last().SwipeCount != 2 {
		t.Fatalf("swipes = %d", a.Last().SwipeCount)
	}
	if got := entrySlice(a.Screen("story-log"), guidedID); !strings.Contains(got, "Room room_1") {
		t.Errorf("guided retry missing Room room_1: %s", got)
	}
	switchSwipe(t, a, guidedID, 0)
	if got := entrySlice(a.Screen("story-log"), guidedID); strings.Contains(got, "location-header") {
		t.Errorf("first swipe showed room: %s", got)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 30
func TestRetryOfBareImpersonateInputRuns(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "I greet the room."})
	a.Run("/impersonate")
	impID := a.Last().ID
	retryLast(t, a)
	rows := a.Rows()
	last := rows[len(rows)-1]
	if len(rows) != 2 || last.ID != impID || last.Kind != story.MessageImpersonateInput ||
		last.SwipeCount != 2 || last.Text != "I greet the room." {
		t.Fatalf("last = %+v", last)
	}
	reqs := a.RequestTexts("narration")
	if len(reqs) != 2 || strings.Contains(reqs[1], "<PlayerInput>") {
		t.Fatalf("bare impersonate retry prompt unexpected: %+v", reqs)
	}
	if log := a.Screen("story-log"); !strings.Contains(log, "I greet the room.") || !strings.Contains(log, "2 / 2") {
		t.Fatalf("story-log = %s", log)
	}
	requireIdle(t, a)
}

// [docs/specs/swipe_new.md] SCENARIO: 14
func TestEventRetryAfterLaterActionDeletedReusesOwnEventRecord(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First main."},
		mock.Reply{Text: "Second main."},
		mock.Reply{Text: "Retried first bell."},
	)
	a.Run("look")
	ev1ID := seedEventNarration(t, a, story.CloneSwipeState(a.Last().State), story.EventRecord{
		TriggerKey: "bell", Name: "First Bell", Direction: "Ring once.",
	})
	a.Run("listen")
	seedEventNarration(t, a, story.CloneSwipeState(a.Last().State), story.EventRecord{
		TriggerKey: "horn", Name: "Second Horn", Direction: "Sound the horn.",
	})

	for range 3 {
		last := a.Last()
		if rec := a.Post("/history/delete", msgForm(last.ID)); rec.Code != 200 {
			t.Fatalf("delete %d = %d %s", last.ID, rec.Code, rec.Body)
		}
	}
	if got := a.Last().ID; got != ev1ID {
		t.Fatalf("last message after delete = %d, want %d", got, ev1ID)
	}

	retryLast(t, a)
	last := a.Last()
	if last.ID != ev1ID || last.SwipeCount != 2 || last.Text != "Retried first bell." || last.EventHeader != "First Bell" {
		t.Fatalf("retried event = %+v", last)
	}
	requireIdle(t, a)
}

// [docs/specs/swipe_new.md] SCENARIO: 21
func TestEventRetryTriggerNarrationFailureSetsFailedAndPreservesMainNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration",
		mock.Reply{Text: "Main in room2."},
		mock.Reply{Err: fmt.Errorf("trigger narrator down")},
	)
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	a.Run("walk north")
	mainRow := a.Last()
	evState := story.CloneSwipeState(mainRow.State)
	evState.FiredTriggers = []ident.TriggerKey{"bell"}
	evID := seedEventNarration(t, a, evState, story.EventRecord{
		TriggerKey: "bell", Name: "Bell", Direction: "Ring loudly.",
	})
	beforeRows := a.Rows()

	retryLast(t, a)
	st := a.Status()
	if !strings.Contains(st, `data-status="failed"`) || !strings.Contains(st, "The event narration failed.") {
		t.Fatalf("status = %s", st)
	}
	afterRows := a.Rows()
	if len(afterRows) != len(beforeRows) {
		t.Fatalf("story gained/lost rows: %d -> %d", len(beforeRows), len(afterRows))
	}
	if afterRows[len(afterRows)-2].ID != mainRow.ID || afterRows[len(afterRows)-2].Text != "Main in room2." {
		t.Fatalf("main narration changed: %+v", afterRows[len(afterRows)-2])
	}
	last := a.Last()
	if last.ID != evID || last.SwipeCount != 1 || last.State.CurrentRoomID != "room2" ||
		!slices.Contains(last.State.FiredTriggers, ident.TriggerKey("bell")) {
		t.Fatalf("event state changed on failed retry: %+v", last)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 11
func TestEventRetryRunsQuantifierThatMovesPlayerThenRunsOptionsWhenOn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		harness.TwoRoomsSeed(false)(s)
		s.Worlds[0].OptionsAlwaysOn = true
		s.Worlds[0].Triggers = []world.Trigger{{
			Key: "back_home", RoomID: "room_1", Narration: &world.TriggerNarration{Name: "Home", Direction: "A door creaks."},
		}}
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "Main in room2."},
		mock.Reply{Text: "Retried event."},
		mock.Reply{Text: "Retried event again."},
	)
	a.Model.Queue("quantifier",
		harness.QuantifierResult("room2", "", "ann"),
		harness.QuantifierResult("room_1", "", "ann"),
		harness.QuantifierResult("room_1", "", "ann"),
	)
	a.Model.Queue("options",
		mock.Reply{Text: "<Option>Initial option</Option>"},
		mock.Reply{Text: "<Option>Set A One</Option><Option>Set A Two</Option>"},
	)

	a.Run("walk north")
	mainState := story.CloneSwipeState(a.Last().State)
	evID := seedEventNarration(t, a, mainState, story.EventRecord{
		TriggerKey: "bell", Name: "Bell", Direction: "Ring once.",
	})
	qBefore := a.RequestsOf("quantifier")

	retryLast(t, a)
	if a.RequestsOf("quantifier") != qBefore+1 {
		t.Fatalf("quantifier calls = %d, want %d", a.RequestsOf("quantifier"), qBefore+1)
	}
	if rows := a.Rows(); len(rows) != 4 {
		t.Fatalf("story rows = %d, want 4 (no new event Narration)", len(rows))
	}
	last := a.Last()
	if last.ID != evID || last.SwipeCount != 2 || last.State.CurrentRoomID != "room_1" {
		t.Fatalf("after event retry last = %+v", last)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Set A One") {
		t.Fatalf("options-dock = %s, want Set A One", dock)
	}

	form := a.GameSettingsFormValues(a.Game)
	form.Del("options_always_on")
	postExpectEmpty200(t, a, "/games/"+a.Game.String()+"/settings", form)
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Offered: []string{"Older option"}})
	}); err != nil {
		t.Fatal(err)
	}
	optBefore := a.RequestsOf("options")

	retryLast(t, a)
	if a.RequestsOf("options") != optBefore {
		t.Errorf("options calls = %d, want %d (toggle off)", a.RequestsOf("options"), optBefore)
	}
	if dock := a.Screen("options-dock"); strings.Contains(dock, "options-strip") {
		t.Errorf("dock rendered options strip when toggle off: %s", dock)
	}
}
