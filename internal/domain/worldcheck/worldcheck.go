// Package worldcheck says what is wrong with a World. The check page, the pages of the parts, the
// save of an edit and the start of a Game all ask it, so that they always say the same.
package worldcheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Finding is one thing that is wrong with a World, in plain words, at the part where it is put
// right.
type Finding struct {
	// Stops says that a Game cannot be played. Everything else is only something to look at.
	Stops bool
	// Group is a kind that a World often has many of, so a list can show them as one.
	Group Group
	Part  world.PartRef
	// Name is what the part is called, and empty for the World itself.
	Name string
	Text string
	// Item is what a finding of a Group names under the sentence of its group.
	Item string
}

type Group string

const (
	GroupExits  Group = "exits"
	GroupHidden Group = "hidden"
)

// Stops are the mistakes that keep a Game of the World from being played.
func Stops(w world.World) []Finding {
	var found []Finding
	stop := func(part world.PartRef, name, text string) {
		found = append(found, Finding{Stops: true, Part: part, Name: name, Text: text})
	}
	for _, s := range w.Scenarios {
		if _, ok := w.Map.Room(s.StartingRoomID); !ok {
			stop(ref(world.PartScenario, s.ID), s.Name, fmt.Sprintf(
				"The starting scenario “%s” starts in the Room “%s”, which is not on the map.", s.Name, s.StartingRoomID))
		}
	}
	if len(w.Scenarios) == 0 {
		if _, ok := w.Map.Room(story.DefaultStartingRoomID()); !ok {
			stop(world.PartRef{}, "", "There is no starting scenario, so a Game has no Room to start in. Add a starting scenario.")
		}
	}
	seen := map[ident.RoomID]bool{}
	for _, room := range w.Map.Rooms() {
		if seen[room.ID] {
			stop(ref(world.PartRoom, room.ID), room.Name, fmt.Sprintf(
				"Two Rooms have the key “%s”, so nothing can reach the Room “%s”.", room.ID, room.Name))
		}
		seen[room.ID] = true
	}
	return found
}

// Faults are the Stops that are mistakes, and not only a World that is not finished: a World
// without a starting scenario can be kept and brought in.
func Faults(w world.World) []Finding {
	return slices.DeleteFunc(Stops(w), func(f Finding) bool { return f.Part == (world.PartRef{}) })
}

// Check is everything that is wrong with the World, what stops a Game first.
func Check(c world.Contents) []Finding {
	w := c.World
	k := &checker{w: w, characters: c.CharacterList(), never: story.NeverStarts(w.Objectives, w.Scenarios)}
	k.found = Stops(w)
	k.objectives()
	k.triggers()
	k.scenarios()
	k.rooms()
	k.cards(c)
	k.lore()
	return k.found
}

type checker struct {
	w          world.World
	characters []world.Character
	never      map[ident.ObjectiveKey]bool
	found      []Finding
}

func ref[K ~string](kind world.PartKind, key K) world.PartRef {
	return world.PartRef{Kind: kind, Key: string(key)}
}

func (k *checker) look(part world.PartRef, name, format string, args ...any) {
	k.found = append(k.found, Finding{Part: part, Name: name, Text: fmt.Sprintf(format, args...)})
}

func (k *checker) lookGroup(group Group, part world.PartRef, name, item, format string, args ...any) {
	k.look(part, name, format, args...)
	last := &k.found[len(k.found)-1]
	last.Group, last.Item = group, item
}

func (k *checker) hasCharacter(id ident.CharacterID) bool {
	return slices.ContainsFunc(k.characters, func(c world.Character) bool { return c.ID == id })
}

func (k *checker) hasTrigger(key ident.TriggerKey) (world.Trigger, bool) {
	at := slices.IndexFunc(k.w.Triggers, func(t world.Trigger) bool { return t.Key == key })
	if at < 0 {
		return world.Trigger{}, false
	}
	return k.w.Triggers[at], true
}

func (k *checker) missingLore(keys []ident.LoreKey) []string {
	var missing []string
	for _, key := range keys {
		if _, ok := k.w.Lorebook.Entry(key); !ok {
			missing = append(missing, string(key))
		}
	}
	return missing
}

func (k *checker) objectives() {
	w := k.w
	for _, o := range w.Objectives {
		part, name := ref(world.PartObjective, o.Key), o.DisplayName()
		if why := NeverStarts(w, o); why != "" {
			k.look(part, name, "The Objective “%s” never starts: %s.", name, why)
		}
		if Unended(w, o) {
			k.look(part, name, "The Objective “%s” has no ending. %s", name, UnendedResult(w, o))
		}
		if o.DoneBy != "" {
			t, ok := k.hasTrigger(o.DoneBy)
			switch err := w.CheckEndsObjective(o, o.DoneBy); {
			case !ok:
				k.look(part, name, "The Objective “%s” ends with the Event “%s”, which is not in this World.", name, o.DoneBy)
			case t.Objective != o.Key && t.Nudge == "":
				k.look(part, name, "The Objective “%s” ends with the Event “%s”, which does not belong to it. "+
					"The Event can happen at another time and then ends nothing.", name, t.DisplayName())
			case err != nil:
				k.look(part, name, "The Objective “%s” never ends. %s", name, err.Error())
			}
		}
		if strings.TrimSpace(o.Direction) == "" {
			k.look(part, name, "The Objective “%s” has no Direction, so the narrator does not know what to steer for.", name)
		}
		if o.Place != "" && w.PlaceName(o.Place) == "" {
			k.look(part, name, "The Objective “%s” has the Place “%s”, which is not on the map.", name, o.Place)
		}
		for _, room := range o.Shows {
			if _, ok := w.Map.Room(room); !ok {
				k.look(part, name, "The Objective “%s” shows the Room “%s”, which is not on the map.", name, room)
			}
		}
		for _, key := range k.missingLore(o.Material) {
			k.look(part, name, "The Objective “%s” loads the Lore entry “%s”, which is not in this World.", name, key)
		}
	}
}

func (k *checker) triggers() {
	w := k.w
	for _, t := range w.Triggers {
		part, name := ref(world.PartTrigger, t.Key), t.DisplayName()
		called := t.Kind().String() + " “" + name + "”"
		flags := Flags(w, k.characters, t, k.never)
		for _, flag := range flags {
			k.look(part, name, "The %s never comes: %s.", called, flag.Sentence())
		}
		if err := world.ValidateTriggerFields(t); err != nil && len(flags) == 0 {
			k.look(part, name, "The %s is not complete: %s", called, err.Error())
		}
		for _, id := range t.Loads.Characters {
			if !k.hasCharacter(id) {
				k.look(part, name, "The %s loads the Character “%s”, who is not in this World.", called, id)
			}
		}
		for _, key := range k.missingLore(t.Loads.Lore) {
			k.look(part, name, "The %s loads the Lore entry “%s”, which is not in this World.", called, key)
		}
		if t.Nudge != "" {
			continue
		}
		if _, blocker := Together(w, t); blocker != "" && t.Narration != nil {
			k.look(part, name, "The %s waits behind “%s”, which repeats: only one Event can have its scene after a "+
				"Narration.", called, blocker)
		}
		if t.Narration != nil && len(flags) == 0 && unconditional(t) && comesFirst(w, t) {
			ends := ""
			if at := slices.IndexFunc(w.Objectives, func(o world.Objective) bool { return o.DoneBy == t.Key }); at >= 0 {
				ends = " It ends the Objective “" + w.Objectives[at].DisplayName() + "” at once."
			}
			when := "comes with the first Narration of the Game"
			if eventBefore(w, t) {
				when = "comes early in the Game, after the Events before it that are due, one with each Narration"
			}
			k.look(part, name, "The Event “%s” has no condition, so it %s.%s "+
				"Add a condition if the player should do something first.", name, when, ends)
		}
		k.unledPlace(t, part, name, called)
	}
}

// eventBefore says that an Event before t in the World can be due after the same Narration. Only
// one Event comes with a Narration, so t then waits.
func eventBefore(w world.World, t world.Trigger) bool {
	for _, other := range w.Triggers {
		if other.Key == t.Key {
			break
		}
		if other.Nudge == "" && rules.CanComeTogether(w, t, other) {
			return true
		}
	}
	return false
}

// unconditional says that the author set nothing that the Event waits for.
func unconditional(t world.Trigger) bool {
	return t.Place() == "" && t.Requirement == nil && (t.After == nil || *t.After == 0)
}

// comesFirst says that a Game can begin with the Objective of the Event current, or that the Event
// has none.
func comesFirst(w world.World, t world.Trigger) bool {
	o, ok := w.Objective(t.Objective)
	if !ok {
		return true
	}
	if len(w.Scenarios) == 0 {
		return len(o.Needs) == 0
	}
	return slices.ContainsFunc(w.Scenarios, func(s world.Scenario) bool {
		return story.StartingObjectives(w.Objectives, s.Objectives)[o.Key].Status == story.ObjectiveCurrent
	})
}

// unledPlace finds an Event of an Objective that has a Place, when the Event waits in a Region
// that is neither that of the Place, nor one where the story was just before, nor next to one of
// these.
func (k *checker) unledPlace(t world.Trigger, part world.PartRef, name, called string) {
	w := k.w
	o, ok := w.Objective(t.Objective)
	region, placed := regionOf(w, t.Place())
	if !ok || !placed {
		return
	}
	led, points := regionOf(w, o.Place)
	if !points {
		return
	}
	near := cameFrom(w, o)
	near[led] = true
	for _, room := range w.Map.Rooms() {
		if !near[room.RegionID] {
			continue
		}
		for _, to := range room.Exits {
			if r, ok := regionOf(w, string(to)); ok && r == region {
				return
			}
		}
	}
	if !near[region] {
		k.look(part, name, "The %s waits in “%s”, but its Objective “%s” leads the player to “%s”.",
			called, w.PlaceName(t.Place()), o.DisplayName(), w.PlaceName(o.Place))
	}
}

// cameFrom are the Regions of the nearest Objectives before o that say where they happen.
func cameFrom(w world.World, o world.Objective) map[ident.RegionID]bool {
	near := map[ident.RegionID]bool{}
	seen := map[ident.ObjectiveKey]bool{}
	for before := o.Needs; len(before) > 0 && len(near) == 0; {
		var earlier []ident.ObjectiveKey
		for _, key := range before {
			need, ok := w.Objective(key)
			if !ok || seen[key] {
				continue
			}
			seen[key] = true
			places := []string{need.Place}
			for _, t := range w.Triggers {
				if t.Objective == key {
					places = append(places, t.Place())
				}
			}
			for _, place := range places {
				if r, ok := regionOf(w, place); ok {
					near[r] = true
				}
			}
			earlier = append(earlier, need.Needs...)
		}
		before = earlier
	}
	return near
}

func regionOf(w world.World, place string) (ident.RegionID, bool) {
	if w.Map.HasRegion(ident.RegionID(place)) {
		return ident.RegionID(place), true
	}
	room, ok := w.Map.Room(ident.RoomID(place))
	return room.RegionID, ok
}

func (k *checker) scenarios() {
	w := k.w
	usual := func(s world.Scenario) bool { return s.ID == w.DefaultScenarioID }
	if w.DefaultScenarioID != "" && !slices.ContainsFunc(w.Scenarios, usual) {
		k.look(world.PartRef{}, "", "The default starting scenario “%s” is not in this World.", w.DefaultScenarioID)
	}
	for _, s := range w.Scenarios {
		part := ref(world.PartScenario, s.ID)
		for _, id := range s.Characters {
			if !k.hasCharacter(id) {
				k.look(part, s.Name, "The starting scenario “%s” names the Character “%s”, who is not in this World.", s.Name, id)
			}
		}
		for _, key := range s.Objectives {
			if _, ok := w.Objective(key); !ok {
				k.look(part, s.Name, "The starting scenario “%s” starts with the Objective “%s”, which is not in this World.", s.Name, key)
			}
		}
		for _, key := range s.FiredTriggers {
			if _, ok := k.hasTrigger(key); !ok {
				k.look(part, s.Name, "The starting scenario “%s” says that “%s” already happened, but no Event or Nudge has that key.", s.Name, key)
			}
		}
	}
}

func (k *checker) rooms() {
	w := k.w
	ledTo := map[ident.RoomID]bool{story.DefaultStartingRoomID(): len(w.Scenarios) == 0}
	for _, s := range w.Scenarios {
		ledTo[s.StartingRoomID] = true
	}
	inRegion := map[ident.RegionID]int{}
	for _, region := range w.Map.Regions {
		ledTo[region.TravelRoom] = true
		inRegion[region.ID] = len(region.Rooms)
		for _, room := range region.Rooms {
			for _, to := range room.Exits {
				ledTo[to] = true
			}
		}
	}
	for _, region := range w.Map.Regions {
		if _, ok := w.Map.Room(region.TravelRoom); !ok && region.TravelRoom != "" {
			k.look(ref(world.PartRegion, region.ID), region.Name, "The Travel Room of “%s” is “%s”, which is not on the map.",
				region.Name, region.TravelRoom)
		}
	}
	shown := map[ident.RoomID]bool{}
	for _, o := range w.Objectives {
		for _, room := range w.Map.Rooms() {
			if o.ShowsRoom(room) {
				shown[room.ID] = true
			}
		}
	}
	for _, region := range w.Map.Regions {
		for _, room := range region.Rooms {
			part := ref(world.PartRoom, room.ID)
			// A Region of one Room is a place that the player travels to.
			if !ledTo[room.ID] && inRegion[region.ID] > 1 {
				k.look(part, room.Name, "No exit leads to the Room “%s”.", room.Name)
			}
			if (room.Hidden || region.Hidden) && !shown[room.ID] {
				k.lookGroup(GroupHidden, part, room.Name, room.Name, "Nothing tells the player about the hidden Room “%s”. It shows on the map only "+
					"after a visit. To show it earlier, name it in “Shows hidden Rooms” of an Objective.", room.Name)
			}
			for _, side := range world.ExitSides {
				if to, ok := room.Exits[side]; ok {
					if _, there := w.Map.Room(to); !there {
						k.look(part, room.Name, "The exit %s of “%s” leads to the Room “%s”, which is not on the map.", side, room.Name, to)
					}
				}
			}
			for _, exit := range Unmentioned(w.Map, room) {
				k.lookGroup(GroupExits, part, room.Name,
					fmt.Sprintf("“%s”: %s to “%s”", room.Name, exit.Side, exit.Name), "The Description of “%s” does not mention the exit %s to “%s”.",
					room.Name, exit.Side, exit.Name)
			}
		}
	}
}

func (k *checker) cards(c world.Contents) {
	relationships := func(part world.PartRef, card world.CardSheet) {
		for _, r := range card.Relationships {
			if !k.hasCharacter(r.With) {
				k.look(part, card.Name, "“%s” has a relationship with “%s”, who is not in this World.", card.Name, r.With)
			}
		}
	}
	for _, character := range k.characters {
		relationships(ref(world.PartCharacter, character.ID), character.CardSheet)
	}
	for _, persona := range c.PersonaList() {
		relationships(ref(world.PartPersona, persona.Key), persona.CardSheet)
	}
}

func (k *checker) lore() {
	w := k.w
	loaded := map[ident.LoreKey]bool{}
	for _, o := range w.Objectives {
		for _, key := range o.Material {
			loaded[key] = true
		}
	}
	for _, t := range w.Triggers {
		for _, key := range t.Loads.Lore {
			loaded[key] = true
		}
	}
	for _, e := range w.Lorebook.Entries {
		if e.Mode == world.LoadKeyed && !loaded[e.Key] && !slices.ContainsFunc(e.Keys, func(key string) bool { return strings.TrimSpace(key) != "" }) {
			name := e.DisplayName()
			k.look(ref(world.PartLoreEntry, e.Key), name, "The Lore entry “%s” is never used: it has no key word, and nothing loads it.", name)
		}
	}
}
