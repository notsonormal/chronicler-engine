package scenarios_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func eventAfterAction(t *testing.T) *harness.App {
	t.Helper()
	a := harness.New(t,
		harness.WithSeed(harness.TwoRoomsSeed(false)),
		harness.WithSeed(triggerSeed(world.Trigger{
			Key: "omen", Narration: &world.TriggerNarration{Name: "Omen", Direction: "A bell tolls."},
		})),
	)
	a.Model.Queue("narration", mock.Reply{Text: "You wait."}, mock.Reply{Text: "The bell draws you on."}).
		Queue("quantifier", harness.QuantifierResult("", ""), harness.QuantifierResult("room2", ""))
	a.Run("wait")
	return a
}

// [docs/specs/actions.md] SCENARIO: 44
func TestEventNarrationThatMovesPlayerRecordsMoveOnItself(t *testing.T) {
	t.Parallel()
	a := eventAfterAction(t)
	if got := a.Last().State.CurrentRoomID; got != "room2" {
		t.Fatalf("player stands in %q, want room2", got)
	}
	log := storyLogEntries(a)
	if action, event := log[len(log)-2], log[len(log)-1]; action.Location != "" || event.Location != "Room room2" {
		t.Fatalf("room headers = %q, %q; want none, then Room room2", action.Location, event.Location)
	}

	a.Model.Queue("narration", mock.Reply{Text: "You look."}).Queue("quantifier", harness.QuantifierResult("", ""))
	a.Run("look")
	log = storyLogEntries(a)
	if got := log[len(log)-1].Location; got != "" {
		t.Fatalf("Narration after the event shows the room %q, want none", got)
	}
}

// [docs/specs/story_log.md] SCENARIO: 28
func TestEventNarrationThatChangesRoomShowsRoomAndEvent(t *testing.T) {
	t.Parallel()
	log := storyLogEntries(eventAfterAction(t))
	if got := log[len(log)-1]; got.Location != "Room room2" || got.Event != "Omen" {
		t.Fatalf("event Narration headers = room %q, event %q", got.Location, got.Event)
	}
}

// [docs/specs/swipe_new.md] SCENARIO: 32
func TestEventRetryThatMovesPlayerHoldsUntilSwipeBack(t *testing.T) {
	t.Parallel()
	a := harness.New(t,
		harness.WithSeed(harness.TwoRoomsSeed(false)),
		harness.WithSeed(triggerSeed(world.Trigger{
			Key: "ambush", RoomID: "room2", Narration: &world.TriggerNarration{Name: "Ambush", Direction: "A guard."},
		})),
	)
	a.Model.Queue("narration",
		mock.Reply{Text: "You enter."}, mock.Reply{Text: "A guard steps out."}, mock.Reply{Text: "The guard drags you back."},
	).Queue("quantifier",
		harness.QuantifierResult("room2", ""), harness.QuantifierResult("", ""), harness.QuantifierResult("room_1", ""),
	)
	a.Run("enter room2")
	ev := a.Last()
	retryLast(t, a)

	stands := func(want ident.RoomID) {
		t.Helper()
		if got := readDebugState(t, a).CurrentRoomID; got != string(want) {
			t.Fatalf("player stands in %q, want %q", got, want)
		}
	}
	stands("room_1")
	switchSwipe(t, a, ev.ID, 0)
	stands("room2")
	switchSwipe(t, a, ev.ID, 1)
	stands("room_1")
}

// [docs/specs/swipe_new.md] SCENARIO: 32
func TestEventNarrationWithoutMovementLeavesPlayerWhereTheEventBegan(t *testing.T) {
	t.Parallel()
	a := eventAfterAction(t)
	ev := a.Last()
	nowhere := harness.QuantifierResult("", "")
	stands := func(after string, want ident.RoomID) {
		t.Helper()
		if got := readDebugState(t, a).CurrentRoomID; got != string(want) {
			t.Errorf("after %s the player stands in %q, want %q", after, got, want)
		}
	}
	headers := func() logEntry {
		log := storyLogEntries(a)
		return log[len(log)-1]
	}

	a.Model.Queue("narration", mock.Reply{Text: "The bell is silent."}).Queue("quantifier", nowhere)
	retryLast(t, a)
	stands("a Retry", "room_1")
	if got := headers(); got.Location != "" || got.Event != "Omen" {
		t.Errorf("headers of the Retry = room %q, event %q; want no room and Omen", got.Location, got.Event)
	}

	a.Model.Queue("narration", mock.Reply{Text: "The bell calls again."}).
		Queue("quantifier", harness.QuantifierResult("room2", ""))
	retryLast(t, a)
	stands("a Retry that moves", "room2")
	if got := headers(); got.Location != "Room room2" || got.Event != "Omen" {
		t.Errorf("headers of the Retry that moves = room %q, event %q", got.Location, got.Event)
	}

	switchSwipe(t, a, ev.ID, 0)
	stands("switching back", "room2")

	a.Model.Queue("narration", mock.Reply{Text: "A muffled bell."}).Queue("quantifier", nowhere)
	postExpectEmpty200(t, a, "/rewrite", url.Values{"message": {fmt.Sprint(ev.ID)}, "request": {"Quieter"}})
	a.Done()
	postUseDraftOK(t, a, ev.ID, firstReqDraftID(t, a, ev.ID, 0))
	stands("a used Draft", "room_1")

	switchSwipe(t, a, ev.ID, 0)
	stands("switching back from the Draft", "room2")

	postExpectEmpty200(t, a, "/history/delete", msgForm(ev.ID))
	a.Done()
	stands("deleting the event Narration", "room_1")
}

// [docs/specs/swipe_new.md] SCENARIO: 13
func TestRetryOfEventNarrationKeepsRoomChosenByHand(t *testing.T) {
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
}

// [docs/specs/actions.md] SCENARIO: 8
func TestAddedRoomRegionFiresTriggerOfThatRegion(t *testing.T) {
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
}

// [docs/specs/actions.md] SCENARIO: 45
func TestUnknownRegionIsWarnedOnce(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	a := harness.New(t,
		harness.WithSeed(twoRegionsSeed),
		harness.WithLog(slog.New(slog.NewTextHandler(&log, nil))),
	)
	long := "Valley" + strings.Repeat("y", 200)
	a.Model.Queue("narration", mock.Reply{Text: "You walk."}).
		Queue("quantifier", moveWithRegion("Guard Shack", `,"new_room_region":"`+long+`"`))

	a.Run("go to the guard shack")

	if got := strings.Count(log.String(), "a Region that the map lacks"); got != 1 {
		t.Errorf("the unknown Region is warned %d times, want once:\n%s", got, &log)
	}
	if want := " game=1 region=" + long[:64] + "\n"; !strings.Contains(log.String(), want) {
		t.Errorf("the warning does not name the Game and the start of the Region:\n%s", &log)
	}
	if got := a.Last().State.AddedRooms["added_guard_shack"].RegionID; got != "mall" {
		t.Errorf("Region of the added Room = %q, want mall, the Region of the Room left", got)
	}
	if dbg := readDebugState(t, a); dbg.CurrentRoomID != "added_guard_shack" {
		t.Fatalf("debug state CurrentRoomID = %q, want added_guard_shack", dbg.CurrentRoomID)
	}
	if m := rmMap(t, a); m.Title != "Mall" {
		t.Fatalf("Room map Title = %q, want Mall", m.Title)
	}
	entries := storyLogEntries(a)
	if got := entries[len(entries)-1].Location; got != "Guard Shack" {
		t.Fatalf("story-log Location = %q, want Guard Shack", got)
	}
}

func twoRegionsSeed(s *ports.Shipped) {
	w := &s.Worlds[0]
	w.Map.Regions = []world.Region{
		{ID: "mall", Name: "Mall", Rooms: []world.Room{{ID: "fountain", Name: "Fountain", Description: "A fountain."}}},
		{ID: "valley", Name: "Valley", Rooms: []world.Room{{ID: "road", Name: "Road", Description: "A road."}}},
	}
	w.Scenarios[0].StartingRoomID = "fountain"
}

func moveWithRegion(destination, region string) mock.Reply {
	return mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"` + destination + `"` + region + `}}`}
}

// [docs/specs/actions.md] SCENARIO: 45
func TestAddedRoomTakesRegionThatQuantifierNames(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoRegionsSeed))
	a.Model.Queue("narration", mock.Reply{Text: "One."}, mock.Reply{Text: "Two."}, mock.Reply{Text: "Three."}).
		Queue("quantifier",
			moveWithRegion("Guard Shack", `,"new_room_region":"valley"`),
			moveWithRegion("Fish Market", ""),
			moveWithRegion("Harbour Quay", `,"new_room_region":null`),
		)
	a.Run("go to the guard shack")
	a.Run("go to the fish market")
	a.Run("go to the harbour quay")

	added := a.Last().State.AddedRooms
	for id, want := range map[ident.RoomID]ident.RegionID{
		"added_guard_shack": "valley", "added_fish_market": "valley", "added_harbour_quay": "",
	} {
		if room, ok := added[id]; !ok || room.RegionID != want {
			t.Errorf("added Room %s = %+v (held %v), want Region %q", id, room, ok, want)
		}
	}
	if dbg := readDebugState(t, a); dbg.CurrentRoomID != "added_harbour_quay" || dbg.AddedRoomCount != 3 {
		t.Fatalf("debug state = %+v", dbg)
	}
	m := rmMap(t, a)
	if m.Title != "Harbour Quay" || len(m.Rooms) != 1 {
		t.Fatalf("Room map for unregioned added Room = %+v", m)
	}
	log := storyLogEntries(a)
	if got := log[len(log)-1].Location; got != "Harbour Quay" {
		t.Fatalf("story-log Location = %q, want Harbour Quay", got)
	}
}

// [docs/specs/actions.md] SCENARIO: 47
func TestAddedRoomJoinsRoomThatQuantifierNames(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	a := harness.New(t,
		harness.WithSeed(twoRegionsSeed),
		harness.WithLog(slog.New(slog.NewTextHandler(&log, nil))),
	)
	a.Model.Queue("narration", mock.Reply{Text: "One."}, mock.Reply{Text: "Two."}, mock.Reply{Text: "Three."}, mock.Reply{Text: "Four."}).
		Queue("quantifier",
			moveWithRegion("Pier", `,"new_room_region":null,"new_room_joins":null,"new_room_direction":null`),
			moveWithRegion("Boat Shed", `,"new_room_region":null,"new_room_joins":"added_pier","new_room_direction":"past the nets"`),
			moveWithRegion("Cinema", `,"new_room_region":"mall","new_room_joins":"fountain","new_room_direction":"up"`),
			moveWithRegion("Lighthouse", `,"new_room_region":null,"new_room_joins":"Moon Base"`),
		)
	a.Run("sail to the pier")
	a.Run("enter the shed")
	pierMap := rmMap(t, a)
	if !rmHasWay(pierMap, "added_pier", "added_boat_shed") {
		t.Fatalf("Pier map missing join way to Boat Shed: %+v", pierMap)
	}
	a.Run("go to the cinema")
	mallMap := rmMap(t, a)
	if mallMap.Title != "Mall" || !rmHasWay(mallMap, "fountain", "added_cinema") {
		t.Fatalf("Mall map missing join way to Cinema: %+v", mallMap)
	}
	a.Run("go to the lighthouse")

	added := a.Last().State.AddedRooms
	for id, want := range map[ident.RoomID]story.AddedRoom{
		"added_pier": {}, "added_boat_shed": {Joins: "added_pier", Direction: "past the nets"},
		"added_cinema": {Joins: "fountain", Direction: "up"}, "added_lighthouse": {},
	} {
		if room, ok := added[id]; !ok || room.Joins != want.Joins || room.Direction != want.Direction {
			t.Errorf("added Room %s = %+v (held %v), want it to join %q in the direction %q", id, room, ok, want.Joins, want.Direction)
		}
	}
	if got := strings.Count(log.String(), "to a Room that does not exist"); got != 1 {
		t.Errorf("the unknown joined Room is warned %d times, want once:\n%s", got, &log)
	}
	if dbg := readDebugState(t, a); dbg.CurrentRoomID != "added_lighthouse" || dbg.AddedRoomCount != 4 {
		t.Fatalf("debug state = %+v", dbg)
	}
	if m := rmMap(t, a); m.Title != "Lighthouse" || len(m.Ways) != 0 {
		t.Fatalf("Lighthouse map should stand alone without ways: %+v", m)
	}
}

// [docs/specs/actions.md] SCENARIO: 48
func TestTravellingPlayerIsOnTheRoadOutsideEveryRegion(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoRegionsSeed), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Triggers = []world.Trigger{{
			Key: "mall_bell", RegionID: "mall", Narration: &world.TriggerNarration{Name: "Bell", Direction: "Ring the bell."},
		}}
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You ride."}, mock.Reply{Text: "You arrive."}, mock.Reply{Text: "You ride on."}).
		Queue("quantifier",
			moveWithRegion("On the Road", `,"new_room_region":"mall","new_room_joins":"fountain","new_room_description":"A dark road west."`),
			moveWithRegion("road", ""),
			moveWithRegion("on the road", ""),
		)

	a.Run("ride west")

	want := story.AddedRoom{ID: "added_on_the_road", Name: "On the Road", Description: "The way between two places."}
	last := a.Last()
	if last.Kind != story.MessageNarration {
		t.Fatalf("the last Message is %s, want the Narration of the ride with no event after it", last.Kind)
	}
	if last.State.CurrentRoomID != want.ID || last.State.AddedRooms[want.ID] != want {
		t.Errorf("the player is in %q with the added Rooms %+v, want %+v", last.State.CurrentRoomID, last.State.AddedRooms, want)
	}
	if m := rmMap(t, a); !m.OnTheRoad || m.Title != "On the Road" || len(m.Rooms) != 0 || len(m.Ways) != 0 {
		t.Fatalf("On the Road map = %+v", m)
	}
	log := storyLogEntries(a)
	if entry := log[len(log)-1]; entry.Event != "" || entry.Location != "On the Road" {
		t.Fatalf("On the Road story-log entry = %+v", entry)
	}

	a.Run("ride to the valley")
	a.Run("ride on")

	state := a.Last().State
	if state.CurrentRoomID != want.ID || len(state.AddedRooms) != 1 {
		t.Errorf("after the second ride the player is in %q with the added Rooms %+v, want the same Room", state.CurrentRoomID, state.AddedRooms)
	}
	if dbg := readDebugState(t, a); dbg.CurrentRoomID != string(want.ID) || dbg.AddedRoomCount != 1 {
		t.Fatalf("debug state after second ride = %+v", dbg)
	}
	if m := rmMap(t, a); !m.OnTheRoad || m.Title != "On the Road" {
		t.Fatalf("Room map after second ride = %+v", m)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 45
func TestStoryMemoryWriterTurnsReasoningOff(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShape{window: 6000, history: 300, padding: 30},
		harness.WithConnection(func(c *settings.Connection) { c.ReasoningEffort, c.MaxOutputTokens = "low", 700 }))
	a.Model.Queue("memory", mock.Reply{Text: "not JSON"}, sceneReply("Mara asked about the inn.")).
		Queue("narration", mock.Reply{Text: "Mara nods."})

	calls := callsOfAction(a, "look")
	writers := writerCalls(calls)
	if len(writers) < 2 {
		t.Fatalf("writer calls = %v, want a first and a second try", kindsOf(calls))
	}
	for i, writer := range writers {
		if got := writer.Connection.ReasoningEffort; got != settings.EffortOff || writer.MaxTokens != 700 {
			t.Errorf("writer call %d: effort %q and token limit %d, want %q and 700", i, got, writer.MaxTokens, settings.EffortOff)
		}
	}
	if got := ofKind(t, calls, "narration").Connection.ReasoningEffort; got != "low" {
		t.Errorf("narrator call effort = %q, want low", got)
	}
}
