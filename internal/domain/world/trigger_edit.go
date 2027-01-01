package world

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// TriggerKind is what the author makes: an Event or a Nudge. A Trigger that only brings in lore
// is sorted with the Events.
type TriggerKind int

const (
	TriggerEvent TriggerKind = iota + 1
	TriggerNudge
)

// withArticle names one of the kind in a sentence.
func (k TriggerKind) withArticle() string {
	if k == TriggerNudge {
		return "a " + k.String()
	}
	return "an " + k.String()
}

func (k TriggerKind) String() string {
	if k == TriggerNudge {
		return "Nudge"
	}
	return "Event"
}

func (t Trigger) Kind() TriggerKind {
	if t.Nudge != "" {
		return TriggerNudge
	}
	return TriggerEvent
}

// NewTrigger is what the author gives for a new Event or Nudge. An empty Objective means that it
// can come at any point of the story.
type NewTrigger struct {
	Kind      TriggerKind
	Name      string
	Text      string
	Objective ident.ObjectiveKey
}

// MeetingCondition compares how often the Persona has met a Character with a count. The zero
// value is no condition.
type MeetingCondition struct {
	Character ident.CharacterID
	Operator  RequirementOperator
	Count     int
}

// TriggerEdit holds the fields to change. A nil or empty field changes nothing, and so does a
// value that the Trigger already has, so that nothing is rewritten that the author did not touch.
// An edit of a list names only what comes or goes, so that two edits made on the same view of the
// World keep both changes.
type TriggerEdit struct {
	Name      *string
	Text      *string
	Objective *ident.ObjectiveKey
	// After is the count of Narrations before which it does not come. 0 is no count.
	After *int
	// Place is the id of a Room or a Region, or "" for anywhere.
	Place   *string
	Meeting *MeetingCondition
	// Repeat lets an Event come again. A Nudge repeats by Every.
	Repeat *bool
	// Every is the count of Narrations between two showings of a Nudge. 0 shows it once.
	Every *int

	AddLore         ident.LoreKey
	RemoveLore      ident.LoreKey
	AddCharacter    ident.CharacterID
	RemoveCharacter ident.CharacterID
}

// MoveDirection is one place up or down in the order of the Triggers.
type MoveDirection int

const (
	MoveUp MoveDirection = iota + 1
	MoveDown
)

// AddTrigger puts a new Event or Nudge at the end of the Triggers. Its key is made of the name
// and tag, and never changes. A caller gives a new tag each time, because a running Game keeps
// what it knows of a deleted Trigger under the old key.
func (w *World) AddTrigger(draft NewTrigger, tag string) (ident.TriggerKey, error) {
	if draft.Kind != TriggerEvent && draft.Kind != TriggerNudge {
		return "", errtext.New("Add an Event or a Nudge.")
	}
	name, text := strings.TrimSpace(draft.Name), strings.TrimSpace(withLF(draft.Text))
	switch {
	case name == "":
		return "", errtext.Errorf("%s name cannot be empty.", draft.Kind)
	case text == "":
		return "", errtext.Errorf("%s text cannot be empty.", draft.Kind)
	}
	if err := w.checkObjective(draft.Objective); err != nil {
		return "", err
	}
	added := Trigger{Key: ident.TriggerKey(newPartKey(name, "trigger", tag)), Objective: draft.Objective}
	if draft.Kind == TriggerNudge {
		added.Name, added.Nudge = name, text
	} else {
		added.Narration = &TriggerNarration{Name: name, Direction: text}
	}
	if w.triggerIndex(added.Key) >= 0 {
		return "", errtext.Errorf("The World already has %s '%s'.", draft.Kind.withArticle(), added.Key)
	}
	if err := ValidateTriggerFields(added); err != nil {
		return "", err
	}
	w.Triggers = append(w.Triggers, added)
	return added.Key, nil
}

// EditTrigger changes the fields that edit names. cast are the Characters of the World, which a
// stored World does not carry.
func (w *World) EditTrigger(key ident.TriggerKey, edit TriggerEdit, cast []Character) error {
	i := w.triggerIndex(key)
	if i < 0 {
		return triggerMissing(key)
	}
	// Only whole fields are replaced, because a version for Undo may share the old lists.
	t := w.Triggers[i]
	for _, step := range []func() error{
		func() error { return t.editName(edit.Name) },
		func() error { return t.editText(edit.Text) },
		func() error { return w.editObjective(&t, edit.Objective) },
		func() error { return t.editAfter(edit.After) },
		func() error { return w.editPlace(&t, edit.Place) },
		func() error { return t.editMeeting(edit.Meeting, cast) },
		func() error { return t.editHowOften(edit.Repeat, edit.Every) },
		func() error { return w.editLoads(&t, edit, cast) },
	} {
		if err := step(); err != nil {
			return err
		}
	}
	if err := ValidateTriggerFields(t); err != nil {
		return err
	}
	w.Triggers[i] = t
	return nil
}

func (t *Trigger) editName(name *string) error {
	current := t.Name
	if t.Narration != nil {
		current = t.Narration.Name
	}
	if name == nil || *name == current {
		return nil
	}
	v := strings.TrimSpace(*name)
	switch {
	case t.Nudge != "":
		t.Name = v
	case t.Narration == nil:
		return errtext.Errorf("“%s” only brings in lore, so it has no name to change.", t.DisplayName())
	case v == "":
		return errtext.New("Event name cannot be empty.")
	default:
		t.Narration = &TriggerNarration{Name: v, Direction: t.Narration.Direction}
	}
	return nil
}

func (t *Trigger) editText(text *string) error {
	if text == nil || withLF(*text) == t.Text() {
		return nil
	}
	v := strings.TrimSpace(withLF(*text))
	switch {
	case t.Nudge == "" && t.Narration == nil:
		return errtext.Errorf("“%s” only brings in lore, so it has no text to change.", t.DisplayName())
	case v == "":
		return errtext.Errorf("%s text cannot be empty.", t.Kind())
	case t.Nudge != "":
		t.Nudge = v
	default:
		t.Narration = &TriggerNarration{Name: t.Narration.Name, Direction: v}
	}
	return nil
}

func (w *World) editObjective(t *Trigger, objective *ident.ObjectiveKey) error {
	if objective == nil || *objective == t.Objective {
		return nil
	}
	if err := w.checkObjective(*objective); err != nil {
		return err
	}
	if o, ok := w.endedBy(t.Key, *objective); ok {
		return errtext.Errorf("“%s” ends the Objective “%s”, so it cannot leave it. Give “%s” another ending first.",
			t.DisplayName(), o.DisplayName(), o.DisplayName())
	}
	t.Objective = *objective
	return nil
}

func (t *Trigger) editAfter(after *int) error {
	if after == nil || *after == count(t.After) {
		return nil
	}
	if *after < 0 {
		return errtext.New("The count of Narrations must be at least 0.")
	}
	t.After = countOrNone(*after)
	return nil
}

func (w *World) editPlace(t *Trigger, place *string) error {
	if place == nil || *place == t.Place() {
		return nil
	}
	id := *place
	switch {
	case id == "":
		t.RoomID, t.RegionID = "", ""
	case w.Map.HasRegion(ident.RegionID(id)):
		t.RoomID, t.RegionID = "", ident.RegionID(id)
	case w.PlaceName(id) != "":
		t.RoomID, t.RegionID = ident.RoomID(id), ""
	default:
		return errtext.Errorf("The map has no Room or Region '%s'.", id)
	}
	return nil
}

func (t *Trigger) editMeeting(meeting *MeetingCondition, cast []Character) error {
	current := MeetingCondition{Character: t.CharacterID}
	if t.Requirement != nil {
		current.Operator, current.Count = t.Requirement.Operator, t.Requirement.Threshold
	}
	if meeting == nil || *meeting == current {
		return nil
	}
	m := *meeting
	if m == (MeetingCondition{}) {
		t.CharacterID, t.Requirement = "", nil
		return nil
	}
	if m.Character == "" || m.Operator == "" {
		return errtext.New("A meeting condition needs both a Character and a count.")
	}
	if m.Character != t.CharacterID {
		if err := checkCast(cast, m.Character); err != nil {
			return err
		}
	}
	t.CharacterID, t.Requirement = m.Character, &TriggerRequirement{Operator: m.Operator, Threshold: m.Count}
	return nil
}

// editHowOften changes the repeat. A Nudge repeats by its count, so repeat turns that count on,
// as 1, or off.
func (t *Trigger) editHowOften(repeat *bool, every *int) error {
	switch {
	case repeat == nil:
	case t.Nudge == "":
		t.Repeat = *repeat
	case !*repeat:
		t.Every = nil
	case count(t.Every) == 0:
		t.Every = countOrNone(1)
	}
	if every == nil || *every == count(t.Every) {
		return nil
	}
	if t.Nudge == "" {
		return errtext.New("Only a Nudge comes every few Narrations.")
	}
	if *every < 0 {
		return errtext.New("The count of Narrations must be at least 0.")
	}
	t.Every = countOrNone(*every)
	return nil
}

func (w *World) editLoads(t *Trigger, edit TriggerEdit, cast []Character) error {
	loaded := len(t.Loads.Lore) + len(t.Loads.Characters)
	if lore := edit.AddLore; lore != "" && !slices.Contains(t.Loads.Lore, lore) {
		if _, ok := w.Lorebook.Entry(lore); !ok {
			return errtext.Errorf("The Lorebook has no entry '%s'.", lore)
		}
		t.Loads.Lore = with(t.Loads.Lore, lore)
	}
	if lore := edit.RemoveLore; slices.Contains(t.Loads.Lore, lore) {
		t.Loads.Lore = without(t.Loads.Lore, lore)
	}
	if id := edit.AddCharacter; id != "" && !slices.Contains(t.Loads.Characters, id) {
		if err := checkCast(cast, id); err != nil {
			return err
		}
		t.Loads.Characters = with(t.Loads.Characters, id)
	}
	if id := edit.RemoveCharacter; slices.Contains(t.Loads.Characters, id) {
		t.Loads.Characters = without(t.Loads.Characters, id)
	}
	if loaded > 0 && len(t.Loads.Lore)+len(t.Loads.Characters) == 0 && t.Nudge == "" && t.Narration == nil {
		return errtext.Errorf("“%s” only brings in lore, and this takes the last of it. Delete it instead.", t.DisplayName())
	}
	return nil
}

// SwitchTrigger makes an Event of a Nudge, or a Nudge of an Event, with the same name, text and
// conditions. A repeat does not carry over, because the two repeat in different ways.
func (w *World) SwitchTrigger(key ident.TriggerKey, to TriggerKind) error {
	i := w.triggerIndex(key)
	if i < 0 {
		return triggerMissing(key)
	}
	t := w.Triggers[i]
	switch {
	case to != TriggerEvent && to != TriggerNudge:
		return errtext.New("Switch to an Event or a Nudge.")
	case t.Kind() == to:
		return nil
	case to == TriggerNudge:
		if t.Narration == nil {
			return errtext.Errorf("“%s” only brings in lore, so it cannot become a Nudge.", t.DisplayName())
		}
		if o, ok := w.endedBy(key, ""); ok {
			return errtext.Errorf("“%s” ends the Objective “%s”, and a Nudge cannot end one. Give “%s” another ending first.",
				t.DisplayName(), o.DisplayName(), o.DisplayName())
		}
		t.Name, t.Nudge, t.Narration = t.Narration.Name, t.Narration.Direction, nil
	default:
		// An Event shows its name in the story, so a Nudge without one takes the words of its key.
		t.Narration = &TriggerNarration{Name: t.DisplayName(), Direction: t.Nudge}
		t.Name, t.Nudge, t.Every = "", "", nil
	}
	t.Repeat = false
	if err := ValidateTriggerFields(t); err != nil {
		return err
	}
	w.Triggers[i] = t
	return nil
}

// TriggerNeighbour finds the Trigger key and the one that it changes places with: the nearest one
// in that direction of the same kind and of the same Objective, or also without one. ok is false
// when there is none.
func (w World) TriggerNeighbour(key ident.TriggerKey, dir MoveDirection) (at, other int, ok bool) {
	at = w.triggerIndex(key)
	step := 1
	if dir == MoveUp {
		step = -1
	}
	if at < 0 {
		return at, -1, false
	}
	t := w.Triggers[at]
	for other = at + step; other >= 0 && other < len(w.Triggers); other += step {
		if w.Triggers[other].Objective == t.Objective && w.Triggers[other].Kind() == t.Kind() {
			return at, other, true
		}
	}
	return at, -1, false
}

// MoveTrigger moves a Trigger one place among those that TriggerNeighbour sorts it with.
func (w *World) MoveTrigger(key ident.TriggerKey, dir MoveDirection) error {
	if dir != MoveUp && dir != MoveDown {
		return errtext.New("Move direction must be 'up' or 'down'.")
	}
	at, other, ok := w.TriggerNeighbour(key, dir)
	switch {
	case at < 0:
		return triggerMissing(key)
	case !ok && dir == MoveUp:
		return errtext.New("It is already first.")
	case !ok:
		return errtext.New("It is already last.")
	}
	w.Triggers[at], w.Triggers[other] = w.Triggers[other], w.Triggers[at]
	return nil
}

// DeleteTrigger takes a Trigger out of the World. An Objective that it ends could never end
// without it.
func (w *World) DeleteTrigger(key ident.TriggerKey) (AlsoChanged, error) {
	if o, ok := w.endedBy(key, ""); ok {
		return AlsoChanged{}, errtext.Errorf("It ends the Objective “%s”. Give “%s” another ending first.", o.DisplayName(), o.DisplayName())
	}
	w.Triggers = slices.DeleteFunc(w.Triggers, func(t Trigger) bool { return t.Key == key })
	var changes AlsoChanged
	w.unfire(key, &changes)
	return changes, nil
}

// unload takes what drop names out of what each Trigger loads. A Trigger that only brought that in
// is deleted, because it would do nothing, unless an Objective ends with it.
func (w *World) unload(drop func(*TriggerLoads), changes *AlsoChanged) {
	triggers := slices.Clone(w.Triggers)
	var emptied []Trigger
	for i, t := range triggers {
		loads := t.Loads
		drop(&loads)
		if len(loads.Lore) == len(t.Loads.Lore) && len(loads.Characters) == len(t.Loads.Characters) {
			continue
		}
		triggers[i].Loads = loads
		if _, ends := w.endedBy(t.Key, ""); triggers[i].idle() && !ends {
			emptied = append(emptied, t)
			continue
		}
		changes.Loads = append(changes.Loads, t.Key)
	}
	for _, t := range emptied {
		triggers = slices.DeleteFunc(triggers, func(o Trigger) bool { return o.Key == t.Key })
	}
	w.Triggers = triggers
	for _, t := range emptied {
		changes.Triggers = append(changes.Triggers, t)
		w.unfire(t.Key, changes)
	}
}

// idle says that the Trigger does nothing when it comes: it can only end an Objective.
func (t Trigger) idle() bool {
	return len(t.Loads.Lore)+len(t.Loads.Characters) == 0 && t.Nudge == "" && t.Narration == nil
}

// dropIdle deletes the Trigger key when it was only there to end an Objective and ends none now.
func (w *World) dropIdle(key ident.TriggerKey, changes *AlsoChanged) {
	i := w.triggerIndex(key)
	if _, ends := w.endedBy(key, ""); i < 0 || ends || !w.Triggers[i].idle() {
		return
	}
	changes.Triggers = append(changes.Triggers, w.Triggers[i])
	w.Triggers = slices.Delete(slices.Clone(w.Triggers), i, i+1)
	w.unfire(key, changes)
}

// unfire takes a deleted Trigger out of what each Scenario counts as already fired.
func (w *World) unfire(key ident.TriggerKey, changes *AlsoChanged) {
	for s := range w.Scenarios {
		sc := &w.Scenarios[s]
		if !slices.Contains(sc.FiredTriggers, key) {
			continue
		}
		sc.FiredTriggers = slices.DeleteFunc(sc.FiredTriggers, func(k ident.TriggerKey) bool { return k == key })
		changes.Scenarios = with(changes.Scenarios, sc.ID)
	}
}

func (w *World) checkObjective(key ident.ObjectiveKey) error {
	if _, ok := w.Objective(key); key != "" && !ok {
		return objectiveMissing(key)
	}
	return nil
}

func (w World) triggerIndex(key ident.TriggerKey) int {
	return slices.IndexFunc(w.Triggers, func(t Trigger) bool { return t.Key == key })
}

func checkCast(cast []Character, id ident.CharacterID) error {
	if !slices.ContainsFunc(cast, func(c Character) bool { return c.ID == id }) {
		return errtext.Errorf("The World has no Character '%s'.", id)
	}
	return nil
}

func triggerMissing(key ident.TriggerKey) error {
	return errtext.Wrapf(errtext.ErrNotFound, "The Event or Nudge '%s' no longer exists.", key)
}

func count(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}

func countOrNone(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}
