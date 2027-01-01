package catalogue

import (
	"context"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type Triggers struct {
	worlds *Worlds
}

func NewTriggers(worlds *Worlds) *Triggers {
	return &Triggers{worlds: worlds}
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
func (s *Triggers) Switch(
	ctx context.Context, worldKey ident.WorldKey, triggerKey ident.TriggerKey, to world.TriggerKind,
) (world.AlsoChanged, error) {
	return s.worlds.changeWorld(ctx, worldKey, func(w *world.World) (world.AlsoChanged, error) {
		var changes world.AlsoChanged
		for _, tr := range w.Triggers {
			if tr.Key == triggerKey && tr.Kind() != to {
				changes.Switched = new(tr)
			}
		}
		return changes, refused(w.SwitchTrigger(triggerKey, to))
	})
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
