package scenarios_test

import (
	"context"
	"errors"
	"slices"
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

func firstMeetingTrigger(key ident.TriggerKey, charID ident.CharacterID, name, direction string) world.Trigger {
	return world.Trigger{
		Key:         key,
		CharacterID: charID,
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
		Narration:   &world.TriggerNarration{Name: name, Direction: direction},
	}
}

func firstMeetingSeed(charID ident.CharacterID, charName string, tr world.Trigger) func(*ports.Shipped) {
	return func(s *ports.Shipped) {
		s.Worlds[0].Characters = append(s.Worlds[0].Characters, world.Character{
			ID:        charID,
			WorldKey:  s.Worlds[0].Key,
			CardSheet: world.CardSheet{Name: charName},
		})
		s.Worlds[0].Scenarios[0].Characters = nil
		s.Worlds[0].Triggers = append(s.Worlds[0].Triggers, tr)
	}
}

func eventHeadersOf(rows []story.Row) []string {
	var headers []string
	for _, r := range rows {
		if r.Kind == story.MessageEventNarration && r.EventHeader != "" {
			headers = append(headers, r.EventHeader)
		}
	}
	return headers
}

// [docs/specs/actions.md] SCENARIO: 3
func TestQuantifierCharacterFiresTrigger(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you warmly.")
	a := harness.New(t, harness.WithSeed(firstMeetingSeed("character_1", "Test Character", tr)))
	a.Model.Queue("narration",
		mock.Reply{Text: "The main narration."},
		mock.Reply{Text: "The Character greets you warmly."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
	)

	a.Run("enter the shop")

	rows := a.Rows()
	headers := eventHeadersOf(rows)
	if !slices.Contains(headers, "Greeting") {
		t.Fatalf("event headers = %v, want Greeting", headers)
	}
	if got := a.Narrations(); got < 3 {
		t.Fatalf("narration count = %d, want >= 3 (opening + main + event)", got)
	}
	entries := storyLogEntries(a)
	hasRenderedEvent := false
	for _, e := range entries {
		if e.Event == "Greeting" {
			hasRenderedEvent = true
			break
		}
	}
	if !hasRenderedEvent {
		t.Fatalf("story-log missing Greeting event header: %+v", entries)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 5
func TestTriggerContinuationRerunsQuantifierAndDetectsNewCharacter(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("meet_shopkeeper", "shopkeeper", "Shopkeeper", "The shopkeeper waves.")
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		firstMeetingSeed("shopkeeper", "Shopkeeper Sarah", tr)(s)
		s.Worlds[0].Characters = append(s.Worlds[0].Characters, world.Character{
			ID:        "gabriella",
			WorldKey:  s.Worlds[0].Key,
			CardSheet: world.CardSheet{Name: "Gabriella"},
		})
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You step into the shop."},
		mock.Reply{Text: "Gabriella emerges from the shadows."},
	).Queue("quantifier",
		harness.QuantifierResult("", ""),
		harness.QuantifierResult("", "", "gabriella"),
	)

	a.Run("enter shop")

	dbg := readDebugState(t, a)
	if !slices.Contains(dbg.CharactersPresent, "gabriella") {
		t.Fatalf("characters_present = %v, want gabriella", dbg.CharactersPresent)
	}
	last := a.Last()
	enc, ok := last.State.Encounters["gabriella"]
	if !ok || enc.TimesMet != 1 {
		t.Fatalf("gabriella encounter = %+v (ok=%v), want times_met=1", enc, ok)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 7
func TestOneShotTriggerDoesNotRefireOnSecondAction(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greet_shopkeeper", "shopkeeper", "Shopkeeper Sarah", "The shopkeeper greets you.")
	a := harness.New(t, harness.WithSeed(firstMeetingSeed("shopkeeper", "Shopkeeper Sarah", tr)))
	a.Model.Queue("narration",
		mock.Reply{Text: "The shopkeeper greets you."},
		mock.Reply{Text: "The shopkeeper greets you warmly."},
		mock.Reply{Text: "The shopkeeper greets you again."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "shopkeeper"),
		harness.QuantifierResult("", "", "shopkeeper"),
		harness.QuantifierResult("", "", "shopkeeper"),
	)

	a.Run("talk to shopkeeper")
	a.Run("talk to shopkeeper")

	headers := eventHeadersOf(a.Rows())
	if len(headers) > 1 || len(headers) == 0 {
		t.Fatalf("event headers = %v, want exactly 1 event Narration", headers)
	}
	requireIdle(t, a)
}

// [docs/specs/actions.md] SCENARIO: 8
func TestRegionScopedTriggerFiresInAuthoredAndAddedRoomsOfRegion(t *testing.T) {
	t.Parallel()
	t.Run("authored and inherited rooms", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
			w := &s.Worlds[0]
			w.Map.Regions = []world.Region{
				{ID: "mall", Name: "Mall", Rooms: []world.Room{{ID: "fountain", Name: "Fountain", Description: "A stone fountain."}}},
				{ID: "valley", Name: "Valley", Rooms: []world.Room{{ID: "valley_road", Name: "Valley Road", Description: "A winding road."}}},
			}
			w.Scenarios[0].StartingRoomID = "fountain"
			w.Scenarios[0].Characters = nil
			w.Triggers = []world.Trigger{
				{
					Key:       "valley_arrival",
					RegionID:  "valley",
					Narration: &world.TriggerNarration{Name: "Valley Arrival", Direction: "Cold wind sweeps the valley."},
				},
				{
					Key:       "valley_echo",
					RegionID:  "valley",
					Repeat:    true,
					Narration: &world.TriggerNarration{Name: "Valley Echo", Direction: "Distant hum in the valley."},
				},
			}
		}))
		a.Model.Queue("narration",
			mock.Reply{Text: "You reach the valley road."},
			mock.Reply{Text: "A cold wind greets you."},
			mock.Reply{Text: "You slip into an old shed."},
			mock.Reply{Text: "The hum reaches even inside the shed."},
			mock.Reply{Text: "You head back to the mall."},
		).Queue("quantifier",
			harness.QuantifierResult("valley_road", ""),
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("Old Shed", "A rusted shed."),
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("fountain", ""),
		)

		a.Run("walk to valley")
		a.Run("enter old shed")
		added := a.Last().State.AddedRooms["added_old_shed"]
		if added.RegionID != "valley" {
			t.Fatalf("added room RegionID = %q, want valley (%+v)", added.RegionID, added)
		}
		a.Run("return to mall")

		headers := eventHeadersOf(a.Rows())
		want := []string{"Valley Arrival", "Valley Echo"}
		if !slices.Equal(headers, want) {
			t.Fatalf("event headers = %v, want %v", headers, want)
		}
		requireIdle(t, a)
	})

	t.Run("quantifier named region", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t,
			harness.WithSeed(twoRegionsSeed),
			harness.WithSeed(triggerSeed(world.Trigger{
				Key: "valley_bell", RegionID: "valley",
				Narration: &world.TriggerNarration{Name: "Bell", Direction: "A bell tolls in the valley."},
			})),
		)
		a.Model.Queue("narration", mock.Reply{Text: "You walk."}, mock.Reply{Text: "A bell tolls."}).
			Queue("quantifier",
				moveWithRegion("Guard Shack", `,"new_room_region":"valley"`),
				moveWithRegion("Bell Tower", `,"new_room_region":"mall"`),
			)

		a.Run("go to the guard shack")

		last := a.Last()
		if last.Kind != story.MessageEventNarration {
			t.Fatalf("the last Message is %s, want the event Narration", last.Kind)
		}
		if got := last.State.AddedRooms["added_guard_shack"].RegionID; got != "valley" {
			t.Errorf("Region of the first added Room = %q, want valley", got)
		}
		if got := last.State.AddedRooms["added_bell_tower"].RegionID; got != "mall" {
			t.Errorf("Region of the Room that the event added = %q, want mall", got)
		}
		var narrationCalls int
		for _, req := range a.Model.Requests() {
			if mock.KindOf(req) == "narration" {
				narrationCalls++
			}
		}
		if narrationCalls != 2 {
			t.Fatalf("narration model calls = %d, want 2 (Action + Event)", narrationCalls)
		}
		log := storyLogEntries(a)
		if action, event := log[len(log)-2], log[len(log)-1]; action.Location != "Guard Shack" || event.Location != "Bell Tower" || event.Event != "Bell" {
			t.Fatalf("story-log headers = (%q, %q) / (%q, %q)", action.Location, action.Event, event.Location, event.Event)
		}
		if dbg := readDebugState(t, a); dbg.CurrentRoomID != "added_bell_tower" {
			t.Fatalf("debug state CurrentRoomID = %q, want added_bell_tower", dbg.CurrentRoomID)
		}
		if m := rmMap(t, a); m.Title != "Mall" {
			t.Fatalf("Room map Title = %q, want Mall (Region of added_bell_tower)", m.Title)
		}
	})
}

// [docs/specs/actions.md] SCENARIO: 9
func TestLoadOnlyAndMultiMatchTriggers(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Triggers = []world.Trigger{
			{Key: "silent_load"},
			{Key: "first_event", Narration: &world.TriggerNarration{Name: "First Event", Direction: "First event happens."}},
			{Key: "second_event", Narration: &world.TriggerNarration{Name: "Second Event", Direction: "Second event happens."}},
		}
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You look around."},
		mock.Reply{Text: "First event strikes."},
		mock.Reply{Text: "You look again."},
		mock.Reply{Text: "Second event strikes."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
	)

	a.Run("look")

	if got := eventHeadersOf(a.Rows()); !slices.Equal(got, []string{"First Event"}) {
		t.Fatalf("event headers after first Action = %v, want [First Event]", got)
	}
	dbg := readObjDebug(t, a)
	if !slices.Contains(dbg.FiredTriggers, "silent_load") ||
		!slices.Contains(dbg.FiredTriggers, "first_event") ||
		slices.Contains(dbg.FiredTriggers, "second_event") {
		t.Fatalf("fired_triggers after first Action = %v", dbg.FiredTriggers)
	}

	a.Run("look again")

	if got := eventHeadersOf(a.Rows()); !slices.Equal(got, []string{"First Event", "Second Event"}) {
		t.Fatalf("event headers after second Action = %v, want [First Event Second Event]", got)
	}
}

// [docs/specs/actions.md] SCENARIO: 21
func TestTriggerNarrationFailurePreservesMainAndReportsError(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you.")
	a := harness.New(t, harness.WithSeed(firstMeetingSeed("character_1", "Test Character", tr)))
	a.Model.Queue("narration",
		mock.Reply{Text: "Main narration preserved."},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrParse, Detail: "bad json"}},
	).Queue("quantifier", harness.QuantifierResult("", "", "character_1"))

	a.Run("examine the character")

	harness.CheckFailed(t, a.Status(), "The event narration failed.", "The language model's answer could not be read.")
	rows := a.Rows()
	last := rows[len(rows)-1]
	if last.Kind != story.MessageNarration || last.Text != "Main narration preserved." {
		t.Fatalf("last row = %+v, want main Narration preserved", last)
	}
	logHTML := a.Screen("story-log")
	if lastSlice := entrySlice(logHTML, last.ID); !strings.Contains(lastSlice, "retrigger-btn") {
		t.Fatalf("last entry missing .retrigger-btn:\n%s", lastSlice)
	}
	entries := logEntries(logHTML)
	if len(entries) == 0 || !strings.Contains(entries[len(entries)-1].Text, "Main narration preserved.") {
		t.Fatalf("story-log last entry = %+v, want Main narration preserved.", entries)
	}
}

// [docs/specs/options.md] SCENARIO: 17
func TestOptionsRunFollowsFailedEventNarration(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you.")
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		alwaysOnSeed(s)
		firstMeetingSeed("character_1", "Test Character", tr)(s)
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You examine the guard."},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrParse, Detail: "bad event output"}},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "character_1"),
	).Queue("options", mock.Reply{Text: setA})

	a.Run("examine the character")

	d := currentDock(t, a)
	if !slices.Equal(d.Offered, setAItems) || d.Failure != nil {
		t.Fatalf("dock = %+v, want %v with no failure", d, setAItems)
	}
	dockHTML := a.Screen("options-dock")
	if !strings.Contains(dockHTML, "options-strip") || dockNotice(dockHTML) != "" {
		t.Fatalf("options-dock = %s", dockHTML)
	}
	harness.CheckFailed(t, a.Status(), "The event narration failed.", "The language model's answer could not be read.")
}

// [docs/specs/options.md] SCENARIO: 19
func TestOptionsRunFollowsFailedEventTextSave(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you.")
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		alwaysOnSeed(s)
		firstMeetingSeed("character_1", "Test Character", tr)(s)
	}))
	eventGate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: "You examine the guard."},
		mock.Reply{Gate: eventGate, Text: "The guard greets you."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "character_1"),
	).Queue("options", mock.Reply{Text: setA})

	a.Act("examine the character")
	waitNarrationCalls(a, 2)
	a.Faults.Fail("AddEvent", errors.New("the message write failed"))
	close(eventGate)
	a.Done()
	a.Faults.Heal("AddEvent")

	d := currentDock(t, a)
	if !slices.Equal(d.Offered, setAItems) || d.Failure != nil {
		t.Fatalf("dock = %+v, want %v with no failure", d, setAItems)
	}
	if dockHTML := a.Screen("options-dock"); !strings.Contains(dockHTML, "options-strip") || dockNotice(dockHTML) != "" {
		t.Fatalf("options-dock = %s", dockHTML)
	}
	harness.CheckFailed(t, a.Status(), "The event narration failed.", "The new text could not be saved.")
}

// [docs/specs/options.md] SCENARIO: 27
func TestFailedEventNarrationKeepsSendLockedDuringOptionsAndSavesFailureLine(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you.")
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		alwaysOnSeed(s)
		firstMeetingSeed("character_1", "Test Character", tr)(s)
	}))
	optGate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: "Main narration."},
		mock.Reply{Err: errors.New("event call failed")},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "character_1"),
	).Queue("options", mock.Reply{Gate: optGate, Text: setB})

	a.Act("examine the guard")
	waitOptionsCalls(a, 1)

	sendCtrl := a.Screen("send-control")
	if strings.Contains(sendCtrl, "submit-btn") || !strings.Contains(sendCtrl, `id="stop-btn"`) {
		t.Fatalf("send-control during Options = %s", sendCtrl)
	}
	refused := a.Post("/action", harness.Command("second"))
	if refused.Code != 409 || !strings.Contains(refused.Body.String(), "Still thinking...") {
		t.Fatalf("second Action = %d %s, want 409 Still thinking...", refused.Code, refused.Body)
	}

	close(optGate)
	a.Done()

	d := currentDock(t, a)
	if !slices.Equal(d.Offered, setBItems) {
		t.Fatalf("dock = %v, want %v", d.Offered, setBItems)
	}
	if dockHTML := a.Screen("options-dock"); !strings.Contains(dockHTML, "Open the gate") {
		t.Fatalf("options-dock missing set B: %s", dockHTML)
	}
	harness.CheckFailed(t, a.Status(), "The event narration failed.", "The language model could not be reached.")
}

// [docs/specs/swipe_new.md] SCENARIO: 5
func TestMainRetryReevaluatesTriggers(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:         "shopkeeper_room2",
		CharacterID: "shopkeeper",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
		RoomID:      "room2",
		Narration:   &world.TriggerNarration{Name: "Shopkeeper Sarah", Direction: "The shopkeeper greets you."},
	}
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		harness.TwoRoomsSeed(false)(s)
		firstMeetingSeed("shopkeeper", "Shopkeeper Sarah", tr)(s)
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You walk around."},
		mock.Reply{Text: "You enter room2."},
		mock.Reply{Text: "The shopkeeper greets you."},
	).Queue("quantifier",
		harness.QuantifierResult("", ""),
		harness.QuantifierResult("room2", ""),
		harness.QuantifierResult("", ""),
	)

	a.Run("walk around")
	if got := eventHeadersOf(a.Rows()); len(got) != 0 {
		t.Fatalf("first action event headers = %v, want none", got)
	}

	retryLast(t, a)

	if got := eventHeadersOf(a.Rows()); !slices.Equal(got, []string{"Shopkeeper Sarah"}) {
		t.Fatalf("after retry event headers = %v, want [Shopkeeper Sarah]", got)
	}
	requireIdle(t, a)
}

// [docs/specs/swipe_new.md] SCENARIO: 23
func TestFailedRetryThatWroteNarrationKeepsAnalysisWorldState(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:         "shopkeeper_room2",
		CharacterID: "shopkeeper",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
		RoomID:      "room2",
		Narration:   &world.TriggerNarration{Name: "Shopkeeper Sarah", Direction: "The shopkeeper greets you."},
	}
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		harness.TwoRoomsSeed(false)(s)
		firstMeetingSeed("shopkeeper", "Shopkeeper Sarah", tr)(s)
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "You look around."},
		mock.Reply{Text: "You enter room2."},
		mock.Reply{Err: errors.New("event call down")},
	).Queue("quantifier",
		harness.QuantifierResult("", ""),
		harness.QuantifierResult("room2", ""),
	)

	a.Run("look")
	retryLast(t, a)

	harness.CheckFailed(t, a.Status(), "The event narration failed.", "The language model could not be reached.")
	if dbg := readDebugState(t, a); dbg.CurrentRoomID != "room2" {
		t.Fatalf("current_room_id = %q, want room2", dbg.CurrentRoomID)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 31
func TestRetryOfOpeningNarrationRunsQuantifierRulesAndOptions(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:       "gabriella_room2",
		RoomID:    "room2",
		Narration: &world.TriggerNarration{Name: "Gabriella", Direction: "Gabriella is here."},
	}
	seedOpening := func(alwaysOn bool) func(*ports.Shipped) {
		return func(s *ports.Shipped) {
			harness.TwoRoomsSeed(false)(s)
			firstMeetingSeed("gabriella", "Gabriella", tr)(s)
			s.Worlds[0].OptionsAlwaysOn = alwaysOn
		}
	}

	t.Run("always-on true runs Quantifier, Rules, Trigger event, and Options", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithSeed(seedOpening(true)))
		a.Model.Queue("narration",
			mock.Reply{Text: "A new opening."},
			mock.Reply{Text: "Gabriella is here."},
		).Queue("quantifier",
			harness.QuantifierResult("room2", "", "gabriella"),
			harness.QuantifierResult("", "", "gabriella"),
		).Queue("options", mock.Reply{Text: setA})

		opening := a.Rows()[0]
		if rec := a.Post("/swipe/new", msgForm(opening.ID)); rec.Code != 200 {
			t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body)
		}
		a.Done()

		rows := a.Rows()
		if rows[0].SwipeCount != 2 {
			t.Fatalf("opening SwipeCount = %d, want 2", rows[0].SwipeCount)
		}
		qReqs := a.RequestTexts("quantifier")
		if len(qReqs) == 0 || !strings.Contains(qReqs[0], "A new opening.") {
			t.Fatalf("quantifier did not read new opening Swipe: %v", qReqs)
		}
		dbg := readDebugState(t, a)
		if dbg.CurrentRoomID != "room2" || !slices.Contains(dbg.CharactersPresent, "gabriella") {
			t.Fatalf("debug state = %+v, want room2 and gabriella", dbg)
		}
		if len(rows) != 2 || rows[1].Kind != story.MessageEventNarration || rows[1].EventHeader != "Gabriella" {
			t.Fatalf("expected event Narration after opening, got %+v", rows)
		}
		if d := currentDock(t, a); !slices.Equal(d.Offered, setAItems) {
			t.Fatalf("dock = %v, want %v", d.Offered, setAItems)
		}
	})

	t.Run("always-on false skips Options and clears dock", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithSeed(seedOpening(false)))
		seedOffered(t, a, setBItems)
		a.Model.Queue("narration",
			mock.Reply{Text: "A new opening."},
			mock.Reply{Text: "Gabriella is here."},
		).Queue("quantifier",
			harness.QuantifierResult("room2", "", "gabriella"),
			harness.QuantifierResult("", "", "gabriella"),
		)

		opening := a.Rows()[0]
		if rec := a.Post("/swipe/new", msgForm(opening.ID)); rec.Code != 200 {
			t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body)
		}
		a.Done()

		if n := a.RequestsOf("options"); n != 0 {
			t.Fatalf("options calls = %d, want 0", n)
		}
		if d := currentDock(t, a); len(d.Offered) != 0 {
			t.Fatalf("dock offered = %v, want empty", d.Offered)
		}
		if dockHTML := a.Screen("options-dock"); strings.Contains(dockHTML, "options-strip") {
			t.Fatalf("options-dock rendered strip: %s", dockHTML)
		}
	})
}

// [docs/specs/failure_display.md] SCENARIO: 29
func TestFailedEventTextSaveMovesNoRoleHealth(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The guard greets you.")
	a := harness.New(t, harness.WithSeed(firstMeetingSeed("character_1", "Test Character", tr)))
	eventGate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: "You examine the guard."},
		mock.Reply{Gate: eventGate, Text: "The guard greets you."},
	).Queue("quantifier", harness.QuantifierResult("", "", "character_1"))

	a.Act("examine the character")
	waitNarrationCalls(a, 2)
	a.Faults.Fail("AddEvent", errors.New("the message write failed"))
	close(eventGate)
	a.Done()
	a.Faults.Heal("AddEvent")

	harness.CheckFailed(t, a.Status(), "The event narration failed.", "The new text could not be saved.")
	if got := a.Narrations(); got != 2 {
		t.Fatalf("narrations = %d, want 2 (opening + main)", got)
	}
	healths, err := a.Reader.RoleHealthAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	byRole := make(map[failure.Role]bool, len(healths))
	for _, h := range healths {
		if h.HasCalls && h.FailureID != 0 && h.LastError == "" {
			byRole[h.Role] = true
		}
	}
	for _, role := range []failure.Role{failure.Narrator, failure.Quantifier, failure.Trigger} {
		if !byRole[role] {
			t.Fatalf("role %s health = %+v, want recorded call with no error", role, healths)
		}
	}
	banner := a.Screen("failure-banner")
	if harness.BannerLines(banner) != 0 || strings.Contains(banner, "error-disclosure") {
		t.Fatalf("unexpected failure banner: %s", banner)
	}
}

// [docs/specs/games.md] SCENARIO: 11
func TestNewGameFromScenarioWithFiredTriggersStartsMarkedFired(t *testing.T) {
	t.Parallel()
	w := harness.NewWorld("chapter_three", "Chapter Three", "novel")
	w.Scenarios = []world.Scenario{{
		ID:             "ch3",
		Name:           "Day 2",
		Description:    "Later chapter.",
		StartingRoomID: "start",
		Text:           "You wake up.",
		FiredTriggers:  []ident.TriggerKey{"ch1_intro"},
	}}
	w.Triggers = []world.Trigger{{
		Key:       "ch1_intro",
		Narration: &world.TriggerNarration{Name: "Chapter 1 Intro", Direction: "Should not fire again."},
	}}
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{w},
		[]world.Persona{harness.NewPersona("free_hero", "Free Hero", "")},
	))

	rec := a.Post("/games", harness.CreateForm(t, a, "chapter_three", "free_hero"))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST /games = %d %q", rec.Code, rec.Body)
	}
	a.Game = initialGame(t, a)

	dbg := readObjDebug(t, a)
	if !slices.Contains(dbg.FiredTriggers, "ch1_intro") {
		t.Fatalf("fired_triggers = %v, want ch1_intro", dbg.FiredTriggers)
	}

	a.Model.Queue("narration", mock.Reply{Text: "Morning breaks quietly."}).
		Queue("quantifier", harness.QuantifierResult("", ""))
	a.Run("look around")

	if got := eventHeadersOf(a.Rows()); len(got) != 0 {
		t.Fatalf("already-fired Trigger fired on Action: %v", got)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 17
func TestEventNarrationCallShowsStoryMemory(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you warmly.")
	a := newStoryMemoryApp(t, memShapeOneCut, harness.WithSeed(firstMeetingSeed("character_1", "Test Character", tr)))
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration",
			mock.Reply{Text: "You look around."},
			mock.Reply{Text: "The Character greets you warmly."},
		).
		Queue("quantifier",
			harness.QuantifierResult("", "", "character_1"),
			harness.QuantifierResult("", "", "character_1"),
		)

	calls := callsOfAction(a, "look")

	var eventCall *ports.ModelRequest
	for i := range calls {
		if mock.KindOf(calls[i]) == "narration" && strings.Contains(reqUserPrompt(calls[i]), "The Character greets you warmly.") {
			eventCall = &calls[i]
			break
		}
	}
	if eventCall == nil {
		t.Fatalf("missing event Narration call in %v", kindsOf(calls))
	}
	block, ok := narratorMemoryBlock(*eventCall)
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("event Narration prompt missing story memory %q: ok=%v\n%s", memFirstEntry, ok, reqUserPrompt(*eventCall))
	}
}

// [docs/specs/story_memory.md] SCENARIO: 25
func TestJobEndingWithFailureLineWritesNothingAhead(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you.")
	a := newStoryMemoryApp(t, memShapeNearACut, harness.WithSeed(firstMeetingSeed("character_1", "Test Character", tr)))
	a.Model.Queue("narration",
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Err: errors.New("event backend down")},
	).Queue("quantifier", harness.QuantifierResult("", "", "character_1"))

	calls := callsOfAction(a, "look")

	harness.CheckFailed(t, a.Status(), "The event narration failed.", "The language model could not be reached.")
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier", "narration"}) {
		t.Fatalf("calls = %v, want [narration quantifier narration] with no write-ahead", got)
	}
	if got := writerCalls(calls); len(got) != 0 {
		t.Fatalf("unexpected story memory writer calls: %d", len(got))
	}
}
