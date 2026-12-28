package catalogue

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// TriggerMoveDirection chooses which way a Trigger moves in its World's ordered list.
type TriggerMoveDirection int

const (
	MoveUp TriggerMoveDirection = iota + 1
	MoveDown
)

// TriggerEdit holds the editable fields submitted by the Trigger editor dialog.
type TriggerEdit struct {
	CharacterID ident.CharacterID
	Operator    world.RequirementOperator
	Threshold   int
	RoomID      ident.RoomID
	Repeat      bool
	Name        string
	Direction   string
}

// TriggerFormContext supplies the Trigger create/edit dialog.
type TriggerFormContext struct {
	Details WorldDetails
	Trigger *world.Trigger
}

// Triggers reads and mutates a World's ordered Trigger list over ports.Store.
type Triggers struct {
	store ports.Store
}

// NewTriggers constructs a Triggers catalogue service backed by store.
func NewTriggers(store ports.Store) *Triggers {
	return &Triggers{store: store}
}

// Save replaces the ordered Triggers of worldKey.
func (s *Triggers) Save(ctx context.Context, worldKey ident.WorldKey, triggers []world.Trigger) error {
	err := s.store.SaveTriggers(ctx, worldKey, triggers)
	if errors.Is(err, errtext.ErrNotFound) {
		return worldNotFound(worldKey)
	}
	return err
}

// NewContext loads the form context for creating a Trigger inside worldKey.
func (s *Triggers) NewContext(ctx context.Context, worldKey ident.WorldKey) (TriggerFormContext, error) {
	details, err := NewWorlds(s.store).Details(ctx, worldKey)
	if err != nil {
		return TriggerFormContext{}, err
	}
	return TriggerFormContext{Details: details}, nil
}

// EditContext loads the form context for editing triggerKey inside worldKey.
func (s *Triggers) EditContext(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey) (TriggerFormContext, error) {
	details, err := NewWorlds(s.store).Details(ctx, worldKey)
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

// StoredName returns the stored event header name of triggerKey in worldKey, or "" when absent.
func (s *Triggers) StoredName(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey) string {
	w, err := s.store.World(ctx, worldKey)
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

// Create validates and appends a new Trigger to worldKey, copying a shipped World on first edit.
func (s *Triggers) Create(ctx context.Context, worldKey ident.WorldKey, tr world.Trigger) error {
	if _, err := world.ValidateCardKey(string(tr.Key), "Trigger"); err != nil {
		return invalid(err.Error())
	}
	if err := validateFormTrigger(tr); err != nil {
		return invalid(err.Error())
	}
	w, err := s.store.World(ctx, worldKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return worldNotFound(worldKey)
	}
	if err != nil {
		return err
	}
	for _, existing := range w.Triggers {
		if existing.Key == tr.Key {
			return errtext.Wrapf(errtext.ErrDuplicateName, "A Trigger with key '%s' already exists in %s.", tr.Key, w.Name)
		}
	}
	next := append(slices.Clone(w.Triggers), tr)
	return s.Save(ctx, worldKey, next)
}

// Update replaces the editable fields of triggerKey in worldKey while preserving its key,
// position, loads, Objective, after count, and Region (unless edit names a Room).
func (s *Triggers) Update(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, edit TriggerEdit) error {
	return s.mutate(ctx, worldKey, triggerKey, func(triggers []world.Trigger, idx int) error {
		stored := triggers[idx]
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
		triggers[idx] = updated
		return nil
	})
}

// Delete removes triggerKey from worldKey.
func (s *Triggers) Delete(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey) error {
	w, err := s.store.World(ctx, worldKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return worldNotFound(worldKey)
	}
	if err != nil {
		return err
	}
	idx := -1
	for i := range w.Triggers {
		if w.Triggers[i].Key == triggerKey {
			idx = i
			break
		}
	}
	if idx < 0 {
		return triggerNotFound(triggerKey)
	}
	next := slices.Delete(slices.Clone(w.Triggers), idx, idx+1)
	return s.Save(ctx, worldKey, next)
}

// Move swaps triggerKey one step up or down in worldKey's ordered Trigger list.
func (s *Triggers) Move(ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, dir TriggerMoveDirection) error {
	return s.mutate(ctx, worldKey, triggerKey, func(triggers []world.Trigger, idx int) error {
		var target int
		switch dir {
		case MoveUp:
			if idx == 0 {
				return invalid("Trigger is already first.")
			}
			target = idx - 1
		case MoveDown:
			if idx+1 >= len(triggers) {
				return invalid("Trigger is already last.")
			}
			target = idx + 1
		default:
			return invalid("Move direction must be 'up' or 'down'.")
		}
		triggers[idx], triggers[target] = triggers[target], triggers[idx]
		return nil
	})
}

func (s *Triggers) mutate(
	ctx context.Context,
	worldKey ident.WorldKey,
	triggerKey ident.TriggerKey,
	fn func(triggers []world.Trigger, idx int) error,
) error {
	w, err := s.store.World(ctx, worldKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return worldNotFound(worldKey)
	}
	if err != nil {
		return err
	}
	idx := -1
	for i := range w.Triggers {
		if w.Triggers[i].Key == triggerKey {
			idx = i
			break
		}
	}
	if idx < 0 {
		return triggerNotFound(triggerKey)
	}
	triggers := slices.Clone(w.Triggers)
	if err := fn(triggers, idx); err != nil {
		return err
	}
	return s.Save(ctx, worldKey, triggers)
}
