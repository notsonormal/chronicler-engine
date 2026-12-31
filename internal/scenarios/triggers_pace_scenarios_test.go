package scenarios_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func setGamePace(t *testing.T, a *harness.App, nudges story.NudgesMode, events story.EventsMode) {
	t.Helper()
	g, err := a.Store.Game(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	form := settingsFormValues(g)
	form.Set("nudges", string(nudges))
	form.Set("events", string(events))
	postExpectEmpty200(t, a, "/games/"+a.Game.String()+"/settings", form)
}

func paceSeed(triggers []world.Trigger) func(*ports.Shipped) {
	return func(s *ports.Shipped) {
		s.Worlds[0].Lorebook.Entries = append(s.Worlds[0].Lorebook.Entries, world.LoreEntry{
			Key: "bell_lore", Name: "Bell Lore", Text: "The bronze bell wakes the keep.", Mode: world.LoadKeyed, Keys: []string{"bronze bell"},
		})
		s.Worlds[0].Objectives = []world.Objective{
			{Key: "obj1", Name: "Obj 1", Direction: "Wait in the hall.", DoneBy: "ev_first"},
			{Key: "obj2", Name: "Obj 2", Direction: "Climb to the roof.", Needs: []ident.ObjectiveKey{"obj1"}},
		}
		s.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"obj1"}
		s.Worlds[0].Triggers = append(s.Worlds[0].Triggers, triggers...)
	}
}

// [docs/specs/triggers.md] SCENARIO: 16
func TestNudgesAndEventsModesControlPromptsAndFiring(t *testing.T) {
	t.Parallel()
	afterTwo := 2
	everyTwo := 2
	triggers := []world.Trigger{
		{Key: "n_once", Objective: "obj1", After: &afterTwo, Nudge: "Notice the keyhole."},
		{Key: "n_rep", Objective: "obj1", After: &afterTwo, Every: &everyTwo, Nudge: "The clock ticks."},
		{
			Key:       "ev_after",
			Objective: "obj1",
			After:     &afterTwo,
			Narration: &world.TriggerNarration{Name: "Early Bell", Direction: "The bell rings."},
		},
	}

	// Nudges=Off: no Nudge reaches the narrator prompt across 3 Actions.
	a := harness.New(t, harness.WithSeed(paceSeed(triggers)))
	setGamePace(t, a, story.NudgesOff, story.EventsNormal)
	for range 3 {
		a.Model.Queue("narration", mock.Reply{Text: "Quiet hall."}).
			Queue("quantifier", harness.QuantifierResult("", "", "ann"))
		a.Run("look")
	}
	for _, prompt := range a.RequestTexts("narration") {
		if strings.Contains(prompt, "Notice the keyhole.") || strings.Contains(prompt, "The clock ticks.") {
			t.Fatalf("Nudges=off leaked Nudge into prompt:\n%s", prompt)
		}
	}

	// Nudges=Instant & Events=Instant: ignores after=2 on Turn 1 while keeping every=2.
	b := harness.New(t, harness.WithSeed(paceSeed(triggers)))
	setGamePace(t, b, story.NudgesInstant, story.EventsInstant)
	b.Model.Queue("narration",
		mock.Reply{Text: "Turn 1 main."},
		mock.Reply{Text: "The bell rings right away."},
		mock.Reply{Text: "Turn 2 main."},
		mock.Reply{Text: "Turn 3 main."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
	)
	b.Run("look")
	b.Run("listen")
	b.Run("wait")

	rows := b.Rows()
	if len(rows) < 4 || rows[3].Kind != story.MessageEventNarration || rows[3].EventHeader != "Early Bell" {
		t.Fatalf("Events=instant did not fire ev_after on first Action: %+v", rows)
	}
	prompts := b.RequestTexts("narration")
	// prompts[0]=Turn 1 main, prompts[1]=ev_after, prompts[2]=Turn 2 main, prompts[3]=Turn 3 main
	if !strings.Contains(prompts[0], "Notice the keyhole.") || !strings.Contains(prompts[0], "The clock ticks.") {
		t.Fatalf("Turn 1 with Nudges=instant missing nudges:\n%s", prompts[0])
	}
	if strings.Contains(prompts[2], "Notice the keyhole.") || strings.Contains(prompts[2], "The clock ticks.") {
		t.Fatalf("Turn 2 showed one-shot or off-cadence repeating nudge:\n%s", prompts[2])
	}
	if strings.Contains(prompts[3], "Notice the keyhole.") || !strings.Contains(prompts[3], "The clock ticks.") {
		t.Fatalf("Turn 3 did not repeat n_rep on every=2:\n%s", prompts[3])
	}
}

// [docs/specs/triggers.md] SCENARIO: 17
func TestManualEventsRenderButtonsAndFireViaHttp(t *testing.T) {
	t.Parallel()
	afterThree := 3
	triggers := []world.Trigger{
		{
			Key:       "ev_first",
			Objective: "obj1",
			After:     &afterThree,
			RoomID:    "room_1",
			Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}},
			Narration: &world.TriggerNarration{Name: "Bell Tolls", Direction: "The bell tolls loudly."},
		},
		{
			Key:       "ev_second",
			RoomID:    "room_1",
			Narration: &world.TriggerNarration{Name: "", Direction: "The iron gate creaks."},
		},
		{
			Key:       "ev_room2",
			RoomID:    "room2",
			Narration: &world.TriggerNarration{Name: "Room2 Wind", Direction: "Wind blows across room2."},
		},
	}
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)), harness.WithSeed(paceSeed(triggers)))
	setGamePace(t, a, story.NudgesNormal, story.EventsManual)

	readyHTML := a.Screen("ready-events")
	for _, want := range []string{`hx-post="/events/trigger"`, `data-trigger="ev_first"`, `Bell Tolls`, `data-trigger="ev_second"`, `ev_second`} {
		if !strings.Contains(readyHTML, want) {
			t.Fatalf("ready-events missing %q:\n%s", want, readyHTML)
		}
	}
	if strings.Contains(readyHTML, "ev_room2") || strings.Contains(readyHTML, "Room2 Wind") {
		t.Fatalf("ready-events leaked other Room trigger:\n%s", readyHTML)
	}
	if strings.Contains(readyHTML, " disabled") {
		t.Fatalf("idle ready-events disabled:\n%s", readyHTML)
	}

	// Normal Action in Manual mode fires no automatic event.
	a.Model.Queue("narration", mock.Reply{Text: "Quiet hall."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	a.Run("look")
	if rows := a.Rows(); rows[len(rows)-1].Kind == story.MessageEventNarration {
		t.Fatalf("Manual mode auto-fired event: %+v", rows)
	}

	// Fire first ready event via HTTP.
	lastID := a.Last().ID
	a.Model.Queue("narration", mock.Reply{Text: "The bronze bell tolls."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	rec := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(lastID)}, "trigger": {"ev_first"}})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST /events/trigger ev_first = %d %q", rec.Code, rec.Body)
	}
	a.Done()

	last := a.Last()
	if last.Kind != story.MessageEventNarration || last.EventHeader != "Bell Tolls" {
		t.Fatalf("last after ev_first = kind=%v header=%q", last.Kind, last.EventHeader)
	}
	evReqs := a.RequestTexts("narration")
	if !strings.Contains(evReqs[len(evReqs)-1], "The bronze bell wakes the keep.") {
		t.Fatalf("manual event prompt missing loaded lore:\n%s", evReqs[len(evReqs)-1])
	}
	if last.State.Objectives["obj1"].Status != story.ObjectiveDone || last.State.Objectives["obj2"].Status != story.ObjectiveCurrent {
		t.Fatalf("objectives after ev_first done_by = %+v", last.State.Objectives)
	}

	afterFirst := a.Screen("ready-events")
	if strings.Contains(afterFirst, "ev_first") || !strings.Contains(afterFirst, "ev_second") || strings.Contains(afterFirst, " disabled") {
		t.Fatalf("ready-events after ev_first = %s", afterFirst)
	}

	// Fire second ready event back-to-back after the first event Narration.
	a.Model.Queue("narration", mock.Reply{Text: "The iron gate creaks open."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	rec2 := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(last.ID)}, "trigger": {"ev_second"}})
	if rec2.Code != http.StatusOK || rec2.Body.Len() != 0 {
		t.Fatalf("POST /events/trigger ev_second = %d %q", rec2.Code, rec2.Body)
	}
	a.Done()
	if got := a.Last(); got.Kind != story.MessageEventNarration {
		t.Fatalf("last after ev_second = %+v", got)
	}
	if afterSecond := a.Screen("ready-events"); strings.Contains(afterSecond, "ready-event-btn") {
		t.Fatalf("ready-events after both fired should be empty: %s", afterSecond)
	}

	// Move to room2 so ev_room2 becomes ready, then switch to Normal -> ready-events disappears.
	a.Model.Queue("narration", mock.Reply{Text: "You walk into room2."}).
		Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	a.Run("walk to room2")
	if !strings.Contains(a.Screen("ready-events"), "ev_room2") {
		t.Fatalf("expected ev_room2 in room2 under Manual mode")
	}
	setGamePace(t, a, story.NudgesNormal, story.EventsNormal)
	if got := a.Screen("ready-events"); strings.Contains(got, "ready-event-btn") {
		t.Fatalf("ready-events did not hide after switching to Normal: %s", got)
	}
}

// [docs/specs/triggers.md] SCENARIO: 18
func TestManualEventsDisableWhileBusyAndRefuseInvalidRequests(t *testing.T) {
	t.Parallel()
	triggers := []world.Trigger{
		{
			Key:       "ev_room1",
			RoomID:    "room_1",
			Narration: &world.TriggerNarration{Name: "Room1 Bell", Direction: "Bell rings."},
		},
		{
			Key:       "ev_room2",
			RoomID:    "room2",
			Narration: &world.TriggerNarration{Name: "Room2 Wind", Direction: "Wind blows."},
		},
	}
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)), harness.WithSeed(paceSeed(triggers)))
	setGamePace(t, a, story.NudgesNormal, story.EventsManual)
	lastID := a.Last().ID

	// Busy state disables buttons and refuses POST /events/trigger with 409.
	release := a.Held("look", mock.Reply{Text: "You look around."})
	busyScreen := a.Screen("ready-events")
	if !strings.Contains(busyScreen, `data-trigger="ev_room1"`) || !strings.Contains(busyScreen, " disabled>") {
		t.Fatalf("busy ready-events not disabled:\n%s", busyScreen)
	}
	busyPost := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(lastID)}, "trigger": {"ev_room1"}})
	if lines := errorLines(t, busyPost.Body.String()); busyPost.Code != http.StatusConflict || len(lines) != 2 ||
		lines[0] != "The Game is busy, so the event was not started." || lines[1] != "Still thinking..." {
		t.Fatalf("busy POST /events/trigger = %d %q", busyPost.Code, lines)
	}
	release()
	a.Done()

	// Leaving the Room removes ev_room1 and refuses it with 400.
	a.Model.Queue("narration", mock.Reply{Text: "You walk into room2."}).
		Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	a.Run("walk to room2")
	newLast := a.Last().ID
	room2Screen := a.Screen("ready-events")
	if strings.Contains(room2Screen, "ev_room1") || !strings.Contains(room2Screen, "ev_room2") {
		t.Fatalf("ready-events after moving to room2 = %s", room2Screen)
	}
	notReady := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(newLast)}, "trigger": {"ev_room1"}})
	if notReady.Code != http.StatusBadRequest || !strings.Contains(notReady.Body.String(), "The event was not started: That event is not ready.") {
		t.Fatalf("not-ready POST /events/trigger = %d %s", notReady.Code, notReady.Body)
	}

	// Stale Message ID refuses with 409 ReasonLastChanged.
	stale := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(lastID)}, "trigger": {"ev_room2"}})
	if stale.Code != http.StatusConflict || !strings.Contains(stale.Body.String(), "The last Message changed, so the event was not started.") {
		t.Fatalf("stale POST /events/trigger = %d %s", stale.Code, stale.Body)
	}

	// Missing trigger key refuses with 400.
	noTrig := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(newLast)}})
	if noTrig.Code != http.StatusBadRequest || !strings.Contains(noTrig.Body.String(), "The event was not started: No event was named.") {
		t.Fatalf("missing trigger POST /events/trigger = %d %s", noTrig.Code, noTrig.Body)
	}

	// Narrator failure keeps prior state and keeps button ready.
	a.Model.Queue("narration", mock.Reply{Err: errors.New("backend down")})
	if rec := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(newLast)}, "trigger": {"ev_room2"}}); rec.Code != http.StatusOK {
		t.Fatalf("accepted failing manual event = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	if !strings.Contains(a.Status(), "The event narration failed.") {
		t.Fatalf("expected failed event status, got %s", a.Status())
	}
	if !strings.Contains(a.Screen("ready-events"), `data-trigger="ev_room2"`) {
		t.Fatalf("button missing after failed manual event")
	}

	// Typed Input as last Message refuses with 400.
	var inputID ident.MessageID
	st := a.Last().State
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Wait.", State: st}})
		if e == nil {
			inputID = ids[0]
		}
		return e
	}); err != nil {
		t.Fatal(err)
	}
	afterInput := a.Post("/events/trigger", url.Values{"message": {fmt.Sprint(inputID)}, "trigger": {"ev_room2"}})
	if afterInput.Code != http.StatusBadRequest || !strings.Contains(afterInput.Body.String(), "The event was not started: The last Message is a typed Input.") {
		t.Fatalf("typed input POST /events/trigger = %d %s", afterInput.Code, afterInput.Body)
	}
	if strings.Contains(a.Screen("ready-events"), "ready-event-btn") {
		t.Fatalf("ready-events should be empty after typed Input: %s", a.Screen("ready-events"))
	}
}
