package storetest

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// OnWorld makes an edit of a World, without its cards, an edit that ports.Store.UpdateWorld takes.
func OnWorld(edit func(*world.World) error) func(*world.Contents) error {
	return func(c *world.Contents) error { return edit(&c.World) }
}

var seeds atomic.Int64

// PutImage seeds an image that no record names: it imports a World with the image, and deletes the
// World again.
func PutImage(ctx context.Context, store ports.Store, img world.Image) error {
	key := ident.WorldKey(fmt.Sprintf("image-seed-%d", seeds.Add(1)))
	imp := ports.WorldImport{
		World:  world.World{WorldMeta: world.WorldMeta{Key: key, Name: string(key)}},
		Images: []world.Image{img},
	}
	if err := store.ImportWorld(ctx, imp); err != nil {
		return err
	}
	return store.DeleteWorld(ctx, key)
}

// SaveCharacter seeds or changes one Character with an edit of its World, which can bring the images
// that the card names.
func SaveCharacter(ctx context.Context, store ports.Store, ch world.Character, images ...world.Image) error {
	return store.UpdateWorld(ctx, ch.WorldKey, func(c *world.Contents) error {
		c.NewImages = images
		c.Characters[ch.ID] = ch.Clone().CardSheet
		return nil
	})
}

func DeleteCharacter(ctx context.Context, store ports.Store, worldKey ident.WorldKey, id ident.CharacterID) error {
	return store.UpdateWorld(ctx, worldKey, func(c *world.Contents) error {
		if _, ok := c.Characters[id]; !ok {
			return fmt.Errorf("%w: character %q in world %q", errtext.ErrNotFound, id, worldKey)
		}
		delete(c.Characters, id)
		return nil
	})
}

// SavePersona seeds or changes one Persona: a free one alone, a World Persona with her World.
func SavePersona(ctx context.Context, store ports.Store, p world.Persona, images ...world.Image) error {
	if p.IsFree() {
		return store.SavePersona(ctx, p, images...)
	}
	return store.UpdateWorld(ctx, p.WorldKey, func(c *world.Contents) error {
		c.NewImages = images
		c.Personas[p.Key] = p.Clone().CardSheet
		return nil
	})
}

func DeletePersona(ctx context.Context, store ports.Store, key ident.PersonaKey) error {
	p, err := store.Persona(ctx, key)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return err
	}
	if err != nil || p.IsFree() {
		return store.DeletePersona(ctx, key)
	}
	return store.UpdateWorld(ctx, p.WorldKey, func(c *world.Contents) error {
		delete(c.Personas, key)
		return nil
	})
}
