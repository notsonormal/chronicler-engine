package storesuite

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// randomCardEdits runs random card edits on both stores. Each store must take or refuse the same
// edits, hold the cards that a plain model holds, and hold the same images.
func randomCardEdits(t *testing.T, design storetest.Design) {
	rapid.Check(t, func(rt *rapid.T) {
		ctx := context.Background()
		dir, err := os.MkdirTemp("", "storesuite-cards-*")
		if err != nil {
			rt.Fatalf("mkdtemp: %v", err)
		}
		defer func() { _ = os.RemoveAll(dir) }()
		shipped := storetest.DefaultShipped()
		sq, err := design.OpenSQLite(ctx, filepath.Join(dir, "cards.db"), ports.Options{Shipped: shipped})
		if err != nil {
			rt.Fatalf("OpenSQLite: %v", err)
		}
		defer func() { _ = sq.Close() }()
		mem, err := design.OpenMemory(ports.Options{Shipped: shipped})
		if err != nil {
			rt.Fatalf("OpenMemory: %v", err)
		}
		defer func() { _ = mem.Close() }()

		images := []world.Image{
			storetest.MakeImage(world.ImagePNG, []byte("card-img-1")),
			storetest.MakeImage(world.ImagePNG, []byte("card-img-2")),
		}
		model := map[ident.WorldKey]world.Contents{}
		reserved := map[string]bool{}
		for _, key := range []ident.WorldKey{"alpha", "beta"} {
			model[key] = world.NewContents(world.World{WorldMeta: world.WorldMeta{Key: key}}, shippedCharactersOf(shipped, key), shipped.Personas)
		}

		for step := range rapid.IntRange(1, 15).Draw(rt, "steps") {
			label := func(what string) string { return fmt.Sprintf("%s-%d", what, step) }
			key := rapid.SampledFrom([]ident.WorldKey{"alpha", "beta"}).Draw(rt, label("world"))
			persona := rapid.Bool().Draw(rt, label("persona"))
			remove := rapid.Bool().Draw(rt, label("remove"))
			id := rapid.SampledFrom([]string{"aria", "bram", "hero-alpha", "u1", "u2"}).Draw(rt, label("card"))
			sheet := world.CardSheet{
				Name:   rapid.SampledFrom([]string{"A", "B"}).Draw(rt, label("name")),
				Colour: rapid.SampledFrom([]string{"", "#ff9ecb", "#7fd9ff", "#112233"}).Draw(rt, label("colour")),
			}
			img := rapid.IntRange(-1, len(images)-1).Draw(rt, label("image"))
			if img >= 0 {
				sheet.HeadshotImage = world.UploadedImagePrefix + images[img].Hash
			}

			var errs []error
			for _, store := range []ports.Store{sq, mem} {
				errs = append(errs, store.UpdateWorld(ctx, key, func(c *world.Contents) error {
					if img >= 0 {
						c.NewImages = []world.Image{images[img]}
					}
					switch {
					case persona && remove:
						delete(c.Personas, ident.PersonaKey(id))
					case persona:
						c.Personas[ident.PersonaKey(id)] = sheet
					case remove:
						delete(c.Characters, ident.CharacterID(id))
					default:
						c.Characters[ident.CharacterID(id)] = sheet
					}
					return nil
				}))
			}
			assertSameOutcome(rt, label("edit"), errs[0], errs[1])

			want := model[key].Clone()
			scope := "character/" + string(key) + "/" + id
			if persona {
				scope = "persona/" + id
			}
			taken := false
			for other, c := range model {
				_, has := c.Personas[ident.PersonaKey(id)]
				taken = taken || (persona && !remove && other != key && has)
			}
			_, hadCharacter := want.Characters[ident.CharacterID(id)]
			_, hadPersona := want.Personas[ident.PersonaKey(id)]
			had := persona && hadPersona || !persona && hadCharacter
			refused := !remove && (reserved[scope] || taken)
			if (errs[0] != nil) != refused {
				rt.Fatalf("%s: err = %v, want a refusal: %v", label("edit"), errs[0], refused)
			}
			if refused {
				continue
			}
			switch {
			case persona && remove:
				delete(want.Personas, ident.PersonaKey(id))
			case persona:
				want.Personas[ident.PersonaKey(id)] = sheet
			case remove:
				delete(want.Characters, ident.CharacterID(id))
			default:
				want.Characters[ident.CharacterID(id)] = sheet
			}
			model[key] = want
			if remove && had && isShippedCard(shipped, key, id, persona) {
				reserved[scope] = true
			}
		}

		for _, store := range []ports.Store{sq, mem} {
			for key, want := range model {
				got := storedCards(ctx, rt, store, key)
				if !maps.EqualFunc(got.Characters, want.Characters, sameSheet) || !maps.EqualFunc(got.Personas, want.Personas, sameSheet) {
					rt.Fatalf("world %s holds %+v, want %+v", key, got, want)
				}
				for _, ref := range got.UploadedImageRefs() {
					if _, err := store.Image(ctx, ref[len(world.UploadedImagePrefix):]); err != nil {
						rt.Fatalf("a stored card names a missing image: %v", err)
					}
				}
			}
		}
		sqImages, errS := sq.ListImageHashes(ctx)
		memImages, errM := mem.ListImageHashes(ctx)
		if errS != nil || errM != nil || !slices.Equal(slices.Sorted(slices.Values(sqImages)), slices.Sorted(slices.Values(memImages))) {
			rt.Fatalf("images sqlite=%v (%v) memory=%v (%v)", sqImages, errS, memImages, errM)
		}
	})
}

func shippedCharactersOf(shipped ports.Shipped, key ident.WorldKey) []world.Character {
	var out []world.Character
	for _, ch := range shipped.Characters {
		if ch.WorldKey == key {
			out = append(out, ch)
		}
	}
	return out
}

func isShippedCard(shipped ports.Shipped, key ident.WorldKey, id string, persona bool) bool {
	if persona {
		for _, p := range shipped.Personas {
			if p.WorldKey == key && string(p.Key) == id {
				return true
			}
		}
		return false
	}
	for _, ch := range shippedCharactersOf(shipped, key) {
		if string(ch.ID) == id {
			return true
		}
	}
	return false
}

func storedCards(ctx context.Context, rt *rapid.T, store ports.Store, key ident.WorldKey) world.Contents {
	characters, errC := store.Characters(ctx, key)
	personas, errP := store.Personas(ctx)
	if errC != nil || errP != nil {
		rt.Fatalf("read cards: %v, %v", errC, errP)
	}
	return world.NewContents(world.World{WorldMeta: world.WorldMeta{Key: key}}, characters, personas)
}

func sameSheet(a, b world.CardSheet) bool { return reflect.DeepEqual(a.Clone(), b.Clone()) }

// assertSameOutcome fails unless both stores took the edit, or both refused it for the same reason.
func assertSameOutcome(rt *rapid.T, label string, errS, errM error) {
	if (errS == nil) != (errM == nil) {
		rt.Fatalf("%s: sqlite err = %v, memory err = %v", label, errS, errM)
	}
	for _, s := range sentinels {
		if errors.Is(errS, s) != errors.Is(errM, s) {
			rt.Fatalf("%s: sentinel %v mismatch sqlite=%v memory=%v", label, s, errS, errM)
		}
	}
}
