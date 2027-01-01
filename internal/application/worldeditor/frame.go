package worldeditor

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

// Frame is the editor of one World: the list of its parts, the page of the selected one and what
// that part is connected to.
type Frame struct {
	Key     ident.WorldKey
	Name    string
	CanUndo bool
	CanRedo bool
	Tally   Tally

	// Current is the selected part. It is the World settings when the asked part is not there.
	Current world.PartRef

	Groups []Group
	// Find is what the person looks for. Hits are the parts that have it.
	Find string
	Hits []HitGroup

	// Settings is the page of the World settings, and Part the page of any other part.
	Settings *Settings
	Part     *PartPage
	Links    []LinkGroup
}

// Group is one group of the list of parts.
type Group struct {
	Kind world.PartKind
	// Title is the heading of the group.
	Title string
	Count int
	Items []Item
}

// Item is a part in the list.
type Item struct {
	Ref  world.PartRef
	Name string
	// Tag says which of the two a Trigger is: "Event" or "Nudge".
	Tag string
	// Pictured is set for a part that has a portrait, with its path in Image.
	Pictured bool
	Image    string
	// Flagged marks a Trigger that never fires.
	Flagged bool
	// Lacks says in words what the part still needs to work.
	Lacks    string
	Children []Item
}

// Settings is what the page of the World settings edits.
type Settings struct {
	Name             string
	Description      string
	StoryFrame       string
	WritingStyle     string
	DefaultRoomImage string
	NarratorMode     world.NarratorMode
	Perspective      world.Perspective
	Tense            world.Tense
	OptionsAlwaysOn  bool
	SystemPreset     string
	// SystemPresets are the choices of SystemPreset. The first is the Mode default, whose key is empty.
	SystemPresets []Option
}

// Edit reads the editor of a World with part selected. found is false when there is no such World.
func (r *Reader) Edit(ctx context.Context, key ident.WorldKey, part world.PartRef, find string) (frame Frame, found bool, err error) {
	c, found, err := r.contents(ctx, key)
	if err != nil || !found {
		return Frame{}, found, err
	}
	undo, redo, err := r.worlds.Steps(ctx, key)
	if err != nil {
		return Frame{}, false, err
	}
	w := c.World
	frame = Frame{Key: w.Key, Name: w.Name, CanUndo: undo, CanRedo: redo, Tally: checked(c).Tally, Current: part, Find: find}
	frame.Groups = groups(c)
	if part.Kind != world.PartSettings {
		frame.Part = partPage(c, part)
		if frame.Part == nil {
			frame.Current = world.PartRef{Kind: world.PartSettings}
		} else {
			frame.Links = links(c, part)
		}
	}
	if frame.Part == nil {
		frame.Settings = &Settings{
			Name: w.Name, Description: w.Description, StoryFrame: w.StoryFrame, WritingStyle: w.WritingStyle,
			DefaultRoomImage: w.DefaultRoomImage, NarratorMode: w.NarratorMode, Perspective: w.Perspective,
			Tense: w.Tense, OptionsAlwaysOn: w.OptionsAlwaysOn, SystemPreset: string(w.SystemPreset),
		}
		presets, err := r.store.Presets(ctx)
		if err != nil {
			return Frame{}, false, err
		}
		frame.Settings.SystemPresets = systemPresets(presets, w)
	}
	if find != "" {
		frame.Hits = search(c, find)
	}
	return frame, true, nil
}

func groups(c world.Contents) []Group {
	w := c.World
	never := story.NeverStarts(w.Objectives, w.Scenarios)
	scenarios := Group{Kind: world.PartScenario, Title: "Starting scenarios", Count: len(w.Scenarios)}
	for _, s := range w.Scenarios {
		scenarios.Items = append(scenarios.Items, Item{Ref: ref(world.PartScenario, s.ID), Name: s.Name})
	}

	triggers := func(objective ident.ObjectiveKey) (items []Item) {
		for _, t := range w.Triggers {
			if ownerOf(w, t) == objective {
				items = append(items, Item{Ref: ref(world.PartTrigger, t.Key), Name: t.DisplayName(), Tag: t.Kind().String(), Flagged: len(worldcheck.Flags(w, c.CharacterList(), t, never)) > 0})
			}
		}
		return items
	}
	objectives := Group{Kind: world.PartObjective, Title: "Objectives", Count: len(w.Objectives)}
	for _, key := range inStoryOrder(w.Objectives) {
		o, _ := w.Objective(key)
		item := Item{Ref: ref(world.PartObjective, key), Name: o.DisplayName(), Children: triggers(key)}
		switch {
		case never[key]:
			item.Lacks = neverStartsMark
		case worldcheck.Unended(w, o):
			item.Lacks = noEndingMark
		}
		objectives.Items = append(objectives.Items, item)
	}
	other := triggers("")
	loose := Group{Kind: world.PartTrigger, Title: "Other Events and Nudges", Count: len(other), Items: other}
	if len(w.Objectives) == 0 {
		loose.Title = "Events and Nudges"
	}

	rooms := Group{Kind: world.PartRegion, Title: "Regions and Rooms", Count: len(w.Map.Rooms())}
	for _, region := range w.Map.Regions {
		item := Item{Ref: ref(world.PartRegion, region.ID), Name: region.Name}
		for _, room := range region.Rooms {
			item.Children = append(item.Children, Item{Ref: ref(world.PartRoom, room.ID), Name: room.Name})
		}
		rooms.Items = append(rooms.Items, item)
	}

	people := func(kind world.PartKind, title string, cards []Card) Group {
		g := Group{Kind: kind, Title: title, Count: len(cards)}
		for _, card := range cards {
			g.Items = append(g.Items, Item{Ref: world.PartRef{Kind: kind, Key: card.Key}, Name: card.Name, Pictured: true, Image: card.Image})
		}
		return g
	}
	characters := people(world.PartCharacter, "Characters", cards(c.Characters, func(ident.CharacterID) bool { return true }))
	personas := people(world.PartPersona, "World Personas", cards(c.Personas, func(ident.PersonaKey) bool { return true }))

	lore := Group{Kind: world.PartLoreEntry, Title: "Lore entries", Count: len(w.Lorebook.Entries)}
	for _, e := range w.Lorebook.Entries {
		lore.Items = append(lore.Items, Item{Ref: ref(world.PartLoreEntry, e.Key), Name: e.DisplayName()})
	}
	return []Group{scenarios, objectives, loose, characters, personas, lore, rooms}
}

// ownerOf is the Objective that a Trigger belongs to, or "" when it has none that exists.
func ownerOf(w world.World, t world.Trigger) ident.ObjectiveKey {
	if _, ok := w.Objective(t.Objective); !ok {
		return ""
	}
	return t.Objective
}

func ref[K ~string](kind world.PartKind, key K) world.PartRef {
	return world.PartRef{Kind: kind, Key: string(key)}
}

// systemPresets are the System presets that the World's Narrator Mode allows, and the stored one
// also when it is not among them.
func systemPresets(all []preset.Preset, w world.World) []Option {
	var out []Option
	stored := Option{Key: string(w.SystemPreset), Name: "(missing) " + string(w.SystemPreset)}
	found := w.SystemPreset == ""
	for _, p := range all {
		if p.Type != preset.System {
			continue
		}
		if p.ID == w.SystemPreset {
			stored.Name = p.Name
		}
		if p.Allows(w.NarratorMode) {
			out = append(out, Option{Key: string(p.ID), Name: p.Name})
			found = found || p.ID == w.SystemPreset
		}
	}
	world.SortByNameThenKey(out, func(o Option) (string, string) { return o.Name, o.Key })
	if !found {
		out = append(out, stored)
	}
	return append([]Option{{Name: "Mode default"}}, out...)
}
