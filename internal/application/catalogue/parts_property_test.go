package catalogue_test

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
)

// brokenLinks names each exit, starting Room, Objective link, Lore name and Character of a
// starting scenario that names a part which the World does not have, and the same of the other
// places that an edit cleans.
func brokenLinks(c world.Contents) map[string]bool {
	w := c.World
	out := map[string]bool{}
	note := func(ok bool, format string, args ...any) {
		if !ok {
			out[fmt.Sprintf(format, args...)] = true
		}
	}
	room := func(id ident.RoomID) bool { _, ok := w.Map.Room(id); return ok }
	place := func(id string) bool { return id == "" || room(ident.RoomID(id)) || w.Map.HasRegion(ident.RegionID(id)) }
	objective := func(key ident.ObjectiveKey) bool { _, ok := w.Objective(key); return ok }
	lore := func(key ident.LoreKey) bool { _, ok := w.Lorebook.Entry(key); return ok }
	character := func(id ident.CharacterID) bool { _, ok := c.Characters[id]; return ok }
	for _, region := range w.Map.Regions {
		note(region.TravelRoom == "" || room(region.TravelRoom), "Travel Room of %s: %s", region.ID, region.TravelRoom)
		for to := range region.TravelDirections {
			note(w.Map.HasRegion(to), "direction of %s: %s", region.ID, to)
		}
		for _, r := range region.Rooms {
			for side, to := range r.Exits {
				note(room(to), "exit %s of %s: %s", side, r.ID, to)
			}
		}
	}
	for _, s := range w.Scenarios {
		note(room(s.StartingRoomID), "start of %s: %s", s.ID, s.StartingRoomID)
		for _, id := range s.Characters {
			note(character(id), "Character of %s: %s", s.ID, id)
		}
		for _, key := range s.Objectives {
			note(objective(key), "Objective of %s: %s", s.ID, key)
		}
		for _, key := range s.FiredTriggers {
			note(slices.ContainsFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == key }), "fired of %s: %s", s.ID, key)
		}
	}
	for _, o := range w.Objectives {
		note(place(o.Place), "Place of %s: %s", o.Key, o.Place)
		for _, id := range o.Shows {
			note(room(id), "Shows of %s: %s", o.Key, id)
		}
		for _, key := range o.Needs {
			note(objective(key), "Needs of %s: %s", o.Key, key)
		}
		for _, key := range o.Material {
			note(lore(key), "Material of %s: %s", o.Key, key)
		}
	}
	for _, t := range w.Triggers {
		note(t.Objective == "" || objective(t.Objective), "Objective of Trigger %s: %s", t.Key, t.Objective)
		for _, key := range t.Loads.Lore {
			note(lore(key), "Lore of %s: %s", t.Key, key)
		}
		for _, id := range t.Loads.Characters {
			note(character(id), "load of %s: %s", t.Key, id)
		}
	}
	return out
}

// randomEdit applies one edit of a part, which may name a part that is not there.
func randomEdit(rt *rapid.T, c *world.Contents, step int) error {
	pick := func(label string, ids []string) string {
		return rapid.SampledFrom(append(ids, "gone")).Draw(rt, label)
	}
	var rooms, regions, scenarios, objectives, lore, triggers []string
	for _, r := range c.World.Map.Regions {
		regions = append(regions, string(r.ID))
		for _, room := range r.Rooms {
			rooms = append(rooms, string(room.ID))
		}
	}
	for _, s := range c.World.Scenarios {
		scenarios = append(scenarios, string(s.ID))
	}
	for _, o := range c.World.Objectives {
		objectives = append(objectives, string(o.Key))
	}
	for _, e := range c.World.Lorebook.Entries {
		lore = append(lore, string(e.Key))
	}
	for _, t := range c.World.Triggers {
		triggers = append(triggers, string(t.Key))
	}
	var cast []string
	for _, id := range slices.Sorted(maps.Keys(c.Characters)) {
		cast = append(cast, string(id))
	}

	room := func(label string) ident.RoomID { return ident.RoomID(pick(label, rooms)) }
	region := func(label string) ident.RegionID { return ident.RegionID(pick(label, regions)) }
	scenario := ident.ScenarioID(pick("scenario", scenarios))
	entry := ident.LoreKey(pick("lore", lore))
	who := ident.CharacterID(pick("character", cast))
	side := rapid.SampledFrom([]string{"north", "south", "east", "west", "up", "down"}).Draw(rt, "side")
	name := fmt.Sprintf("New %d", step)
	tag := fmt.Sprint(step)

	var err error
	switch rapid.SampledFrom([]string{
		"add Room", "set exit", "remove exit", "move Room", "delete Room",
		"add Region", "edit Region", "delete Region",
		"add scenario", "edit scenario", "delete scenario",
		"add Lore", "delete Lore", "add Character", "delete Character", "shows",
	}).Draw(rt, "edit") {
	case "add Room":
		_, err = c.World.AddRoom(region("region"), name, tag)
	case "set exit":
		_, err = c.World.EditRoom(room("room"), world.RoomEdit{SetExit: world.RoomExit{Side: side, To: room("to")}})
	case "remove exit":
		_, err = c.World.EditRoom(room("room"), world.RoomEdit{RemoveExit: side})
	case "move Room":
		to := region("region")
		_, err = c.World.EditRoom(room("room"), world.RoomEdit{Region: &to})
	case "delete Room":
		_, err = c.World.DeleteRoom(room("room"))
	case "add Region":
		_, err = c.World.AddRegion(name, tag)
	case "edit Region":
		travel := room("travel room")
		_, err = c.World.EditRegion(region("region"), world.RegionEdit{
			TravelRoom: &travel, SetDirection: world.TravelDirection{To: region("other"), Side: side},
		})
	case "delete Region":
		_, err = c.World.DeleteRegion(region("region"))
	case "add scenario":
		_, err = c.World.AddScenario(name, room("room"), tag)
	case "edit scenario":
		start := room("room")
		_, err = c.World.EditScenario(scenario, world.ScenarioEdit{
			StartingRoom: &start, AddCharacter: who, AddObjective: ident.ObjectiveKey(pick("objective", objectives)),
			AddFired: ident.TriggerKey(pick("fired", triggers)),
		}, c.CharacterList())
	case "delete scenario":
		_, err = c.World.DeleteScenario(scenario)
	case "add Lore":
		_, err = c.World.AddLoreEntry(name, tag)
	case "delete Lore":
		_, err = c.World.DeleteLoreEntry(entry)
	case "add Character":
		_, err = c.AddCharacter(name, tag)
	case "delete Character":
		_, err = c.DeleteCharacter(who)
	case "shows":
		_, err = c.World.EditObjective(ident.ObjectiveKey(pick("objective", objectives)),
			world.ObjectiveEdit{AddShows: room("room"), RemoveShows: room("other")})
	}
	return err
}

func breakNoNewLink(rt *rapid.T, c world.Contents) {
	before := brokenLinks(c)
	for step := range rapid.IntRange(1, 20).Draw(rt, "steps") {
		was := c.Clone()
		if err := randomEdit(rt, &c, step); err != nil {
			if !reflect.DeepEqual(c.Clone(), was) {
				rt.Fatalf("a refused edit (%v) changed the World", err)
			}
			continue
		}
		now := brokenLinks(c)
		for link := range now {
			if !before[link] {
				rt.Fatalf("a new broken link: %s", link)
			}
		}
		before = now
	}
}

func shippedContents(t *testing.T) []world.Contents {
	t.Helper()
	shipped := shippeddata.LoadShipped(t, "../../../data")
	out := make([]world.Contents, len(shipped.Worlds))
	for i, w := range shipped.Worlds {
		var cast []world.Character
		for _, c := range shipped.Characters {
			if c.WorldKey == w.Key {
				cast = append(cast, c)
			}
		}
		out[i] = world.NewContents(w, cast, shipped.Personas)
	}
	if len(out) == 0 {
		t.Fatal("no shipped World")
	}
	return out
}

// breakLinks gives c a broken link of each kind, as a file may.
func breakLinks(c world.Contents) world.Contents {
	c = c.Clone()
	w := &c.World
	region := &w.Map.Regions[0]
	region.TravelRoom = "lost"
	region.TravelDirections["lost"] = "north"
	region.Rooms[0].Exits["up"] = "lost"
	for i := range w.Scenarios {
		w.Scenarios[i].StartingRoomID = "lost"
		w.Scenarios[i].Characters = append(w.Scenarios[i].Characters, "lost")
	}
	w.Objectives = append(w.Objectives, world.Objective{
		Key: "lost_goal", Place: "lost", Shows: []ident.RoomID{"lost"}, Needs: []ident.ObjectiveKey{"lost"}, Material: []ident.LoreKey{"lost"},
	})
	w.Triggers = append(w.Triggers, world.Trigger{
		Key: "lost_load", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"lost"}, Characters: []ident.CharacterID{"lost"}},
	})
	return c
}

func TestPropertyEditsOfThePartsOfAShippedWorldBreakNoNewLink(t *testing.T) {
	t.Parallel()
	for _, c := range shippedContents(t) {
		for name, start := range map[string]world.Contents{"as shipped": c, "with broken links": breakLinks(c)} {
			t.Run(string(c.World.Key)+"/"+name, func(t *testing.T) {
				t.Parallel()
				rapid.Check(t, func(rt *rapid.T) { breakNoNewLink(rt, start.Clone()) })
			})
		}
	}
}
