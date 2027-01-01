package scenarios_test

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func retryLast(t *testing.T, a *harness.App) {
	t.Helper()
	last := a.Last()
	rec := a.Post("/swipe/new", msgForm(last.ID))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST /swipe/new = %d %q", rec.Code, rec.Body)
	}
	a.Done()
}

func switchSwipe(t *testing.T, a *harness.App, id ident.MessageID, idx int) {
	t.Helper()
	rec := a.Post(fmt.Sprintf("/message/%d/swipe/%d", id, idx), url.Values{})
	if rec.Code != 200 {
		t.Fatalf("switch %d/%d = %d %s", id, idx, rec.Code, rec.Body)
	}
}

func entrySlice(log string, id ident.MessageID) string {
	marker := fmt.Sprintf(`id="entry-%d"`, id)
	_, rest, ok := strings.Cut(log, marker)
	if !ok {
		return ""
	}
	if next := strings.Index(rest, `class="log-entry `); next >= 0 {
		return rest[:next]
	}
	return rest
}

// [docs/specs/swipe_new.md] SCENARIO: 1
func TestMainRetryReplacesNarrationWithNewSwipe(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("look")
	firstID := a.Last().ID
	retryLast(t, a)

	rows := a.Rows()
	var narrations int
	for _, r := range rows {
		if story.IsNarrationKind(r.Kind) {
			narrations++
		}
	}
	if narrations != 2 {
		t.Fatalf("narrations = %d, want 2: %+v", narrations, rows)
	}
	last := a.Last()
	if last.ID != firstID || last.SwipeCount != 2 || last.ActiveSwipeIndex != 1 || last.Text != "Second." {
		t.Fatalf("last = %+v", last)
	}
	requireSwipeTexts(t, a, firstID, "First.", "Second.")
	requireIdle(t, a)

	a.Model.Queue("narration", mock.Reply{Text: "Third."})
	retryLast(t, a)
	requireSwipeTexts(t, a, firstID, "First.", "Second.", "Third.")
}

func requireSwipeTexts(t *testing.T, a *harness.App, id ident.MessageID, want ...string) {
	t.Helper()
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, id)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if rp.SwipeCount == 1 {
		got = []string{rp.CurrentText}
	} else {
		origIdx := rp.Swipe - 1
		got = make([]string, rp.SwipeCount)
		for i := range rp.SwipeCount {
			switchSwipe(t, a, id, i)
			sw, err := a.Reader.RewritePanel(t.Context(), a.Game, id)
			if err != nil {
				t.Fatal(err)
			}
			got[i] = sw.CurrentText
		}
		if origIdx >= 0 && origIdx < rp.SwipeCount && origIdx != rp.SwipeCount-1 {
			switchSwipe(t, a, id, origIdx)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("swipe texts = %q, want %q", got, want)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 2
func TestMainRetryRerunsQuantifierAndCanMovePlayer(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Model.Queue("quantifier",
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("room2", "", "ann"),
	)
	a.Run("walk around")
	retryLast(t, a)

	last := a.Last()
	if last.State.CurrentRoomID != "room2" {
		t.Fatalf("room = %q", last.State.CurrentRoomID)
	}
	if got := entrySlice(a.Screen("story-log"), last.ID); !strings.Contains(got, `<span class="location-header">Room room2</span>`) {
		t.Errorf("missing Room room2 header: %s", got)
	}
	switchSwipe(t, a, last.ID, 0)
	if got := entrySlice(a.Screen("story-log"), last.ID); strings.Contains(got, "location-header") {
		t.Errorf("first swipe shows room header: %s", got)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 3
func TestMainRetryPreservesInputMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("walk around")
	retryLast(t, a)
	rows := a.Rows()
	if rows[1].Kind != story.MessageTypedInput || rows[1].Text != "walk around" {
		t.Fatalf("input row = %+v", rows[1])
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 4
func TestMainRetryUsesEditedInputText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."})
	a.Run("walk around")
	rows := a.Rows()
	if rec := a.Post(fmt.Sprintf("/history/%d", rows[1].ID), url.Values{"text": {"sprint forward"}}); rec.Code != 200 {
		t.Fatalf("edit = %d %s", rec.Code, rec.Body)
	}
	retryLast(t, a)
	reqs := a.RequestTexts("narration")
	if len(reqs) != 2 || !strings.Contains(reqs[1], "sprint forward") || strings.Contains(reqs[1], "walk around") {
		t.Fatalf("retry prompt = %s", reqs[1])
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 6
func TestMainRetryCompletesWhenQuantifierReturnsNoMovement(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Model.Queue("quantifier", harness.QuantifierResult("", "", "ann"), harness.QuantifierResult("", "", "ann"))
	a.Run("walk around")
	retryLast(t, a)
	requireIdle(t, a)
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, a.Last().ID)
	if err != nil {
		t.Fatal(err)
	}
	if rp.SwipeCount != 2 || rp.Swipe != 2 || rp.CurrentText != "Second." {
		t.Errorf("the Message after the Retry = %+v, want 2 Swipes with the new one active", rp)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 7
func TestMainRetryWhoseRedoStaysPutShowsNoRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "Moved."}, mock.Reply{Text: "Stayed."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"), harness.QuantifierResult("", "", "ann"))
	a.Run("walk north")
	last := a.Last()
	if got := entrySlice(a.Screen("story-log"), last.ID); !strings.Contains(got, "Room room2") {
		t.Fatalf("initial entry missing Room room2: %s", got)
	}
	retryLast(t, a)
	last = a.Last()
	if last.SwipeCount != 2 {
		t.Fatalf("swipes = %d", last.SwipeCount)
	}
	if got := entrySlice(a.Screen("story-log"), last.ID); strings.Contains(got, "location-header") {
		t.Errorf("retry kept sibling room header: %s", got)
	}
	switchSwipe(t, a, last.ID, 0)
	if got := entrySlice(a.Screen("story-log"), last.ID); !strings.Contains(got, "Room room2") {
		t.Errorf("first swipe lost Room room2: %s", got)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 8
func TestMainRetryWhoseRedoStaysPutStartsBeforeMoveWithNoAddedRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration", mock.Reply{Text: "Found chandlery."}, mock.Reply{Text: "Stayed put."})
	a.Model.Queue("quantifier",
		harness.QuantifierResult("Salt Lane Chandlery", "Smells of tar.", "ann"),
		harness.QuantifierResult("", "", "ann"),
	)
	a.Run("go to chandlery")
	retryLast(t, a)

	last := a.Last()
	if last.State.CurrentRoomID != "room_1" || len(last.State.AddedRooms) != 0 {
		t.Fatalf("state = %+v", last.State)
	}
	switchSwipe(t, a, last.ID, 0)
	last = a.Last()
	if len(last.State.AddedRooms) != 1 || last.State.AddedRooms[last.State.CurrentRoomID].Name != "Salt Lane Chandlery" {
		t.Fatalf("first swipe state = %+v", last.State)
	}
}

func twoScenariosSeed() harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		harness.TwoRoomsSeed(false)(s)
		w := &s.Worlds[0]
		w.Characters = append(w.Characters, world.Character{
			ID:        "bob",
			CardSheet: world.CardSheet{Name: "Bob", Inventory: []string{}},
		})
		w.DefaultScenarioID = "s1"
		w.Scenarios = []world.Scenario{
			{ID: "s1", Name: "One", Text: "In room one.", StartingRoomID: "room_1", Characters: []ident.CharacterID{"ann"}},
			{ID: "s2", Name: "Two", Text: "In room two.", StartingRoomID: "room2", Characters: []ident.CharacterID{"bob"}},
		}
	})
}

// [docs/specs/swipe_new.md] SCENARIO: 9
func TestRetryOfOpeningNarrationStartsFromSwitchedScenario(t *testing.T) {
	t.Parallel()
	t.Run("switched scenario", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, twoScenariosSeed())
		opening := a.Rows()[0]
		switchSwipe(t, a, opening.ID, 1)
		a.Model.Queue("narration", mock.Reply{Text: "Retried scenario two."})
		retryLast(t, a)

		reqs := a.RequestTexts("narration")
		if len(reqs) != 1 || !strings.Contains(reqs[0], "Room room2") || !strings.Contains(reqs[0], "Bob") {
			t.Fatalf("opening retry prompt = %s", reqs[0])
		}
	})

	t.Run("quantifier reads active scenario", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, twoScenariosSeed())
		a.Model.Queue("quantifier", mock.Reply{Err: errors.New("down")}, mock.Reply{Err: errors.New("down")})
		retryLast(t, a)

		reqs := a.RequestTexts("quantifier")
		if len(reqs) == 0 {
			t.Fatal("the Retry made no Quantifier call")
		}
		_, current, _ := strings.Cut(reqs[0], "<CurrentRoom>")
		if !strings.Contains(current, "room_1") || !strings.Contains(current, "Ann") || strings.Contains(current, "Bob") {
			t.Fatalf("the Quantifier of a Retry of the first Scenario reads:\n%s", current)
		}
		if present := a.Last().State.CharactersPresent; !slices.Equal(present, []ident.CharacterID{"ann"}) {
			t.Fatalf("after a failed Quantifier the Characters present are %v, want ann", present)
		}
	})
}

// [docs/specs/swipe_new.md] SCENARIO: 33
func TestRetryOfOpeningNarrationKeepsStartPremise(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Scenarios[0].StartPremise = "The guard expects a password."
	}))
	a.Model.Queue("narration", mock.Reply{Text: "Retried opening text."})
	retryLast(t, a)

	reqs := a.RequestTexts("narration")
	if len(reqs) != 1 || !strings.Contains(reqs[0], "The guard expects a password.") {
		t.Fatalf("opening retry lacked StartPremise: %v", reqs)
	}
	a.Act("look")
	a.Done()
	reqs = a.RequestTexts("narration")
	if len(reqs) != 2 || !strings.Contains(reqs[1], "The guard expects a password.") {
		t.Fatalf("follow-up narration lacked StartPremise after opening retry: %v", reqs)
	}
}
