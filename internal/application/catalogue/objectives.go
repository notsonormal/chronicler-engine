package catalogue

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Objectives edits the story of a World.
type Objectives struct {
	worlds *Worlds
}

func NewObjectives(worlds *Worlds) *Objectives {
	return &Objectives{worlds: worlds}
}

func (s *Objectives) Add(ctx context.Context, worldKey ident.WorldKey, name string, spot world.ObjectiveSpot) (ident.ObjectiveKey, world.StoryChanges, error) {
	tag := newKeyTag()
	var key ident.ObjectiveKey
	changes, err := s.edit(ctx, worldKey, func(w *world.World) (changes world.StoryChanges, err error) {
		key, changes, err = w.AddObjective(name, tag, spot)
		return changes, err
	})
	return key, changes, err
}

func (s *Objectives) Update(ctx context.Context, worldKey ident.WorldKey, key ident.ObjectiveKey, edit world.ObjectiveEdit) (world.StoryChanges, error) {
	return s.edit(ctx, worldKey, func(w *world.World) (world.StoryChanges, error) { return w.EditObjective(key, edit) })
}

func (s *Objectives) Delete(ctx context.Context, worldKey ident.WorldKey, key ident.ObjectiveKey) (world.StoryChanges, error) {
	return s.edit(ctx, worldKey, func(w *world.World) (world.StoryChanges, error) { return w.DeleteObjective(key) })
}

func (s *Objectives) edit(ctx context.Context, worldKey ident.WorldKey, change func(*world.World) (world.StoryChanges, error)) (world.StoryChanges, error) {
	var changes world.StoryChanges
	err := s.worlds.edit(ctx, worldKey, func(w *world.World) error {
		var err error
		changes, err = change(w)
		return refused(err)
	})
	if err != nil {
		return world.StoryChanges{}, err
	}
	return changes, nil
}

// refused marks a rule of the World that said no as invalid input.
func refused(err error) error {
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return invalid(err.Error())
	}
	return err
}

const keyTagLen = 6

// newKeyTag makes the random end of the key of a new part of a World.
func newKeyTag() string {
	return strings.ToLower(rand.Text()[:keyTagLen])
}
