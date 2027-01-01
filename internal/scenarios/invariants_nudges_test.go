package scenarios_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// The schedule proof: an opening Retry whose Swipes hold different counts, a Swipe switch back to
// the authored opening and to the Retry, four Actions, and a Retry of the fourth Narration. Both
// nudges name the hall, so the opening Retry at the gate shows none.
func TestNudgeScheduleThroughHTTPServer(t *testing.T) {
	t.Parallel()
	every := 3
	one := world.Trigger{Key: "one_shot_nudge", Repeat: true, RoomID: "hall", Nudge: "One-shot nudge."}
	repeat := world.Trigger{Key: "every_three_nudge", Repeat: true, RoomID: "hall", Every: &every, Nudge: "Every-third nudge."}
	a := appWithTriggerWorld(t, []world.Trigger{one, repeat}, true)

	narr := make([]mock.Reply, 0, 6)
	quants := make([]mock.Reply, 0, 6)
	narr = append(narr, mock.Reply{Text: "Opening retried in the hall."})
	quants = append(quants, harness.QuantifierResult("hall", "", "aria"))
	for i := 1; i <= 5; i++ {
		narr = append(narr, mock.Reply{Text: "Narration " + string(rune('0'+i)) + "."})
		quants = append(quants, harness.QuantifierResult("", "", "aria"))
	}
	a.Model.Queue("narration", narr...).Queue("quantifier", quants...)

	retryLast(t, a)
	openingNarr := a.RequestTexts("narration")
	if len(openingNarr) != 1 || strings.Contains(openingNarr[0], "<Nudge>") {
		t.Fatalf("opening Retry at the gate held Nudge:\n%v", openingNarr)
	}
	openingID := a.Last().ID
	if got := a.Last().State.NarrationCount; got != 1 {
		t.Fatalf("after opening Retry narration_count = %d, want 1", got)
	}
	if got := a.Last().State.CurrentRoomID; got != "hall" {
		t.Fatalf("after opening Retry room = %q, want hall", got)
	}
	switchSwipe(t, a, openingID, 0)
	if got := a.Last().State.NarrationCount; got != 0 {
		t.Fatalf("authored opening Swipe narration_count = %d, want 0", got)
	}
	switchSwipe(t, a, openingID, 1)
	if got := a.Last().State.NarrationCount; got != 1 {
		t.Fatalf("Retry opening Swipe narration_count = %d, want 1", got)
	}

	var users []string
	labels := []string{"action 1", "action 2", "action 3", "action 4", "action 4 retry"}
	submit := func(label string, act func()) {
		before := len(a.RequestTexts("narration"))
		act()
		after := a.RequestTexts("narration")
		if len(after) != before+1 {
			t.Fatalf("%s made %d narration requests, want 1", label, len(after)-before)
		}
		users = append(users, after[len(after)-1])
	}
	submit("action 1", func() { a.Run("action one") })
	submit("action 2", func() { a.Run("action two") })
	submit("action 3", func() { a.Run("action three") })
	submit("action 4", func() { a.Run("action four") })
	if got := a.Last().State.NarrationCount; got != 5 {
		t.Fatalf("after action 4 narration_count = %d, want 5", got)
	}
	submit("action 4 retry", func() { retryLast(t, a) })
	if got := a.Last().State.NarrationCount; got != 5 {
		t.Fatalf("after Retry narration_count = %d, want 5 (Retry must not count twice)", got)
	}
	if got := a.Last().SwipeCount; got != 2 {
		t.Fatalf("action 4 SwipeCount = %d, want 2", got)
	}
	want := []struct{ one, every bool }{
		{true, true},   // action 1: count 1, both first show
		{false, false}, // action 2: count 2
		{false, false}, // action 3: count 3
		{false, true},  // action 4: count 4, 4-1 is a multiple of 3
		{false, true},  // Retry action 4: same starting state count 4
	}
	for i, user := range users {
		gotOne := strings.Contains(user, "One-shot nudge.")
		gotEvery := strings.Contains(user, "Every-third nudge.")
		if gotOne != want[i].one || gotEvery != want[i].every {
			t.Errorf("%s: one=%v every=%v, want one=%v every=%v\n%s",
				labels[i], gotOne, gotEvery, want[i].one, want[i].every, user)
		}
	}
	// The next Message would start from the Retry's Swipe, so it keeps the first count of the nudge.
	if got := a.Last().State.NudgeFirstShown["every_three_nudge"]; got != 1 {
		t.Fatalf("after Retry nudge_first_shown = %d, want 1", got)
	}
}

func TestANudgeThatCanNeverBeDueIsWarned(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	never := 0
	a := harness.New(t,
		harness.WithSeed(triggerSeed(world.Trigger{Key: "whisper", Nudge: "A whisper.", Every: &never})),
		harness.WithLog(slog.New(slog.NewTextHandler(&log, nil))),
	)
	a.Model.Queue("narration", mock.Reply{Text: "You walk."})

	a.Run("walk")

	if !strings.Contains(log.String(), "every must be at least 1\" game=1 trigger_key=whisper\n") {
		t.Errorf("no warning names the Game and the Trigger:\n%s", &log)
	}
}
