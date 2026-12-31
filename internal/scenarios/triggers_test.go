package scenarios_test

import (
	"context"
	"net/http"
	"net/url"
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

func triggerFormValues(key, name, charID, op, threshold, roomID string, repeat bool, direction string) url.Values {
	v := url.Values{
		"key":              {key},
		"name":             {name},
		"character_id":     {charID},
		"operator":         {op},
		"threshold":        {threshold},
		"room_id":          {roomID},
		"narration_prompt": {direction},
	}
	if repeat {
		v.Set("repeat", "true")
	}
	return v
}

// [docs/specs/triggers.md] SCENARIO: 1
func TestTriggerFormsRenderWorldCharactersRoomsAndValues(t *testing.T) {
	t.Parallel()
	stored := world.Trigger{
		Key:         "hall_welcome",
		CharacterID: "bram",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 2},
		Narration:   &world.TriggerNarration{Name: "Hall Welcome", Direction: "Bram steps forward."},
		Repeat:      true,
		RoomID:      "hall",
	}
	a := appWithTriggerWorld(t, []world.Trigger{stored}, false)

	newRec := a.Get("/fragment/worlds/keep/triggers/new")
	if newRec.Code != http.StatusOK {
		t.Fatalf("GET new trigger = %d: %s", newRec.Code, newRec.Body)
	}
	newBody := newRec.Body.String()
	for _, want := range []string{
		`hx-post="/worlds/keep/triggers"`,
		`name="name"`, `data-autokey-src`,
		`name="key"`, `data-autokey`,
		`name="character_id"`, `<option value="aria" selected>Aria</option>`, `<option value="bram">Bram</option>`,
		`name="operator"`, `<option value="Eq" selected>exactly</option>`, `<option value="Lt">fewer than</option>`, `<option value="Gte">at least</option>`,
		`name="threshold"`,
		`name="room_id"`, `<option value="" selected>Any Room</option>`,
		`<optgroup label="Outer Ward">`, `<option value="gate">Keep Gate</option>`,
		`<optgroup label="Inner Keep">`, `<option value="hall">Great Hall</option>`,
		`name="repeat"`,
		`name="narration_prompt"`,
		`data-error-slot="trigger-form"`,
	} {
		if !strings.Contains(newBody, want) {
			t.Errorf("new trigger form missing %q\nbody: %s", want, newBody)
		}
	}

	editRec := a.Get("/fragment/worlds/keep/triggers/hall_welcome/edit")
	if editRec.Code != http.StatusOK {
		t.Fatalf("GET edit trigger = %d: %s", editRec.Code, editRec.Body)
	}
	editBody := editRec.Body.String()
	for _, want := range []string{
		`hx-post="/worlds/keep/triggers/hall_welcome"`,
		`name="key" value="hall_welcome" readonly`,
		`name="name" value="Hall Welcome"`,
		`<option value="bram" selected>Bram</option>`,
		`<option value="Gte" selected>at least</option>`,
		`name="threshold" min="0" step="1" value="2"`,
		`<option value="hall" selected>Great Hall</option>`,
		`name="repeat" value="true" checked`,
		`Bram steps forward.</textarea>`,
	} {
		if !strings.Contains(editBody, want) {
			t.Errorf("edit trigger form missing %q\nbody: %s", want, editBody)
		}
	}

	for _, missingURI := range []string{
		"/fragment/worlds/missing_world/triggers/new",
		"/fragment/worlds/missing_world/triggers/hall_welcome/edit",
		"/fragment/worlds/keep/triggers/missing_trigger/edit",
	} {
		rec := a.Get(missingURI)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404: %s", missingURI, rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "<form") {
			t.Errorf("GET %s rendered form on 404: %s", missingURI, rec.Body)
		}
	}
}

// [docs/specs/triggers.md] SCENARIO: 2
func TestCreateEditAndDeleteTriggerUpdatesWorldAndPreview(t *testing.T) {
	t.Parallel()
	other := world.Trigger{
		Key:         "other_trigger",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Other", Direction: "Other direction."},
	}
	a := appWithTriggerWorld(t, []world.Trigger{other}, false)

	createRec := a.Post("/worlds/keep/triggers", triggerFormValues(
		"hall_welcome", "Hall Welcome", "bram", "Gte", "1", "hall", true, "Bram greets you.",
	))
	if createRec.Code != http.StatusOK || createRec.Body.Len() != 0 {
		t.Fatalf("POST create trigger = %d %q, want empty 200", createRec.Code, createRec.Body)
	}

	listScreen := a.Get("/screen?parts=worlds&worlds_selection=world:keep:triggers")
	if listScreen.Code != http.StatusOK || !strings.Contains(listScreen.Body.String(), "Hall Welcome") {
		t.Fatalf("triggers list missing Hall Welcome: %d %s", listScreen.Code, listScreen.Body)
	}

	itemScreen := a.Get("/screen?parts=worlds&worlds_selection=world:keep:trigger:hall_welcome")
	itemBody := itemScreen.Body.String()
	for _, want := range []string{"Hall Welcome", "Great Hall", "Bram", "at least 1 time", "every time", "Bram greets you.", "<code>hall_welcome</code>"} {
		if !strings.Contains(itemBody, want) {
			t.Errorf("trigger preview missing %q: %s", want, itemBody)
		}
	}

	if rec := a.Post("/worlds/keep/triggers", triggerFormValues("last_trigger", "Last", "bram", "Gte", "1", "hall", true, "Bram waves.")); rec.Code != http.StatusOK {
		t.Fatalf("POST create trigger = %d %q", rec.Code, rec.Body)
	}
	editForm := triggerFormValues(
		"ignored_new_key", "Updated Welcome", "aria", "Eq", "2", "gate", false, "Aria nods from the gate.",
	)
	editRec := a.Post("/worlds/keep/triggers/hall_welcome", editForm)
	if editRec.Code != http.StatusOK || editRec.Body.Len() != 0 {
		t.Fatalf("POST update trigger = %d %q, want empty 200", editRec.Code, editRec.Body)
	}

	w := storedWorld(t, a, "keep")
	if len(w.Triggers) != 3 || w.Triggers[0].Key != "other_trigger" || w.Triggers[1].Key != "hall_welcome" || w.Triggers[2].Key != "last_trigger" {
		t.Fatalf("trigger key or order changed unexpectedly: %+v", w.Triggers)
	}

	updatedScreen := a.Get("/screen?parts=worlds&worlds_selection=world:keep:trigger:hall_welcome").Body.String()
	for _, want := range []string{"in <b>Keep Gate</b> and has met <b>Aria</b> 2 times → <b>Updated Welcome</b>, once", "Aria nods from the gate.", "<code>hall_welcome</code>"} {
		if !strings.Contains(updatedScreen, want) {
			t.Errorf("updated trigger preview missing %q: %s", want, updatedScreen)
		}
	}

	delRec := a.Post("/worlds/keep/triggers/hall_welcome/delete", nil)
	if delRec.Code != http.StatusOK || delRec.Body.Len() != 0 {
		t.Fatalf("POST delete trigger = %d %q, want empty 200", delRec.Code, delRec.Body)
	}
	afterDel := a.Get("/screen?parts=worlds&worlds_selection=world:keep:triggers").Body.String()
	if strings.Contains(afterDel, "Updated Welcome") || strings.Contains(afterDel, "hall_welcome") {
		t.Fatalf("deleted trigger still visible: %s", afterDel)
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

	initial := a.Get("/screen?parts=worlds&worlds_selection=world:keep:triggers").Body.String()
	firstIdx := strings.Index(initial, "world-trigger-row-keep-first_trigger")
	secondIdx := strings.Index(initial, "world-trigger-row-keep-second_trigger")
	if firstIdx < 0 || secondIdx < 0 || firstIdx >= secondIdx {
		t.Fatalf("expected first_trigger before second_trigger in %s", initial)
	}
	firstRow := initial[firstIdx:secondIdx]
	if !strings.Contains(firstRow, `title="Move up" disabled`) {
		t.Fatalf("first_trigger Move up should be disabled: %s", firstRow)
	}
	secondRow := initial[secondIdx:]
	if !strings.Contains(secondRow, `title="Move down" disabled`) {
		t.Fatalf("second_trigger Move down should be disabled: %s", secondRow)
	}

	upRec := a.Post("/worlds/keep/triggers/second_trigger/move", url.Values{"direction": {"up"}})
	if upRec.Code != http.StatusOK || upRec.Body.Len() != 0 {
		t.Fatalf("move up = %d %q", upRec.Code, upRec.Body)
	}
	afterUp := a.Get("/screen?parts=worlds&worlds_selection=world:keep:triggers").Body.String()
	if strings.Index(afterUp, "world-trigger-row-keep-second_trigger") >= strings.Index(afterUp, "world-trigger-row-keep-first_trigger") {
		t.Fatalf("expected second_trigger before first_trigger after move up: %s", afterUp)
	}

	downRec := a.Post("/worlds/keep/triggers/second_trigger/move", url.Values{"direction": {"down"}})
	if downRec.Code != http.StatusOK || downRec.Body.Len() != 0 {
		t.Fatalf("move down = %d %q", downRec.Code, downRec.Body)
	}
	afterDown := a.Get("/screen?parts=worlds&worlds_selection=world:keep:triggers").Body.String()
	if strings.Index(afterDown, "world-trigger-row-keep-first_trigger") >= strings.Index(afterDown, "world-trigger-row-keep-second_trigger") {
		t.Fatalf("expected first_trigger before second_trigger after move down: %s", afterDown)
	}
}

// [docs/specs/triggers.md] SCENARIO: 4
func TestTriggerValidationRefusesBadKeysFieldsOperatorsThresholdsAndFewerThanZero(t *testing.T) {
	t.Parallel()
	existing := world.Trigger{
		Key:         "existing_trigger",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Existing Trigger", Direction: "Existing direction."},
	}
	a := appWithTriggerWorld(t, []world.Trigger{existing}, false)

	for _, tc := range []struct {
		name string
		key  string
		want string
	}{
		{"empty key", "", "key cannot be empty"},
		{"uppercase key", "BadKey", "lowercase letter"},
		{"digit-leading key", "1bad", "lowercase letter"},
		{"over-64 key", strings.Repeat("a", 65), "64 characters"},
		{"duplicate key", "existing_trigger", "already exists"},
	} {
		rec := a.Post("/worlds/keep/triggers", triggerFormValues(
			tc.key, "Valid Name", "aria", "Eq", "1", "", false, "Valid direction.",
		))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: code=%d body=%s (want 400 containing %q)", tc.name, rec.Code, rec.Body, tc.want)
		}
	}

	invalidCases := []struct {
		label string
		form  url.Values
		want  string
	}{
		{"blank name", triggerFormValues("new_k", "   ", "aria", "Eq", "1", "", false, "Dir"), "name cannot be empty"},
		{"blank direction", triggerFormValues("new_k", "Name", "aria", "Eq", "1", "", false, "   "), "direction cannot be empty"},
		{"empty character", triggerFormValues("new_k", "Name", "", "Eq", "1", "", false, "Dir"), "Character cannot be empty"},
		{"empty character fewer than 0", triggerFormValues("new_k", "Name", "", "Lt", "0", "", false, "Dir"), "Character cannot be empty"},
		{"missing operator", triggerFormValues("new_k", "Name", "aria", "", "1", "", false, "Dir"), "operator is required"},
		{"unknown operator", triggerFormValues("new_k", "Name", "aria", "Neq", "1", "", false, "Dir"), "Unknown Trigger comparison operator"},
		{"missing threshold", triggerFormValues("new_k", "Name", "aria", "Eq", "", "", false, "Dir"), "meeting count is required"},
		{"non-numeric threshold", triggerFormValues("new_k", "Name", "aria", "Eq", "abc", "", false, "Dir"), "whole number"},
		{"negative threshold", triggerFormValues("new_k", "Name", "aria", "Eq", "-1", "", false, "Dir"), "at least 0"},
		{"fewer than 0", triggerFormValues("new_k", "Name", "aria", "Lt", "0", "", false, "Dir"), "fewer than 0 times"},
	}
	for _, tc := range invalidCases {
		for _, uri := range []string{"/worlds/keep/triggers", "/worlds/keep/triggers/existing_trigger"} {
			rec := a.Post(uri, tc.form)
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.want) {
				t.Errorf("%s on %s: code=%d body=%s (want 400 containing %q)", tc.label, uri, rec.Code, rec.Body, tc.want)
			}
		}
	}

	wBefore := storedWorld(t, a, "keep")
	if len(wBefore.Triggers) != 1 || wBefore.Triggers[0].Narration.Name != "Existing Trigger" {
		t.Fatalf("invalid submissions modified stored triggers: %+v", wBefore.Triggers)
	}

	eqZero := a.Post("/worlds/keep/triggers", triggerFormValues(
		"eq_zero", "Exact Zero", "aria", "Eq", "0", "", false, "Exact zero dir.",
	))
	if eqZero.Code != http.StatusOK || eqZero.Body.Len() != 0 {
		t.Fatalf("exactly 0 times = %d %q, want empty 200", eqZero.Code, eqZero.Body)
	}
	gteZero := a.Post("/worlds/keep/triggers", triggerFormValues(
		"gte_zero", "At Least Zero", "aria", "Gte", "0", "", false, "At least zero dir.",
	))
	if gteZero.Code != http.StatusOK || gteZero.Body.Len() != 0 {
		t.Fatalf("at least 0 times = %d %q, want empty 200", gteZero.Code, gteZero.Body)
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

	validEdit := triggerFormValues("missing", "Name", "aria", "Eq", "1", "", false, "Dir.")
	for _, tc := range []struct {
		uri  string
		form url.Values
	}{
		{"/worlds/keep/triggers/missing_trigger", validEdit},
		{"/worlds/keep/triggers/missing_trigger/delete", nil},
		{"/worlds/keep/triggers/missing_trigger/move", url.Values{"direction": {"up"}}},
		{"/worlds/missing_world/triggers/first_trigger", validEdit},
		{"/worlds/missing_world/triggers/first_trigger/delete", nil},
		{"/worlds/missing_world/triggers/first_trigger/move", url.Values{"direction": {"up"}}},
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
		{"/worlds/keep/triggers/first_trigger/move", "up"},
		{"/worlds/keep/triggers/second_trigger/move", "down"},
		{"/worlds/keep/triggers/first_trigger/move", "sideways"},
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

	editDlg := a.Get("/fragment/worlds/keep/triggers/broken_ref/edit")
	if editDlg.Code != http.StatusOK {
		t.Fatalf("GET edit = %d: %s", editDlg.Code, editDlg.Body)
	}
	dlgBody := editDlg.Body.String()
	for _, want := range []string{
		`world-flag-banner`,
		`never fires`,
		`<option value="ghost_char" selected>ghost_char — not in this World</option>`,
		`<option value="lost_room" selected>lost_room — not on the map</option>`,
	} {
		if !strings.Contains(dlgBody, want) {
			t.Errorf("edit dialog missing %q: %s", want, dlgBody)
		}
	}

	saveRec := a.Post("/worlds/keep/triggers/broken_ref", triggerFormValues(
		"broken_ref", "Broken Ref", "ghost_char", "Gte", "1", "lost_room", false, "Updated broken direction.",
	))
	if saveRec.Code != http.StatusOK || saveRec.Body.Len() != 0 {
		t.Fatalf("POST save broken trigger = %d %q", saveRec.Code, saveRec.Body)
	}

	preview := a.Get("/screen?parts=worlds&worlds_selection=world:keep:trigger:broken_ref").Body.String()
	for _, want := range []string{
		"Kept, but never fires:",
		"<code>ghost_char</code> is not in this World",
		"<code>lost_room</code> is not on this World’s map",
		"Updated broken direction.",
	} {
		if !strings.Contains(preview, want) {
			t.Errorf("flagged trigger preview missing %q: %s", want, preview)
		}
	}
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

	editRec := a.Post("/worlds/keep/triggers/first_meeting", triggerFormValues(
		"first_meeting", "New Header", "aria", "Gte", "0", "", false, "New direction.",
	))
	if editRec.Code != http.StatusOK || editRec.Body.Len() != 0 {
		t.Fatalf("POST edit trigger = %d %q", editRec.Code, editRec.Body)
	}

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

	moveRec := a.Post("/worlds/keep/triggers/second_match/move", url.Values{"direction": {"up"}})
	if moveRec.Code != http.StatusOK || moveRec.Body.Len() != 0 {
		t.Fatalf("POST move trigger = %d %q", moveRec.Code, moveRec.Body)
	}

	a.Run("second step")
	if headers := eventHeadersOf(a.Rows()); len(headers) != 2 || headers[1] != "Second Match" {
		t.Fatalf("second action event headers = %v, want [First Match, Second Match]", headers)
	}
}

// [docs/specs/triggers.md] SCENARIO: 9
func TestEditingTriggerPreservesObjectiveAfterRegionAndLoads(t *testing.T) {
	t.Parallel()
	afterCount := 2
	tr := world.Trigger{
		Key:         "arrive_notice",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 0},
		Narration:   &world.TriggerNarration{Name: "Arrive Notice", Direction: "Initial direction."},
		RegionID:    "outer",
		Loads:       world.TriggerLoads{Characters: []ident.CharacterID{"bram"}},
		Objective:   "arrive",
		After:       &afterCount,
	}
	a := appWithTriggerWorld(t, []world.Trigger{tr}, false)

	rec := a.Post("/worlds/keep/triggers/arrive_notice", triggerFormValues(
		"arrive_notice", "Updated Arrive", "aria", "Gte", "0", "", false, "Updated direction.",
	))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST edit trigger = %d %q", rec.Code, rec.Body)
	}

	w := storedWorld(t, a, "keep")
	got := w.Triggers[0]
	if got.Objective != "arrive" || got.After == nil || *got.After != 2 {
		t.Fatalf("Objective/After not preserved: %+v", got)
	}
	if got.RegionID != "outer" || len(got.Loads.Characters) != 1 || got.Loads.Characters[0] != "bram" {
		t.Fatalf("RegionID/Loads not preserved when no Room given: %+v", got)
	}

	recRoom := a.Post("/worlds/keep/triggers/arrive_notice", triggerFormValues(
		"arrive_notice", "Updated Arrive", "aria", "Gte", "0", "hall", false, "Room direction.",
	))
	if recRoom.Code != http.StatusOK {
		t.Fatalf("POST edit trigger with room = %d %q", recRoom.Code, recRoom.Body)
	}
	gotRoom := storedWorld(t, a, "keep").Triggers[0]
	if gotRoom.RoomID != "hall" || gotRoom.RegionID != "" || gotRoom.Objective != "arrive" || gotRoom.After == nil || *gotRoom.After != 2 {
		t.Fatalf("Room edit did not replace RegionID cleanly: %+v", gotRoom)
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

	screen := a.Get("/screen?parts=worlds&worlds_selection=world:keep:triggers").Body.String()
	for key, disabled := range map[string]string{
		"arrive_first": "up", "free_first": "up", "arrive_note": "up", "arrive_second": "down", "free_second": "down", "arrive_hint": "down",
	} {
		_, row, found := strings.Cut(screen, "world-trigger-row-keep-"+key)
		row, _, _ = strings.Cut(row, "world-trigger-row-keep-")
		if !found || !strings.Contains(row, `title="Move `+disabled+`" disabled`) {
			t.Errorf("Move %s on %s is not disabled: %s", disabled, key, row)
		}
	}

	rec := a.Post("/worlds/keep/triggers/arrive_second/move", url.Values{"direction": {"up"}})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("move = %d %q, want empty 200", rec.Code, rec.Body)
	}
	want := []ident.TriggerKey{"arrive_second", "free_first", "arrive_note", "arrive_first", "free_second", "arrive_hint"}
	if got := order(); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	rec = a.Post("/worlds/keep/triggers/arrive_hint/move", url.Values{"direction": {"up"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("move of a Nudge = %d %q", rec.Code, rec.Body)
	}
	want = []ident.TriggerKey{"arrive_second", "free_first", "arrive_hint", "arrive_first", "free_second", "arrive_note"}
	if got := order(); !slices.Equal(got, want) {
		t.Fatalf("order after the Nudge moved = %v, want %v", got, want)
	}
	rec = a.Post("/worlds/keep/triggers/free_first/move", url.Values{"direction": {"up"}})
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
