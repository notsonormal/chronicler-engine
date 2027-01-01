package worldeditor

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file holds the page of an Objective.

// ObjectiveFields are the fields of an Objective. Each list comes with what it can still take.
type ObjectiveFields struct {
	Name, Direction, DoneWhen string
	// DoneBy is the Event that ends it, and empty while DoneWhen does. Endings are the choices.
	DoneBy  string
	Endings []Option
	// Unended says that nothing ends it.
	Unended bool
	// Warnings say what keeps it from doing its part in the story.
	Warnings []Warning

	// Events are the Events and Nudges of the Objective. Loose are those of no Objective.
	Events []ObjectiveEvent
	Loose  []Option

	Needs, OtherNeeds []Option
	// NeededBy are the Objectives that wait for this one.
	NeededBy []Option

	HasMap bool
	Place  string
	Places []PlaceGroup
	// HasHidden says that the map has Rooms that it does not show at first.
	HasHidden         bool
	Shows, OtherShows []Option
	Lore, OtherLore   []Option
}

// ObjectiveEvent is an Event or a Nudge of an Objective.
type ObjectiveEvent struct {
	Key, Name, Kind, When string
	Ends                  bool
}

func objectiveFields(c world.Contents, o world.Objective) *ObjectiveFields {
	w := c.World
	characters := c.CharacterList()
	f := &ObjectiveFields{
		Name: o.Name, Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: string(o.DoneBy), Place: o.Place,
		HasMap: len(w.Map.Rooms()) > 0,
	}
	f.Endings = []Option{{Name: "The AI judges that this has happened"}}
	for _, t := range w.Triggers {
		if t.Objective == "" {
			f.Loose = append(f.Loose, Option{string(t.Key), t.DisplayName() + " (" + t.Kind().String() + ")"})
		}
		if t.Objective == o.Key {
			f.Events = append(f.Events, ObjectiveEvent{
				Key: string(t.Key), Name: t.DisplayName(), Kind: t.Kind().String(),
				When: TriggerWhen(w, characters, t), Ends: t.Key == o.DoneBy,
			})
		}
		if t.Key == o.DoneBy || t.Objective == o.Key && t.Kind() == world.TriggerEvent {
			f.Endings = append(f.Endings, Option{string(t.Key), "The Event “" + t.DisplayName() + "” happens"})
		}
	}
	f.Endings = withMissing(f.Endings, f.DoneBy)
	if why := neverStarts(w, o); why != "" {
		f.Warnings = append(f.Warnings, Warning{Text: "This Objective never starts: " + why + "."})
	}
	if f.Unended = unended(w, o); f.Unended {
		f.Warnings = append(f.Warnings, Warning{
			Text:  "This Objective has no ending, so a Game never gets past it and whatever needs it never starts.",
			Field: "done_by", Link: "Choose how it ends",
		})
	}

	all := objectiveOptions(w)
	var others []Option
	for _, other := range all {
		key := ident.ObjectiveKey(other.Key)
		needed, _ := w.Objective(key)
		if slices.Contains(needed.Needs, o.Key) {
			f.NeededBy = append(f.NeededBy, other)
		}
		// One that waits for this one cannot be needed by it.
		if slices.Contains(o.Needs, key) || key != o.Key && !world.ObjectiveNeeds(w.Objectives, key)[o.Key] {
			others = append(others, other)
		}
	}
	f.Needs, f.OtherNeeds = split(o.Needs, others)

	var hidden []Option
	for _, region := range w.Map.Regions {
		group := PlaceGroup{Name: region.Name, Region: Option{string(region.ID), "Anywhere in " + region.Name}}
		for _, room := range region.Rooms {
			group.Rooms = append(group.Rooms, Option{string(room.ID), room.Name})
			if region.Hidden || room.Hidden {
				hidden = append(hidden, Option{string(room.ID), room.Name})
			}
		}
		f.Places = append(f.Places, group)
	}
	if f.Place != "" && w.PlaceName(f.Place) == "" {
		f.Places = append(f.Places, PlaceGroup{Rooms: []Option{{f.Place, f.Place + " (not on this World’s map)"}}})
	}
	f.Shows, f.OtherShows = split(o.Shows, hidden)
	// A Room that is shown and no longer hidden keeps its name.
	for i, shown := range f.Shows {
		if room, ok := w.Map.Room(ident.RoomID(shown.Key)); ok {
			f.Shows[i].Name = room.Name
		}
	}
	f.HasHidden = len(hidden) > 0 || len(f.Shows) > 0

	var lore []Option
	for _, e := range w.Lorebook.Entries {
		lore = append(lore, Option{string(e.Key), e.DisplayName()})
	}
	f.Lore, f.OtherLore = split(o.Material, lore)
	return f
}

// Warning is something that the author has to put right, with the field where that is done.
type Warning struct {
	Text, Field, Link string
}

// neverStarts says why no Game can make the Objective current, and is empty when one can.
func neverStarts(w world.World, o world.Objective) string {
	if !story.NeverStarts(w.Objectives, w.Scenarios)[o.Key] {
		return ""
	}
	needed := world.ObjectiveNeeds(w.Objectives, o.Key)
	needed[o.Key] = true
	for _, other := range w.Objectives {
		for _, need := range other.Needs {
			if _, ok := w.Objective(need); !ok && needed[other.Key] {
				return "an Objective that it waits for is not in this World"
			}
		}
	}
	return "the Objectives that it waits for need each other in a circle"
}

// unended says that nothing ends the Objective.
func unended(w world.World, o world.Objective) bool {
	return o.DoneWhen == "" && !slices.ContainsFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == o.DoneBy })
}

// objectiveDeleteQuestion names what goes and what changes with an Objective. A delete that the
// World refuses says why itself, so the question then names nothing else.
func objectiveDeleteQuestion(w world.World, o world.Objective) string {
	question := "Delete the Objective “" + o.DisplayName() + "”?"
	after := w.Clone()
	changes, err := after.DeleteObjective(o.Key)
	if err != nil {
		return question
	}
	var gone []string
	for _, t := range changes.Triggers {
		gone = append(gone, "the "+t.Kind().String()+" “"+t.DisplayName()+"”")
	}
	var note strings.Builder
	note.WriteString(question)
	// The sentences below name what goes with the Objective and what waits for other ones.
	also := changes
	also.Triggers = nil
	if len(gone) > 0 {
		list := AndList(gone)
		verb := " are deleted too."
		if len(gone) == 1 {
			verb = " is deleted too."
		}
		note.WriteString(" " + strings.ToUpper(list[:1]) + list[1:] + verb)
	}
	for _, key := range changes.Needs {
		other, _ := after.Objective(key)
		waits := "nothing"
		if len(other.Needs) > 0 {
			waits = QuotedNames(after, other.Needs)
		}
		note.WriteString(" “" + other.DisplayName() + "” will then wait for " + waits + ".")
	}
	for _, s := range w.Scenarios {
		if slices.Contains(changes.Starts, s.ID) {
			note.WriteString(" The starting scenario “" + s.Name + "” will then start differently.")
		}
	}
	note.WriteString(deletedAlso(w, also, true))
	return note.String()
}
