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

func (s *Objectives) Add(ctx context.Context, worldKey ident.WorldKey, name, doneWhen string, spot world.ObjectiveSpot) (ident.ObjectiveKey, world.AlsoChanged, error) {
	tag := newKeyTag()
	var key ident.ObjectiveKey
	changes, err := s.worlds.changeWorld(ctx, worldKey, func(w *world.World) (changes world.AlsoChanged, err error) {
		key, changes, err = w.AddObjective(name, tag, spot)
		if err != nil || doneWhen == "" {
			return changes, err
		}
		_, err = w.EditObjective(key, world.ObjectiveEdit{DoneWhen: &doneWhen})
		return changes, err
	})
	return key, changes, err
}

func (s *Objectives) Update(ctx context.Context, worldKey ident.WorldKey, key ident.ObjectiveKey, edit world.ObjectiveEdit) (world.AlsoChanged, error) {
	return s.worlds.changeWorld(ctx, worldKey, func(w *world.World) (world.AlsoChanged, error) { return w.EditObjective(key, edit) })
}

func (s *Objectives) Delete(ctx context.Context, worldKey ident.WorldKey, key ident.ObjectiveKey) (world.AlsoChanged, error) {
	return s.worlds.changeWorld(ctx, worldKey, func(w *world.World) (world.AlsoChanged, error) { return w.DeleteObjective(key) })
}

// refused marks a rule of the World that said no as invalid input.
func refused(err error) error {
	var card *world.CardPrepareError
	switch {
	case errors.As(err, &card):
		return mapPrepareError(err)
	case err != nil && !errors.Is(err, errtext.ErrNotFound):
		return invalid(err.Error())
	}
	return err
}

const keyTagLen = 6

// newKeyTag makes the random end of the key of a new part of a World.
func newKeyTag() string {
	return strings.ToLower(rand.Text()[:keyTagLen])
}
