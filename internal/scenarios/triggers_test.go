package scenarios_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func triggerSeedWorld() (world.World, []world.Character, []world.Persona) {
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key:               "keep",
			Name:              "Alpha Keep",
			Description:       "A stone keep.",
			NarratorMode:      world.ModeNovel,
			Perspective:       world.PerspectiveThird,
			Tense:             world.TensePast,
			DefaultScenarioID: "intro",
			Scenarios: []world.Scenario{{
				ID:             "intro",
				Name:           "Intro",
				StartingRoomID: "gate",
				Text:           "You stand at the gate.",
				Characters:     []ident.CharacterID{"aria"},
			}},
			Map: world.Map{
				ID:   "overworld",
				Name: "Overworld",
				Regions: []world.Region{
					{
						ID:   "outer",
						Name: "Outer Ward",
						Rooms: []world.Room{
							{ID: "gate", Name: "Keep Gate", Description: "Iron gate."},
						},
					},
					{
						ID:   "inner",
						Name: "Inner Keep",
						Rooms: []world.Room{
							{ID: "hall", Name: "Great Hall", Description: "Stone hall."},
						},
					},
				},
			},
		},
		Objectives: []world.Objective{
			{Key: "arrive", Direction: "Enter the keep."},
		},
	}
	chars := []world.Character{
		{WorldKey: "keep", ID: "aria", CardSheet: world.CardSheet{Name: "Aria"}},
		{WorldKey: "keep", ID: "bram", CardSheet: world.CardSheet{Name: "Bram"}},
	}
	personas := []world.Persona{
		{Key: "knight", WorldKey: "keep", CardSheet: world.CardSheet{Name: "Knight"}},
	}
	return w, chars, personas
}

func appWithTriggerWorld(t *testing.T, triggers []world.Trigger, withGame bool, extra ...harness.Option) *harness.App {
	t.Helper()
	w, chars, personas := triggerSeedWorld()
	w.Triggers = triggers
	opts := []harness.Option{
		harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds = []world.World{w}
			s.Characters = chars
			s.Personas = personas
		}),
	}
	opts = append(opts, extra...)
	if withGame {
		opts = append(opts, harness.WithGame("keep", "knight"))
	} else {
		opts = append(opts, harness.NoGame())
	}
	return harness.New(t, opts...)
}

// saveEvent posts one field of the page of an Event or a Nudge, as the page does.
func saveEvent(t *testing.T, a *harness.App, key, field string, values ...string) {
	t.Helper()
	rec := a.Post("/worlds/keep/events/"+key, url.Values{field: values})
	if rec.Code != http.StatusOK {
		t.Fatalf("save %s=%v on %s = %d %s", field, values, key, rec.Code, rec.Body)
	}
}

// [docs/specs/triggers.md] SCENARIO: 2
func TestAddEditAndDeleteEventUpdatesWorldAndPage(t *testing.T) {
	t.Parallel()
	other := world.Trigger{
		Key:       "other_trigger",
		Narration: &world.TriggerNarration{Name: "Other", Direction: "Other direction."},
	}
	a := appWithTriggerWorld(t, []world.Trigger{other}, false)

	addRec := a.Post("/worlds/keep/events", url.Values{"name": {"Hall Welcome"}, "text": {"Bram greets you."}})
	if addRec.Code != http.StatusOK || addRec.Body.Len() != 0 {
		t.Fatalf("POST add Event = %d %q, want empty 200", addRec.Code, addRec.Body)
	}
	key := string(storedWorld(t, a, "keep").Triggers[1].Key)
	if list := a.Get(editURI("keep")).Body.String(); !strings.Contains(list, "Hall Welcome") {
		t.Fatalf("list lacks Hall Welcome: %s", list)
	}

	saveEvent(t, a, key, "character", "bram")
	saveEvent(t, a, key, "place", "hall")
	saveEvent(t, a, key, "repeat", "false", "true")
	contains(t, a.Get(editURI("keep", "trigger/"+key)).Body.String(),
		"Hall Welcome", `<option value="hall" selected>Great Hall</option>`, `<option value="bram" selected>Bram</option>`,
		`<option value="met" selected>has met before</option>`, `name="repeat" value="true" checked`, "Bram greets you.", "Key: "+key)

	saveEvent(t, a, key, "name", "Updated Welcome")
	saveEvent(t, a, key, "text", "Aria nods from the gate.")
	saveEvent(t, a, key, "repeat", "false")
	w := storedWorld(t, a, "keep")
	if len(w.Triggers) != 2 || w.Triggers[0].Key != "other_trigger" || string(w.Triggers[1].Key) != key {
		t.Fatalf("key or order changed: %+v", w.Triggers)
	}
	contains(t, a.Get(editURI("keep", "trigger/"+key)).Body.String(),
		"Updated Welcome", "Aria nods from the gate.", "It happens once.", "Key: "+key)

	delRec := a.Post("/worlds/keep/events/"+key+"/delete", nil)
	if delRec.Code != http.StatusOK || !strings.Contains(delRec.Body.String(), "Updated Welcome” is deleted.") {
		t.Fatalf("POST delete = %d %q, want 200 with the note", delRec.Code, delRec.Body)
	}
	if after := a.Get(editURI("keep")).Body.String(); strings.Contains(after, "Updated Welcome") || strings.Contains(after, key) {
		t.Fatalf("deleted Event still listed: %s", after)
	}
}

// [docs/specs/triggers.md] SCENARIO: 3
func TestMoveTriggerReordersWorldListAndUpdatesPreview(t *testing.T) {
	t.Parallel()
	first := world.Trigger{
		Key:         "first_trigger",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "First Trigger", Direction: "First dir."},
	}
	second := world.Trigger{
		Key:         "second_trigger",
		CharacterID: "bram",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Second Trigger", Direction: "Second dir."},
	}
	a := appWithTriggerWorld(t, []world.Trigger{first, second}, false)

	initial := a.Get(editURI("keep")).Body.String()
	firstIdx := strings.Index(initial, `id="world-part-trigger-first_trigger"`)
	secondIdx := strings.Index(initial, `id="world-part-trigger-second_trigger"`)
	if firstIdx < 0 || secondIdx < 0 || firstIdx >= secondIdx {
		t.Fatalf("expected first_trigger before second_trigger in %s", initial)
	}
	assertMoveOff(t, a, "first_trigger", "up")
	assertMoveOff(t, a, "second_trigger", "down")

	upRec := a.Post("/worlds/keep/events/second_trigger/move", url.Values{"direction": {"up"}})
	if upRec.Code != http.StatusOK || upRec.Body.Len() != 0 {
		t.Fatalf("move up = %d %q", upRec.Code, upRec.Body)
	}
	afterUp := a.Get(editURI("keep")).Body.String()
	if strings.Index(afterUp, `id="world-part-trigger-second_trigger"`) >= strings.Index(afterUp, `id="world-part-trigger-first_trigger"`) {
		t.Fatalf("expected second_trigger before first_trigger after move up: %s", afterUp)
	}

	downRec := a.Post("/worlds/keep/events/second_trigger/move", url.Values{"direction": {"down"}})
	if downRec.Code != http.StatusOK || downRec.Body.Len() != 0 {
		t.Fatalf("move down = %d %q", downRec.Code, downRec.Body)
	}
	afterDown := a.Get(editURI("keep")).Body.String()
	if strings.Index(afterDown, `id="world-part-trigger-first_trigger"`) >= strings.Index(afterDown, `id="world-part-trigger-second_trigger"`) {
		t.Fatalf("expected first_trigger before second_trigger after move down: %s", afterDown)
	}
}

// [docs/specs/triggers.md] SCENARIO: 4
func TestEventValidationRefusesBadFieldsAndWritesNothing(t *testing.T) {
	t.Parallel()
	a := appWithTriggerWorld(t, []world.Trigger{{
		Key:       "existing_trigger",
		Narration: &world.TriggerNarration{Name: "Existing Trigger", Direction: "Existing direction."},
	}}, false)
	before := storedWorld(t, a, "keep").Triggers

	for _, tc := range []struct {
		uri  string
		form url.Values
		want string
	}{
		{"/worlds/keep/events", url.Values{"name": {"   "}, "text": {"Text."}}, "Event name cannot be empty"},
		{"/worlds/keep/events", url.Values{"name": {"Name"}, "text": {"   "}}, "Event text cannot be empty"},
		{"/worlds/keep/nudges", url.Values{"name": {"Name"}, "text": {""}}, "Nudge text cannot be empty"},
		{"/worlds/keep/events/existing_trigger", url.Values{"name": {"   "}}, "Event name cannot be empty"},
		{"/worlds/keep/events/existing_trigger", url.Values{"text": {"   "}}, "Event text cannot be empty"},
		{"/worlds/keep/events/existing_trigger", url.Values{"after": {"soon"}}, "whole number"},
		{"/worlds/keep/events/existing_trigger", url.Values{"after": {"-1"}}, "whole number"},
		{"/worlds/keep/events/existing_trigger", url.Values{"every": {"2"}}, "Only a Nudge"},
		{"/worlds/keep/events/existing_trigger", url.Values{"place": {"cellar"}}, "no Room or Region"},
		{"/worlds/keep/events/existing_trigger", url.Values{"character": {"nobody"}}, "nobody"},
	} {
		rec := a.Post(tc.uri, tc.form)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("POST %s %v: code=%d body=%s (want 400 containing %q)", tc.uri, tc.form, rec.Code, rec.Body, tc.want)
		}
	}

	if after := storedWorld(t, a, "keep").Triggers; !reflect.DeepEqual(before, after) {
		t.Fatalf("refused submissions changed the Triggers: %+v", after)
	}
}

// [docs/specs/triggers.md] SCENARIO: 5
func TestMissingTriggerAnswers404AndInvalidMoveAnswers400(t *testing.T) {
	t.Parallel()
	t1 := world.Trigger{
		Key:         "first_trigger",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "First", Direction: "First."},
	}
	t2 := world.Trigger{
		Key:         "second_trigger",
		CharacterID: "bram",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Second", Direction: "Second."},
	}
	a := appWithTriggerWorld(t, []world.Trigger{t1, t2}, false)

	validEdit := url.Values{"name": {"Name"}}
	for _, tc := range []struct {
		uri  string
		form url.Values
	}{
		{"/worlds/keep/events/missing_trigger", validEdit},
		{"/worlds/keep/events/missing_trigger/delete", nil},
		{"/worlds/keep/events/missing_trigger/move", url.Values{"direction": {"up"}}},
		{"/worlds/missing_world/events/first_trigger", validEdit},
		{"/worlds/missing_world/events/first_trigger/delete", nil},
		{"/worlds/missing_world/events/first_trigger/move", url.Values{"direction": {"up"}}},
	} {
		rec := a.Post(tc.uri, tc.form)
		if rec.Code != http.StatusNotFound {
			t.Errorf("POST %s = %d, want 404: %s", tc.uri, rec.Code, rec.Body)
		}
	}

	for _, tc := range []struct {
		uri string
		dir string
	}{
		{"/worlds/keep/events/first_trigger/move", "up"},
		{"/worlds/keep/events/second_trigger/move", "down"},
		{"/worlds/keep/events/first_trigger/move", "sideways"},
	} {
		rec := a.Post(tc.uri, url.Values{"direction": {tc.dir}})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("POST %s (%s) = %d, want 400: %s", tc.uri, tc.dir, rec.Code, rec.Body)
		}
	}

	w := storedWorld(t, a, "keep")
	if len(w.Triggers) != 2 || w.Triggers[0].Key != "first_trigger" || w.Triggers[1].Key != "second_trigger" {
		t.Fatalf("trigger order changed after invalid moves: %+v", w.Triggers)
	}
}

// [docs/specs/triggers.md] SCENARIO: 6
func TestTriggerWithMissingCharacterOrRoomIsKeptAndFlagged(t *testing.T) {
	t.Parallel()
	broken := world.Trigger{
		Key:         "broken_ref",
		CharacterID: "ghost_char",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Broken Ref", Direction: "Old direction."},
		RoomID:      "lost_room",
	}
	a := appWithTriggerWorld(t, []world.Trigger{broken}, false)

	contains(t, a.Get(editURI("keep", "trigger/broken_ref")).Body.String(),
		`world-flag-banner`, "Kept, but never fires:",
		`<option value="ghost_char" selected>ghost_char`, `<option value="lost_room" selected>lost_room`)

	saveEvent(t, a, "broken_ref", "text", "Updated broken direction.")
	contains(t, a.Get(editURI("keep", "trigger/broken_ref")).Body.String(),
		"Kept, but never fires:",
		"<code>ghost_char</code> is not in this World",
		"<code>lost_room</code> is not on this World’s map",
		"Updated broken direction.")
}

// [docs/specs/triggers.md] SCENARIO: 7
func TestEditedOneTimeTriggerAlreadyFiredDoesNotFireAgainInSameGame(t *testing.T) {
	t.Parallel()
	oneShot := world.Trigger{
		Key:         "first_meeting",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Old Header", Direction: "Old direction."},
		Repeat:      false,
	}
	a := appWithTriggerWorld(t, []world.Trigger{oneShot}, true)

	a.Model.Queue("narration",
		mock.Reply{Text: "You enter."},
		mock.Reply{Text: "Old event narration."},
		mock.Reply{Text: "Second action narration."},
		mock.Reply{Text: "Second game main."},
		mock.Reply{Text: "New event narration."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "aria"),
		harness.QuantifierResult("", "", "aria"),
		harness.QuantifierResult("", "", "aria"),
		harness.QuantifierResult("", "", "aria"),
		harness.QuantifierResult("", "", "aria"),
	)

	a.Run("look around")
	if headers := eventHeadersOf(a.Rows()); len(headers) != 1 || headers[0] != "Old Header" {
		t.Fatalf("first action event headers = %v, want [Old Header]", headers)
	}

	saveEvent(t, a, "first_meeting", "name", "New Header")
	saveEvent(t, a, "first_meeting", "text", "New direction.")
	saveEvent(t, a, "first_meeting", "meets", "met")

	a.Run("look again")
	if headers := eventHeadersOf(a.Rows()); len(headers) != 1 || headers[0] != "Old Header" {
		t.Fatalf("same game after edit fired again: headers = %v", headers)
	}

	secondGame, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "keep", PersonaKey: "knight"})
	if err != nil {
		t.Fatalf("create second game: %v", err)
	}
	a.Game = secondGame
	a.Run("enter in second game")
	rows := a.Rows()
	if headers := eventHeadersOf(rows); len(headers) != 1 || headers[0] != "New Header" {
		t.Fatalf("second game event headers = %v, want [New Header]", headers)
	}
	last := rows[len(rows)-1]
	if last.Kind != story.MessageEventNarration || last.EventHeader != "New Header" {
		t.Fatalf("second game last row = %+v, want event narration New Header", last)
	}
	calls := a.Calls()
	foundDirection := false
	for _, c := range calls {
		if c.GameID != nil && *c.GameID == secondGame && strings.Contains(string(c.RawRequest), "New direction.") {
			foundDirection = true
			break
		}
	}
	if !foundDirection {
		t.Fatalf("second game event prompt did not include edited direction")
	}
}

// [docs/specs/triggers.md] SCENARIO: 8
func TestMovingTriggerChangesWhichMatchingTriggerFiresInRunningGame(t *testing.T) {
	t.Parallel()
	t1 := world.Trigger{
		Key:         "first_match",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 0},
		Narration:   &world.TriggerNarration{Name: "First Match", Direction: "First event direction."},
		Repeat:      true,
	}
	t2 := world.Trigger{
		Key:         "second_match",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 0},
		Narration:   &world.TriggerNarration{Name: "Second Match", Direction: "Second event direction."},
		Repeat:      true,
	}
	a := appWithTriggerWorld(t, []world.Trigger{t1, t2}, true)

	a.Model.Queue("narration",
		mock.Reply{Text: "Main 1."},
		mock.Reply{Text: "Event 1."},
		mock.Reply{Text: "Main 2."},
		mock.Reply{Text: "Event 2."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "aria"),
		harness.QuantifierResult("", "", "aria"),
		harness.QuantifierResult("", "", "aria"),
		harness.QuantifierResult("", "", "aria"),
	)

	a.Run("first step")
	if headers := eventHeadersOf(a.Rows()); len(headers) != 1 || headers[0] != "First Match" {
		t.Fatalf("first action event headers = %v, want [First Match]", headers)
	}

	moveRec := a.Post("/worlds/keep/events/second_match/move", url.Values{"direction": {"up"}})
	if moveRec.Code != http.StatusOK || moveRec.Body.Len() != 0 {
		t.Fatalf("POST move trigger = %d %q", moveRec.Code, moveRec.Body)
	}

	a.Run("second step")
	if headers := eventHeadersOf(a.Rows()); len(headers) != 2 || headers[1] != "Second Match" {
		t.Fatalf("second action event headers = %v, want [First Match, Second Match]", headers)
	}
}

// [docs/specs/triggers.md] SCENARIO: 9
func TestEditingEventKeepsEveryOtherStoredValue(t *testing.T) {
	t.Parallel()
	after := 2
	tr := world.Trigger{
		Key:         "arrive_notice",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 3},
		Narration:   &world.TriggerNarration{Name: "Arrive Notice", Direction: "Initial direction."},
		RegionID:    "outer",
		Loads:       world.TriggerLoads{Characters: []ident.CharacterID{"bram"}},
		Objective:   "arrive",
		After:       &after,
	}
	a := appWithTriggerWorld(t, []world.Trigger{tr}, false)

	want := storedWorld(t, a, "keep").Triggers[0]
	saveEvent(t, a, "arrive_notice", "name", "Updated Arrive")
	saveEvent(t, a, "arrive_notice", "text", "Updated direction.")
	want.Narration = &world.TriggerNarration{Name: "Updated Arrive", Direction: "Updated direction."}
	if got := storedWorld(t, a, "keep").Triggers[0]; !reflect.DeepEqual(got, want) {
		t.Fatalf("stored = %+v, want %+v", got, want)
	}

	saveEvent(t, a, "arrive_notice", "place", "hall")
	want.RoomID, want.RegionID = "hall", ""
	if got := storedWorld(t, a, "keep").Triggers[0]; !reflect.DeepEqual(got, want) {
		t.Fatalf("stored after the place = %+v, want %+v", got, want)
	}
}

// [docs/specs/triggers.md] SCENARIO: 19
func TestMoveTriggerSortsOnlyAmongTheTriggersOfItsObjective(t *testing.T) {
	t.Parallel()
	trigger := func(key, objective string) world.Trigger {
		return world.Trigger{
			Key: ident.TriggerKey(key), Objective: ident.ObjectiveKey(objective),
			Narration: &world.TriggerNarration{Name: key, Direction: "Something happens."},
		}
	}
	nudge := func(key string) world.Trigger {
		return world.Trigger{Key: ident.TriggerKey(key), Objective: "arrive", Nudge: "Something may happen."}
	}
	a := appWithTriggerWorld(t, []world.Trigger{
		trigger("arrive_first", "arrive"), trigger("free_first", ""), nudge("arrive_note"),
		trigger("arrive_second", "arrive"), trigger("free_second", ""), nudge("arrive_hint"),
	}, false)
	order := func() (keys []ident.TriggerKey) {
		for _, tr := range storedWorld(t, a, "keep").Triggers {
			keys = append(keys, tr.Key)
		}
		return keys
	}

	for key, disabled := range map[string]string{
		"arrive_first": "up", "free_first": "up", "arrive_note": "up", "arrive_second": "down", "free_second": "down", "arrive_hint": "down",
	} {
		assertMoveOff(t, a, key, disabled)
	}

	rec := a.Post("/worlds/keep/events/arrive_second/move", url.Values{"direction": {"up"}})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("move = %d %q, want empty 200", rec.Code, rec.Body)
	}
	want := []ident.TriggerKey{"arrive_second", "free_first", "arrive_note", "arrive_first", "free_second", "arrive_hint"}
	if got := order(); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	rec = a.Post("/worlds/keep/events/arrive_hint/move", url.Values{"direction": {"up"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("move of a Nudge = %d %q", rec.Code, rec.Body)
	}
	want = []ident.TriggerKey{"arrive_second", "free_first", "arrive_hint", "arrive_first", "free_second", "arrive_note"}
	if got := order(); !slices.Equal(got, want) {
		t.Fatalf("order after the Nudge moved = %v, want %v", got, want)
	}
	rec = a.Post("/worlds/keep/events/free_first/move", url.Values{"direction": {"up"}})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("move past the end = %d %q, want 400", rec.Code, rec.Body)
	}
	if got := order(); !slices.Equal(got, want) {
		t.Fatalf("order after the refusal = %v, want %v", got, want)
	}
}

// [docs/specs/triggers.md] SCENARIO: 20
func TestAfterCountWithoutAnObjectiveCountsTheNarrationsOfTheGame(t *testing.T) {
	t.Parallel()
	a := appWithTriggerWorld(t, []world.Trigger{{
		Key: "later", After: new(3), Narration: &world.TriggerNarration{Name: "Later", Direction: "The bell rings."},
	}}, true, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Objectives = nil
		for i := range s.Worlds[0].Scenarios {
			s.Worlds[0].Scenarios[i].Objectives = nil
		}
	}))

	a.Run("wait")
	a.Run("wait more")
	if headers := eventHeadersOf(a.Rows()); len(headers) != 0 {
		t.Fatalf("event headers before the third Narration = %v", headers)
	}
	a.Run("wait again")
	if headers := eventHeadersOf(a.Rows()); !slices.Equal(headers, []string{"Later"}) {
		t.Fatalf("event headers = %v, want Later", headers)
	}
}

// assertMoveOff checks that the page of the Trigger of key does not offer a move in direction.
func assertMoveOff(t *testing.T, a *harness.App, key, direction string) {
	t.Helper()
	page := a.Get(editURI("keep", "trigger/"+key)).Body.String()
	_, button, found := strings.Cut(page, `id="event-`+direction+`-keep-`+key+`"`)
	button, _, _ = strings.Cut(button, "</button>")
	if !found || !strings.Contains(button, " disabled>") {
		t.Errorf("Move %s on %s is not disabled: %s", direction, key, button)
	}
}
