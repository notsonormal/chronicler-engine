package worldeditor

import (
	"context"
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Store reads the cards that the screens show.
type Store interface {
	Characters(ctx context.Context, key ident.WorldKey) ([]world.Character, error)
	Personas(ctx context.Context) ([]world.Persona, error)
	Presets(ctx context.Context) ([]preset.Preset, error)
}

type Reader struct {
	store  Store
	worlds *catalogue.Worlds
}

func NewReader(store Store, worlds *catalogue.Worlds) *Reader {
	return &Reader{store: store, worlds: worlds}
}

// contents reads the World with its cards. found is false when there is no such World.
func (r *Reader) contents(ctx context.Context, key ident.WorldKey) (c world.Contents, found bool, err error) {
	w, err := r.worlds.Get(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.Contents{}, false, nil
	}
	if err != nil {
		return world.Contents{}, false, err
	}
	characters, err := r.store.Characters(ctx, key)
	if err != nil {
		return world.Contents{}, false, err
	}
	personas, err := r.store.Personas(ctx)
	if err != nil {
		return world.Contents{}, false, err
	}
	return world.NewContents(w, characters, personas), true, nil
}
