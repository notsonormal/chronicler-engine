package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const (
	objArrive          = "The storm presses against the shutters."
	objLeave           = "The innkeeper reaches for the door bolt."
	objEnd             = "Dawn breaks over the empty road."
	objArriveMaterial  = "Wet coats steam beside the hearth."
	objLeaveMaterial   = "The iron bolt drags across weathered oak."
	objQuestion        = "<ObjectiveCheck>"
	objDoorDone        = "The player unlocked the iron door."
	objLeadIn          = "Where the author wants the story to go next. It has not happened unless the story above shows it."
	objAuthorsNoteText = "Keep it dark."
)

func storyObjectives() []world.Objective {
	return []world.Objective{
		{Key: "arrive", Direction: objArrive, DoneBy: "knock_done", Material: []ident.LoreKey{"arrive_lore"}},
		{
			Key: "leave", Direction: objLeave, DoneBy: "bolt_door",
			Needs: []ident.ObjectiveKey{"arrive"}, Material: []ident.LoreKey{"leave_lore"},
		},
		{Key: "end", Direction: objEnd, Needs: []ident.ObjectiveKey{"leave"}},
	}
}

func objectiveLorebook() []world.LoreEntry {
	return []world.LoreEntry{
		{Key: "arrive_lore", Name: "Hearth Room", Text: objArriveMaterial, Mode: world.LoadKeyed},
		{Key: "leave_lore", Name: "Iron Bolt", Text: objLeaveMaterial, Mode: world.LoadKeyed},
	}
}

func timedTrigger(key ident.TriggerKey, obj ident.ObjectiveKey, after *int, direction string) world.Trigger {
	return world.Trigger{
		Key:       key,
		Objective: obj,
		After:     after,
		Narration: &world.TriggerNarration{
			Name:      string(key),
			Direction: direction,
		},
	}
}

func objectiveSeed(objs []world.Objective, triggers []world.Trigger) harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Objectives = objs
		s.Worlds[0].Triggers = triggers
		s.Worlds[0].Lorebook.Entries = append(s.Worlds[0].Lorebook.Entries, objectiveLorebook()...)
		for i := range s.Presets {
			if s.Presets[i].Type == preset.System && s.Presets[i].WritingStyle == "" {
				s.Presets[i].WritingStyle = "Plain prose."
			}
		}
	})
}

func objReport() mock.Reply {
	return mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`}
}

func objBlockOf(direction string) string {
	return "<Objective>\n" + objLeadIn + "\n" + direction + "\n</Objective>"
}

type objDebugState struct {
	Objectives    []views.DebugObjective `json:"objectives"`
	FiredTriggers []string               `json:"fired_triggers"`
}

func readObjDebug(t *testing.T, a *harness.App) objDebugState {
	t.Helper()
	rec := a.Get("/debug/state")
	if rec.Code != 200 {
		t.Fatalf("GET /debug/state = %d: %s", rec.Code, rec.Body.String())
	}
	var st objDebugState
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode debug state: %v", err)
	}
	return st
}

func assertObjectives(t *testing.T, st objDebugState, want ...string) {
	t.Helper()
	got := make([]string, len(st.Objectives))
	for i, o := range st.Objectives {
		got[i] = o.Key + " " + o.State
		if o.Narrations != nil {
			got[i] += " " + strconv.Itoa(*o.Narrations)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("debug objectives = %v, want %v", got, want)
	}
}

func setObjAuthorsNote(t *testing.T, a *harness.App, note string) {
	t.Helper()
	err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.AuthorsNote = note
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func reqsOfKind(a *harness.App, kind string) []ports.ModelRequest {
	var out []ports.ModelRequest
	for _, req := range a.Model.Requests() {
		if mock.KindOf(req) == kind {
			out = append(out, req)
		}
	}
	return out
}

func assertBetween(t *testing.T, text, block, before, after string) {
	t.Helper()
	bi := strings.Index(text, before)
	mi := strings.Index(text, block)
	ai := strings.Index(text, after)
	if bi < 0 || mi < 0 || ai < 0 {
		t.Fatalf("missing segment (before=%d block=%d after=%d) in:\n%s", bi, mi, ai, text)
	}
	if bi >= mi || mi >= ai {
		t.Fatalf("expected %q between %q and %q in:\n%s", block, before, after, text)
	}
}

// [docs/specs/objectives.md] SCENARIO: 1
func TestObjectiveDirectionShowsAfterAuthorsNoteAndLaterDirectionsNeverShow(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(storyObjectives(), []world.Trigger{
		timedTrigger("knock", "arrive", nil, "Someone knocks."),
	}))
	setObjAuthorsNote(t, a, objAuthorsNoteText)
	a.Model.Queue("narration",
		mock.Reply{Text: "You look around."},
		mock.Reply{Text: "Someone knocks at the door."},
	).Queue("quantifier", objReport(), objReport())

	a.Run("look")

	block := objBlockOf(objArrive)
	narrs := reqsOfKind(a, "narration")
	if len(narrs) != 2 {
		t.Fatalf("got %d narration/event calls, want 2", len(narrs))
	}
	for _, call := range narrs {
		user := reqUserPrompt(call)
		assertBetween(t, user, block, "</AuthorsNote>", "<WritingStyle>")
		assertBetween(t, harness.RequestText(call), objArriveMaterial, "<ObjectiveStarted>\nObjective: arrive\n", "<ConversationHistory>")
	}
	if checks := reqsOfKind(a, "objective_check"); len(checks) != 0 {
		t.Fatalf("got %d Objective check calls, want none", len(checks))
	}
	for _, req := range a.Model.Requests() {
		all := harness.RequestText(req)
		if strings.Contains(all, objLeave) || strings.Contains(all, objEnd) || strings.Contains(all, objQuestion) {
			t.Fatalf("call held a later direction or a question:\n%s", all)
		}
		if mock.KindOf(req) == "quantifier" && strings.Contains(all, objArrive) {
			t.Fatalf("quantifier call contained objective direction:\n%s", all)
		}
	}
}

// [docs/specs/objectives.md] SCENARIO: 2
func TestImpersonateShowsNoObjectiveMakesNoCheckAndCountsNoNarration(t *testing.T) {
	t.Parallel()
	objs := storyObjectives()
	objs[0].DoneBy, objs[0].DoneWhen = "", "The traveler has come in."
	a := harness.New(t, objectiveSeed(objs, nil))
	a.Model.Queue("narration",
		mock.Reply{Text: "I sit by the fire."},
		mock.Reply{Text: "You look around."},
	).Queue("quantifier", objReport(), objReport())

	a.Run("/impersonate")

	impCall := reqsOfKind(a, "narration")[0]
	impUser := reqUserPrompt(impCall)
	impAll := harness.RequestText(impCall)
	if strings.Contains(impUser, "<Objective>") || strings.Contains(impUser, objLeadIn) ||
		strings.Contains(impAll, "<ObjectiveStarted>") || strings.Contains(impAll, "<ObjectiveEnded>") ||
		strings.Contains(impAll, objArriveMaterial) {
		t.Fatalf("impersonate prompt held objective block or material:\n%s", impAll)
	}
	if checks := reqsOfKind(a, "objective_check"); len(checks) != 0 {
		t.Fatalf("an Impersonate made %d Objective check calls", len(checks))
	}
	assertObjectives(t, readObjDebug(t, a), "arrive current 0", "leave waiting", "end waiting")

	a.Run("look")
	assertObjectives(t, readObjDebug(t, a), "arrive current 1", "leave waiting", "end waiting")
}

// [docs/specs/objectives.md] SCENARIO: 3
func TestDoneByTriggerWithEventNarrationEndsItsObjectiveInTheEventState(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(storyObjectives(), []world.Trigger{
		timedTrigger("knock_done", "arrive", nil, "A heavy knock rattles the door."),
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You listen to the shutters."},
		mock.Reply{Text: "A heavy knock rattles the door."},
		mock.Reply{Text: "Someone hammers on the door."},
		mock.Reply{Text: "You cross toward the bolt."},
	).Queue("quantifier", objReport(), objReport(), objReport(), objReport())

	a.Run("listen")

	st := readObjDebug(t, a)
	if !slices.Equal(st.FiredTriggers, []string{"knock_done"}) {
		t.Fatalf("fired_triggers = %v, want [knock_done]", st.FiredTriggers)
	}
	assertObjectives(t, st, "arrive done", "leave current 0", "end waiting")
	event := reqUserPrompt(reqsOfKind(a, "narration")[1])
	if !strings.Contains(event, objBlockOf(objArrive)) {
		t.Fatalf("event call lacks the direction of arrive:\n%s", event)
	}

	rows := a.Rows()
	knock := rows[len(rows)-1]
	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(knock.ID)}}); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d: %s", rec.Code, rec.Body.String())
	}
	a.Done()
	rows = a.Rows()
	if last := rows[len(rows)-1]; last.ID != knock.ID || last.ActiveSwipeIndex != 1 {
		t.Fatalf("after the Retry: Message %d, Swipe %d", last.ID, last.ActiveSwipeIndex)
	}
	assertObjectives(t, readObjDebug(t, a), "arrive done", "leave current 0", "end waiting")

	a.Run("cross the room")

	next := reqUserPrompt(reqsOfKind(a, "narration")[3])
	for _, want := range []string{
		"<ObjectiveEnded>\nObjective: arrive\nStatus: done\n</ObjectiveEnded>",
		"<ObjectiveStarted>\nObjective: leave\n",
		objLeaveMaterial,
		objBlockOf(objLeave),
	} {
		if !strings.Contains(next, want) {
			t.Fatalf("next Narration lacks %q:\n%s", want, next)
		}
	}
	if strings.Contains(next, objBlockOf(objArrive)) {
		t.Fatalf("next Narration still holds the direction of arrive:\n%s", next)
	}
}

// [docs/specs/objectives.md] SCENARIO: 4
func TestFailedEventCallForDoneByTriggerLeavesTheObjectiveCurrent(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(storyObjectives(), []world.Trigger{
		timedTrigger("knock_done", "arrive", nil, "A heavy knock rattles the door."),
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You listen to the shutters."},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrParse, Detail: "bad json"}},
		mock.Reply{Text: "You listen again."},
		mock.Reply{Text: "A heavy knock rattles the door."},
	).Queue("quantifier", objReport(), objReport(), objReport())

	a.Run("listen")

	st := readObjDebug(t, a)
	if len(st.FiredTriggers) != 0 {
		t.Fatalf("a failed event call marked its Trigger fired: %v", st.FiredTriggers)
	}
	assertObjectives(t, st, "arrive current 1", "leave waiting", "end waiting")

	a.Run("listen again")

	st = readObjDebug(t, a)
	if !slices.Equal(st.FiredTriggers, []string{"knock_done"}) {
		t.Fatalf("fired_triggers = %v, want [knock_done]", st.FiredTriggers)
	}
	assertObjectives(t, st, "arrive done", "leave current 0", "end waiting")
}

// [docs/specs/objectives.md] SCENARIO: 5
func TestTriggerWithAfterWaitsForThatManyNarrationsOfItsObjective(t *testing.T) {
	t.Parallel()
	two, three := 2, 3
	a := harness.New(t, objectiveSeed([]world.Objective{
		{Key: "branch_a", Direction: objArrive, DoneWhen: "The traveler has come in."},
		{Key: "branch_b", Direction: objLeave},
	}, []world.Trigger{
		timedTrigger("late_a", "branch_a", &two, "A knock sounds."),
		timedTrigger("never_b", "branch_b", &three, "B knocks."),
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You look around."},
		mock.Reply{Text: "You look again."},
		mock.Reply{Text: "A late knock sounds."},
		mock.Reply{Text: "A second knock sounds."},
	).Queue("quantifier", objReport(), objReport(), objReport(), objReport())
	open := mock.Reply{Text: `[{"key": "branch_a", "done": false}]`}
	a.Model.Queue("objective_check", open, open, open, open)

	a.Run("look")
	if st := readObjDebug(t, a); len(st.FiredTriggers) != 0 || len(reqsOfKind(a, "narration")) != 1 {
		t.Fatalf("trigger fired early: fired=%v calls=%d", st.FiredTriggers, len(reqsOfKind(a, "narration")))
	}

	a.Run("look again")
	st := readObjDebug(t, a)
	if !slices.Equal(st.FiredTriggers, []string{"late_a"}) || len(reqsOfKind(a, "narration")) != 3 {
		t.Fatalf("after 2 Narrations: fired=%v calls=%d, want only late_a", st.FiredTriggers, len(reqsOfKind(a, "narration")))
	}
	assertObjectives(t, st, "branch_a current 2", "branch_b current 2")
	last := reqUserPrompt(reqsOfKind(a, "narration")[1])
	if first, second := strings.Index(last, objArrive), strings.Index(last, objLeave); first < 0 || second < first {
		t.Errorf("directions not in World order: %s", last)
	}
	if got := len(reqsOfKind(a, "objective_check")); got != 3 {
		t.Fatalf("Objective check calls = %d, want one after each of the 2 Narrations and one after the event Narration", got)
	}

	if rec := a.Post("/history/delete", url.Values{"message": {fmt.Sprint(a.Last().ID)}}); rec.Code != 200 {
		t.Fatalf("POST /history/delete = %d: %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/retrigger", url.Values{"message": {fmt.Sprint(a.Last().ID)}}); rec.Code != 200 {
		t.Fatalf("POST /retrigger = %d: %s", rec.Code, rec.Body)
	}
	a.Done()
	if got := len(reqsOfKind(a, "objective_check")); got != 4 || a.Last().Text != "A second knock sounds." {
		t.Fatalf("after the Retrigger: Objective check calls = %d, last Message %q", got, a.Last().Text)
	}
}

// [docs/specs/objectives.md] SCENARIO: 6
func TestRetryStartsFromThePriorObjectiveState(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(storyObjectives(), []world.Trigger{{Key: "knock_done", Objective: "arrive"}}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You look around."},
		mock.Reply{Text: "You wait by the door."},
	).Queue("quantifier", objReport(), objReport())

	a.Run("look")
	assertObjectives(t, readObjDebug(t, a), "arrive done", "leave current 0", "end waiting")

	rows := a.Rows()
	last := rows[len(rows)-1]
	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(last.ID)}}); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d: %s", rec.Code, rec.Body.String())
	}
	a.Done()

	narrs := reqsOfKind(a, "narration")
	retry := reqUserPrompt(narrs[len(narrs)-1])
	if len(narrs) != 2 || !strings.Contains(retry, objBlockOf(objArrive)) || strings.Contains(retry, objLeaveMaterial) {
		t.Fatalf("Retry of %d calls must start before the advance:\n%s", len(narrs), retry)
	}
}

// [docs/specs/objectives.md] SCENARIO: 7
func TestScenarioSwipeStartsAtItsObjectivesAndMarksNeededOnesDone(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		roomID := s.Worlds[0].Map.Rooms()[0].ID
		s.Worlds[0].Objectives = storyObjectives()
		s.Worlds[0].Lorebook.Entries = append(s.Worlds[0].Lorebook.Entries, objectiveLorebook()...)
		s.Worlds[0].Scenarios = []world.Scenario{
			{ID: "first", Name: "first", Description: "first", StartingRoomID: roomID, Text: "The first scenario opens."},
			{
				ID: "second", Name: "second", Description: "second", StartingRoomID: roomID,
				Text: "The second scenario opens.", Objectives: []ident.ObjectiveKey{"leave"},
			},
		}
	}))
	assertObjectives(t, readObjDebug(t, a), "arrive current 0", "leave waiting", "end waiting")

	openingID := a.Rows()[0].ID
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/1", openingID), nil); rec.Code != 200 {
		t.Fatalf("POST /message/%d/swipe/1 = %d: %s", openingID, rec.Code, rec.Body.String())
	}
	assertObjectives(t, readObjDebug(t, a), "arrive done", "leave current 0", "end waiting")

	a.Model.Queue("narration", mock.Reply{Text: "You wait."})
	a.Run("wait")
	user := reqUserPrompt(reqsOfKind(a, "narration")[0])
	if !strings.Contains(user, objBlockOf(objLeave)) || !strings.Contains(user, objLeaveMaterial) ||
		strings.Contains(user, objArrive) {
		t.Fatalf("after the Scenario Swipe want the direction and material of leave alone:\n%s", user)
	}
}

// [docs/specs/objectives.md] SCENARIO: 8
func TestWorldWithoutObjectivesShowsNoneAndAddsNoWordsToAnyCall(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(nil, nil))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})

	a.Run("look")

	assertObjectives(t, readObjDebug(t, a))
	if checks := reqsOfKind(a, "objective_check"); len(checks) != 0 {
		t.Fatalf("got %d Objective check calls, want none", len(checks))
	}
	for _, req := range a.Model.Requests() {
		all := harness.RequestText(req)
		for _, word := range []string{"<Objective>", "<ObjectiveStarted>", "<ObjectiveEnded>", objQuestion} {
			if strings.Contains(all, word) {
				t.Fatalf("call holds %s:\n%s", word, all)
			}
		}
	}
}

func unlockDoor() []world.Objective {
	return []world.Objective{{Key: "unlock_door", Direction: objArrive, DoneWhen: objDoorDone}}
}

// [docs/specs/objectives.md] SCENARIO: 9
func TestAnObjectiveCheckYesEndsTheObjectiveWithItsQuoteAndARetryUndoesIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(unlockDoor(), nil))
	a.Model.Queue("narration",
		mock.Reply{Text: "The key turns and the iron door swings open."},
		mock.Reply{Text: "The key sticks."},
	).Queue("objective_check",
		mock.Reply{Text: `[{"key": "unlock_door", "done": true, "quote": "The key turns and the iron door swings open."}]`},
		mock.Reply{Text: `[{"key": "unlock_door", "done": false}]`},
	).Queue("quantifier", objReport(), objReport())

	a.Run("turn the key")

	st := readObjDebug(t, a)
	assertObjectives(t, st, "unlock_door done")
	if got := st.Objectives[0].Quote; got != "The key turns and the iron door swings open." {
		t.Fatalf("quote = %q", got)
	}
	var rows []story.LLMMessage
	for _, row := range a.Calls() {
		if row.Kind == story.CallObjectiveCheck {
			rows = append(rows, row)
		}
	}
	if len(rows) != 1 || rows[0].Error != "" {
		t.Fatalf("objective_check LLM messages = %+v, want one without error", rows)
	}

	msgs := a.Rows()
	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(msgs[len(msgs)-1].ID)}}); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d: %s", rec.Code, rec.Body.String())
	}
	a.Done()

	st = readObjDebug(t, a)
	assertObjectives(t, st, "unlock_door current 1")
	if got := st.Objectives[0].Quote; got != "" {
		t.Fatalf("quote after the Retry = %q, want none", got)
	}
}

// [docs/specs/objectives.md] SCENARIO: 10
func TestImpersonateMakesNoObjectiveCheckAndLeavesTheObjectiveCurrent(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(unlockDoor(), nil))
	a.Model.Queue("narration", mock.Reply{Text: "I try the key."})

	a.Run("/impersonate")

	if checks := reqsOfKind(a, "objective_check"); len(checks) != 0 {
		t.Fatalf("an Impersonate made %d Objective check calls", len(checks))
	}
	assertObjectives(t, readObjDebug(t, a), "unlock_door current 0")
}

// [docs/specs/objectives.md] SCENARIO: 11
func TestTheObjectiveCheckAsksOnlyWhatTheStoryCanReach(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed([]world.Objective{
		{Key: "arrive", Direction: objArrive, DoneBy: "knock_done"},
		{Key: "investigate", Direction: objLeave, DoneWhen: "The room is searched.", Needs: []ident.ObjectiveKey{"arrive"}},
		{Key: "escape", Direction: objEnd, DoneWhen: "The gate is behind them.", Needs: []ident.ObjectiveKey{"investigate"}},
		{Key: "dawn", Direction: "The sun comes.", DoneWhen: "The sun is up.", Needs: []ident.ObjectiveKey{"escape"}},
	}, []world.Trigger{{Key: "knock_done", Objective: "arrive"}}))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You slip through the gate."}).
		Queue("quantifier", objReport(), objReport()).
		Queue("objective_check", mock.Reply{Text: `[{"key": "escape", "done": true}]`})

	a.Run("look")

	if checks := reqsOfKind(a, "objective_check"); len(checks) != 0 {
		t.Fatalf("got %d Objective check calls, want none", len(checks))
	}
	assertObjectives(t, readObjDebug(t, a), "arrive done", "investigate current 0", "escape waiting", "dawn waiting")

	a.Run("reach the gate")

	checks := reqsOfKind(a, "objective_check")
	if len(checks) != 1 {
		t.Fatalf("got %d Objective check calls, want 1", len(checks))
	}
	text := harness.RequestText(checks[0])
	question := text[strings.LastIndex(text, "<ObjectiveCheck>"):]
	for _, want := range []string{`key: "investigate"`, `key: "escape"`} {
		if !strings.Contains(question, want) {
			t.Fatalf("the question lacks %s:\n%s", want, question)
		}
	}
	if strings.Contains(question, `key: "dawn"`) {
		t.Fatalf("the question asks about dawn:\n%s", question)
	}
	assertObjectives(t, readObjDebug(t, a), "arrive done", "investigate skipped", "escape done", "dawn current 0")
}

// [docs/specs/options.md] SCENARIO: 31
func TestOptionsCallHoldsNoObjectiveOrLifecycleBlocks(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(storyObjectives(), []world.Trigger{
		{Key: "knock_done", Objective: "arrive"},
	}))
	setObjAuthorsNote(t, a, objAuthorsNoteText)
	a.Model.Queue("narration", mock.Reply{Text: "You listen at the door."}).
		Queue("quantifier", objReport()).
		Queue("options", mock.Reply{Text: setA})

	a.Run("listen")
	a.Run("/options")

	opts := reqsOfKind(a, "options")
	if len(opts) != 1 {
		t.Fatalf("got %d options calls, want 1", len(opts))
	}
	all := harness.RequestText(opts[0])
	if !strings.Contains(all, objAuthorsNoteText) {
		t.Fatalf("Options call lost Author's Note:\n%s", all)
	}
	for _, forbidden := range []string{"<Objective>", "<ObjectiveStarted>", "<ObjectiveEnded>", objLeadIn, objArrive, objLeave, objArriveMaterial, objLeaveMaterial} {
		if strings.Contains(all, forbidden) {
			t.Fatalf("Options call held %q:\n%s", forbidden, all)
		}
	}
}

func assertRoleDegraded(t *testing.T, a *harness.App, want ...string) {
	t.Helper()
	var degraded []string
	for _, r := range harness.BannerRoles(a.Screen("failure-banner")) {
		if r.Degraded() {
			degraded = append(degraded, r.Name)
		}
	}
	if !slices.Equal(degraded, want) {
		t.Fatalf("degraded roles = %v, want %v", degraded, want)
	}
}

// [docs/specs/objectives.md] SCENARIO: 12
func TestFailedQuantifierKeepsObjectiveCheckAnswer(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(unlockDoor(), nil))
	a.Model.Queue("narration", mock.Reply{Text: "The key turns."}).
		Queue("quantifier", mock.Reply{Text: "no reading"}, mock.Reply{Text: "no reading"}).
		Queue("objective_check", mock.Reply{Text: `[{"key": "unlock_door", "done": true, "quote": "The key turns."}]`})

	a.Run("turn the key")

	st := readObjDebug(t, a)
	assertObjectives(t, st, "unlock_door done")
	if st.Objectives[0].Quote != "The key turns." {
		t.Fatalf("quote = %q", st.Objectives[0].Quote)
	}
	assertRoleDegraded(t, a, "Quantifier")
	if status := a.Status(); !strings.Contains(status, `data-status="idle"`) {
		t.Fatalf("status = %s, want idle without failure line", status)
	}
}

// [docs/specs/objectives.md] SCENARIO: 13
func TestFailedObjectiveCheckRetriesOnceAndNeverFailsJob(t *testing.T) {
	t.Parallel()
	bad := map[string]mock.Reply{
		"unusable answer":    {Text: "The door is open, I think."},
		"cut answer":         {Text: `[{"key": "unlock_door", "done": true}]`, Cut: true},
		"failed HTTP call":   {Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500}},
		"item without a key": {Text: `[{"done": true}]`},
	}
	for name, reply := range bad {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)), objectiveSeed(unlockDoor(), nil))
			a.Model.Queue("narration", mock.Reply{Text: "The door swings open."}).
				Queue("quantifier", harness.QuantifierResult("room2", "")).
				Queue("objective_check", reply, reply)

			a.Run("look")

			if got := len(reqsOfKind(a, "objective_check")); got != 2 {
				t.Fatalf("objective_check calls = %d, want 2", got)
			}
			assertObjectives(t, readObjDebug(t, a), "unlock_door current 1")
			if got := readDebugState(t, a).CurrentRoomID; got != "room2" {
				t.Fatalf("room = %q, want room2", got)
			}
			assertRoleDegraded(t, a, "Objective check")
			if status := a.Status(); !strings.Contains(status, `data-status="idle"`) {
				t.Fatalf("status = %s, want idle without failure line", status)
			}
		})
	}

	t.Run("second try succeeds", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, objectiveSeed(unlockDoor(), nil))
		a.Model.Queue("narration", mock.Reply{Text: "The door swings open."}).
			Queue("quantifier", objReport()).
			Queue("objective_check", mock.Reply{Text: "not json"}, mock.Reply{Text: `[{"key": "unlock_door", "done": true, "quote": "The door swings open."}]`})

		a.Run("look")

		assertObjectives(t, readObjDebug(t, a), "unlock_door done")
		assertRoleDegraded(t, a)
	})
}

// [docs/specs/objectives.md] SCENARIO: 14
func TestOnlyDoneTrueForAskedObjectiveMarksItDone(t *testing.T) {
	t.Parallel()
	twoObjectives := func() []world.Objective {
		return []world.Objective{
			{Key: "free_cassie", Direction: "Free Cassie.", DoneWhen: "Cassie is free."},
			{Key: "find_car", Direction: "Find the car.", DoneWhen: "The car is found."},
		}
	}
	cases := map[string]struct {
		replies []mock.Reply
		want    []string
		quotes  [2]string
	}{
		"string true, number 1, and unasked key": {
			replies: []mock.Reply{{Text: `[{"key": "free_cassie", "done": "true"}, {"key": "find_car", "done": 1}, {"key": "unasked", "done": true}]`}},
			want:    []string{"free_cassie current 1", "find_car current 1"},
		},
		"duplicate done keeps first quote": {
			replies: []mock.Reply{{Text: `[{"key": "free_cassie", "done": true, "quote": "First quote."}, {"key": "free_cassie", "done": true, "quote": "Second quote."}]`}},
			want:    []string{"free_cassie done", "find_car current 1"},
			quotes:  [2]string{"First quote.", ""},
		},
		"blank quote and non-text quote": {
			replies: []mock.Reply{{Text: `[{"key": "free_cassie", "done": true, "quote": "   "}, {"key": "find_car", "done": true, "quote": 7}]`}},
			want:    []string{"free_cassie done", "find_car done"},
		},
		"item without key refuses whole answer": {
			replies: []mock.Reply{{Text: `[{"key": "free_cassie", "done": true}, {"done": true}]`}, {Text: `[{"key": "free_cassie", "done": true}, {"done": true}]`}},
			want:    []string{"free_cassie current 1", "find_car current 1"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t, objectiveSeed(twoObjectives(), nil))
			a.Model.Queue("narration", mock.Reply{Text: "You look around."}).
				Queue("quantifier", objReport()).
				Queue("objective_check", tc.replies...)

			a.Run("look")

			st := readObjDebug(t, a)
			assertObjectives(t, st, tc.want...)
			for i, wantQuote := range tc.quotes {
				if st.Objectives[i].Quote != wantQuote {
					t.Fatalf("%s quote = %q, want %q", st.Objectives[i].Key, st.Objectives[i].Quote, wantQuote)
				}
			}
		})
	}
}

// [docs/specs/objectives.md] SCENARIO: 15
func TestDoneObjectiveSkipsNeededAndPromotesNext(t *testing.T) {
	t.Parallel()
	t.Run("skips needed objectives and promotes next", func(t *testing.T) {
		t.Parallel()
		objs := []world.Objective{
			{Key: "a", Direction: "A.", DoneWhen: "A done."},
			{Key: "b", Direction: "B.", DoneWhen: "B done.", Needs: []ident.ObjectiveKey{"a"}},
			{Key: "c", Direction: "C.", DoneWhen: "C done.", Needs: []ident.ObjectiveKey{"b"}},
			{Key: "d", Direction: "D.", DoneWhen: "D done.", Needs: []ident.ObjectiveKey{"c"}},
		}
		a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].Objectives = objs
			s.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"a", "b"}
		}))
		a.Model.Queue("narration", mock.Reply{Text: "You leap to C."}).
			Queue("quantifier", objReport()).
			Queue("objective_check", mock.Reply{Text: `[{"key": "c", "done": true}]`})

		a.Run("leap")
		assertObjectives(t, readObjDebug(t, a), "a skipped", "b skipped", "c done", "d current 0")
	})

	t.Run("marks both need and dependent done in one step", func(t *testing.T) {
		t.Parallel()
		objs := []world.Objective{
			{Key: "a", Direction: "A.", DoneWhen: "A done."},
			{Key: "b", Direction: "B.", DoneWhen: "B done.", Needs: []ident.ObjectiveKey{"a"}},
		}
		a := harness.New(t, objectiveSeed(objs, nil))
		a.Model.Queue("narration", mock.Reply{Text: "Both happen."}).
			Queue("quantifier", objReport()).
			Queue("objective_check", mock.Reply{Text: `[{"key": "a", "done": true}, {"key": "b", "done": true}]`})

		a.Run("both")
		assertObjectives(t, readObjDebug(t, a), "a done", "b done")
	})
}

// [docs/specs/objectives.md] SCENARIO: 16
func TestDoneByTriggerWithoutEventEndsObjectiveOnMatchingNarration(t *testing.T) {
	t.Parallel()
	t.Run("ends on matching narration", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, objectiveSeed([]world.Objective{
			{Key: "b", Direction: objArrive, DoneBy: "t_b"},
			{Key: "c", Direction: objLeave, Needs: []ident.ObjectiveKey{"b"}},
		}, []world.Trigger{{Key: "t_b", Objective: "b"}}))
		a.Model.Queue("narration", mock.Reply{Text: "Done."}).Queue("quantifier", objReport())

		a.Run("act")
		assertObjectives(t, readObjDebug(t, a), "b done", "c current 0")
	})

	t.Run("already matching trigger of new objective waits for next narration", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)), objectiveSeed([]world.Objective{
			{Key: "a", Direction: objArrive, DoneBy: "t_a"},
			{Key: "b", Direction: objLeave, DoneBy: "t_b", Needs: []ident.ObjectiveKey{"a"}},
		}, []world.Trigger{
			{Key: "t_a", Objective: "a"},
			{Key: "t_b", Objective: "b", RoomID: "room_1"},
		}))
		a.Model.Queue("narration", mock.Reply{Text: "One."}, mock.Reply{Text: "Two."}).
			Queue("quantifier", objReport(), objReport())

		a.Run("one")
		assertObjectives(t, readObjDebug(t, a), "a done", "b current 0")

		a.Run("two")
		assertObjectives(t, readObjDebug(t, a), "a done", "b done")
	})
}

// [docs/specs/objectives.md] SCENARIO: 17
func TestObjectiveMaterialShowsInsideObjectiveStartedAndNotLoadedLore(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Characters = append(s.Worlds[0].Characters, world.Character{
			ID: "sera", WorldKey: s.Worlds[0].Key, CardSheet: world.CardSheet{Name: "Sera", Description: "Bridge watcher."},
		})
		s.Worlds[0].Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{{CharacterID: "sera", Mode: world.LoadKeyed, Keys: []string{"Sera"}}},
			Entries: []world.LoreEntry{
				{Key: "vault", Name: "Vault", Text: "Vault text.", Mode: world.LoadKeyed, Keys: []string{"vault"}},
				{Key: "bridge_bar", Name: "Bridge Bar", Text: "Bridge Bar material.", Mode: world.LoadKeyed, Keys: []string{"bridge"}},
			},
		}
		s.Worlds[0].Objectives = []world.Objective{
			{Key: "chase", Direction: "Chase.", DoneBy: "t_chase"},
			{
				Key: "bridge", Direction: "Sera waits where the vault hums under the bridge.",
				DoneBy: "t_bridge", Needs: []ident.ObjectiveKey{"chase"}, Material: []ident.LoreKey{"bridge_bar"},
			},
		}
		s.Worlds[0].Triggers = []world.Trigger{
			{Key: "t_chase", Objective: "chase"},
			{Key: "t_bridge", Objective: "bridge"},
		}
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "Chase ended."},
		mock.Reply{Text: "At the bridge."},
		mock.Reply{Text: "Past the bridge."},
	).Queue("quantifier", objReport(), objReport(), objReport())

	a.Run("start")
	a.Run("look")

	second := reqUserPrompt(reqsOfKind(a, "narration")[1])
	_, bridgeStart, ok := strings.Cut(second, "<ObjectiveStarted>\nObjective: bridge\n")
	if !ok {
		t.Fatalf("missing <ObjectiveStarted> for bridge:\n%s", second)
	}
	bridgeBlock, _, ok := strings.Cut(bridgeStart, "</ObjectiveStarted>")
	if !ok || !strings.Contains(bridgeBlock, "Bridge Bar material.") {
		t.Fatalf("bridge block missing material:\n%s", bridgeStart)
	}
	loadedLore, _, ok := strings.Cut(second, "</LoadedLore>")
	if !ok {
		t.Fatalf("missing </LoadedLore>:\n%s", second)
	}
	if strings.Contains(loadedLore, "Bridge Bar material.") {
		t.Fatalf("material leaked into LoadedLore:\n%s", loadedLore)
	}
	if !strings.Contains(loadedLore, "Sera") || !strings.Contains(loadedLore, "Vault text.") {
		t.Fatalf("direction-named character or lore missing:\n%s", loadedLore)
	}

	a.Run("after")
	third := reqUserPrompt(reqsOfKind(a, "narration")[2])
	assertBetween(t, third, "Bridge Bar material.", "<ObjectiveStarted>\nObjective: bridge\n", "<ObjectiveEnded>\nObjective: bridge\n")
}

// [docs/specs/objectives.md] SCENARIO: 18
func TestHistoryCutReshowsMaterialOfCurrentObjectiveAlone(t *testing.T) {
	t.Parallel()
	a := harness.New(t,
		harness.WithConnection(func(c *settings.Connection) {
			c.MaxContextTokens = 4096
			c.MaxHistoryTokens = 450
		}),
		harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].Lorebook.Entries = append(s.Worlds[0].Lorebook.Entries, world.LoreEntry{
				Key: "mat_lore", Name: "Silver Key", Text: "The silver key unlocks the vault.", Mode: world.LoadKeyed,
			})
			s.Worlds[0].Objectives = []world.Objective{
				{Key: "first", Direction: "First.", DoneBy: "t_first"},
				{Key: "active_mat", Direction: "Hold the key.", Needs: []ident.ObjectiveKey{"first"}, Material: []ident.LoreKey{"mat_lore"}},
				{Key: "active_plain", Direction: "Watch the door.", Needs: []ident.ObjectiveKey{"first"}},
			}
			s.Worlds[0].Triggers = []world.Trigger{{Key: "t_first", Objective: "first"}}
		}),
	)
	a.Model.Queue("narration", mock.Reply{Text: "First Message."}, mock.Reply{Text: "Second Message."}).
		Queue("quantifier", objReport(), objReport()).
		Queue("memory", sceneReply("Earlier events."))

	a.Run("step one")
	padStory(a, len(a.Rows()), 25)
	a.Run("step two")

	prompt := reqUserPrompt(reqsOfKind(a, "narration")[1])
	assertBetween(t, prompt, "The silver key unlocks the vault.", "<ObjectiveStarted>\nObjective: active_mat\nStill active from earlier in the story", "</ObjectiveStarted>")
	for _, unexpected := range []string{"Objective: active_plain", "Objective: first"} {
		if strings.Contains(prompt, unexpected) {
			t.Fatalf("prompt unexpectedly carried %s:\n%s", unexpected, prompt)
		}
	}
}
