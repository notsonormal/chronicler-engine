package world

import (
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

const (
	// UndoStepsKept is how many edits of a World Undo can take back.
	UndoStepsKept = 20
	// sittingGap without an edit ends a sitting: the next edit starts a new version.
	sittingGap = time.Hour
)

// Patch turns one Contents into another. It holds only the records that differ, with the value each
// one gets. The values are never changed, so copies of a Patch can share them.
type Patch struct {
	// Details are the World's fields outside the parts below.
	Details    *WorldMeta
	Map        *Map
	Scenarios  *[]Scenario
	Triggers   *[]Trigger
	Lorebook   *Lorebook
	Objectives *[]Objective
	// A nil card says that there is no card with that key.
	Characters map[ident.CharacterID]*CardSheet
	Personas   map[ident.PersonaKey]*CardSheet
}

// Diff gives the Patch that turns have into want. It shares no value with want.
func Diff(have, want Contents) Patch {
	a, b := have.World, want.World
	return Patch{
		Map:        differing(a.Map, b.Map, Map.Clone),
		Scenarios:  differing(a.Scenarios, b.Scenarios, cloneEach[Scenario]),
		Triggers:   differing(a.Triggers, b.Triggers, cloneEach[Trigger]),
		Lorebook:   differing(a.Lorebook, b.Lorebook, Lorebook.Clone),
		Objectives: differing(a.Objectives, b.Objectives, cloneEach[Objective]),
		Details:    differing(detailsOf(a), detailsOf(b), func(m WorldMeta) WorldMeta { return detailsOf(World{WorldMeta: m.Clone()}) }),
		Characters: cardPatch(have.Characters, want.Characters),
		Personas:   cardPatch(have.Personas, want.Personas),
	}
}

// differing gives want when it differs from have. Both are compared as clones, as a clone can differ
// from its source in what is nil, but most parts are equal as they are and need no clone.
func differing[T any](have, want T, clone func(T) T) *T {
	if reflect.DeepEqual(have, want) {
		return nil
	}
	a, b := clone(have), clone(want)
	if reflect.DeepEqual(a, b) {
		return nil
	}
	return &b
}

func detailsOf(w World) WorldMeta {
	m := w.WorldMeta
	m.Map, m.Scenarios = Map{}, nil
	return m
}

func cardPatch[K ~string](have, want map[K]CardSheet) map[K]*CardSheet {
	saved, deleted := changedCards(have, want)
	if len(saved)+len(deleted) == 0 {
		return nil
	}
	out := map[K]*CardSheet{}
	for _, key := range saved {
		sheet := want[key].Clone()
		out[key] = &sheet
	}
	for _, key := range deleted {
		out[key] = nil
	}
	return out
}

// ApplyTo changes the records that the Patch holds.
func (p Patch) ApplyTo(c *Contents) {
	if p.Details != nil {
		m := p.Details.Clone()
		m.Map, m.Scenarios = c.World.Map, c.World.Scenarios
		c.World.WorldMeta = m
	}
	if p.Map != nil {
		c.World.Map = p.Map.Clone()
	}
	if p.Scenarios != nil {
		c.World.Scenarios = cloneEach(*p.Scenarios)
	}
	if p.Triggers != nil {
		c.World.Triggers = cloneEach(*p.Triggers)
	}
	if p.Lorebook != nil {
		c.World.Lorebook = p.Lorebook.Clone()
	}
	if p.Objectives != nil {
		c.World.Objectives = cloneEach(*p.Objectives)
	}
	applyCards(c.Characters, p.Characters)
	applyCards(c.Personas, p.Personas)
}

func applyCards[K ~string](cards map[K]CardSheet, patch map[K]*CardSheet) {
	for key, sheet := range patch {
		if sheet == nil {
			delete(cards, key)
		} else {
			cards[key] = sheet.Clone()
		}
	}
}

func (p Patch) Empty() bool {
	return p.Details == nil && p.Map == nil && p.Scenarios == nil && p.Triggers == nil &&
		p.Lorebook == nil && p.Objectives == nil && len(p.Characters) == 0 && len(p.Personas) == 0
}

// view gives the records of the Patch as Contents, to measure them and to find their images. It
// shares the values with the Patch, so the caller only reads it.
func (p Patch) view() Contents {
	c := Contents{Characters: map[ident.CharacterID]CardSheet{}, Personas: map[ident.PersonaKey]CardSheet{}}
	if p.Details != nil {
		c.World.WorldMeta = *p.Details
	}
	if p.Map != nil {
		c.World.Map = *p.Map
	}
	if p.Scenarios != nil {
		c.World.Scenarios = *p.Scenarios
	}
	if p.Triggers != nil {
		c.World.Triggers = *p.Triggers
	}
	if p.Lorebook != nil {
		c.World.Lorebook = *p.Lorebook
	}
	if p.Objectives != nil {
		c.World.Objectives = *p.Objectives
	}
	for id, sheet := range p.Characters {
		if sheet != nil {
			c.Characters[id] = *sheet
		}
	}
	for key, sheet := range p.Personas {
		if sheet != nil {
			c.Personas[key] = *sheet
		}
	}
	return c
}

// Bytes says about how much memory the Patch takes.
func (p Patch) Bytes() int64 {
	n := p.view().Bytes()
	for id := range p.Characters {
		n += int64(len(id)) + 16
	}
	for key := range p.Personas {
		n += int64(len(key)) + 16
	}
	return n
}

// UploadedImageRefs gives each uploaded image that a record of the Patch names, once.
func (p Patch) UploadedImageRefs() []string { return p.view().UploadedImageRefs() }

// Version is an earlier state of a World with its cards. Back turns the next newer version into it.
type Version struct {
	Number int
	// At is the time of the last edit of the version.
	At   time.Time
	Back Patch
}

// Step is an edit that Undo or Redo can apply.
type Step struct {
	ID   int
	At   time.Time
	Back Patch
}

// VersionMark names one version of a World.
type VersionMark struct {
	Number int
	At     time.Time
}

// History is what a World keeps of its earlier states. The newest version is the World as it is now,
// so it has no record of its own. A World that was never edited has the zero History.
type History struct {
	Newest int
	// EditedAt is the time of the last edit.
	EditedAt time.Time
	LastStep int
	// Older are the versions before the newest one, oldest first.
	Older []Version
	// Undo and Redo hold the steps oldest first, so the next one to apply is the last.
	Undo []Step
	Redo []Step
}

// Clone gives a History that can be changed without a change of h.
func (h History) Clone() History {
	h.Older, h.Undo, h.Redo = slices.Clone(h.Older), slices.Clone(h.Undo), slices.Clone(h.Redo)
	return h
}

// Versions lists the versions, oldest first.
func (h History) Versions() []VersionMark {
	if h.Newest == 0 {
		return nil
	}
	out := make([]VersionMark, 0, len(h.Older)+1)
	for _, v := range h.Older {
		out = append(out, VersionMark{Number: v.Number, At: v.At})
	}
	return append(out, VersionMark{Number: h.Newest, At: h.EditedAt})
}

// Version gives the World with its cards as that version holds it. current is the World as it is now.
func (h History) Version(current Contents, number int) (Contents, bool) {
	out := current.Clone()
	if h.Newest != 0 && number == h.Newest {
		return out, true
	}
	for i := len(h.Older) - 1; i >= 0; i-- {
		h.Older[i].Back.ApplyTo(&out)
		if h.Older[i].Number == number {
			return out, true
		}
	}
	return Contents{}, false
}

// Each calls see for every version, newest first, with the World of the version before it and its
// own. The oldest kept version has nothing before it and is given twice. see must not change them.
func (h History) Each(current Contents, see func(mark VersionMark, before, after Contents)) {
	marks := h.Versions()
	after := current.Clone()
	for i := len(h.Older) - 1; i >= 0; i-- {
		before := after.Clone()
		h.Older[i].Back.ApplyTo(&before)
		see(marks[i+1], before, after)
		after = before
	}
	if len(marks) > 0 {
		see(marks[0], after, after)
	}
}

// Record takes an edit into the history: it belongs to the version of this sitting, Undo can take it
// back, and Redo has nothing left. An edit that changed nothing is none.
func (h *History) Record(before, after Contents, at time.Time) {
	back := Diff(after, before)
	if back.Empty() {
		return
	}
	h.keepVersion(before, after, at, false)
	h.Undo = h.push(h.Undo, back, at)
	h.Redo = nil
}

// Restore makes current the contents of a version, as a new version that Undo can take back. A
// version with the contents of current changes nothing. It is false when there is no such version.
func (h *History) Restore(current *Contents, number int, at time.Time) bool {
	restored, ok := h.Version(*current, number)
	if !ok {
		return false
	}
	back := Diff(restored, *current)
	if back.Empty() {
		return true
	}
	h.keepVersion(*current, restored, at, true)
	h.Undo = h.push(h.Undo, back, at)
	h.Redo = nil
	*current = restored
	return true
}

// UndoStep takes back the last edit of current. It is false when there is none.
func (h *History) UndoStep(current *Contents, at time.Time) bool {
	return h.move(&h.Undo, &h.Redo, current, at)
}

// RedoStep makes the last edit that UndoStep took back again. It is false when there is none.
func (h *History) RedoStep(current *Contents, at time.Time) bool {
	return h.move(&h.Redo, &h.Undo, current, at)
}

// move applies the last step of from to current, and puts its reverse on to.
func (h *History) move(from, to *[]Step, current *Contents, at time.Time) bool {
	n := len(*from)
	if n == 0 {
		return false
	}
	step := (*from)[n-1]
	*from = (*from)[: n-1 : n-1]
	next := current.Clone()
	step.Back.ApplyTo(&next)
	h.keepVersion(*current, next, at, false)
	*to = h.push(*to, Diff(next, *current), at)
	*current = next
	return true
}

func (h *History) push(steps []Step, back Patch, at time.Time) []Step {
	h.LastStep++
	steps = append(steps, Step{ID: h.LastStep, At: stamp(at), Back: back})
	return steps[max(0, len(steps)-UndoStepsKept):]
}

// keepVersion keeps the versions true across a change of the World from before to after. The change
// starts a new version after sittingGap, or when fresh says so. Otherwise it changes the newest one.
func (h *History) keepVersion(before, after Contents, at time.Time, fresh bool) {
	at = stamp(at)
	switch {
	case h.Newest == 0:
		h.Older = []Version{{Number: 1, At: at, Back: Diff(after, before)}}
		h.Newest = 2
	case fresh || at.Sub(h.EditedAt) >= sittingGap:
		h.Older = append(h.Older, Version{Number: h.Newest, At: h.EditedAt, Back: Diff(after, before)})
		h.Newest++
	case len(h.Older) > 0:
		// The version before the newest one is held against the newest one, which changes here.
		last := &h.Older[len(h.Older)-1]
		kept := before.Clone()
		last.Back.ApplyTo(&kept)
		last.Back = Diff(after, kept)
	}
	h.EditedAt = at
}

// stamp gives a time that reads back equal from a store.
func stamp(at time.Time) time.Time { return at.UTC().Round(0) }

// rowBytes is what a version or a step takes besides its Patch, and historyBytes what a History
// takes besides its key and its rows. They cover the fields as the costs of the records do.
const (
	rowBytes     = 512
	historyBytes = 256
)

// HistoryBytes says about how much memory the History of the World key takes without its versions
// and steps.
func HistoryBytes(key ident.WorldKey) int64 { return int64(len(key)) + historyBytes }

// RowBytes says about how much memory a version or a step with this Patch takes.
func RowBytes(back Patch) int64 { return back.Bytes() + rowBytes }

// UploadedImageRefs gives each uploaded image that a version or a step names.
func (h History) UploadedImageRefs() []string {
	var refs []string
	for _, v := range h.Older {
		refs = append(refs, v.Back.UploadedImageRefs()...)
	}
	for _, steps := range [][]Step{h.Undo, h.Redo} {
		for _, s := range steps {
			refs = append(refs, s.Back.UploadedImageRefs()...)
		}
	}
	return MissingRefs(nil, refs)
}

// DropOldest makes room: of all the histories it drops the oldest version, when there is no version
// left the oldest Undo step, and then the oldest Redo step. It gives the Patch that went, and false
// when nothing is left. It changes the map and leaves the histories that the map held untouched.
func DropOldest(histories map[ident.WorldKey]History) (Patch, bool) {
	drops := []struct {
		first func(History) (time.Time, Patch, bool)
		drop  func(*History)
	}{
		{
			func(h History) (time.Time, Patch, bool) {
				if len(h.Older) == 0 {
					return time.Time{}, Patch{}, false
				}
				return h.Older[0].At, h.Older[0].Back, true
			},
			func(h *History) { h.Older = h.Older[1:] },
		},
		{
			func(h History) (time.Time, Patch, bool) { return firstStep(h.Undo) },
			func(h *History) { h.Undo = h.Undo[1:] },
		},
		{
			func(h History) (time.Time, Patch, bool) { return firstStep(h.Redo) },
			func(h *History) { h.Redo = h.Redo[1:] },
		},
	}
	for _, d := range drops {
		var found ident.WorldKey
		var back Patch
		var oldest time.Time
		ok := false
		for _, key := range slices.Sorted(maps.Keys(histories)) {
			if at, patch, has := d.first(histories[key]); has && (!ok || at.Before(oldest)) {
				found, back, oldest, ok = key, patch, at, true
			}
		}
		if ok {
			h := histories[found]
			d.drop(&h)
			histories[found] = h
			return back, true
		}
	}
	return Patch{}, false
}

func firstStep(steps []Step) (time.Time, Patch, bool) {
	if len(steps) == 0 {
		return time.Time{}, Patch{}, false
	}
	return steps[0].At, steps[0].Back, true
}
