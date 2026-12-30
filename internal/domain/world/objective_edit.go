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

// ObjectiveEdit holds the fields to change. A nil or empty field changes nothing. DoneWhen
// empties DoneBy, because an Objective has one ending. DoneBy keeps DoneWhen, so that the author can
// go back to the text. An edit of a list names only what
// comes or goes, so that two edits made on the same view of the World keep both changes.
type ObjectiveEdit struct {
	Name      *string
	Direction *string
	DoneWhen  *string
	DoneBy    *ident.TriggerKey
	Place     *string

	AddNeed        ident.ObjectiveKey
	RemoveNeed     ident.ObjectiveKey
	AddMaterial    ident.LoreKey
	RemoveMaterial ident.LoreKey
}

// StoryChanges are the parts of a World that an edit of one Objective also changed.
type StoryChanges struct {
	Needs     []ident.ObjectiveKey
	Scenarios []ident.ScenarioID
	// Triggers are the deleted ones.
	Triggers []Trigger
}

// AddObjective puts a new Objective into the story. Its key is made of name and tag, and never
// changes. A caller gives a new tag each time, because a running Game keeps what it knows of a
// deleted Objective under the old key.
func (w *World) AddObjective(name, tag string, spot ObjectiveSpot) (ident.ObjectiveKey, StoryChanges, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", StoryChanges{}, errtext.New("Objective name cannot be empty.")
	}
	added := Objective{Key: newObjectiveKey(name, tag), Name: name}
	if w.objectiveIndex(added.Key) >= 0 {
		return "", StoryChanges{}, errtext.Errorf("The World already has an Objective '%s'.", added.Key)
	}
	var changes StoryChanges
	at := len(w.Objectives)
	switch {
	case spot.After != "":
		i := w.objectiveIndex(spot.After)
		if i < 0 {
			return "", StoryChanges{}, objectiveMissing(spot.After)
		}
		at = i + 1
		added.Needs = []ident.ObjectiveKey{spot.After}
		changes.Needs = w.replaceNeed(spot.After, []ident.ObjectiveKey{added.Key})
	case spot.Beside != "":
		i := w.objectiveIndex(spot.Beside)
		if i < 0 {
			return "", StoryChanges{}, objectiveMissing(spot.Beside)
		}
		at = i + 1
		added.Needs = slices.Clone(w.Objectives[i].Needs)
		changes.Scenarios = w.addToScenarios(added.Key, func(listed []ident.ObjectiveKey) bool {
			return slices.Contains(listed, spot.Beside)
		})
	default:
		changes.Scenarios = w.addToScenarios(added.Key, func(listed []ident.ObjectiveKey) bool {
			return len(listed) > 0 && !slices.ContainsFunc(listed, func(key ident.ObjectiveKey) bool {
				o, ok := w.Objective(key)
				return !ok || len(o.Needs) > 0
			})
		})
	}
	w.Objectives = slices.Insert(w.Objectives, at, added)
	return added.Key, changes, nil
}

// EditObjective changes the fields that edit names.
func (w *World) EditObjective(key ident.ObjectiveKey, edit ObjectiveEdit) (StoryChanges, error) {
	i := w.objectiveIndex(key)
	if i < 0 {
		return StoryChanges{}, objectiveMissing(key)
	}
	o := w.Objectives[i]
	var changes StoryChanges
	if edit.Name != nil {
		if o.Name = strings.TrimSpace(*edit.Name); o.Name == "" {
			return StoryChanges{}, errtext.New("Objective name cannot be empty.")
		}
	}
	if edit.Direction != nil {
		o.Direction = strings.TrimSpace(*edit.Direction)
	}
	if edit.DoneWhen != nil {
		o.DoneWhen, o.DoneBy = strings.TrimSpace(*edit.DoneWhen), ""
	}
	if edit.DoneBy != nil {
		if err := w.checkEndsObjective(o, *edit.DoneBy); err != nil {
			return StoryChanges{}, err
		}
		o.DoneBy = *edit.DoneBy
	}
	if edit.Place != nil {
		if *edit.Place != "" && w.PlaceName(*edit.Place) == "" {
			return StoryChanges{}, errtext.Errorf("The map has no Room or Region '%s'.", *edit.Place)
		}
		o.Place = *edit.Place
	}
	if lore := edit.AddMaterial; lore != "" {
		if _, ok := w.Lorebook.Entry(lore); !ok {
			return StoryChanges{}, errtext.Errorf("The Lorebook has no entry '%s'.", lore)
		}
		o.Material = with(o.Material, lore)
	}
	o.Material = without(o.Material, edit.RemoveMaterial)
	if edit.AddNeed != "" || edit.RemoveNeed != "" {
		needs := without(o.Needs, edit.RemoveNeed)
		if edit.AddNeed != "" {
			if err := w.checkNeed(o, edit.AddNeed); err != nil {
				return StoryChanges{}, err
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
				changes.Scenarios = append(changes.Scenarios, sc.ID)
			}
		}
	}
	w.Objectives[i] = o
	return changes, nil
}

// DeleteObjective takes an Objective out of the story, with the Triggers that belong to it. What
// needed it now needs what it needed, so that the story keeps its order.
func (w *World) DeleteObjective(key ident.ObjectiveKey) (StoryChanges, error) {
	i := w.objectiveIndex(key)
	if i < 0 {
		return StoryChanges{}, objectiveMissing(key)
	}
	gone := w.Objectives[i]
	belongs := func(t Trigger) bool { return t.Objective == key }
	var changes StoryChanges
	for _, t := range w.Triggers {
		if !belongs(t) {
			continue
		}
		if o, ok := w.endedBy(t.Key, key); ok {
			return StoryChanges{}, errtext.Errorf("“%s” cannot be deleted: its Trigger “%s” ends “%s”. Give “%s” another ending first.",
				gone.DisplayName(), t.DisplayName(), o.DisplayName(), o.DisplayName())
		}
		changes.Triggers = append(changes.Triggers, t)
	}

	before := slices.Clone(w.Objectives)
	w.Triggers = slices.DeleteFunc(w.Triggers, belongs)
	w.Objectives = slices.Delete(w.Objectives, i, i+1)
	changes.Needs = w.replaceNeed(key, gone.Needs)
	for s := range w.Scenarios {
		sc := &w.Scenarios[s]
		sc.FiredTriggers = slices.DeleteFunc(sc.FiredTriggers, func(k ident.TriggerKey) bool {
			return slices.ContainsFunc(changes.Triggers, func(t Trigger) bool { return t.Key == k })
		})
		if !slices.Contains(sc.Objectives, key) {
			continue
		}
		over := ObjectiveNeeds(before, sc.Objectives...)
		sc.Objectives = w.startsWithout(gone, sc.Objectives, over, changes.Needs)
		changes.Scenarios = append(changes.Scenarios, sc.ID)
	}
	return changes, nil
}

// DeleteTrigger takes a Trigger out of the World. An Objective that it ends could never end
// without it.
func (w *World) DeleteTrigger(key ident.TriggerKey) error {
	if o, ok := w.endedBy(key, ""); ok {
		return errtext.Errorf("It ends the Objective “%s”. Give “%s” another ending first.", o.DisplayName(), o.DisplayName())
	}
	w.Triggers = slices.DeleteFunc(w.Triggers, func(t Trigger) bool { return t.Key == key })
	return nil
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

func (w *World) checkEndsObjective(o Objective, key ident.TriggerKey) error {
	if key == "" {
		return nil
	}
	i := slices.IndexFunc(w.Triggers, func(t Trigger) bool { return t.Key == key })
	if i < 0 {
		return errtext.Errorf("The World has no Trigger '%s'.", key)
	}
	if w.Triggers[i].Nudge != "" {
		return errtext.Errorf("“%s” is a nudge, and a nudge cannot end an Objective.", key)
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

const objectiveKeyMaxLen = 48

func newObjectiveKey(name, tag string) ident.ObjectiveKey {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r == '\'' || r == '’':
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if gap && b.Len() > 0 {
				b.WriteByte('_')
			}
			gap = false
			b.WriteRune(r)
		default:
			gap = true
		}
		if b.Len() >= objectiveKeyMaxLen {
			break
		}
	}
	words := b.String()
	if words == "" || words[0] < 'a' {
		words = strings.TrimSuffix("objective_"+words, "_")
	}
	return ident.ObjectiveKey(words + "_" + tag)
}

func objectiveMissing(key ident.ObjectiveKey) error {
	return errtext.Wrapf(errtext.ErrNotFound, "The Objective '%s' no longer exists.", key)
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
