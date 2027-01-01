package story

import (
	"maps"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type ObjectiveStatus string

const (
	// ObjectiveWaiting is an Objective that needs one that has not ended.
	ObjectiveWaiting ObjectiveStatus = "waiting"
	ObjectiveCurrent ObjectiveStatus = "current"
	ObjectiveDone    ObjectiveStatus = "done"
	// ObjectiveSkipped is an Objective that the story went past: a done Objective needed it, or
	// the World got it too late for this Game.
	ObjectiveSkipped ObjectiveStatus = "skipped"
)

// Message ids are not changed through the pointers.
type ObjectiveState struct {
	Status ObjectiveStatus `json:"state"`
	// Narrations counts the ordinary Narrations while the Objective is current.
	Narrations int `json:"narrations,omitempty"`
	// StartedAt is the Message at which it became current, 0 for the start of the Game. It is
	// nil for an Objective that was never current.
	StartedAt *ident.MessageID `json:"started_at,omitempty"`
	// EndedAt is the Message at which it was done or skipped. It is nil while it has not ended,
	// and for one that was done at the start of the Game.
	EndedAt *ident.MessageID `json:"ended_at,omitempty"`
	// Quote is the sentence of the story that the Objective check quoted when it ended the
	// Objective as done.
	Quote string `json:"quote,omitempty"`
}

// CompletedObjective names an Objective that has happened, with the sentence of the story that
// shows it when a model gave one.
type CompletedObjective struct {
	Key   ident.ObjectiveKey
	Quote string
}

func (s ObjectiveState) Ended() bool {
	return s.Status == ObjectiveDone || s.Status == ObjectiveSkipped
}

type ObjectiveProgress map[ident.ObjectiveKey]ObjectiveState

// StartingObjectives returns the progress of a new Game. The named Objectives that the World has
// are current, everything that they need is done and the rest waits. With none named, each
// Objective that needs nothing is current.
func StartingObjectives(objectives []world.Objective, named []ident.ObjectiveKey) ObjectiveProgress {
	var current []ident.ObjectiveKey
	for _, key := range named {
		if slices.ContainsFunc(objectives, func(o world.Objective) bool { return o.Key == key }) {
			current = append(current, key)
		}
	}
	if len(current) == 0 {
		for _, o := range objectives {
			if len(o.Needs) == 0 {
				current = append(current, o.Key)
			}
		}
	}
	needed := world.ObjectiveNeeds(objectives, current...)
	progress := AllObjectives(objectives, ObjectiveWaiting)
	for _, o := range objectives {
		switch {
		case slices.Contains(current, o.Key):
			progress.start(o.Key, 0)
		case needed[o.Key]:
			progress[o.Key] = ObjectiveState{Status: ObjectiveDone}
		}
	}
	return progress
}

// NeverStarts are the Objectives that no Game of a World can make current, whatever happens: what
// they need goes in a circle, or is not in the World, and no starting scenario starts them.
func NeverStarts(objectives []world.Objective, scenarios []world.Scenario) map[ident.ObjectiveKey]bool {
	reached := map[ident.ObjectiveKey]bool{}
	starts := [][]ident.ObjectiveKey{nil}
	if len(scenarios) > 0 {
		starts = starts[:0]
		for _, s := range scenarios {
			starts = append(starts, s.Objectives)
		}
	}
	for _, named := range starts {
		for key, state := range StartingObjectives(objectives, named) {
			if state.Status != ObjectiveWaiting {
				reached[key] = true
			}
		}
	}
	for grew := true; grew; {
		grew = false
		for _, o := range objectives {
			if !reached[o.Key] && !slices.ContainsFunc(o.Needs, func(k ident.ObjectiveKey) bool { return !reached[k] }) {
				reached[o.Key], grew = true, true
			}
		}
	}
	never := map[ident.ObjectiveKey]bool{}
	for _, o := range objectives {
		if !reached[o.Key] {
			never[o.Key] = true
		}
	}
	return never
}

func AllObjectives(objectives []world.Objective, status ObjectiveStatus) ObjectiveProgress {
	progress := make(ObjectiveProgress, len(objectives))
	for _, o := range objectives {
		progress[o.Key] = ObjectiveState{Status: status}
	}
	return progress
}

// Join brings p in line with a World that was edited after the Game began. It gives a status to
// each Objective that p lacks: skipped when the story is past it, and waiting otherwise. The story
// is past it when an Objective that needs it has started, or when one that could not open before
// it has ended and none that opened together with it is still current. An Objective without needs
// is never too late in that second way. p forgets an unended Objective that the World no longer
// has, so that it joins anew if an Undo brings it back.
func (p ObjectiveProgress) Join(objectives []world.Objective) {
	maps.DeleteFunc(p, func(key ident.ObjectiveKey, s ObjectiveState) bool {
		return !s.Ended() && !slices.ContainsFunc(objectives, func(o world.Objective) bool { return o.Key == key })
	})
	var reached []ident.ObjectiveKey
	var ended, current []world.Objective
	for _, o := range objectives {
		s := p[o.Key]
		if s.Status == ObjectiveCurrent || s.Ended() {
			reached = append(reached, o.Key)
		}
		if s.Ended() {
			ended = append(ended, o)
		}
		if s.Status == ObjectiveCurrent {
			current = append(current, o)
		}
	}
	needed := world.ObjectiveNeeds(objectives, reached...)
	// waitsForAll reports whether a waits for everything that b waits for.
	waitsForAll := func(a, b world.Objective) bool {
		return !slices.ContainsFunc(b.Needs, func(k ident.ObjectiveKey) bool { return !slices.Contains(a.Needs, k) })
	}
	tooLate := func(o world.Objective) bool {
		return len(o.Needs) > 0 &&
			slices.ContainsFunc(ended, func(e world.Objective) bool { return waitsForAll(e, o) }) &&
			!slices.ContainsFunc(current, func(c world.Objective) bool { return waitsForAll(c, o) && waitsForAll(o, c) })
	}
	for _, o := range objectives {
		if p[o.Key].Status != "" {
			continue
		}
		p[o.Key] = ObjectiveState{Status: ObjectiveWaiting}
		if needed[o.Key] || tooLate(o) {
			p[o.Key] = ObjectiveState{Status: ObjectiveSkipped}
		}
	}
}

func (p ObjectiveProgress) Current(objectives []world.Objective) []world.Objective {
	var current []world.Objective
	for _, o := range objectives {
		if p[o.Key].Status == ObjectiveCurrent {
			current = append(current, o)
		}
	}
	return current
}

func (p ObjectiveProgress) CountNarration() {
	for key, s := range p {
		if s.Status == ObjectiveCurrent {
			s.Narrations++
			p[key] = s
		}
	}
}

// MarkDoneAndPromote ends the Objectives of done at the Message at, skips every unended one that
// they need, and then makes current each waiting Objective whose needs have all ended. It returns
// those new current Objectives in the order of the World's list. The first entry of done that
// names an Objective gives its quote.
func (p ObjectiveProgress) MarkDoneAndPromote(
	objectives []world.Objective,
	done []CompletedObjective,
	at ident.MessageID,
) []world.Objective {
	var newlyDone []ident.ObjectiveKey
	quotes := map[ident.ObjectiveKey]string{}
	for _, o := range objectives {
		i := slices.IndexFunc(done, func(c CompletedObjective) bool { return c.Key == o.Key })
		if i >= 0 && !p[o.Key].Ended() {
			newlyDone = append(newlyDone, o.Key)
			quotes[o.Key] = strings.TrimSpace(done[i].Quote)
		}
	}
	// All of done end before the skip, so that one of them that another needs stays done.
	for _, key := range newlyDone {
		p.end(key, ObjectiveDone, at)
		s := p[key]
		s.Quote = quotes[key]
		p[key] = s
	}
	for key := range world.ObjectiveNeeds(objectives, newlyDone...) {
		if !p[key].Ended() {
			p.end(key, ObjectiveSkipped, at)
		}
	}
	// A need that the World lacks never ends, whatever the Swipe state holds for its key.
	unended := func(needed ident.ObjectiveKey) bool {
		return !p[needed].Ended() || !slices.ContainsFunc(objectives, func(o world.Objective) bool { return o.Key == needed })
	}
	var promoted []world.Objective
	for _, o := range objectives {
		if p[o.Key].Status == ObjectiveWaiting && !slices.ContainsFunc(o.Needs, unended) {
			p.start(o.Key, at)
			promoted = append(promoted, o)
		}
	}
	return promoted
}

func (p ObjectiveProgress) start(key ident.ObjectiveKey, at ident.MessageID) {
	p[key] = ObjectiveState{Status: ObjectiveCurrent, StartedAt: &at}
}

func (p ObjectiveProgress) end(key ident.ObjectiveKey, status ObjectiveStatus, at ident.MessageID) {
	p[key] = ObjectiveState{Status: status, StartedAt: p[key].StartedAt, EndedAt: &at}
}

// A nil p becomes an empty one, as when a store reads it back.
func (p ObjectiveProgress) Clone() ObjectiveProgress {
	out := make(ObjectiveProgress, len(p))
	maps.Copy(out, p)
	return out
}

// ObjectiveStartLoads are the keyed entries that an Objective loads when it becomes current:
// those that its direction names, without its material, which is shown with the Objective.
func ObjectiveStartLoads(objective world.Objective, w world.World) []world.LoadedEntryKey {
	named := LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{},
		Lore:       map[ident.LoreKey]ident.MessageID{},
	}
	named.RecordMatchesAt(w.Lorebook, w.Characters, objective.Direction, 0)
	for _, key := range objective.Material {
		delete(named.Lore, key)
	}
	var keys []world.LoadedEntryKey
	for id := range named.Characters {
		keys = append(keys, world.CharacterEntryKey(id))
	}
	for key := range named.Lore {
		keys = append(keys, world.LoreEntryKey(key))
	}
	slices.SortFunc(keys, world.LoadedEntryKey.Compare)
	return keys
}
