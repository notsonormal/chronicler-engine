package world_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// house: a hall with a cellar under it and a yard north of it, in two Regions, with one part of
// each other kind that names them.
func house() world.Contents {
	return world.Contents{
		World: world.World{
			WorldMeta: world.WorldMeta{
				Name: "House",
				Map: world.Map{Regions: []world.Region{
					{ID: "inside", Name: "Inside", TravelRoom: "hall", TravelDirections: map[ident.RegionID]string{"outside": "north"}, Rooms: []world.Room{
						{ID: "hall", Name: "Hall", Exits: map[string]ident.RoomID{"north": "yard", "down": "cellar"}},
						{ID: "cellar", Name: "Cellar", Exits: map[string]ident.RoomID{"up": "hall"}},
					}},
					{ID: "outside", Name: "Outside", Rooms: []world.Room{
						{ID: "yard", Name: "Yard", Exits: map[string]ident.RoomID{"south": "hall"}},
						{ID: "shed", Name: "Shed", Exits: map[string]ident.RoomID{}},
					}},
				}},
				Scenarios: []world.Scenario{{ID: "morning", Name: "Morning", StartingRoomID: "hall", Characters: []ident.CharacterID{"ann", "bo"}}},
			},
			Objectives: []world.Objective{
				{Key: "wake", Place: "cellar", Shows: []ident.RoomID{"cellar", "yard"}, Material: []ident.LoreKey{"rats"}},
				{Key: "leave", Place: "outside", Needs: []ident.ObjectiveKey{"wake"}, DoneBy: "door"},
			},
			Triggers: []world.Trigger{
				{Key: "drip", RoomID: "cellar", Narration: &world.TriggerNarration{Name: "Drip", Direction: "It drips."},
					Loads: world.TriggerLoads{Lore: []ident.LoreKey{"rats"}, Characters: []ident.CharacterID{"bo"}}},
				{Key: "wind", RegionID: "outside", Nudge: "The wind."},
				{Key: "squeak", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"rats"}}},
				{Key: "knock", Loads: world.TriggerLoads{Characters: []ident.CharacterID{"bo"}}},
				{Key: "met", CharacterID: "bo", Narration: &world.TriggerNarration{Name: "Met", Direction: "Bo waves."}},
				{Key: "door", Objective: "leave", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"rats"}}},
			},
			Lorebook: world.Lorebook{
				Entries:        []world.LoreEntry{{Key: "rats", Name: "Rats", Text: "Big.", Mode: world.LoadAlwaysOn}},
				CharacterModes: []world.CharacterLoadRule{{CharacterID: "bo", Mode: world.LoadKeyed}},
			},
		},
		Characters: map[ident.CharacterID]world.CardSheet{
			"ann": {Name: "Ann", Relationships: []world.Relationship{{With: "bo", Static: "Friends."}}},
			"bo":  {Name: "Bo"},
		},
		Personas: map[ident.PersonaKey]world.CardSheet{},
	}
}

func roomOf(t *testing.T, c world.Contents, id ident.RoomID) world.Room {
	t.Helper()
	room, ok := c.World.Map.Room(id)
	if !ok {
		t.Fatalf("no Room %q", id)
	}
	return room
}

func ok[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func want(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %+v, want %+v", what, got, want)
	}
}

// wantNothing checks that an edit was refused for reason and left c as it was.
func wantNothing(t *testing.T, c world.Contents, reason string, edit func(*world.Contents) error) {
	t.Helper()
	before := c.Clone()
	err := edit(&c)
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("got %v, want a refusal with %q", err, reason)
	}
	want(t, "the World after a refused edit", c.Clone(), before)
}

func text(s string) *string { return &s }

func TestANewRoomGetsItsKeyFromItsNameAndStandsInTheRegion(t *testing.T) {
	t.Parallel()
	c := house()

	id := ok[ident.RoomID](t)(c.World.AddRoom("outside", " The Well ", "t1"))

	want(t, "id", id, ident.RoomID("the_well_t1"))
	want(t, "Room", roomOf(t, c, id), world.Room{ID: id, Name: "The Well", RegionID: "outside"})
	wantNothing(t, c, "Room name cannot be empty", func(c *world.Contents) error {
		_, err := c.World.AddRoom("outside", " ", "t2")
		return err
	})
}

func TestARoomEditChangesOnlyTheNamedFields(t *testing.T) {
	t.Parallel()
	c := house()
	hidden := true

	changes := ok[world.AlsoChanged](t)(c.World.EditRoom("hall", world.RoomEdit{
		Description: text("Dark."), Navigation: text("Mind the step."), ImagePath: text("hall.png"), Hidden: &hidden,
	}))

	room := roomOf(t, c, "hall")
	want(t, "fields", []any{room.Name, room.Description, room.NavigationDescription, room.ImagePath, room.Hidden},
		[]any{"Hall", "Dark.", "Mind the step.", "hall.png", true})
	want(t, "exits", room.Exits, roomOf(t, house(), "hall").Exits)
	want(t, "changes", changes, world.AlsoChanged{})
}

func TestANewExitAlsoGetsItsWayBackWhenThatSideIsFree(t *testing.T) {
	t.Parallel()
	c := house()

	changes := ok[world.AlsoChanged](t)(c.World.EditRoom("yard", world.RoomEdit{SetExit: world.RoomExit{Side: "east", To: "shed"}}))

	want(t, "exit", roomOf(t, c, "yard").Exits["east"], ident.RoomID("shed"))
	want(t, "way back", roomOf(t, c, "shed").Exits["west"], ident.RoomID("yard"))
	want(t, "changes", changes, world.AlsoChanged{NewExits: []world.Exit{{Room: "shed", Side: "west", To: "yard"}}})
}

func TestANewExitIsMadeOneWayWhenTheOtherSideLeadsElsewhere(t *testing.T) {
	t.Parallel()
	c := house()

	changes := ok[world.AlsoChanged](t)(c.World.EditRoom("shed", world.RoomEdit{SetExit: world.RoomExit{Side: "north", To: "yard"}}))

	want(t, "exit", roomOf(t, c, "shed").Exits["north"], ident.RoomID("yard"))
	want(t, "the other side", roomOf(t, c, "yard").Exits["south"], ident.RoomID("hall"))
	want(t, "changes", changes, world.AlsoChanged{OneWay: []world.Exit{{Room: "shed", Side: "north", To: "yard"}}})
}

func TestAnExitThatGoesTakesItsWayBack(t *testing.T) {
	t.Parallel()
	c := house()

	changes := ok[world.AlsoChanged](t)(c.World.EditRoom("hall", world.RoomEdit{RemoveExit: "down"}))

	want(t, "hall", roomOf(t, c, "hall").Exits, map[string]ident.RoomID{"north": "yard"})
	want(t, "cellar", roomOf(t, c, "cellar").Exits, map[string]ident.RoomID{})
	want(t, "changes", changes, world.AlsoChanged{GoneExits: []world.Exit{{Room: "cellar", Side: "up", To: "hall"}}})
}

func TestAnExitThatLeadsSomewhereNewTakesTheOldWayBack(t *testing.T) {
	t.Parallel()
	c := house()

	changes := ok[world.AlsoChanged](t)(c.World.EditRoom("hall", world.RoomEdit{SetExit: world.RoomExit{Side: "north", To: "shed"}}))

	want(t, "changes", changes, world.AlsoChanged{
		GoneExits: []world.Exit{{Room: "yard", Side: "south", To: "hall"}},
		NewExits:  []world.Exit{{Room: "shed", Side: "south", To: "hall"}},
	})
}

func TestARoomMovesToAnotherRegion(t *testing.T) {
	t.Parallel()
	c := house()
	region := ident.RegionID("outside")

	ok[world.AlsoChanged](t)(c.World.EditRoom("cellar", world.RoomEdit{Region: &region, Name: text("Well")}))

	want(t, "inside", len(c.World.Map.Regions[0].Rooms), 1)
	want(t, "outside", c.World.Map.Regions[1].Rooms[2].Name, "Well")
	want(t, "exits", roomOf(t, c, "cellar").Exits, map[string]ident.RoomID{"up": "hall"})
}

func TestARoomEditRefusesWhatTheMapDoesNotHave(t *testing.T) {
	t.Parallel()
	nowhere := ident.RegionID("nowhere")
	for reason, edit := range map[string]world.RoomEdit{
		"no Room 'attic'":   {Name: text("New"), SetExit: world.RoomExit{Side: "up", To: "attic"}},
		"not “sideways”":    {SetExit: world.RoomExit{Side: "sideways", To: "yard"}},
		"lead back into it": {SetExit: world.RoomExit{Side: "up", To: "hall"}},
		"no Region":         {RemoveExit: "north", Region: &nowhere},
		"cannot be empty":   {Name: text(" ")},
	} {
		wantNothing(t, house(), reason, func(c *world.Contents) error {
			_, err := c.World.EditRoom("hall", edit)
			return err
		})
	}
}

func TestADeletedRoomLeavesTheExitsAndTheObjectives(t *testing.T) {
	t.Parallel()
	c := house()

	changes := ok[world.AlsoChanged](t)(c.World.DeleteRoom("cellar"))

	if _, found := c.World.Map.Room("cellar"); found {
		t.Error("the Room is still there")
	}
	want(t, "hall", roomOf(t, c, "hall").Exits, map[string]ident.RoomID{"north": "yard"})
	want(t, "Place", c.World.Objectives[0].Place, "")
	want(t, "Shows", c.World.Objectives[0].Shows, []ident.RoomID{"yard"})
	want(t, "the Event there stays", c.World.Triggers[0].RoomID, ident.RoomID("cellar"))
	want(t, "changes", changes, world.AlsoChanged{
		Objectives: []ident.ObjectiveKey{"wake"},
		Stranded:   []ident.TriggerKey{"drip"},
		GoneExits:  []world.Exit{{Room: "hall", Side: "down", To: "cellar"}},
	})
}

func TestARoomWhereAStartingScenarioStartsCannotBeDeleted(t *testing.T) {
	t.Parallel()
	wantNothing(t, house(), "“Morning” starts in “Hall”", func(c *world.Contents) error {
		_, err := c.World.DeleteRoom("hall")
		return err
	})
}

func TestATravelRoomCannotBeDeleted(t *testing.T) {
	t.Parallel()
	c := house()
	c.World.Scenarios = nil

	wantNothing(t, c, "Travel Room of the Region “Inside”", func(c *world.Contents) error {
		_, err := c.World.DeleteRoom("hall")
		return err
	})
}

func TestANewRegionHasNoRooms(t *testing.T) {
	t.Parallel()
	c := house()

	id := ok[ident.RegionID](t)(c.World.AddRegion("The Hills", "t1"))

	want(t, "Region", c.World.Map.Regions[2], world.Region{ID: "the_hills_t1", Name: "The Hills"})
	want(t, "id", id, ident.RegionID("the_hills_t1"))
	wantNothing(t, c, "already has the key", func(c *world.Contents) error {
		_, err := c.World.AddRegion("The Hills", "t1")
		return err
	})
}

func TestARegionEditChangesItsFieldsTravelRoomAndDirections(t *testing.T) {
	t.Parallel()
	c := house()
	hidden, room := true, ident.RoomID("shed")

	ok[world.AlsoChanged](t)(c.World.EditRegion("outside", world.RegionEdit{
		Name: text("Garden"), Hidden: &hidden, TravelRoom: &room,
		SetDirection: world.TravelDirection{To: "inside", Side: "south"},
	}))
	ok[world.AlsoChanged](t)(c.World.EditRegion("inside", world.RegionEdit{RemoveDirection: "outside"}))

	outside := c.World.Map.Regions[1]
	want(t, "fields", []any{outside.Name, outside.Hidden, outside.TravelRoom, outside.TravelDirections["inside"]},
		[]any{"Garden", true, ident.RoomID("shed"), "south"})
	want(t, "inside", c.World.Map.Regions[0].TravelDirections, map[ident.RegionID]string{})
	want(t, "inside keeps its Travel Room", c.World.Map.Regions[0].TravelRoom, ident.RoomID("hall"))
	wantNothing(t, c, "north, south, east or west", func(c *world.Contents) error {
		_, err := c.World.EditRegion("outside", world.RegionEdit{SetDirection: world.TravelDirection{To: "inside", Side: "up"}})
		return err
	})
}

func TestARegionWithRoomsCannotBeDeleted(t *testing.T) {
	t.Parallel()
	wantNothing(t, house(), "still has Rooms", func(c *world.Contents) error {
		_, err := c.World.DeleteRegion("outside")
		return err
	})
}

func TestADeletedRegionLeavesTheTravelDirectionsAndTheObjectives(t *testing.T) {
	t.Parallel()
	c := house()
	region := ident.RegionID("inside")
	for _, id := range []ident.RoomID{"yard", "shed"} {
		ok[world.AlsoChanged](t)(c.World.EditRoom(id, world.RoomEdit{Region: &region}))
	}

	changes := ok[world.AlsoChanged](t)(c.World.DeleteRegion("outside"))

	want(t, "Regions", len(c.World.Map.Regions), 1)
	want(t, "Place", c.World.Objectives[1].Place, "")
	want(t, "the Nudge there stays", c.World.Triggers[1].RegionID, ident.RegionID("outside"))
	want(t, "changes", changes, world.AlsoChanged{
		Regions:    []ident.RegionID{"inside"},
		Objectives: []ident.ObjectiveKey{"leave"},
		Stranded:   []ident.TriggerKey{"wind"},
	})
}

func TestAPlaceStaysWhileTheMapStillHasItsID(t *testing.T) {
	t.Parallel()
	twin := func() world.Contents {
		c := house()
		c.World.Map.Regions = append(c.World.Map.Regions, world.Region{ID: "cellar", Name: "Vaults"})
		return c
	}

	c := twin()
	changes := ok[world.AlsoChanged](t)(c.World.DeleteRegion("cellar"))
	want(t, "Place after the Region", c.World.Objectives[0].Place, "cellar")
	want(t, "Shows after the Region", c.World.Objectives[0].Shows, []ident.RoomID{"cellar", "yard"})
	want(t, "changed Objectives", len(changes.Objectives), 0)

	c = twin()
	ok[world.AlsoChanged](t)(c.World.DeleteRoom("cellar"))
	want(t, "Place after the Room", c.World.Objectives[0].Place, "cellar")
	want(t, "Shows after the Room", c.World.Objectives[0].Shows, []ident.RoomID{"yard"})
}

func TestAnEmptyTriggerGoesWhenItsObjectiveGetsAnotherEnding(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*world.World) (world.AlsoChanged, error){
		"a text": func(w *world.World) (world.AlsoChanged, error) {
			return w.EditObjective("leave", world.ObjectiveEdit{DoneWhen: text("They are out.")})
		},
		"another Event": func(w *world.World) (world.AlsoChanged, error) {
			by := ident.TriggerKey("drip")
			w.Triggers[0].Objective = ""
			return w.EditObjective("leave", world.ObjectiveEdit{DoneBy: &by})
		},
		"its Objective is deleted and it is loose": func(w *world.World) (world.AlsoChanged, error) {
			w.Triggers[len(w.Triggers)-1].Objective = ""
			return w.DeleteObjective("leave")
		},
	} {
		c := house()
		ok[world.AlsoChanged](t)(c.World.DeleteLoreEntry("rats"))
		door := c.World.Triggers[len(c.World.Triggers)-1]
		want(t, name+": the empty Trigger that ends an Objective stays", door.Key, ident.TriggerKey("door"))
		c.World.Scenarios[0].FiredTriggers = []ident.TriggerKey{"door"}

		changes, err := end(&c.World)

		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if slices.ContainsFunc(c.World.Triggers, func(tr world.Trigger) bool { return tr.Key == "door" }) {
			t.Errorf("%s: the empty Trigger is still there", name)
		}
		if len(changes.Triggers) != 1 || changes.Triggers[0].Key != "door" {
			t.Errorf("%s: deleted = %+v", name, changes.Triggers)
		}
		want(t, name+": fired", len(c.World.Scenarios[0].FiredTriggers), 0)
		want(t, name+": scenarios", changes.Scenarios, []ident.ScenarioID{"morning"})
		want(t, name+": starts", len(changes.Starts), 0)
	}
}

func TestADeletedEventOrObjectiveReportsTheScenariosThatCountedItAsFired(t *testing.T) {
	t.Parallel()
	c := house()
	c.World.Scenarios[0].FiredTriggers = []ident.TriggerKey{"drip", "door"}

	changes := ok[world.AlsoChanged](t)(c.World.DeleteTrigger("drip"))
	want(t, "Event", changes, world.AlsoChanged{Scenarios: []ident.ScenarioID{"morning"}})

	changes = ok[world.AlsoChanged](t)(c.World.DeleteObjective("leave"))
	want(t, "Objective", changes.Scenarios, []ident.ScenarioID{"morning"})
	want(t, "starts", len(changes.Starts), 0)
	want(t, "fired", len(c.World.Scenarios[0].FiredTriggers), 0)
}

func TestAStartingScenarioIsAddedAndChangedOnePartAtATime(t *testing.T) {
	t.Parallel()
	c := house()
	id := ok[ident.ScenarioID](t)(c.World.AddScenario("Night", "shed", "t1"))
	room := ident.RoomID("yard")

	for _, edit := range []world.ScenarioEdit{
		{Description: text("Late."), Text: text("It is dark."), Premise: text("You woke."), StartingRoom: &room},
		{AddCharacter: "ann"}, {AddCharacter: "bo"}, {RemoveCharacter: "ann"},
		{AddObjective: "wake"},
		{AddFired: "drip"}, {AddFired: "wind"}, {RemoveFired: "drip"},
	} {
		ok[world.AlsoChanged](t)(c.World.EditScenario(id, edit, c.CharacterList()))
	}

	want(t, "scenario", c.World.Scenarios[1], world.Scenario{
		ID: "night_t1", Name: "Night", Description: "Late.", StartingRoomID: "yard", Text: "It is dark.", StartPremise: "You woke.",
		Characters: []ident.CharacterID{"bo"}, Objectives: []ident.ObjectiveKey{"wake"}, FiredTriggers: []ident.TriggerKey{"wind"},
	})
	for reason, edit := range map[string]world.ScenarioEdit{
		"no Room 'attic'":         {StartingRoom: new(ident.RoomID)},
		"no Character 'cy'":       {AddCharacter: "cy"},
		"one waits for the other": {AddObjective: "leave"},
		"no Event or Nudge":       {AddFired: "bell"},
	} {
		if edit.StartingRoom != nil {
			*edit.StartingRoom = "attic"
		}
		wantNothing(t, c, reason, func(c *world.Contents) error {
			_, err := c.World.EditScenario(id, edit, c.CharacterList())
			return err
		})
	}
}

func TestEveryStartingScenarioCanBeDeleted(t *testing.T) {
	t.Parallel()
	c := house()
	c.World.DefaultScenarioID = "morning"

	changes := ok[world.AlsoChanged](t)(c.World.DeleteScenario("morning"))

	want(t, "scenarios", len(c.World.Scenarios), 0)
	want(t, "default", c.World.DefaultScenarioID, ident.ScenarioID(""))
	want(t, "changes", changes, world.AlsoChanged{DefaultScenario: true})
}

func TestALoreEntryIsAddedAndChanged(t *testing.T) {
	t.Parallel()
	c := house()
	key := ok[ident.LoreKey](t)(c.World.AddLoreEntry("Old Well", "t1"))
	keyed := world.LoadKeyed

	ok[world.AlsoChanged](t)(c.World.EditLoreEntry(key, world.LoreEdit{Text: text("Deep."), Mode: &keyed, AddKey: "well"}))
	ok[world.AlsoChanged](t)(c.World.EditLoreEntry(key, world.LoreEdit{AddKey: "water"}))
	ok[world.AlsoChanged](t)(c.World.EditLoreEntry(key, world.LoreEdit{RemoveKey: "well"}))

	entry, _ := c.World.Lorebook.Entry(key)
	want(t, "entry", entry, world.LoreEntry{Key: "old_well_t1", Name: "Old Well", Text: "Deep.", Mode: world.LoadKeyed, Keys: []string{"water"}})
	wantNothing(t, c, "always on or keyed", func(c *world.Contents) error {
		bad := world.LoadingMode("sometimes")
		_, err := c.World.EditLoreEntry(key, world.LoreEdit{Mode: &bad})
		return err
	})
}

func TestADeletedLoreEntryLeavesTheObjectivesAndTheTriggers(t *testing.T) {
	t.Parallel()
	c := house()
	c.World.Scenarios[0].FiredTriggers = []ident.TriggerKey{"squeak"}
	squeak := c.World.Triggers[2]

	changes := ok[world.AlsoChanged](t)(c.World.DeleteLoreEntry("rats"))

	want(t, "entries", len(c.World.Lorebook.Entries), 0)
	want(t, "Material", len(c.World.Objectives[0].Material), 0)
	want(t, "triggers", []ident.TriggerKey{c.World.Triggers[0].Key, c.World.Triggers[1].Key, c.World.Triggers[2].Key, c.World.Triggers[3].Key},
		[]ident.TriggerKey{"drip", "wind", "knock", "met"})
	want(t, "fired", len(c.World.Scenarios[0].FiredTriggers), 0)
	want(t, "changes", changes, world.AlsoChanged{
		Objectives: []ident.ObjectiveKey{"wake"},
		Loads:      []ident.TriggerKey{"drip", "door"},
		Triggers:   []world.Trigger{squeak},
		Scenarios:  []ident.ScenarioID{"morning"},
	})
}

func TestANewCharacterTakesAFreeName(t *testing.T) {
	t.Parallel()
	c := house()

	id := ok[ident.CharacterID](t)(c.AddCharacter(" Cy ", "t1"))

	want(t, "id", id, ident.CharacterID("cy_t1"))
	want(t, "name", c.Characters[id].Name, "Cy")
	wantNothing(t, c, "already exists", func(c *world.Contents) error {
		_, err := c.AddCharacter("ann", "t2")
		return err
	})
}

func TestACharacterEditChangesHerFieldsAndHerLoading(t *testing.T) {
	t.Parallel()
	c := house()
	keyed, always := world.LoadKeyed, world.LoadAlwaysOn

	for _, edit := range []world.CharacterEdit{
		{Description: text("Tall."), Personality: text("Calm."), Scenario: text("Waits."), Secrets: text("None."),
			ExampleDialogue: text("Hm."), ProfileImage: text("p.png"), HeadshotImage: text("h.png"), Name: text("Anna")},
		{AddItem: "lamp"}, {AddItem: "rope"}, {SetItem: &world.ItemEdit{Old: "rope", Text: " a rope "}}, {RemoveItem: "lamp"}, {RemoveItem: "lamp"},
		{SetRelationship: &world.Relationship{WithPersona: true, Static: "Trusts."}},
		{SetRelationship: &world.Relationship{With: "bo", Static: "Rivals."}},
		{RemoveRelationship: &world.Relationship{WithPersona: true}},
		{Mode: &keyed, AddKey: "annie"},
	} {
		ok[world.AlsoChanged](t)(c.EditCharacter("ann", edit))
	}

	want(t, "card", c.Characters["ann"], world.CardSheet{
		Name: "Anna", Description: "Tall.", Personality: "Calm.", Scenario: "Waits.", Secrets: "None.", ExampleDialogue: "Hm.",
		ProfileImage: "p.png", HeadshotImage: "h.png", Inventory: []string{"a rope"},
		Relationships: []world.Relationship{{With: "bo", Static: "Rivals."}},
	})
	want(t, "rules", c.World.Lorebook.CharacterModes, []world.CharacterLoadRule{
		{CharacterID: "bo", Mode: world.LoadKeyed}, {CharacterID: "ann", Mode: world.LoadKeyed, Keys: []string{"annie"}},
	})
	ok[world.AlsoChanged](t)(c.EditCharacter("ann", world.CharacterEdit{Mode: &always, RemoveKey: "annie"}))
	want(t, "a rule that says nothing goes", c.World.Lorebook.CharacterModes, house().World.Lorebook.CharacterModes)
	wantNothing(t, c, "no Character 'cy'", func(c *world.Contents) error {
		_, err := c.EditCharacter("ann", world.CharacterEdit{SetRelationship: &world.Relationship{With: "cy", Static: "?"}})
		return err
	})
}

func TestADeletedCharacterLeavesTheScenariosTheLorebookAndTheLoads(t *testing.T) {
	t.Parallel()
	c := house()
	knock := c.World.Triggers[3]

	changes := ok[world.AlsoChanged](t)(c.DeleteCharacter("bo"))

	want(t, "scenario", c.World.Scenarios[0].Characters, []ident.CharacterID{"ann"})
	want(t, "rules", len(c.World.Lorebook.CharacterModes), 0)
	want(t, "loads", len(c.World.Triggers[0].Loads.Characters), 0)
	want(t, "the condition that names him stays", c.World.Triggers[len(c.World.Triggers)-2].CharacterID, ident.CharacterID("bo"))
	want(t, "the Relationship that names him stays", c.Characters["ann"].Relationships, house().Characters["ann"].Relationships)
	want(t, "changes", changes, world.AlsoChanged{
		Scenarios: []ident.ScenarioID{"morning"},
		Loads:     []ident.TriggerKey{"drip"},
		Triggers:  []world.Trigger{knock},
	})
}

func TestAnObjectiveShowsOneMoreOrOneLessRoom(t *testing.T) {
	t.Parallel()
	c := house()

	ok[world.AlsoChanged](t)(c.World.EditObjective("wake", world.ObjectiveEdit{AddShows: "shed"}))
	ok[world.AlsoChanged](t)(c.World.EditObjective("wake", world.ObjectiveEdit{RemoveShows: "cellar"}))

	want(t, "Shows", c.World.Objectives[0].Shows, []ident.RoomID{"yard", "shed"})
	wantNothing(t, c, "no Room 'attic'", func(c *world.Contents) error {
		_, err := c.World.EditObjective("wake", world.ObjectiveEdit{AddShows: "attic"})
		return err
	})
}

func TestAnEditOfAPartThatIsGoneStoresNothing(t *testing.T) {
	t.Parallel()
	name := world.RoomEdit{Name: text("New")}
	for part, edit := range map[string]func(*world.Contents) error{
		"add a Room":      func(c *world.Contents) error { _, err := c.World.AddRoom("gone", "New", "t"); return err },
		"edit a Room":     func(c *world.Contents) error { _, err := c.World.EditRoom("gone", name); return err },
		"delete a Room":   func(c *world.Contents) error { _, err := c.World.DeleteRoom("gone"); return err },
		"edit a Region":   func(c *world.Contents) error { _, err := c.World.EditRegion("gone", world.RegionEdit{}); return err },
		"delete a Region": func(c *world.Contents) error { _, err := c.World.DeleteRegion("gone"); return err },
		"edit a scenario": func(c *world.Contents) error {
			_, err := c.World.EditScenario("gone", world.ScenarioEdit{}, nil)
			return err
		},
		"delete a scenario":   func(c *world.Contents) error { _, err := c.World.DeleteScenario("gone"); return err },
		"edit a Lore entry":   func(c *world.Contents) error { _, err := c.World.EditLoreEntry("gone", world.LoreEdit{}); return err },
		"delete a Lore entry": func(c *world.Contents) error { _, err := c.World.DeleteLoreEntry("gone"); return err },
		"edit a Character":    func(c *world.Contents) error { _, err := c.EditCharacter("gone", world.CharacterEdit{}); return err },
		"delete a Character":  func(c *world.Contents) error { _, err := c.DeleteCharacter("gone"); return err },
	} {
		c := house()
		if err := edit(&c); !errors.Is(err, errtext.ErrNotFound) {
			t.Errorf("%s: got %v, want not found", part, err)
		}
		want(t, part, c, house())
	}
}

// breakHouse gives house a broken link of each kind, as a file may.
func breakHouse() world.Contents {
	c := house()
	c.World.Map.Regions[0].TravelRoom = "lost"
	c.World.Map.Regions[0].TravelDirections["lost"] = "up"
	c.World.Map.Regions[0].Rooms[0].Exits["east"] = "lost"
	c.World.Scenarios[0].StartingRoomID = "lost"
	c.World.Scenarios[0].Characters = append(c.World.Scenarios[0].Characters, "lost")
	c.World.Objectives[0].Material = append(c.World.Objectives[0].Material, "lost")
	c.World.Objectives[0].Shows = append(c.World.Objectives[0].Shows, "lost")
	c.World.Triggers[0].Loads.Lore = append(c.World.Triggers[0].Loads.Lore, "lost")
	ann := c.Characters["ann"]
	ann.Relationships = append(slices.Clone(ann.Relationships), world.Relationship{With: "lost", Static: "?"})
	c.Characters["ann"] = ann
	return c
}

func TestAWorldThatAlreadyBreaksARuleCanStillBeEdited(t *testing.T) {
	t.Parallel()
	c := breakHouse()

	ok[world.AlsoChanged](t)(c.World.EditRoom("hall", world.RoomEdit{Name: text("Great hall")}))
	ok[world.AlsoChanged](t)(c.World.EditRegion("inside", world.RegionEdit{Name: text("In")}))
	ok[world.AlsoChanged](t)(c.World.EditScenario("morning", world.ScenarioEdit{Name: text("Dawn")}, c.CharacterList()))
	ok[world.AlsoChanged](t)(c.World.EditLoreEntry("rats", world.LoreEdit{Text: text("Small.")}))
	ok[world.AlsoChanged](t)(c.EditCharacter("ann", world.CharacterEdit{
		Description: text("Tall."), SetRelationship: &world.Relationship{With: "lost", Static: "Gone."},
	}))
	ok[world.AlsoChanged](t)(c.World.EditObjective("wake", world.ObjectiveEdit{AddShows: "shed"}))

	want(t, "the broken starting Room stays", c.World.Scenarios[0].StartingRoomID, ident.RoomID("lost"))
}

func TestAnItemIsNamedByItsTextAndAChangeLeavesOneOfACopy(t *testing.T) {
	t.Parallel()
	c := house()
	card := c.Characters["ann"]
	card.Inventory = []string{"rope", "lamp", "rope", "key"}
	c.Characters["ann"] = card
	ok[world.AlsoChanged](t)(c.EditCharacter("ann", world.CharacterEdit{SetItem: &world.ItemEdit{Old: "rope", Text: "cord"}}))
	want(t, "renamed", c.Characters["ann"].Inventory, []string{"cord", "lamp", "key"})
	card.Inventory = []string{"rope", "lamp", "rope"}
	c.Characters["ann"] = card
	ok[world.AlsoChanged](t)(c.EditCharacter("ann", world.CharacterEdit{RemoveItem: "rope"}))
	want(t, "removed", c.Characters["ann"].Inventory, []string{"lamp"})
	if _, err := c.EditCharacter("ann", world.CharacterEdit{SetItem: &world.ItemEdit{Old: "rope", Text: "cord"}}); err == nil {
		t.Error("an item that is gone was renamed")
	}
}
