package scenarios_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/actions.md] SCENARIO: 1
func TestAnActionAnswers200EmptyAndSavesTheInputThenTheNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	opening := a.Rows()
	if len(opening) != 1 {
		t.Fatalf("the story starts with %d Messages", len(opening))
	}
	a.Model.Queue("narration", mock.Reply{Text: "You see a small wooden room."})
	rec := a.Post("/action", harness.Command("look"))
	if rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("X-Revision") == "" {
		t.Fatalf("%d %q %v", rec.Code, rec.Body, rec.Header())
	}
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[0].Text != opening[0].Text || rows[1].Text != "look" || rows[2].Text != "You see a small wooden room." {
		t.Fatalf("%+v", rows)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 2
func TestTheInputIsSavedBeforeTheNarrationMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "It is a small wooden room."})
	a.Act("examine the room")
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[1].Text != "examine the room" || rows[2].Text != "It is a small wooden room." || rows[1].ID >= rows[2].ID {
		t.Fatalf("%+v", rows)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 4
func TestAnEmptyActionContinuesTheStoryWithoutAnInputMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "The scene continues."})
	if rec := a.Post("/action", harness.Command("")); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageNarration)
	if rows[1].Text != "The scene continues." {
		t.Fatalf("%+v", rows)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 6
func TestAWorldWithoutTriggersWritesNarrationWithNoEventHeader(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Characters = append(w.Characters, world.Character{ID: "bartender", CardSheet: world.CardSheet{Name: "Bartender", Inventory: []string{}}})
		w.Scenarios[0].Characters = append(w.Scenarios[0].Characters, "bartender")
	}))
	a.Model.Queue("narration", mock.Reply{Text: "The bartender nods."})
	a.Model.Queue("quantifier", harness.QuantifierResult("", "", "bartender"))
	a.Run("talk to bartender")
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[2].Text != "The bartender nods." || !slicesEqual(rows[2].State.CharactersPresent, "bartender") {
		t.Fatalf("%+v", rows[2])
	}
	for _, row := range rows {
		if row.EventHeader != "" {
			t.Errorf("a Narration carries the event header %q", row.EventHeader)
		}
	}
	body := a.Screen("story-log")
	if strings.Contains(body, "event-header") {
		t.Errorf("the story log shows an event header: %s", body)
	}
	requireIdle(t, a)
}

func slicesEqual(got []ident.CharacterID, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if string(got[i]) != want[i] {
			return false
		}
	}
	return true
}

// [docs/specs/actions.md] SCENARIO: 12
func TestANarrationThatMovesThePlayerShowsTheRoomItArrivesIn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	if got := a.Last().State.CurrentRoomID; got != "room_1" {
		t.Fatalf("the player starts in %q", got)
	}
	a.Model.Queue("narration", mock.Reply{Text: "You walk north."}, mock.Reply{Text: "You look around."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"), harness.QuantifierResult("", "", "ann"))

	a.Run("walk north")
	entries := storyLogEntries(a)
	if len(entries) != 3 || entries[1].Class != "input" || entries[2].Class != "narration" {
		t.Fatalf("%+v", entries)
	}
	if entries[2].Location != "Room room2" || entries[1].Location != "" {
		t.Errorf("the Narration shows %q and the input shows %q", entries[2].Location, entries[1].Location)
	}

	a.Run("look")
	entries = storyLogEntries(a)
	if len(entries) != 5 {
		t.Fatalf("%+v", entries)
	}
	for _, e := range entries[3:] {
		if e.Location != "" {
			t.Errorf("the second Action shows the room %q on a %s entry", e.Location, e.Class)
		}
	}
	if got := a.Last().State.CurrentRoomID; got != "room2" {
		t.Errorf("the player stands in %q", got)
	}
}

// [docs/specs/actions.md] SCENARIO: 13
func TestANarrationThatNamesTheRoomThePlayerIsInShowsNoRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room_1", "", "ann"))
	a.Run("look around")
	if got := a.Last().State.CurrentRoomID; got != "room_1" {
		t.Errorf("the player stands in %q", got)
	}
	entries := storyLogEntries(a)
	if len(entries) != 3 {
		t.Fatalf("%+v", entries)
	}
	if entries[0].Location != "Room room_1" || entries[1].Location != "" || entries[2].Location != "" {
		t.Errorf("%+v", entries)
	}
}

// [docs/specs/actions.md] SCENARIO: 14
func TestAMoveBetweenTwoRoomsWithTheSameNameShowsNoRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(true)))
	a.Model.Queue("narration", mock.Reply{Text: "You walk north."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	a.Run("walk north")
	if got := a.Last().State.CurrentRoomID; got != "room2" {
		t.Errorf("the player stands in %q", got)
	}
	entries := storyLogEntries(a)
	if len(entries) != 3 || entries[1].Location != "" || entries[2].Location != "" {
		t.Errorf("%+v", entries)
	}
}

// [docs/specs/actions.md] SCENARIO: 15
func TestADestinationThatNoRoomHasAddsARoomWithItsOwnDescription(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "You find the chandlery."})
	a.Model.Queue("quantifier", harness.QuantifierResult("Salt Lane Chandlery", "A cramped shop that smells of tar and rope.", "ann"))
	a.Run("go to the chandlery")
	state := a.Last().State
	room, ok := state.AddedRooms[state.CurrentRoomID]
	if !ok || len(state.AddedRooms) != 1 {
		t.Fatalf("the player stands in %q, added Rooms %+v", state.CurrentRoomID, state.AddedRooms)
	}
	if room.Name != "Salt Lane Chandlery" || room.Description != "A cramped shop that smells of tar and rope." {
		t.Errorf("%+v", room)
	}
	entries := storyLogEntries(a)
	if len(entries) != 3 || entries[2].Location != "Salt Lane Chandlery" || entries[1].Location != "" {
		t.Errorf("%+v", entries)
	}
}

// [docs/specs/actions.md] SCENARIO: 16
func TestADestinationThatSpellsTheNameOfAnAddedRoomMovesThePlayerIntoIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.PutState(func(s *story.SwipeState) {
		s.AddedRooms["added_misty_glade"] = story.AddedRoom{ID: "added_misty_glade", Name: "Misty Glade", Description: "Fog.", RegionID: "r1"}
	})
	a.Model.Queue("narration", mock.Reply{Text: "You go back."})
	a.Model.Queue("quantifier", harness.QuantifierResult("the misty glade!", "", "ann"))
	a.Run("walk back")
	state := a.Last().State
	if state.CurrentRoomID != "added_misty_glade" || len(state.AddedRooms) != 1 {
		t.Errorf("the player stands in %q, added Rooms %+v", state.CurrentRoomID, state.AddedRooms)
	}
	entries := storyLogEntries(a)
	if len(entries) != 3 || entries[2].Location != "Misty Glade" {
		t.Errorf("%+v", entries)
	}
}

// [docs/specs/actions.md] SCENARIO: 17
func TestTheNarratorsNextRequestShowsTheAddedRoomThePlayerStandsIn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "You find the chandlery."}, mock.Reply{Text: "You look around the shop."})
	a.Model.Queue("quantifier", harness.QuantifierResult("Salt Lane Chandlery", "A cramped shop that smells of tar and rope.", "ann"))
	a.Run("go to the chandlery")
	a.Run("look around")
	requests := a.RequestTexts("narration")
	if len(requests) != 2 {
		t.Fatalf("%d Narrator requests", len(requests))
	}
	if !strings.Contains(requests[0], "Current Room: Room room_1") {
		t.Errorf("the first request does not show the start Room: %s", requests[0])
	}
	if !strings.Contains(requests[1], "Current Room: Salt Lane Chandlery") ||
		!strings.Contains(requests[1], "A cramped shop that smells of tar and rope.") {
		t.Errorf("the second request does not show the added Room: %s", requests[1])
	}
}

// [docs/specs/actions.md] SCENARIO: 18
func TestAFreeTextActionReplacesUserOnEntryAndLeavesOtherVariablesUnexpanded(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.PersonaSeed("Julian", "A retired courier.")))
	const typed = "Julian checks {{persona_background}}."
	release := a.Held("{{user}} checks {{persona_background}}.", mock.Reply{Text: "She finds nothing."})
	entries := storyLogEntries(a)
	pending := entries[len(entries)-1]
	if pending.Class != "input" || pending.Text != typed {
		t.Fatalf("the pending row is %+v", pending)
	}
	if body := a.Screen("story-log"); !strings.Contains(body, `data-pending="input"`) {
		t.Errorf("the input row is not the pending one: %s", body)
	}
	release()
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[1].Kind != story.MessageTypedInput || rows[1].Text != typed {
		t.Errorf("the saved Input is %+v", rows[1])
	}
	request := a.RequestTexts("narration")[0]
	if !strings.Contains(request, "<LatestMessage>\n"+typed+"\n</LatestMessage>") {
		t.Errorf("the history of the prompt does not hold the Input as typed: %s", request)
	}
	if strings.Contains(request, "{{user}}") || strings.Contains(request, "checks A retired courier") ||
		strings.Contains(rows[1].Text, "retired courier") {
		t.Errorf("a variable was expanded: %s", request)
	}
}

// [docs/specs/actions.md] SCENARIO: 19
func TestAnActionInARoomThatDoesNotExistReportsTheRoomAndAddsNoNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.PutState(func(s *story.SwipeState) { s.CurrentRoomID = "nowhere" })
	a.Run("look")
	requireKinds(t, a, story.MessageOpeningNarration)
	harness.CheckFailed(t, a.Status(), "The room nowhere is not on the map.", "")
	if requests := a.Model.Requests(); len(requests) != 0 {
		t.Errorf("the model was called %d times", len(requests))
	}
}

// [docs/specs/actions.md] SCENARIO: 20
func TestAFailedModelCallReportsAnErrorWithText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrNetwork, URL: "http://llm.invalid", Detail: "connection refused"}})
	a.Run("look")
	body := a.Status()
	d := harness.CheckFailed(t, body, "The language model could not be reached.", "connection refused")
	if d.Line == "" {
		t.Error("the error line is empty")
	}
	requireKinds(t, a, story.MessageOpeningNarration)
}

// [docs/specs/actions.md] SCENARIO: 22
func TestAFailedCutOrUnreadableQuantifierStillCompletesTheActionWithThePriorCharacters(t *testing.T) {
	t.Parallel()
	httpFailure := &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "overloaded"}
	for name, reply := range map[string]mock.Reply{
		"the call fails":             {Err: httpFailure},
		"the answer hits the limit":  {Text: `{"characters_present": []`, Cut: true},
		"the answer is not a report": {Text: "The room is quiet and nobody speaks."},
		"plain text names someone":   {Text: "Bob is here."},
		"the answer has no list":     {Text: `{"error":"I cannot help with that."}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			a.Model.Queue("narration", mock.Reply{Text: "You look around."})
			a.Model.Queue("quantifier", reply, reply)
			a.Run("look")
			requireIdle(t, a)
			rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
			if !slicesEqual(rows[2].State.CharactersPresent, "ann") {
				t.Errorf("the Characters present are %v", rows[2].State.CharactersPresent)
			}
			banner := a.Screen("failure-banner")
			if !strings.Contains(banner, "Quantifier failed") {
				t.Errorf("the banner does not name the Quantifier: %s", banner)
			}
			if strings.Contains(banner, "Narrator failed") {
				t.Errorf("the banner names the Narrator: %s", banner)
			}
		})
	}
}

// [docs/specs/actions.md] SCENARIO: 23
func TestAnActionWhoseNeededDataIsMissingAnswers500WithTheMissingDataLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("Persona", &storageError{"persona record is corrupt"})
	rec := a.Post("/action", harness.Command("look"))
	const line = "The data for this request is missing: the persona."
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), line) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "corrupt") {
		t.Errorf("the answer holds the raw error: %s", rec.Body)
	}
	if rec.Header().Get("HX-Reswap") != "" {
		t.Errorf("HX-Reswap %q", rec.Header().Get("HX-Reswap"))
	}
	requireKinds(t, a, story.MessageOpeningNarration)
	harness.CheckFailed(t, a.Status(), line, "persona record is corrupt")
	if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
		t.Errorf("the Game is still busy: %s", got)
	}
}

type storageError struct{ text string }

func (e *storageError) Error() string { return e.text }

// [docs/specs/actions.md] SCENARIO: 24
func TestAnActionWithNoQuantifierAgentCompletesWithThePriorCharacters(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) { s.DefaultSettings.Agents = nil }))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	requireIdle(t, a)
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if !slicesEqual(rows[2].State.CharactersPresent, "ann") {
		t.Errorf("the Characters present are %v", rows[2].State.CharactersPresent)
	}
	if n := len(a.RequestTexts("quantifier")); n != 0 {
		t.Errorf("the Quantifier was asked %d times", n)
	}
}

// [docs/specs/actions.md] SCENARIO: 26
func TestTwoActionsAtTheSameMomentAcceptOneAndRefuseTheOtherWithStillThinking(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{}) // holds the accepted Job, so the other request meets a busy Game
	a.Model.Queue("narration", mock.Reply{Text: "Looked.", Gate: gate})
	var wg sync.WaitGroup
	codes := make([]int, 2)
	bodies := make([]string, 2)
	stamps := make([]string, 2)
	start := make(chan struct{})
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			rec := a.Post("/action", harness.Command("look"))
			codes[i], bodies[i], stamps[i] = rec.Code, rec.Body.String(), rec.Header().Get("X-Revision")
		}()
	}
	close(start)
	wg.Wait()
	close(gate)
	a.Done()
	accepted, refused := 0, 0
	for i, code := range codes {
		if stamps[i] == "" {
			t.Errorf("answer %d has no X-Revision", i)
		}
		switch code {
		case 200:
			accepted++
			if bodies[i] != "" {
				t.Errorf("the accepted answer holds %q", bodies[i])
			}
		case 409:
			refused++
			lines := strings.Split(strings.TrimSuffix(strings.TrimPrefix(bodies[i], `<div class="error-message">`), "</div>"), "\n")
			if len(lines) != 2 || lines[0] != "The Game is busy, so the Action was not sent." || lines[1] != "Still thinking..." {
				t.Errorf("%q", bodies[i])
			}
		}
	}
	if accepted != 1 || refused != 1 {
		t.Fatalf("%v", codes)
	}
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[1].Text != "look" || rows[2].Text != "Looked." {
		t.Fatalf("%+v", rows)
	}
	if n := len(a.RequestTexts("narration")); n != 1 {
		t.Errorf("the Narrator was called %d times", n)
	}
}

// [docs/specs/actions.md] SCENARIO: 27
func TestThreeActionsInSequenceSaveThreeInputsAndThreeNarrationsInOrder(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	commands := []string{"examine room", "look around", "check inventory"}
	for i := range commands {
		a.Model.Queue("narration", mock.Reply{Text: "Narration " + string(rune('A'+i))})
	}
	for _, command := range commands {
		a.Run(command)
	}
	rows := a.Rows()
	if len(rows) != 7 {
		t.Fatalf("%d Messages: %+v", len(rows), rows)
	}
	var inputs, narrations []string
	for i, row := range rows[1:] {
		wantInput := i%2 == 0
		if (!story.IsNarrationKind(row.Kind)) != wantInput {
			t.Fatalf("Message %d is %s: %+v", i+1, row.Kind, rows)
		}
		if wantInput {
			inputs = append(inputs, row.Text)
		} else {
			narrations = append(narrations, row.Text)
		}
	}
	if strings.Join(inputs, "|") != strings.Join(commands, "|") || len(narrations) != 3 {
		t.Errorf("inputs %v narrations %v", inputs, narrations)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 41
func TestWithTextCheckDisabledTheCheckRouteSendsTheActionAtOnceAndShowsNoCheck(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithTextChecker(realHarperChecker(t))) // the sample settings hold text check mode Disabled
	a.Model.Queue("narration", mock.Reply{Text: "You read it."})
	rec := a.Post("/action/check", harness.Command("look at the casle"))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("%d %q", rec.Code, rec.Body)
	}
	a.Done()
	rows := requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	if rows[1].Kind != story.MessageTypedInput || rows[1].Text != "look at the casle" {
		t.Errorf("the saved Input is %+v", rows[1])
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 42
func TestWhenTheSettingsReadFailsTheCheckRouteSendsTheActionWithoutACheck(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithTextChecker(realHarperChecker(t)), harness.WithSeed(func(s *ports.Shipped) {
		s.DefaultSettings.TextCheck = settings.TextCheck{Mode: settings.TextCheckSpell, IgnoredWords: []string{}}
	}))
	preview := a.Post("/action/check", harness.Command("look at the casle"))
	if preview.Code != 200 || !strings.Contains(preview.Body.String(), "text-check-preview") {
		t.Fatalf("expected preview before fault: %d %s", preview.Code, preview.Body)
	}
	a.Faults.Fail("Settings", &storageError{"settings table is locked"})
	rec := a.Post("/action/check", harness.Command("look at the casle"))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("%d %q", rec.Code, rec.Body)
	}
	a.Done()
	harness.CheckFailed(t, a.Status(), "The data for this request is missing: the settings.", "settings table is locked")
	requireKinds(t, a, story.MessageOpeningNarration)
}
