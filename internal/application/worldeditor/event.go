package worldeditor

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file holds the page of an Event or a Nudge.

// EventFields are the fields of an Event or a Nudge, and what the engine does with them.
type EventFields struct {
	Kind       world.TriggerKind
	Name, Text string
	// KeyName is what a Nudge without a name is called, from its key.
	KeyName string
	// LoreOnly marks a Trigger that has neither name nor text: it only brings in lore.
	LoreOnly bool

	Objective  string
	Objectives []Option
	// After is the count of Narrations before which it does not come, and 0 for no count.
	After int
	// CountedFrom names where that count starts.
	CountedFrom string

	Place  string
	Places []PlaceGroup

	// Meets is MeetsBefore or MeetsNotYet for a condition that the page can make.
	Meets, Character string
	Characters       []Option
	// OtherMeeting words a stored condition on a Character that the page cannot make.
	OtherMeeting string

	// Timing says in sentences when it comes.
	Timing []string

	Repeat bool
	Every  int

	Lore, OtherLore     []Option
	Loaded, OtherLoaded []Option

	// Ends says that it ends its Objective, and CanEnd that it could. EndsName names that Objective.
	Ends, CanEnd bool
	EndsName     string

	// Together are the names of the Events that can be due after the same Narration as this one,
	// with this one, in the order of the World. Blocker is one before it that repeats.
	Together []string
	Blocker  string
}

// PlaceGroup is a Region and its Rooms, as the places of a condition.
type PlaceGroup struct {
	Name   string
	Region Option
	Rooms  []Option
}

// The choices of a meeting condition that the page can make.
const (
	MeetsBefore = "met"
	MeetsNotYet = "not_met"
)

func eventFields(c world.Contents, t world.Trigger) *EventFields {
	w := c.World
	characters := c.CharacterList()
	f := &EventFields{
		Kind: t.Kind(), Name: t.DisplayName(), Text: t.Text(), LoreOnly: t.Nudge == "" && t.Narration == nil,
		Objective: string(t.Objective), Place: t.Place(), Character: string(t.CharacterID), Repeat: t.Repeat,
		Characters: characterOptions(c),
	}
	if t.Nudge != "" {
		f.Name, f.KeyName = t.Name, world.KeyWords(string(t.Key))
	}
	if t.After != nil {
		f.After = *t.After
	}
	if t.Every != nil {
		f.Every = *t.Every
	}
	f.Objectives = objectiveOptions(w)
	f.Objectives = withMissing(f.Objectives, f.Objective)
	f.Characters = withMissing(f.Characters, f.Character)
	for _, o := range w.Objectives {
		switch {
		case o.DoneBy == t.Key:
			f.Ends, f.EndsName = true, o.DisplayName()
		case o.Key == t.Objective && !f.Ends:
			f.EndsName = o.DisplayName()
		}
	}
	f.CountedFrom = "the Game"
	if objectives, _ := rules.CountedBy(w, t); len(objectives) > 0 {
		f.CountedFrom = "“" + objectives[0].DisplayName() + "”"
	}
	f.CanEnd = f.Kind == world.TriggerEvent && f.EndsName != ""

	for _, region := range w.Map.Regions {
		group := PlaceGroup{Name: region.Name, Region: Option{string(region.ID), "Anywhere in " + region.Name}}
		for _, room := range region.Rooms {
			group.Rooms = append(group.Rooms, Option{string(room.ID), room.Name})
		}
		f.Places = append(f.Places, group)
	}
	if f.Place != "" && w.PlaceName(f.Place) == "" {
		f.Places = append(f.Places, PlaceGroup{Rooms: []Option{{f.Place, f.Place + " (not on this World’s map)"}}})
	}
	if r := t.Requirement; r != nil {
		switch {
		case r.Operator == world.OperatorGte && r.Threshold == 1:
			f.Meets = MeetsBefore
		case r.Operator == world.OperatorEq && r.Threshold == 0:
			f.Meets = MeetsNotYet
		default:
			f.OtherMeeting = "the player " + MeetingText(characterName(characters, t.CharacterID), *r)
		}
	}

	f.Timing = timing(w, characters, t, f.CountedFrom)

	var lore []Option
	for _, e := range w.Lorebook.Entries {
		lore = append(lore, Option{string(e.Key), e.DisplayName()})
	}
	f.Lore, f.OtherLore = split(t.Loads.Lore, lore)
	f.Loaded, f.OtherLoaded = split(t.Loads.Characters, characterOptions(c))
	f.Together, f.Blocker = together(w, t)
	return f
}

// timing says when the engine brings the Event or the Nudge. The first sentence completes "Comes:".
func timing(w world.World, characters []world.Character, t world.Trigger, from string) []string {
	every := t.Every != nil && *t.Every > 0
	after := t.After != nil && *t.After > 0
	var first string
	switch {
	case after || t.Place() != "":
		first = TriggerWhen(w, characters, t) + "."
	case t.Requirement == nil:
		if name, waits := startsLater(w, t); waits {
			first = "As soon as “" + name + "” starts."
			break
		}
		first = "At once, with the first Narration of " + from + "."
		if every {
			first = "At once, with the first Narration of " + from + ", and then every " +
				count(*t.Every, "Narration", "Narrations") + "."
		}
	case t.Requirement.Operator == world.OperatorEq && t.Requirement.Threshold == 0:
		first = "At once, unless the player has already met " + characterName(characters, t.CharacterID) + "."
	default:
		first = TriggerWhen(w, characters, t) + "."
	}
	out := []string{first}
	if !after && t.Place() == "" && t.Requirement == nil && strings.HasPrefix(first, "At once") {
		out = append(out, "Add a condition below to make it wait.")
	}
	switch {
	case t.Nudge != "" && !every:
		out = append(out, "It is given once.")
	case t.Nudge != "" && (t.Place() != "" || t.Requirement != nil):
		out = append(out, "It is given again only while the other conditions are met.")
	case t.Nudge == "" && t.Repeat:
		out = append(out, "It comes again with every Narration while its conditions are met.")
	case t.Nudge == "":
		out = append(out, "It happens once.")
	}
	return out
}

// together gives the names of the Events that can be due after the same Narration as t, with t, in
// the order of the World. blocker is the first one before t that repeats, which t waits behind for
// as long as its conditions stay met.
func together(w world.World, t world.Trigger) (names []string, blocker string) {
	before := true
	for _, other := range w.Triggers {
		switch {
		case other.Key == t.Key:
			before = false
			names = append(names, other.DisplayName())
		case other.Nudge == "" && rules.CanComeTogether(w, t, other):
			names = append(names, other.DisplayName())
			if before && other.Repeat && blocker == "" {
				blocker = other.DisplayName()
			}
		}
	}
	if len(names) < 2 {
		return nil, ""
	}
	return names, blocker
}

func objectiveOptions(w world.World) []Option {
	var out []Option
	for _, key := range inStoryOrder(w.Objectives) {
		o, _ := w.Objective(key)
		out = append(out, Option{string(key), o.DisplayName()})
	}
	return out
}

// withMissing adds a stored key that names nothing, so that the field does not show another one.
func withMissing(options []Option, key string) []Option {
	if key == "" || slices.ContainsFunc(options, func(o Option) bool { return o.Key == key }) {
		return options
	}
	return append(options, Option{key, key + " (not in this World)"})
}
