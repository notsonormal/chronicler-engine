package world

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// ScenarioEdit holds the fields to change of a starting scenario. A nil or empty field changes
// nothing, and so does a value that it already has. An edit of a list names only what comes or
// goes.
type ScenarioEdit struct {
	Name         *string
	Description  *string
	StartingRoom *ident.RoomID
	// Text is the opening of the story.
	Text    *string
	Premise *string

	AddCharacter    ident.CharacterID
	RemoveCharacter ident.CharacterID
	AddObjective    ident.ObjectiveKey
	RemoveObjective ident.ObjectiveKey
	// AddFired and RemoveFired name an Event or a Nudge that already happened.
	AddFired    ident.TriggerKey
	RemoveFired ident.TriggerKey
}

// AddScenario puts a new starting scenario, which starts in room, at the end of the World's.
func (w *World) AddScenario(name string, room ident.RoomID, tag string) (ident.ScenarioID, error) {
	name, key, err := newNamed(name, "Starting scenario", tag)
	if err != nil {
		return "", err
	}
	if err := w.checkRoom(room); err != nil {
		return "", err
	}
	if w.scenarioIndex(ident.ScenarioID(key)) >= 0 {
		return "", keyTaken("starting scenario", key)
	}
	added := Scenario{ID: ident.ScenarioID(key), Name: name, StartingRoomID: room, Characters: []ident.CharacterID{}}
	w.Scenarios = append(slices.Clone(w.Scenarios), added)
	return added.ID, nil
}

// EditScenario changes the fields that edit names. cast are the Characters of the World, which a
// stored World does not carry.
func (w *World) EditScenario(id ident.ScenarioID, edit ScenarioEdit, cast []Character) (AlsoChanged, error) {
	i := w.scenarioIndex(id)
	if i < 0 {
		return AlsoChanged{}, partMissing("starting scenario", string(id))
	}
	s := w.Scenarios[i].Clone()
	if err := setName(&s.Name, edit.Name, "Starting scenario"); err != nil {
		return AlsoChanged{}, err
	}
	setText(&s.Description, edit.Description)
	setText(&s.Text, edit.Text)
	setText(&s.StartPremise, edit.Premise)
	if room := edit.StartingRoom; room != nil && *room != s.StartingRoomID {
		if err := w.checkRoom(*room); err != nil {
			return AlsoChanged{}, err
		}
		s.StartingRoomID = *room
	}
	if c := edit.AddCharacter; c != "" && !slices.Contains(s.Characters, c) {
		if err := checkCast(cast, c); err != nil {
			return AlsoChanged{}, err
		}
		s.Characters = with(s.Characters, c)
	}
	if slices.Contains(s.Characters, edit.RemoveCharacter) {
		s.Characters = without(s.Characters, edit.RemoveCharacter)
	}
	if o := edit.AddObjective; o != "" && !slices.Contains(s.Objectives, o) {
		if err := w.checkStartsWith(s.Objectives, o); err != nil {
			return AlsoChanged{}, err
		}
		s.Objectives = with(s.Objectives, o)
	}
	if slices.Contains(s.Objectives, edit.RemoveObjective) {
		s.Objectives = without(s.Objectives, edit.RemoveObjective)
	}
	if key := edit.AddFired; key != "" && !slices.Contains(s.FiredTriggers, key) {
		if w.triggerIndex(key) < 0 {
			return AlsoChanged{}, errtext.Errorf("The World has no Event or Nudge '%s'.", key)
		}
		s.FiredTriggers = with(s.FiredTriggers, key)
	}
	if slices.Contains(s.FiredTriggers, edit.RemoveFired) {
		s.FiredTriggers = without(s.FiredTriggers, edit.RemoveFired)
	}
	scenarios := slices.Clone(w.Scenarios)
	scenarios[i] = s
	w.Scenarios = scenarios
	return AlsoChanged{}, nil
}

// DeleteScenario takes a starting scenario out of the World. A World without one can be saved.
func (w *World) DeleteScenario(id ident.ScenarioID) (AlsoChanged, error) {
	i := w.scenarioIndex(id)
	if i < 0 {
		return AlsoChanged{}, partMissing("starting scenario", string(id))
	}
	var changes AlsoChanged
	w.Scenarios = slices.Delete(slices.Clone(w.Scenarios), i, i+1)
	if w.DefaultScenarioID == id {
		w.DefaultScenarioID = ""
		changes.DefaultScenario = true
	}
	return changes, nil
}

func (w World) scenarioIndex(id ident.ScenarioID) int {
	return slices.IndexFunc(w.Scenarios, func(s Scenario) bool { return s.ID == id })
}

func (w World) checkRoom(room ident.RoomID) error {
	if _, ok := w.Map.Room(room); !ok {
		return noRoom(room)
	}
	return nil
}

func noRoom(room ident.RoomID) error {
	return errtext.Errorf("The map has no Room '%s'.", room)
}

// checkStartsWith refuses an Objective that a scenario, which starts with listed, cannot also
// start with: what an Objective needs starts done, so neither may need the other.
func (w *World) checkStartsWith(listed []ident.ObjectiveKey, key ident.ObjectiveKey) error {
	added, ok := w.Objective(key)
	if !ok {
		return objectiveMissing(key)
	}
	needed := ObjectiveNeeds(w.Objectives, key)
	for _, other := range listed {
		o, ok := w.Objective(other)
		if ok && (needed[other] || ObjectiveNeeds(w.Objectives, other)[key]) {
			return errtext.Errorf("“%s” and “%s” cannot both be current at the start, because one waits for the other.",
				added.DisplayName(), o.DisplayName())
		}
	}
	return nil
}
