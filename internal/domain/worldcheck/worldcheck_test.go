package worldcheck_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

// sound is a World that the check finds nothing in.
func sound() world.Contents {
	w := world.World{WorldMeta: world.WorldMeta{Key: "sound", Name: "Sound"}}
	w.Map.Regions = []world.Region{{ID: "house", Name: "House", Rooms: []world.Room{
		{ID: "hall", Name: "Hall", Description: "A door leads north.", Exits: map[string]ident.RoomID{"north": "study"}},
		{ID: "study", Name: "Study", Exits: map[string]ident.RoomID{"south": "hall"}},
	}}}
	w.Scenarios = []world.Scenario{{ID: "door", Name: "At the door", StartingRoomID: "hall", Characters: []ident.CharacterID{"ann"}}}
	w.Objectives = []world.Objective{
		{Key: "find", Name: "Find", Direction: "Look.", DoneWhen: "Found.", Place: "study"},
		{Key: "leave", Name: "Leave", Direction: "Go.", DoneWhen: "Gone.", Needs: []ident.ObjectiveKey{"find"}},
	}
	w.Triggers = []world.Trigger{{
		Key: "clock", Objective: "find", RoomID: "study",
		Narration: &world.TriggerNarration{Name: "Clock", Direction: "It strikes."},
	}}
	return world.NewContents(w, []world.Character{{ID: "ann", CardSheet: world.CardSheet{Name: "Ann"}}}, nil)
}

func TestTheCheckFindsNothingInASoundWorld(t *testing.T) {
	t.Parallel()
	if found := worldcheck.Check(sound()); len(found) > 0 {
		t.Fatalf("%+v", found)
	}
}

func event(key ident.TriggerKey) world.Trigger {
	return world.Trigger{Key: key, Narration: &world.TriggerNarration{Name: string(key), Direction: "It happens."}}
}

func TestTheCheckFindsEachPlantedFault(t *testing.T) {
	t.Parallel()
	type planted struct {
		name  string
		plant func(w *world.World, c *world.Contents)
		want  string
		stops bool
	}
	room := func(w *world.World, i int) *world.Room { return &w.Map.Regions[0].Rooms[i] }
	cases := []planted{
		{"a start off the map", func(w *world.World, _ *world.Contents) { w.Scenarios[0].StartingRoomID = "loft" }, "starts in the Room “loft”, which is not on the map", true},
		{"no start at all", func(w *world.World, _ *world.Contents) { w.Scenarios = nil }, "There is no starting scenario", true},
		{"one key for two Rooms", func(w *world.World, _ *world.Contents) { room(w, 1).ID = "hall" }, "Two Rooms have the key “hall”", true},
		{"never starts", func(w *world.World, _ *world.Contents) { w.Objectives[0].Needs = []ident.ObjectiveKey{"leave"} }, "never starts: the Objectives that it waits for need each other in a circle", false},
		{"a needed Objective that is gone", func(w *world.World, _ *world.Contents) { w.Objectives[0].Needs = []ident.ObjectiveKey{"gone"} }, "never starts: an Objective that it waits for is not in this World", false},
		{"no ending, and another waits", func(w *world.World, _ *world.Contents) { w.Objectives[0].DoneWhen = "" }, "“Find” has no ending. A Game never gets past it", false},
		{"no ending of the last one", func(w *world.World, _ *world.Contents) { w.Objectives[1].DoneWhen = "" }, "“Leave” has no ending. It stays current", false},
		{"an ending that is gone", func(w *world.World, _ *world.Contents) { w.Objectives[0].DoneWhen, w.Objectives[0].DoneBy = "", "gone" }, "ends with the Event “gone”, which is not in this World", false},
		{"an ending of another Objective", func(w *world.World, _ *world.Contents) {
			w.Objectives[1].DoneWhen, w.Objectives[1].DoneBy = "", "clock"
		}, "which does not belong to it", false},
		{"an ending by a Nudge", func(w *world.World, _ *world.Contents) {
			w.Triggers[0].Narration, w.Triggers[0].Nudge = nil, "It ticks."
			w.Objectives[0].DoneWhen, w.Objectives[0].DoneBy = "", "clock"
		}, "is a Nudge, and a Nudge cannot end", false},
		{"a Travel Room off the map", func(w *world.World, _ *world.Contents) { w.Map.Regions[0].TravelRoom = "loft" }, "The Travel Room of", false},
		{"a default scenario that is gone", func(w *world.World, _ *world.Contents) { w.DefaultScenarioID = "gone" }, "The default starting scenario “gone”", false},
		{"an exit to no Room", func(w *world.World, _ *world.Contents) { room(w, 0).Exits[world.East] = "loft" }, "The exit east of “Hall” leads to the Room “loft”", false},
		{"no Direction", func(w *world.World, _ *world.Contents) { w.Objectives[0].Direction = " " }, "has no Direction", false},
		{"a Place off the map", func(w *world.World, _ *world.Contents) { w.Objectives[1].Place = "loft" }, "has the Place “loft”", false},
		{"a shown Room off the map", func(w *world.World, _ *world.Contents) { w.Objectives[1].Shows = []ident.RoomID{"loft"} }, "shows the Room “loft”", false},
		{"material that is gone", func(w *world.World, _ *world.Contents) { w.Objectives[1].Material = []ident.LoreKey{"gone"} }, "The Objective “Leave” loads the Lore entry “gone”", false},
		{"a condition that can never be met", func(w *world.World, _ *world.Contents) { w.Triggers[0].RoomID = "loft" }, "The Event “Clock” never comes: Room “loft” is not on this World’s map", false},
		{"an Event without a text", func(w *world.World, _ *world.Contents) { w.Triggers[0].Narration.Direction = "" }, "is not complete: Event text cannot be empty.", false},
		{"a loaded Character that is gone", func(w *world.World, _ *world.Contents) { w.Triggers[0].Loads.Characters = []ident.CharacterID{"bob"} }, "loads the Character “bob”", false},
		{"loaded lore that is gone", func(w *world.World, _ *world.Contents) { w.Triggers[0].Loads.Lore = []ident.LoreKey{"gone"} }, "The Event “Clock” loads the Lore entry “gone”", false},
		{"behind an Event that repeats", func(w *world.World, _ *world.Contents) {
			first := event("bell")
			first.Repeat, first.RoomID, first.Objective = true, "study", "find"
			w.Triggers = append([]world.Trigger{first}, w.Triggers...)
		}, "“Clock” waits behind “bell”, which repeats", false},
		{"an ending at once", func(w *world.World, _ *world.Contents) {
			w.Triggers[0].RoomID = ""
			w.Objectives[0].DoneWhen, w.Objectives[0].DoneBy = "", "clock"
		}, "It ends the Objective “Find” at once.", false},
		{"an Event at once", func(w *world.World, _ *world.Contents) { w.Triggers[0].RoomID = "" }, "has no condition, so it comes with the first Narration of the Game. Add", false},
		{"an Event that nothing leads to", func(w *world.World, _ *world.Contents) {
			w.Map.Regions = append(w.Map.Regions, world.Region{ID: "moor", Name: "Moor", Rooms: []world.Room{{ID: "bog", Name: "Bog"}}})
			w.Triggers[0].RoomID = "bog"
		}, "waits in “Bog”, but its Objective “Find” leads the player to “Study”", false},
		{"a cast member who is gone", func(w *world.World, _ *world.Contents) { w.Scenarios[0].Characters = []ident.CharacterID{"bob"} }, "names the Character “bob”", false},
		{"a start Objective that is gone", func(w *world.World, _ *world.Contents) {
			w.Scenarios[0].Objectives = []ident.ObjectiveKey{"find", "gone"}
		}, "starts with the Objective “gone”", false},
		{"a happened Event that is gone", func(w *world.World, _ *world.Contents) { w.Scenarios[0].FiredTriggers = []ident.TriggerKey{"gone"} }, "says that “gone” already happened", false},
		{"a Room without a way in", func(w *world.World, _ *world.Contents) { room(w, 0).Exits = nil }, "No exit leads to the Room “Study”", false},
		{"a hidden Room", func(w *world.World, _ *world.Contents) { room(w, 0).Hidden = true }, "Nothing tells the player about the hidden Room “Hall”", false},
		{"a relationship with nobody", func(_ *world.World, c *world.Contents) {
			card := c.Characters["ann"]
			card.Relationships = []world.Relationship{{With: "bob", Static: "Friend."}}
			c.Characters["ann"] = card
		}, "“Ann” has a relationship with “bob”", false},
		{"lore that nothing loads", func(w *world.World, _ *world.Contents) {
			w.Lorebook.Entries = []world.LoreEntry{{Key: "map", Name: "Map", Mode: world.LoadKeyed}}
		}, "“Map” is never used", false},
		{"an exit that is not mentioned", func(w *world.World, _ *world.Contents) { room(w, 0).Description = "Dust." }, "does not mention the exit north to “Study”", false},
	}
	for _, c := range cases {
		contents := sound()
		c.plant(&contents.World, &contents)
		found := worldcheck.Check(contents)
		at := slices.IndexFunc(found, func(f worldcheck.Finding) bool { return strings.Contains(f.Text, c.want) })
		if at < 0 || found[at].Stops != c.stops {
			t.Errorf("%s: no finding with %q (stops %v) in %+v", c.name, c.want, c.stops, found)
		}
	}
}

func TestAWorldThatIsOnlyUnfinishedHasNoFault(t *testing.T) {
	t.Parallel()
	w := sound().World
	w.Scenarios = nil
	if len(worldcheck.Stops(w)) != 1 || len(worldcheck.Faults(w)) != 0 {
		t.Errorf("stops %+v, faults %+v", worldcheck.Stops(w), worldcheck.Faults(w))
	}
}

func TestTheCheckSaysOnlyWhatIsTrue(t *testing.T) {
	t.Parallel()
	text := func(contents world.Contents) string {
		var all []string
		for _, f := range worldcheck.Check(contents) {
			all = append(all, f.Text)
		}
		return strings.Join(all, "\n")
	}

	both := sound()
	both.World.Objectives[0].DoneBy = "clock"
	if got := text(both); got != "" {
		t.Errorf("a judgement that is kept beside an Event is not read, but the check says %q", got)
	}

	two := sound()
	two.World.Triggers[0].RoomID = ""
	bell := event("bell")
	bell.Objective = "find"
	two.World.Triggers = append(two.World.Triggers, bell)
	got := text(two)
	if strings.Count(got, "comes with the first Narration") != 1 || !strings.Contains(got, "“bell” has no condition, so it comes early in the Game") {
		t.Errorf("one Event comes with a Narration: %q", got)
	}

	gone := sound()
	gone.World.Map.Regions[0].Rooms[0].Exits[world.North] = "loft"
	gone.World.Map.Regions[0].Rooms[0].Description = "Dust."
	if got := text(gone); strings.Contains(got, "does not mention") {
		t.Errorf("a broken exit needs no word in the Description: %q", got)
	}
}

func TestTheCheckListsTheSameFindingsInTheSameOrder(t *testing.T) {
	t.Parallel()
	contents := sound()
	lonely := world.CardSheet{Name: "P", Relationships: []world.Relationship{{With: "bob", Static: "Friend."}}}
	contents.Personas = map[ident.PersonaKey]world.CardSheet{"a": lonely, "b": lonely, "c": lonely, "d": lonely}
	first := worldcheck.Check(contents)
	for range 30 {
		if !slices.Equal(worldcheck.Check(contents), first) {
			t.Fatal("the order of the findings changes")
		}
	}
}
