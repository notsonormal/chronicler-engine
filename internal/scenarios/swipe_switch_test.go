package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/swipe_switch.md] SCENARIO: 1
func TestSwitchingToAnotherSwipeLeavesTheGameReady(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("look")
	last := a.Rows()[len(a.Rows())-1]
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", last.ID), url.Values{})
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("switch = %d %q", rec.Code, rec.Body)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Fatalf("status = %s", st)
	}
}

// [docs/specs/swipe_switch.md] SCENARIO: 2
func TestSwitchingToAnotherSwipeDropsOfferedOptions(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("look")
	last := a.Rows()[len(a.Rows())-1]
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Offered: []string{"Examine the desk", "Open the window"}})
	}); err != nil {
		t.Fatal(err)
	}
	before := a.Screen("options-dock")
	if !strings.Contains(before, "options-strip") || !strings.Contains(before, "Examine the desk") {
		t.Fatalf("dock before switch = %s", before)
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", last.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch = %d %s", rec.Code, rec.Body)
	}
	after := a.Screen("options-dock")
	if strings.Contains(after, "options-strip") || strings.Contains(after, "Examine the desk") {
		t.Fatalf("dock kept options after switch: %s", after)
	}
}

// [docs/specs/swipe_switch.md] SCENARIO: 5
func TestSwipeSwitchClearsFailureLineAndOptionsFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First."},
		mock.Reply{Text: "Second."},
		mock.Reply{Err: fmt.Errorf("narrator down")},
	)
	a.Run("look")
	last := a.Rows()[len(a.Rows())-1]
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Failure: &failure.Failure{Line: "Options failed", Raw: "bad output"}})
	}); err != nil {
		t.Fatal(err)
	}
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("failing retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) {
		t.Fatalf("status before switch = %s", st)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "options-notice-line") {
		t.Fatalf("dock before switch = %s", dock)
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", last.ID), url.Values{}); rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("switch = %d %q", rec.Code, rec.Body)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Fatalf("status after switch = %s", st)
	}
	if dock := a.Screen("options-dock"); strings.Contains(dock, "options-notice-line") {
		t.Fatalf("dock kept failure after switch: %s", dock)
	}
}

// [docs/specs/swipe_switch.md] SCENARIO: 3
func TestSwitchingToAnotherSwipeGivesBackTheStateOfThatSwipe(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "Entered room2."}, mock.Reply{Text: "Stayed in room_1."})
	a.Model.Queue("quantifier",
		harness.QuantifierResult("room2", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
	)
	a.Run("walk north")
	last := a.Rows()[len(a.Rows())-1]
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", last.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch 0 = %d %s", rec.Code, rec.Body)
	}
	if got := a.Last().State.CurrentRoomID; got != "room2" {
		t.Fatalf("room after switch 0 = %q", got)
	}
	if log := a.Screen("story-log"); !strings.Contains(log, `<span class="location-header">Room room2</span>`) {
		t.Errorf("story log missing Room room2: %s", log)
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/1", last.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch 1 = %d %s", rec.Code, rec.Body)
	}
	if got := a.Last().State.CurrentRoomID; got != "room_1" {
		t.Fatalf("room after switch 1 = %q", got)
	}
	log := a.Screen("story-log")
	_, lastEntry, _ := strings.Cut(log, fmt.Sprintf(`id="entry-%d"`, last.ID))
	if strings.Contains(lastEntry, "location-header") {
		t.Errorf("second swipe entry still shows location header: %s", lastEntry)
	}
}

// [docs/specs/swipe_switch.md] SCENARIO: 4
func TestSwipeIndexPastLastSwipeAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("look")
	last := a.Rows()[len(a.Rows())-1]
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	rec := a.Post(fmt.Sprintf("/message/%d/swipe/2", last.ID), url.Values{})
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Swipe index out of bounds") {
		t.Fatalf("out of bounds = %d %s", rec.Code, rec.Body)
	}
	after := a.Last()
	if after.SwipeCount != 2 || after.ActiveSwipeIndex != 1 {
		t.Fatalf("after = %+v", after)
	}
}

// [docs/specs/swipe_switch.md] SCENARIO: 6
func TestSwitchingOpeningNarrationBetweenScenariosUpdatesTextRoomAndCharacters(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		harness.TwoRoomsSeed(false)(s)
		w := &s.Worlds[0]
		w.Characters = append(w.Characters, world.Character{
			ID:        "bob",
			CardSheet: world.CardSheet{Name: "Bob", Inventory: []string{}},
		})
		w.DefaultScenarioID = "s1"
		w.Scenarios = []world.Scenario{
			{ID: "s1", Name: "First", Text: "Opening in room one.", StartingRoomID: "room_1", Characters: []ident.CharacterID{"ann"}},
			{ID: "s2", Name: "Second", Text: "Opening in room two.", StartingRoomID: "room2", Characters: []ident.CharacterID{"bob"}},
		}
	}))
	opening := a.Rows()[0]
	if opening.SwipeCount != 2 || opening.ActiveSwipeIndex != 0 {
		t.Fatalf("opening = %+v", opening)
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/1", opening.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch 1 = %d %s", rec.Code, rec.Body)
	}
	row := a.Last()
	if row.Text != "Opening in room two." || row.State.CurrentRoomID != "room2" ||
		len(row.State.CharactersPresent) != 1 || row.State.CharactersPresent[0] != "bob" {
		t.Fatalf("second opening state = %+v", row)
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", opening.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch 0 = %d %s", rec.Code, rec.Body)
	}
	row = a.Last()
	if row.Text != "Opening in room one." || row.State.CurrentRoomID != "room_1" ||
		len(row.State.CharactersPresent) != 1 || row.State.CharactersPresent[0] != "ann" {
		t.Fatalf("first opening state = %+v", row)
	}
}

// [docs/specs/swipe_switch.md] SCENARIO: 7
func TestSwitchingOpeningNarrationSwitchesStartPremise(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		harness.TwoRoomsSeed(false)(s)
		w := &s.Worlds[0]
		w.DefaultScenarioID = "s1"
		w.Scenarios = []world.Scenario{
			{ID: "s1", Name: "First", Text: "Opening one.", StartingRoomID: "room_1", StartPremise: "Premise one."},
			{ID: "s2", Name: "Second", Text: "Opening two.", StartingRoomID: "room2", StartPremise: "Premise two."},
		}
	}))
	opening := a.Rows()[0]
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/1", opening.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch 1 = %d %s", rec.Code, rec.Body)
	}
	a.Act("look")
	a.Done()
	reqs := a.RequestTexts("narration")
	if len(reqs) != 1 || !strings.Contains(reqs[0], "Premise two.") || strings.Contains(reqs[0], "Premise one.") {
		t.Fatalf("after switch to 1, narrator prompt = %v", reqs)
	}

	b := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		harness.TwoRoomsSeed(false)(s)
		w := &s.Worlds[0]
		w.DefaultScenarioID = "s1"
		w.Scenarios = []world.Scenario{
			{ID: "s1", Name: "First", Text: "Opening one.", StartingRoomID: "room_1", StartPremise: "Premise one."},
			{ID: "s2", Name: "Second", Text: "Opening two.", StartingRoomID: "room2", StartPremise: "Premise two."},
		}
	}))
	openB := b.Rows()[0]
	if rec := b.Post(fmt.Sprintf("/message/%d/swipe/1", openB.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch 1 = %d %s", rec.Code, rec.Body)
	}
	if rec := b.Post(fmt.Sprintf("/message/%d/swipe/0", openB.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch 0 = %d %s", rec.Code, rec.Body)
	}
	b.Act("look")
	b.Done()
	reqsB := b.RequestTexts("narration")
	if len(reqsB) != 1 || !strings.Contains(reqsB[0], "Premise one.") || strings.Contains(reqsB[0], "Premise two.") {
		t.Fatalf("after switch back to 0, narrator prompt = %v", reqsB)
	}
}
