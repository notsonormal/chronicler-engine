package worldeditor

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/storylines"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Page is what the page of a World shows. Without spoilers it holds no hidden text and no hidden
// name, so nothing of them can reach the client.
type Page struct {
	Key         ident.WorldKey
	Name        string
	Description string
	Games       int
	// Version is set when the page shows an earlier version of the World, which can only be read
	// and restored.
	Version *world.VersionMark

	RoomCount      int
	CharacterCount int
	ObjectiveCount int
	EventCount     int

	Characters []Card
	Personas   []Card
	Scenarios  []Passage

	// Spoilers is the rest of the World. It is nil while the person has not asked for it.
	Spoilers *Spoilers
	// Hidden says what the page leaves out while Spoilers is nil.
	Hidden Hidden
}

type Card struct {
	Key         string
	Name        string
	Description string
	Image       string
	// Texts are the other written fields, each with its name.
	Texts []PartText
}

// Passage is a named text.
type Passage struct {
	Key  string
	Name string
	Text string
	// Texts are the other written fields, each with its name.
	Texts []PartText
}

// written gives the fields that have a text.
func written(fields ...PartText) []PartText {
	return slices.DeleteFunc(fields, func(f PartText) bool { return f.Text == "" })
}

type Spoilers struct {
	// LaterCharacters are the Characters that only the story brings in.
	LaterCharacters []Card
	StoryFrame      string
	WritingStyle    string
	Objectives      []PageObjective
	// Events are the Events and Nudges of no Objective.
	Events  []PageEvent
	Regions []PageRegion
	Lore    []Passage
}

type PageObjective struct {
	Key       string
	Name      string
	Direction string
	// DoneWhen is empty while an Event ends the Objective.
	DoneWhen string
	Events   []PageEvent
}

type PageEvent struct {
	Key  string
	Name string
	Kind string
	When string
	Text string
}

type PageRegion struct {
	Name  string
	Rooms []Passage
}

type Hidden struct {
	Characters   int
	Scenarios    int
	StoryFrame   bool
	WritingStyle bool
	Objectives   bool
	Events       bool
	Lore         bool
}

// Page reads the page of a World. found is false when there is no such World.
func (r *Reader) Page(ctx context.Context, key ident.WorldKey, spoilers bool) (page Page, found bool, err error) {
	whole, found, err := r.contents(ctx, key)
	if err != nil || !found {
		return Page{}, found, err
	}
	games, err := r.worlds.GamesPerWorld(ctx)
	if err != nil {
		return Page{}, false, err
	}
	page = buildPage(whole, spoilers)
	page.Games = games[key]
	return page, true, nil
}

func buildPage(whole world.Contents, spoilers bool) Page {
	safe := whole.WithoutSpoilers()
	w := whole.World
	page := Page{
		Key: w.Key, Name: w.Name, Description: w.Description,
		RoomCount: len(w.Map.Rooms()), CharacterCount: len(whole.Characters), ObjectiveCount: len(w.Objectives),
	}
	for _, trigger := range w.Triggers {
		if trigger.Kind() == world.TriggerEvent {
			page.EventCount++
		}
	}
	shown := safe
	if spoilers {
		shown = whole
	}
	page.Characters = pageCards(shown, shown.Characters, func(id ident.CharacterID) bool { _, ok := safe.Characters[id]; return ok })
	page.Personas = pageCards(shown, shown.Personas, func(ident.PersonaKey) bool { return true })
	for _, scenario := range shown.World.Scenarios {
		page.Scenarios = append(page.Scenarios, Passage{
			Key: string(scenario.ID), Name: scenario.Name, Text: scenario.Text,
			Texts: written(PartText{"Description", scenario.Description}, PartText{"Start premise", scenario.StartPremise}),
		})
	}
	if !spoilers {
		page.Hidden = Hidden{
			Characters: len(whole.Characters) - len(safe.Characters),
			Scenarios:  len(w.Scenarios) - len(safe.World.Scenarios),
			StoryFrame: w.StoryFrame != "", WritingStyle: w.WritingStyle != "", Objectives: len(w.Objectives) > 0,
			Events: len(w.Triggers) > 0, Lore: len(w.Lorebook.Entries) > 0,
		}
		return page
	}
	page.Spoilers = spoilersOf(whole, safe)
	return page
}

func spoilersOf(whole, safe world.Contents) *Spoilers {
	w := whole.World
	characters := whole.CharacterList()
	out := &Spoilers{
		LaterCharacters: pageCards(whole, whole.Characters, func(id ident.CharacterID) bool { _, ok := safe.Characters[id]; return !ok }),
		StoryFrame:      w.StoryFrame,
		WritingStyle:    w.WritingStyle,
	}
	events := func(objective ident.ObjectiveKey) []PageEvent {
		var list []PageEvent
		for _, trigger := range w.Triggers {
			if ownerOf(w, trigger) != objective {
				continue
			}
			list = append(list, PageEvent{
				Key: string(trigger.Key), Name: trigger.DisplayName(), Kind: trigger.Kind().String(),
				When: TriggerWhen(w, characters, trigger), Text: trigger.Text(),
			})
		}
		return list
	}
	for _, box := range inStoryOrder(w.Objectives) {
		objective, _ := w.Objective(box)
		shown := PageObjective{
			Key: string(objective.Key), Name: objective.DisplayName(), Direction: objective.Direction, Events: events(objective.Key),
		}
		if objective.DoneBy == "" {
			shown.DoneWhen = objective.DoneWhen
		}
		out.Objectives = append(out.Objectives, shown)
	}
	out.Events = events("")
	for _, region := range w.Map.Regions {
		shown := PageRegion{Name: region.Name}
		for _, room := range region.Rooms {
			shown.Rooms = append(shown.Rooms, Passage{
				Key: string(room.ID), Name: room.Name, Text: room.Description,
				Texts: written(
					PartText{"Navigation", room.NavigationDescription}, PartText{"Items", strings.Join(room.Items, ", ")},
				),
			})
		}
		out.Regions = append(out.Regions, shown)
	}
	for _, entry := range w.Lorebook.Entries {
		out.Lore = append(out.Lore, Passage{Key: string(entry.Key), Name: entry.DisplayName(), Text: entry.Text})
	}
	return out
}

func inStoryOrder(objectives []world.Objective) []ident.ObjectiveKey {
	boxes := storylines.Draw(objectives).Boxes
	slices.SortStableFunc(boxes, func(a, b storylines.Box) int {
		return cmp.Or(cmp.Compare(a.Column, b.Column), cmp.Compare(a.Row, b.Row))
	})
	keys := make([]ident.ObjectiveKey, len(boxes))
	for i, box := range boxes {
		keys[i] = box.Objective
	}
	return keys
}

// pageCards are cards with every field that an author writes on them.
func pageCards[K ~string](c world.Contents, sheets map[K]world.CardSheet, include func(K) bool) []Card {
	out := cards(sheets, include)
	for i := range out {
		sheet := sheets[K(out[i].Key)]
		texts := []PartText{
			{"Personality", sheet.Personality}, {"Scenario", sheet.Scenario}, {"Example dialogue", sheet.ExampleDialogue},
			{"Secrets", sheet.Secrets},
		}
		for _, r := range sheet.Relationships {
			texts = append(texts, PartText{"Relationship with " + partnerName(c, r), r.Static})
		}
		out[i].Texts = written(append(texts, PartText{"Inventory", strings.Join(sheet.Inventory, ", ")})...)
	}
	return out
}

// cards gives, by name, the cards whose key include accepts.
func cards[K ~string](sheets map[K]world.CardSheet, include func(K) bool) []Card {
	keys := slices.Sorted(maps.Keys(sheets))
	var out []Card
	for _, key := range keys {
		if include(key) {
			out = append(out, cardOf(string(key), sheets[key]))
		}
	}
	world.SortByNameThenKey(out, func(c Card) (string, string) { return c.Name, c.Key })
	return out
}

func cardOf(key string, sheet world.CardSheet) Card {
	return Card{Key: key, Name: sheet.Name, Description: sheet.Description, Image: sheet.PreferredImage()}
}
