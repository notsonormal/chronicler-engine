package worldeditor

import (
	"context"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/storylines"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

// This file holds the screen "Story lines" and the dialog of a new Objective.

// StoryLines is the picture of what needs what among the Objectives of a World, and the drawer of
// the selected one.
type StoryLines struct {
	Key     ident.WorldKey
	Name    string
	CanUndo bool
	CanRedo bool
	Tally   Tally

	Columns, Rows int
	Wide          bool
	Boxes         []StoryBox
	Links         []storylines.Link

	// Starts are the starting Objectives of each starting scenario.
	Starts []StoryStart

	// Current is the selected Objective with its Fields. Both are empty when none is selected.
	Current string
	Fields  *ObjectiveFields
}

// StoryBox is one Objective in the picture.
type StoryBox struct {
	storylines.Box
	Name, Place, Unfinished, Direction string
	Events, Nudges                     int
}

type StoryStart struct {
	Scenario   string
	Objectives []Option
}

// Lines reads the screen "Story lines" of a World with the Objective selected open, and none when
// the World has no such Objective. found is false when there is no such World.
func (r *Reader) Lines(ctx context.Context, key ident.WorldKey, selected ident.ObjectiveKey) (lines StoryLines, found bool, err error) {
	c, found, err := r.contents(ctx, key)
	if err != nil || !found {
		return StoryLines{}, found, err
	}
	undo, redo, err := r.worlds.Steps(ctx, key)
	if err != nil {
		return StoryLines{}, false, err
	}
	lines = storyLines(c, selected)
	lines.CanUndo, lines.CanRedo, lines.Tally = undo, redo, checked(c).Tally
	return lines, true, nil
}

func storyLines(c world.Contents, selected ident.ObjectiveKey) StoryLines {
	w := c.World
	drawn := storylines.Draw(w.Objectives)
	lines := StoryLines{Key: w.Key, Name: w.Name, Columns: drawn.Columns, Rows: drawn.Rows, Wide: drawn.Wide, Links: drawn.Links}
	for _, box := range drawn.Boxes {
		o, _ := w.Objective(box.Objective)
		drawnBox := StoryBox{Box: box, Name: o.DisplayName(), Place: w.PlaceName(o.Place), Unfinished: unfinished(w, o), Direction: o.Direction}
		for _, t := range w.Triggers {
			switch {
			case t.Objective != o.Key:
			case t.Kind() == world.TriggerEvent:
				drawnBox.Events++
			default:
				drawnBox.Nudges++
			}
		}
		lines.Boxes = append(lines.Boxes, drawnBox)
	}
	for _, s := range w.Scenarios {
		start := StoryStart{Scenario: s.Name}
		for _, o := range story.StartingObjectives(w.Objectives, s.Objectives).Current(w.Objectives) {
			start.Objectives = append(start.Objectives, Option{string(o.Key), o.DisplayName()})
		}
		lines.Starts = append(lines.Starts, start)
	}
	if o, ok := w.Objective(selected); ok {
		lines.Current, lines.Fields = string(o.Key), objectiveFields(c, o)
	}
	return lines
}

const (
	noEndingMark    = "No ending yet"
	neverStartsMark = "Never starts"
)

// unfinished says what an Objective still lacks.
func unfinished(w world.World, o world.Objective) string {
	noEnding := worldcheck.Unended(w, o)
	switch {
	case worldcheck.NeverStarts(w, o) != "":
		return neverStartsMark
	case o.Direction == "" && noEnding:
		return "No ending, no Direction"
	case o.Direction == "":
		return "No Direction yet"
	case noEnding:
		return noEndingMark
	default:
		return ""
	}
}

// The places in the story where a new Objective can go.
const (
	SpotAfter  = "after"
	SpotBeside = "beside"
	SpotStart  = "start"
)

// NewObjective is the dialog of a new Objective.
type NewObjective struct {
	Key  ident.WorldKey
	Name string
	// Reference is the Objective that the places are named after, and empty when there is none.
	Reference string
	// Choices are the Objectives that can be the Reference, when the person did not name one.
	Choices []Option
	Spots   []Spot
}

type Spot struct {
	Value, Label, Description string
	Selected                  bool
}

// NewObjectiveForm offers the places around reference, and around the end of the last story line
// when there is no such Objective. Only the place that the person asked for is selected at first,
// because each place changes what waits.
func NewObjectiveForm(w world.World, reference ident.ObjectiveKey, spot string) NewObjective {
	form := NewObjective{Key: w.Key, Name: w.Name}
	start := Spot{Value: SpotStart, Label: "Open from the start", Description: "It waits for nothing.", Selected: spot == SpotStart}
	o, ok := w.Objective(reference)
	if !ok {
		lines := storylines.Lines(w.Objectives)
		if len(lines) == 0 {
			start.Selected = true
			form.Spots = []Spot{start}
			return form
		}
		o, _ = w.Objective(lines[0].Last)
		form.Choices = objectiveOptions(w)
	}
	form.Reference = string(o.Key)
	var next []ident.ObjectiveKey
	for _, other := range w.Objectives {
		if slices.Contains(other.Needs, o.Key) {
			next = append(next, other.Key)
		}
	}
	after := "It opens when “" + o.DisplayName() + "” is over."
	switch len(next) {
	case 0:
	case 1:
		after += " " + QuotedNames(w, next) + " then waits for it."
	default:
		after += " " + QuotedNames(w, next) + " then wait for it."
	}
	form.Spots = []Spot{
		{Value: SpotAfter, Label: "After “" + o.DisplayName() + "”", Description: after, Selected: spot == SpotAfter},
		{Value: SpotBeside, Label: "Alongside “" + o.DisplayName() + "”", Description: "Both open at the same time. Nothing waits for the new one.", Selected: spot == SpotBeside},
		start,
	}
	return form
}
