package scenarios_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// appWithMap has a Gate with a Hall north of it, a Vault that is hidden and lies east of the Hall,
// and a Shed with an exit to the Gate that has no way back.
func appWithMap(t *testing.T) *harness.App {
	t.Helper()
	w, chars, personas := triggerSeedWorld()
	w.Map.Regions = []world.Region{{ID: "outer", Name: "Outer Ward", Rooms: []world.Room{
		{ID: "gate", Name: "Keep Gate", Description: "Iron gate.", Exits: map[string]ident.RoomID{"north": "hall"}},
		{ID: "hall", Name: "Great Hall", Description: "The gate is south.", Exits: map[string]ident.RoomID{"south": "gate", "east": "vault"}},
		{ID: "vault", Name: "Old Vault", Description: "West is the hall.", Hidden: true, Exits: map[string]ident.RoomID{"west": "hall"}},
		{ID: "shed", Name: "Shed", Description: "A shed.", Exits: map[string]ident.RoomID{"north": "gate"}},
	}}}
	w.Objectives = []world.Objective{{Key: "arrive", Direction: "Enter.", Place: "gate"}, {Key: "loot", Needs: []ident.ObjectiveKey{"arrive"}, Shows: []ident.RoomID{"vault"}}}
	w.Triggers = []world.Trigger{{Key: "bell", RoomID: "hall", Narration: &world.TriggerNarration{Name: "The bell", Direction: "It tolls."}}}
	return harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds, s.Characters, s.Personas = []world.World{w}, chars, personas
	}))
}

func mapOf(t *testing.T, a *harness.App, part ...string) string {
	t.Helper()
	address := "world/keep/map"
	if len(part) > 0 {
		address += "/" + part[0]
	}
	return getHTML(t, a, worldScreenURI(address))
}

// [docs/specs/map.md] SCENARIO: 1
func TestMapDrawsEveryRoomAndMarksHiddenOnesAndOneWayExits(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	page := mapOf(t, a)
	contains(t, page, "Outer Ward", `data-room-id="gate"`, `data-room-id="hall"`, `data-room-id="shed"`, "data-way-oneway",
		"hidden from the player at first")
	if n := strings.Count(page, "data-room-id="); n != 4 {
		t.Errorf("the Map has %d boxes, want 4", n)
	}
	if strings.Contains(page, "map-plus") {
		t.Error("a Map with no selected Room has plus signs")
	}
	selected := mapOf(t, a, "room/gate")
	contains(t, selected, `id="world-map-drawer"`, "Add a Room south of Keep Gate", "Add a Room west of Keep Gate", "Add a Room east of Keep Gate")
	if strings.Contains(selected, "Add a Room north of Keep Gate") {
		t.Error("a side with an exit has a plus sign")
	}
}

// [docs/specs/map.md] SCENARIO: 2
func TestARoomAddedOnTheMapGetsAnExitAndAWayBack(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	rec := a.Post("/worlds/keep/rooms", url.Values{"name": {"Yard"}, "from": {"gate"}, "side": {"west"}, "screen": {"map"}})
	if rec.Code != 200 {
		t.Fatalf("add = %d %s", rec.Code, rec.Body)
	}
	address := rec.Header().Get("X-Chronicler-World-Address")
	_, id, found := strings.Cut(address, "world/keep/map/room/")
	if !found {
		t.Fatalf("address = %q, want the new Room on the Map", address)
	}
	stored := storedWorld(t, a, "keep")
	gate, _ := stored.Map.Room("gate")
	added, _ := stored.Map.Room(ident.RoomID(id))
	if gate.Exits["west"] != added.ID || added.Exits["east"] != "gate" {
		t.Fatalf("exits = %v and %v", gate.Exits, added.Exits)
	}
	rec = a.Post("/worlds/keep/rooms/gate", url.Values{"exit_west": {""}})
	contains(t, rec.Body.String(), "The way back, east of “Yard”, is removed.")
}

// [docs/specs/map.md] SCENARIO: 3
func TestMapAtAMomentHasOnlyWhatThePlayerKnows(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	contains(t, mapOf(t, a), "At “Arrive”", "At the Event “The bell”", "At the start: “")
	atEvent := mapOf(t, a, "trigger/bell")
	contains(t, atEvent, "What the player sees", "Great Hall")
	if strings.Contains(atEvent, `data-room-id="vault"`) {
		t.Error("the picture shows a Room that the player does not know")
	}
	start := storedWorld(t, a, "keep").Scenarios[0]
	contains(t, mapOf(t, a, "scenario/"+string(start.ID)), "What the player sees")
	loot := mapOf(t, a, "objective/loot")
	contains(t, loot, `data-room-id="vault"`, "“Loot” has no Place. The player is put in", "Keep Gate", "which it needs.")
}

// [docs/specs/map.md] SCENARIO: 7
func TestTheMapAtAnObjectiveTakesThePlaceOfItsEventOrGuessesNothing(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	if rec := a.Post("/worlds/keep/objectives/arrive", url.Values{"place": {""}}); rec.Code != 200 {
		t.Fatalf("clear the Place = %d %s", rec.Code, rec.Body)
	}
	unknown := mapOf(t, a, "objective/loot")
	contains(t, unknown, "The World does not say where the player is at “Loot”")
	if strings.Contains(unknown, "data-room-id=") {
		t.Error("a map is drawn for a moment whose Place is not known")
	}
	if rec := a.Post("/worlds/keep/events/bell", url.Values{"objective": {"arrive"}}); rec.Code != 200 {
		t.Fatalf("move the Event = %d %s", rec.Code, rec.Body)
	}
	contains(t, mapOf(t, a, "objective/loot"), "Great Hall", "where the Event", "an Objective that it needs.")
	contains(t, mapOf(t, a, "objective/arrive"), "has no Place. The player is put in", "where its Event")
}

// [docs/specs/map.md] SCENARIO: 4
func TestARoomWarnsAboutAnExitThatItsDescriptionDoesNotMention(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	page := func() string { return getHTML(t, a, editURI("keep", "room/gate")) }
	const warning = "does not seem to mention the exit north to “Great Hall”"
	contains(t, page(), warning)
	postExpectEmpty200(t, a, "/worlds/keep/rooms/gate", url.Values{"description": {"The hall is north."}})
	if strings.Contains(page(), warning) {
		t.Error("the warning stays")
	}
}

// [docs/specs/map.md] SCENARIO: 5
func TestMapOfAWorldWithOneRoomOrNoRegion(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		regions []world.Region
		boxes   int
		shows   string
	}{
		"no Region": {nil, 0, "This World has no Room yet."},
		"one Room":  {[]world.Region{{ID: "house", Name: "House", Rooms: []world.Room{{ID: "only", Name: "The Only Room"}}}}, 1, "The Only Room"},
	} {
		w, chars, personas := triggerSeedWorld()
		w.Map.Regions, w.Objectives, w.Triggers = c.regions, nil, nil
		a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds, s.Characters, s.Personas = []world.World{w}, chars, personas
		}))
		page := mapOf(t, a)
		contains(t, page, c.shows)
		if n := strings.Count(page, "data-room-id="); n != c.boxes {
			t.Errorf("%s: the Map has %d boxes, want %d", name, n, c.boxes)
		}
	}
}

// [docs/specs/map.md] SCENARIO: 8
func TestAHiddenRoomListsAndTakesTheObjectivesThatShowIt(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	page := func() string { return mapOf(t, a, "room/vault") }
	contains(t, page(), "Hidden at first", "Shown by Objectives", "Writing its name in a Direction does not show it.")

	postExpectEmpty200(t, a, "/worlds/keep/rooms/vault", url.Values{"add_shown_by": {"arrive"}})
	o, _ := storedWorld(t, a, "keep").Objective("arrive")
	if !slices.Contains(o.Shows, "vault") {
		t.Fatalf("Shows = %v, want the Room", o.Shows)
	}
	postExpectEmpty200(t, a, "/worlds/keep/rooms/vault", url.Values{"remove_shown_by": {"arrive"}})
	o, _ = storedWorld(t, a, "keep").Objective("arrive")
	if slices.Contains(o.Shows, "vault") {
		t.Fatalf("Shows = %v, want it without the Room", o.Shows)
	}
}

// [docs/specs/map.md] SCENARIO: 9
func TestAStoredExitToNoRoomShowsOnTheRoomPage(t *testing.T) {
	t.Parallel()
	w, chars, personas := triggerSeedWorld()
	w.Map.Regions = []world.Region{{ID: "outer", Name: "Outer Ward", TravelRoom: "loft", Rooms: []world.Room{
		{ID: "gate", Name: "Keep Gate", Exits: map[string]ident.RoomID{"north": "attic"}},
	}}}
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds, s.Characters, s.Personas = []world.World{w}, chars, personas
	}))
	contains(t, getHTML(t, a, worldScreenURI("world/keep/edit/room/gate")), "“attic”, which is not on the map")
	contains(t, getHTML(t, a, worldScreenURI("world/keep/edit/region/outer")), "“loft”, which is not on the map")
}
