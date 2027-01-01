package worldeditor

import (
	"cmp"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// LinkGroup is the parts of one kind that a part is connected to.
type LinkGroup struct {
	Title string
	Links []Link
}

// Link is one connected part. Note says when a Trigger fires.
type Link struct {
	Ref  world.PartRef
	Name string
	Note string
}

// partGroups are the kinds of part and the title of each, in the order in which Find and the links
// of a page show them.
var partGroups = []struct {
	kind  world.PartKind
	title string
}{
	{world.PartScenario, "Starting scenarios"},
	{world.PartObjective, "Objectives"},
	{world.PartTrigger, "Events and Nudges"},
	{world.PartRegion, "Regions"},
	{world.PartRoom, "Rooms"},
	{world.PartCharacter, "Characters"},
	{world.PartPersona, "World Personas"},
	{world.PartLoreEntry, "Lore entries"},
}

// links gives what part is connected to, whichever of the two names the other.
func links(c world.Contents, part world.PartRef) []LinkGroup {
	connected := map[world.PartRef]bool{}
	for from, to := range connections(c.World) {
		for _, other := range to {
			if from == part {
				connected[other] = true
			}
			if other == part {
				connected[from] = true
			}
		}
	}
	delete(connected, part)

	var out []LinkGroup
	items := flatten(groups(c))
	for _, g := range partGroups {
		group := LinkGroup{Title: g.title}
		for _, item := range items {
			if item.Ref.Kind != g.kind || !connected[item.Ref] {
				continue
			}
			link := Link{Ref: item.Ref, Name: item.Name}
			if g.kind == world.PartTrigger {
				i := slices.IndexFunc(c.World.Triggers, func(t world.Trigger) bool { return string(t.Key) == item.Ref.Key })
				trigger := c.World.Triggers[i]
				link.Note = TriggerWhen(c.World, c.CharacterList(), trigger)
				if objectives, _ := rules.CountedBy(c.World, trigger); len(objectives) > 0 {
					link.Note = "In “" + objectives[0].DisplayName() + "” · " + link.Note
				}
			}
			group.Links = append(group.Links, link)
		}
		if g.kind == world.PartTrigger {
			byStory(c.World, group.Links)
		}
		if len(group.Links) > 0 {
			out = append(out, group)
		}
	}
	return out
}

// byStory puts Events and Nudges in the order of the story of their Objectives, so that the first
// appearance of what they are connected to stands first. Those of no Objective come after.
func byStory(w world.World, links []Link) {
	order := inStoryOrder(w.Objectives)
	at := func(l Link) int {
		i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return string(t.Key) == l.Ref.Key })
		if objectives, _ := rules.CountedBy(w, w.Triggers[i]); len(objectives) > 0 {
			return slices.Index(order, objectives[0].Key)
		}
		return len(order)
	}
	slices.SortStableFunc(links, func(a, b Link) int { return cmp.Compare(at(a), at(b)) })
}

// connections gives, for each part that names others, the parts that it names. A name of a part that
// is not there connects nothing, because no list holds it.
func connections(w world.World) map[world.PartRef][]world.PartRef {
	out := map[world.PartRef][]world.PartRef{}
	add := func(from world.PartRef, to ...world.PartRef) { out[from] = append(out[from], to...) }
	place := func(id string) world.PartRef {
		if _, ok := w.Map.Room(ident.RoomID(id)); ok {
			return ref(world.PartRoom, id)
		}
		return ref(world.PartRegion, id)
	}
	for _, s := range w.Scenarios {
		from := ref(world.PartScenario, s.ID)
		add(from, ref(world.PartRoom, s.StartingRoomID))
		add(from, refs(world.PartCharacter, s.Characters)...)
		add(from, refs(world.PartObjective, s.Objectives)...)
		add(from, refs(world.PartTrigger, s.FiredTriggers)...)
	}
	for _, o := range w.Objectives {
		from := ref(world.PartObjective, o.Key)
		add(from, refs(world.PartObjective, o.Needs)...)
		add(from, refs(world.PartLoreEntry, o.Material)...)
		add(from, refs(world.PartRoom, o.Shows)...)
		add(from, ref(world.PartTrigger, o.DoneBy), place(o.Place))
	}
	for _, t := range w.Triggers {
		from := ref(world.PartTrigger, t.Key)
		add(from, ref(world.PartObjective, t.Objective), place(t.Place()), ref(world.PartCharacter, t.CharacterID))
		add(from, refs(world.PartCharacter, t.Loads.Characters)...)
		add(from, refs(world.PartLoreEntry, t.Loads.Lore)...)
	}
	for _, region := range w.Map.Regions {
		for _, room := range region.Rooms {
			from := ref(world.PartRoom, room.ID)
			add(from, ref(world.PartRegion, region.ID))
			for _, to := range room.Exits {
				add(from, ref(world.PartRoom, to))
			}
		}
	}
	return out
}

func refs[K ~string](kind world.PartKind, keys []K) []world.PartRef {
	out := make([]world.PartRef, len(keys))
	for i, key := range keys {
		out[i] = ref(kind, key)
	}
	return out
}

// flatten gives every part of the list, each with the parts under it after it.
func flatten(groups []Group) []Item {
	var out []Item
	var walk func([]Item)
	walk = func(items []Item) {
		for _, item := range items {
			out = append(out, item)
			walk(item.Children)
		}
	}
	for _, g := range groups {
		walk(g.Items)
	}
	return out
}
