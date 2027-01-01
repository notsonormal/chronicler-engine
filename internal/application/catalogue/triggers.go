package catalogue

import (
	"context"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// TriggerEdit is the input of the dialog that saves a whole Trigger at once.
type TriggerEdit struct {
	CharacterID ident.CharacterID
	Operator    world.RequirementOperator
	Threshold   int
	RoomID      ident.RoomID
	Repeat      bool
	Name        string
	Direction   string
}

type TriggerFormContext struct {
	Details WorldDetails
	Trigger *world.Trigger
}

type Triggers struct {
	worlds *Worlds
}

func NewTriggers(worlds *Worlds) *Triggers {
	return &Triggers{worlds: worlds}
}

func (s *Triggers) NewContext(ctx context.Context, worldKey ident.WorldKey) (TriggerFormContext, error) {
	details, err := s.worlds.Details(ctx, worldKey)
	if err != nil {
		return TriggerFormContext{}, err
	}
	return TriggerFormContext{Details: details}, nil
}

func (s *Triggers) EditContext(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey) (TriggerFormContext, error) {
	details, err := s.worlds.Details(ctx, worldKey)
	if err != nil {
		return TriggerFormContext{}, err
	}
	for i := range details.World.Triggers {
		if details.World.Triggers[i].Key == triggerKey {
			tr := details.World.Triggers[i]
			return TriggerFormContext{Details: details, Trigger: &tr}, nil
		}
	}
	return TriggerFormContext{}, triggerNotFound(triggerKey)
}

// validateFormTrigger checks the editor form, which always names a Character, before the
// domain Trigger rules so that a blank Character is refused before its other fields.
func validateFormTrigger(tr world.Trigger) error {
	if strings.TrimSpace(string(tr.CharacterID)) == "" {
		return errtext.New("Trigger Character cannot be empty.")
	}
	return world.ValidateTriggerFields(tr)
}

func (s *Triggers) StoredName(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey) string {
	w, err := s.worlds.Get(ctx, worldKey)
	if err != nil {
		return ""
	}
	for _, tr := range w.Triggers {
		if tr.Key == triggerKey && tr.Narration != nil {
			return tr.Narration.Name
		}
	}
	return ""
}

func (s *Triggers) Create(ctx context.Context, worldKey ident.WorldKey, tr world.Trigger) error {
	if _, err := world.ValidateCardKey(string(tr.Key), "Trigger"); err != nil {
		return invalid(err.Error())
	}
	if err := validateFormTrigger(tr); err != nil {
		return invalid(err.Error())
	}
	return s.worlds.edit(ctx, worldKey, func(w *world.World) error {
		for _, existing := range w.Triggers {
			if existing.Key == tr.Key {
				return errtext.Wrapf(errtext.ErrDuplicateName, "A Trigger with key '%s' already exists in %s.", tr.Key, w.Name)
			}
		}
		w.Triggers = append(w.Triggers, tr)
		return nil
	})
}

// Fields that edit lacks keep their stored values; naming a Room clears the Region.
func (s *Triggers) Update(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, edit TriggerEdit) error {
	return s.mutate(ctx, worldKey, triggerKey, func(w *world.World, idx int) error {
		stored := w.Triggers[idx]
		regionID := stored.RegionID
		if edit.RoomID != "" {
			regionID = ""
		}
		var narration *world.TriggerNarration
		if stored.Nudge == "" {
			narration = &world.TriggerNarration{
				Name:      edit.Name,
				Direction: edit.Direction,
			}
		}
		updated := world.Trigger{
			Key:         triggerKey,
			Name:        stored.Name,
			CharacterID: edit.CharacterID,
			Requirement: &world.TriggerRequirement{
				Operator:  edit.Operator,
				Threshold: edit.Threshold,
			},
			Narration: narration,
			Repeat:    edit.Repeat,
			RoomID:    edit.RoomID,
			RegionID:  regionID,
			Loads:     stored.Loads,
			Objective: stored.Objective,
			After:     stored.After,
			Nudge:     stored.Nudge,
			Every:     stored.Every,
		}
		if err := validateFormTrigger(updated); err != nil {
			return invalid(err.Error())
		}
		w.Triggers[idx] = updated
		return nil
	})
}

// Add puts a new Event or Nudge into the World and returns its key.
func (s *Triggers) Add(ctx context.Context, worldKey ident.WorldKey, draft world.NewTrigger) (ident.TriggerKey, error) {
	tag := newKeyTag()
	var key ident.TriggerKey
	err := s.worlds.edit(ctx, worldKey, func(w *world.World) (err error) {
		key, err = w.AddTrigger(draft, tag)
		return refused(err)
	})
	if err != nil {
		return "", err
	}
	return key, nil
}

// Edit changes the fields that edit names.
func (s *Triggers) Edit(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, edit world.TriggerEdit) error {
	return s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
		return refused(c.World.EditTrigger(triggerKey, edit, c.CharacterList()))
	})
}

// Switch makes the Trigger an Event or a Nudge.
func (s *Triggers) Switch(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, to world.TriggerKind) error {
	return s.worlds.edit(ctx, worldKey, func(w *world.World) error { return refused(w.SwitchTrigger(triggerKey, to)) })
}

func (s *Triggers) Delete(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey) (world.AlsoChanged, error) {
	return s.worlds.changeWorld(ctx, worldKey, func(w *world.World) (world.AlsoChanged, error) {
		if !slices.ContainsFunc(w.Triggers, func(tr world.Trigger) bool { return tr.Key == triggerKey }) {
			return world.AlsoChanged{}, triggerNotFound(triggerKey)
		}
		return w.DeleteTrigger(triggerKey)
	})
}

// SetEnds makes the Event the ending of its Objective, or takes that ending away.
func (s *Triggers) SetEnds(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, ends bool) (world.AlsoChanged, error) {
	return s.worlds.changeWorld(ctx, worldKey, func(w *world.World) (world.AlsoChanged, error) { return w.SetEnds(triggerKey, ends) })
}

func (s *Triggers) Move(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, dir world.MoveDirection) error {
	return s.mutate(ctx, worldKey, triggerKey, func(w *world.World, _ int) error {
		return refused(w.MoveTrigger(triggerKey, dir))
	})
}

func (s *Triggers) mutate(
	ctx context.Context,
	worldKey ident.WorldKey,
	triggerKey ident.TriggerKey,
	fn func(w *world.World, idx int) error,
) error {
	return s.worlds.edit(ctx, worldKey, func(w *world.World) error {
		idx := slices.IndexFunc(w.Triggers, func(tr world.Trigger) bool { return tr.Key == triggerKey })
		if idx < 0 {
			return triggerNotFound(triggerKey)
		}
		return fn(w, idx)
	})
}
