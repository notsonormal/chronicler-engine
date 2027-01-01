package world

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// ObjectiveSpot says where a new Objective goes in the story. The zero value is an Objective
// that needs nothing.
type ObjectiveSpot struct {
	// After: what needed this Objective needs the new one instead.
	After ident.ObjectiveKey
	// Beside: the new Objective has the same needs as this one, and nothing needs it.
	Beside ident.ObjectiveKey
}

// ObjectiveEdit holds the fields to change. A nil or empty field changes nothing, and so does a
// value that the Objective already has, so that nothing is rewritten that the author did not touch.
// DoneWhen empties DoneBy, because an Objective has one ending. DoneBy keeps DoneWhen, so that the
// author can go back to the text. An edit of a list names only what comes or goes, so that two edits made on the same view of the World keep both changes.
type ObjectiveEdit struct {
	Name      *string
	Direction *string
	DoneWhen  *string
	DoneBy    *ident.TriggerKey
	Place     *string

	// AddTrigger is an Event or a Nudge of no Objective, which then belongs to this one.
	AddTrigger     ident.TriggerKey
	AddNeed        ident.ObjectiveKey
	RemoveNeed     ident.ObjectiveKey
	AddMaterial    ident.LoreKey
	RemoveMaterial ident.LoreKey
	// AddShows and RemoveShows name a Room that the Room map shows from the start of the Objective.
	AddShows    ident.RoomID
	RemoveShows ident.RoomID
}

// AddObjective puts a new Objective into the story. Its key is made of name and tag, and never
// changes. A caller gives a new tag each time, because a running Game keeps what it knows of a
// deleted Objective under the old key.
func (w *World) AddObjective(name, tag string, spot ObjectiveSpot) (ident.ObjectiveKey, AlsoChanged, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", AlsoChanged{}, errtext.New("Objective name cannot be empty.")
	}
	added := Objective{Key: ident.ObjectiveKey(newPartKey(name, "objective", tag)), Name: name}
	if w.objectiveIndex(added.Key) >= 0 {
		return "", AlsoChanged{}, errtext.Errorf("The World already has an Objective '%s'.", added.Key)
	}
	var changes AlsoChanged
	at := len(w.Objectives)
	switch {
	case spot.After != "":
		i := w.objectiveIndex(spot.After)
		if i < 0 {
			return "", AlsoChanged{}, objectiveMissing(spot.After)
		}
		at = i + 1
		added.Needs = []ident.ObjectiveKey{spot.After}
		changes.Needs = w.replaceNeed(spot.After, []ident.ObjectiveKey{added.Key})
	case spot.Beside != "":
		i := w.objectiveIndex(spot.Beside)
		if i < 0 {
			return "", AlsoChanged{}, objectiveMissing(spot.Beside)
		}
		at = i + 1
		added.Needs = slices.Clone(w.Objectives[i].Needs)
		changes.Starts = w.addToScenarios(added.Key, func(listed []ident.ObjectiveKey) bool {
			return slices.Contains(listed, spot.Beside)
		})
	default:
		changes.Starts = w.addToScenarios(added.Key, func(listed []ident.ObjectiveKey) bool {
			return len(listed) > 0 && !slices.ContainsFunc(listed, func(key ident.ObjectiveKey) bool {
				o, ok := w.Objective(key)
				return !ok || len(o.Needs) > 0
			})
		})
	}
	changes.Scenarios = slices.Clone(changes.Starts)
	w.Objectives = slices.Insert(w.Objectives, at, added)
	return added.Key, changes, nil
}

// EditObjective changes the fields that edit names.
func (w *World) EditObjective(key ident.ObjectiveKey, edit ObjectiveEdit) (AlsoChanged, error) {
	i := w.objectiveIndex(key)
	if i < 0 {
		return AlsoChanged{}, objectiveMissing(key)
	}
	o := w.Objectives[i]
	var changes AlsoChanged
	if edit.Name != nil && *edit.Name != o.Name {
		if o.Name = strings.TrimSpace(*edit.Name); o.Name == "" {
			return AlsoChanged{}, errtext.New("Objective name cannot be empty.")
		}
	}
	if edit.Direction != nil && withLF(*edit.Direction) != o.Direction {
		o.Direction = strings.TrimSpace(withLF(*edit.Direction))
	}
	if edit.DoneWhen != nil && withLF(*edit.DoneWhen) != o.DoneWhen {
		o.DoneWhen, o.DoneBy = strings.TrimSpace(withLF(*edit.DoneWhen)), ""
	}
	if edit.DoneBy != nil && *edit.DoneBy != o.DoneBy {
		if err := w.CheckEndsObjective(o, *edit.DoneBy); err != nil {
			return AlsoChanged{}, err
		}
		o.DoneBy = *edit.DoneBy
	}
	if edit.Place != nil && *edit.Place != o.Place {
		if *edit.Place != "" && w.PlaceName(*edit.Place) == "" {
			return AlsoChanged{}, errtext.Errorf("The map has no Room or Region '%s'.", *edit.Place)
		}
		o.Place = *edit.Place
	}
	if lore := edit.AddMaterial; lore != "" {
		if _, ok := w.Lorebook.Entry(lore); !ok {
			return AlsoChanged{}, errtext.Errorf("The Lorebook has no entry '%s'.", lore)
		}
		o.Material = with(o.Material, lore)
	}
	o.Material = without(o.Material, edit.RemoveMaterial)
	if room := edit.AddShows; room != "" && !slices.Contains(o.Shows, room) {
		if err := w.checkRoom(room); err != nil {
			return AlsoChanged{}, err
		}
		o.Shows = with(o.Shows, room)
	}
	if slices.Contains(o.Shows, edit.RemoveShows) {
		o.Shows = without(o.Shows, edit.RemoveShows)
	}
	if edit.AddNeed != "" || edit.RemoveNeed != "" {
		needs := without(o.Needs, edit.RemoveNeed)
		if edit.AddNeed != "" {
			if err := w.checkNeed(o, edit.AddNeed); err != nil {
				return AlsoChanged{}, err
			}
			needs = with(needs, edit.AddNeed)
		}
		if !slices.Equal(needs, o.Needs) {
			changes.Needs = []ident.ObjectiveKey{key}
		}
		before := w.startsTooEarly()
		w.Objectives[i].Needs = needs
		o.Needs = needs
		for s, early := range w.startsTooEarly() {
			sc := &w.Scenarios[s]
			listed := len(sc.Objectives)
			sc.Objectives = slices.DeleteFunc(sc.Objectives, func(k ident.ObjectiveKey) bool {
				return slices.Contains(early, k) && !slices.Contains(before[s], k)
			})
			if len(sc.Objectives) != listed {
				changes.Starts = append(changes.Starts, sc.ID)
				changes.Scenarios = with(changes.Scenarios, sc.ID)
			}
		}
	}
	if edit.AddTrigger != "" {
		if err := w.adopt(edit.AddTrigger, key); err != nil {
			return AlsoChanged{}, err
		}
	}
	ended := w.Objectives[i].DoneBy
	w.Objectives[i] = o
	if o.DoneBy != ended {
		w.dropIdle(ended, &changes)
	}
	return changes, nil
}

// adopt gives a Trigger of no Objective to the Objective.
func (w *World) adopt(trigger ident.TriggerKey, objective ident.ObjectiveKey) error {
	i := w.triggerIndex(trigger)
	if i < 0 {
		return triggerMissing(trigger)
	}
	t := w.Triggers[i]
	if _, ok := w.Objective(t.Objective); ok {
		return errtext.Errorf("“%s” already belongs to an Objective.", t.DisplayName())
	}
	if err := w.editObjective(&t, &objective); err != nil {
		return err
	}
	w.Triggers = slices.Clone(w.Triggers)
	w.Triggers[i] = t
	return nil
}

// DeleteObjective takes an Objective out of the story, with the Triggers that belong to it. What
// needed it now needs what it needed, so that the story keeps its order.
func (w *World) DeleteObjective(key ident.ObjectiveKey) (AlsoChanged, error) {
	i := w.objectiveIndex(key)
	if i < 0 {
		return AlsoChanged{}, objectiveMissing(key)
	}
	gone := w.Objectives[i]
	belongs := func(t Trigger) bool { return t.Objective == key }
	var changes AlsoChanged
	for _, t := range w.Triggers {
		if !belongs(t) {
			continue
		}
		if o, ok := w.endedBy(t.Key, key); ok {
			return AlsoChanged{}, errtext.Errorf("“%s” cannot be deleted: its %s “%s” ends “%s”. Give “%s” another ending first.",
				gone.DisplayName(), t.Kind(), t.DisplayName(), o.DisplayName(), o.DisplayName())
		}
		changes.Triggers = append(changes.Triggers, t)
	}

	before := slices.Clone(w.Objectives)
	w.Triggers = slices.DeleteFunc(w.Triggers, belongs)
	w.Objectives = slices.Delete(w.Objectives, i, i+1)
	changes.Needs = w.replaceNeed(key, gone.Needs)
	for _, t := range changes.Triggers {
		w.unfire(t.Key, &changes)
	}
	w.dropIdle(gone.DoneBy, &changes)
	for s := range w.Scenarios {
		sc := &w.Scenarios[s]
		if !slices.Contains(sc.Objectives, key) {
			continue
		}
		over := ObjectiveNeeds(before, sc.Objectives...)
		sc.Objectives = w.startsWithout(gone, sc.Objectives, over, changes.Needs)
		changes.Starts = append(changes.Starts, sc.ID)
		changes.Scenarios = with(changes.Scenarios, sc.ID)
	}
	return changes, nil
}

// PlaceName is the name of the Room or the Region with this id, or "" when the map has none.
func (w World) PlaceName(id string) string {
	for _, region := range w.Map.Regions {
		if string(region.ID) == id {
			return region.Name
		}
	}
	if room, ok := w.Map.Room(ident.RoomID(id)); ok {
		return room.Name
	}
	return ""
}

// ObjectiveNeeds returns every Objective that one of from needs, directly or through others.
// Needs that go in a circle end the walk.
func ObjectiveNeeds(objectives []Objective, from ...ident.ObjectiveKey) map[ident.ObjectiveKey]bool {
	needs := make(map[ident.ObjectiveKey][]ident.ObjectiveKey, len(objectives))
	for _, o := range objectives {
		needs[o.Key] = o.Needs
	}
	needed := map[ident.ObjectiveKey]bool{}
	open := slices.Clone(from)
	for len(open) > 0 {
		key := open[len(open)-1]
		open = open[:len(open)-1]
		for _, next := range needs[key] {
			if _, known := needs[next]; known && !needed[next] {
				needed[next] = true
				open = append(open, next)
			}
		}
	}
	return needed
}

// startsWithout is what a Scenario starts with after gone left the story. It started with listed,
// and over had ended by then. In place of gone comes what waited for it, or else whatever else can
// open at that point, or else what gone needed. w no longer holds gone.
func (w *World) startsWithout(gone Objective, listed []ident.ObjectiveKey, over map[ident.ObjectiveKey]bool, waited []ident.ObjectiveKey) []ident.ObjectiveKey {
	starts := slices.DeleteFunc(slices.Clone(listed), func(k ident.ObjectiveKey) bool { return k == gone.Key })
	var next, others []ident.ObjectiveKey
	for _, o := range w.Objectives {
		waits := slices.ContainsFunc(o.Needs, func(k ident.ObjectiveKey) bool { return !over[k] })
		switch {
		case waits || over[o.Key] || slices.Contains(starts, o.Key):
		case slices.Contains(waited, o.Key):
			next = append(next, o.Key)
		case len(o.Needs) > 0 || len(starts) == 0:
			others = append(others, o.Key)
		}
	}
	if len(next) == 0 {
		next = others
	}
	if len(next) == 0 {
		next = gone.Needs
	}
	starts = unique(slices.Concat(starts, next))
	needed := ObjectiveNeeds(w.Objectives, starts...)
	return slices.DeleteFunc(starts, func(k ident.ObjectiveKey) bool { return needed[k] })
}

// replaceNeed puts by in place of old, without what another need already waits for.
func (w *World) replaceNeed(old ident.ObjectiveKey, by []ident.ObjectiveKey) (changedNeeds []ident.ObjectiveKey) {
	for i, o := range w.Objectives {
		at := slices.Index(o.Needs, old)
		if at < 0 {
			continue
		}
		kept := slices.Concat(o.Needs[:at], o.Needs[at+1:])
		implied := ObjectiveNeeds(w.Objectives, kept...)
		added := slices.DeleteFunc(slices.Clone(by), func(k ident.ObjectiveKey) bool { return implied[k] })
		w.Objectives[i].Needs = unique(slices.Insert(kept, at, added...))
		changedNeeds = append(changedNeeds, o.Key)
	}
	return changedNeeds
}

func (w *World) checkNeed(o Objective, need ident.ObjectiveKey) error {
	needed, ok := w.Objective(need)
	switch {
	case !ok:
		return objectiveMissing(need)
	case need == o.Key:
		return errtext.Errorf("“%s” cannot wait for itself.", o.DisplayName())
	case ObjectiveNeeds(w.Objectives, need)[o.Key]:
		return errtext.Errorf("“%s” cannot wait for “%s”, because “%s” already waits for “%s”.",
			o.DisplayName(), needed.DisplayName(), needed.DisplayName(), o.DisplayName())
	}
	return nil
}

// endedBy returns an Objective that the Trigger key ends, other than except.
func (w *World) endedBy(key ident.TriggerKey, except ident.ObjectiveKey) (Objective, bool) {
	i := slices.IndexFunc(w.Objectives, func(o Objective) bool { return o.DoneBy == key && o.Key != except })
	if key == "" || i < 0 {
		return Objective{}, false
	}
	return w.Objectives[i], true
}

// CheckEndsObjective says why the Event key cannot be the ending of o.
func (w *World) CheckEndsObjective(o Objective, key ident.TriggerKey) error {
	if key == "" {
		return nil
	}
	i := slices.IndexFunc(w.Triggers, func(t Trigger) bool { return t.Key == key })
	if i < 0 {
		return errtext.Errorf("The World has no Event '%s'.", key)
	}
	if w.Triggers[i].Nudge != "" {
		return errtext.Errorf("“%s” is a Nudge, and a Nudge cannot end an Objective.", w.Triggers[i].DisplayName())
	}
	if of := w.Triggers[i].Objective; of != "" && of != o.Key {
		return errtext.Errorf("“%s” belongs to another Objective, so it cannot end “%s”.", w.Triggers[i].DisplayName(), o.DisplayName())
	}
	return nil
}

// startsTooEarly lists, for each Scenario, the Objectives that it starts with although they need
// another one that it starts with.
func (w *World) startsTooEarly() [][]ident.ObjectiveKey {
	out := make([][]ident.ObjectiveKey, len(w.Scenarios))
	for s, sc := range w.Scenarios {
		for _, key := range sc.Objectives {
			needed := ObjectiveNeeds(w.Objectives, key)
			if slices.ContainsFunc(sc.Objectives, func(k ident.ObjectiveKey) bool { return needed[k] }) {
				out[s] = append(out[s], key)
			}
		}
	}
	return out
}

func (w *World) addToScenarios(key ident.ObjectiveKey, where func(listed []ident.ObjectiveKey) bool) []ident.ScenarioID {
	var changed []ident.ScenarioID
	for s := range w.Scenarios {
		if where(w.Scenarios[s].Objectives) {
			w.Scenarios[s].Objectives = append(w.Scenarios[s].Objectives, key)
			changed = append(changed, w.Scenarios[s].ID)
		}
	}
	return changed
}

func (w *World) objectiveIndex(key ident.ObjectiveKey) int {
	return slices.IndexFunc(w.Objectives, func(o Objective) bool { return o.Key == key })
}

func objectiveMissing(key ident.ObjectiveKey) error {
	return partMissing("Objective", string(key))
}

// with and without return a new list, because a version for Undo may share the old one.
func with[T comparable](in []T, v T) []T {
	if slices.Contains(in, v) {
		return in
	}
	return append(slices.Clone(in), v)
}

func without[T comparable](in []T, v T) []T {
	return slices.DeleteFunc(slices.Clone(in), func(x T) bool { return x == v })
}

func unique[T comparable](in []T) []T {
	var out []T
	for _, v := range in {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
