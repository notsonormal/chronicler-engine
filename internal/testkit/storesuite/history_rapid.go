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
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// shippedDataDir is the data folder from the folder of a store's tests.
const shippedDataDir = "../../../../data"

// randomEditsUndone makes random card edits in each shipped World, takes them all back and makes
// them again, with the store opened again in between.
func randomEditsUndone(t *testing.T, design storetest.Design) {
	shipped := shippeddata.LoadShipped(t, shippedDataDir)
	for _, w := range shipped.Worlds {
		t.Run(string(w.Key), func(t *testing.T) {
			rapid.Check(t, func(rt *rapid.T) { undoRandomEdits(rt, design, shipped, w.Key) })
		})
	}
}

// editedStore is one store under the random edits.
type editedStore struct {
	name   string
	clock  *storetest.Clock
	store  ports.Store
	opts   ports.Options
	reopen func(editedStore) (ports.Store, error)
}

func (s *editedStore) open(rt *rapid.T) {
	store, err := s.reopen(*s)
	if err != nil {
		rt.Fatalf("%s: reopen: %v", s.name, err)
	}
	s.store = store
}

func (s *editedStore) contents(rt *rapid.T, key ident.WorldKey) world.Contents {
	contents, _, err := s.store.WorldHistory(context.Background(), key)
	if err != nil {
		rt.Fatalf("%s: read: %v", s.name, err)
	}
	return contents.Clone()
}

// want fails unless the World and its cards equal state, and each image that they name is there.
func (s *editedStore) want(rt *rapid.T, what string, key ident.WorldKey, state world.Contents) {
	got := s.contents(rt, key)
	if !reflect.DeepEqual(got, state) {
		rt.Fatalf("%s, %s:\n got %+v\nwant %+v", s.name, what, got, state)
	}
	for _, ref := range got.UploadedImageRefs() {
		if _, err := s.store.Image(context.Background(), strings.TrimPrefix(ref, world.UploadedImagePrefix)); err != nil {
			rt.Fatalf("%s, %s: image %s: %v", s.name, what, ref, err)
		}
	}
}

func undoRandomEdits(rt *rapid.T, design storetest.Design, shipped ports.Shipped, key ident.WorldKey) {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "storesuite-history-*")
	if err != nil {
		rt.Fatalf("mkdtemp: %v", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	stores := []*editedStore{
		{name: "sqlite", reopen: func(s editedStore) (ports.Store, error) {
			if s.store != nil {
				if err := s.store.Close(); err != nil {
					return nil, err
				}
			}
			return design.OpenSQLite(ctx, filepath.Join(dir, "history.db"), s.opts)
		}},
		{name: "memory", reopen: func(s editedStore) (ports.Store, error) {
			if s.store != nil {
				return design.ReopenMemory(s.store, s.opts)
			}
			return design.OpenMemory(s.opts)
		}},
	}
	for _, s := range stores {
		s.clock = storetest.NewClock(storetest.BaseTime())
		s.opts = ports.Options{Shipped: shipped, Clock: s.clock.Now}
		s.open(rt)
		defer func() { _ = s.store.Close() }()
	}
	start := stores[0].contents(rt, key)

	steps := rapid.SliceOfN(rapid.Custom(drawEdit), 1, world.UndoStepsKept).Draw(rt, "edits")
	var errs [2][]error
	for i, s := range stores {
		for _, step := range steps {
			s.clock.Advance(step.after)
			errs[i] = append(errs[i], step.run(ctx, s, key))
		}
	}
	for n := range steps {
		assertSameOutcome(rt, fmt.Sprintf("edit %d (%+v)", n, steps[n]), errs[0][n], errs[1][n])
	}
	end := stores[0].contents(rt, key)
	stores[1].want(rt, "after the edits", key, end)

	for _, s := range stores {
		worlds := func() *catalogue.Worlds { return catalogue.NewWorlds(s.store) }
		takeAll := func(move func(context.Context, ident.WorldKey) (world.World, world.World, error)) {
			for {
				if _, _, err := move(ctx, key); errors.Is(err, errtext.ErrInvalidInput) {
					return
				} else if err != nil {
					rt.Fatalf("%s: %v", s.name, err)
				}
			}
		}
		s.open(rt)
		takeAll(worlds().Undo)
		s.want(rt, "after every Undo", key, start)
		s.open(rt)
		s.want(rt, "after every Undo and a new start", key, start)
		takeAll(worlds().Redo)
		s.want(rt, "after every Redo", key, end)
		s.open(rt)
		s.want(rt, "after every Redo and a new start", key, end)
	}
}

// randomEdit is one edit that a page can ask for. A store may refuse it: the key of a deleted
// shipped card is reserved, and a Persona key is taken for every World.
type randomEdit struct {
	kind   string
	card   int
	text   string
	colour string
	image  int
	after  time.Duration
}

func drawEdit(rt *rapid.T) randomEdit {
	return randomEdit{
		kind: rapid.SampledFrom([]string{
			"new character", "change character", "delete character",
			"new persona", "change persona", "delete persona", "describe",
		}).Draw(rt, "kind"),
		card:   rapid.IntRange(0, 7).Draw(rt, "card"),
		text:   rapid.SampledFrom([]string{"one", "two"}).Draw(rt, "text"),
		colour: rapid.SampledFrom([]string{"", "#ff9ecb", "#7fd9ff"}).Draw(rt, "colour"),
		image:  rapid.IntRange(0, 2).Draw(rt, "image"),
		after:  rapid.SampledFrom([]time.Duration{time.Minute, 2 * time.Hour}).Draw(rt, "after"),
	}
}

func (e randomEdit) run(ctx context.Context, s *editedStore, key ident.WorldKey) error {
	contents, _, err := s.store.WorldHistory(ctx, key)
	if err != nil {
		return err
	}
	worlds := catalogue.NewWorlds(s.store)
	characters, personas := catalogue.NewCharacters(worlds), catalogue.NewPersonas(worlds)
	sheet := world.CardSheet{Name: "Card " + e.text, Description: e.text, Colour: e.colour}
	if e.image > 0 {
		img := storetest.MakeImage(world.ImagePNG, []byte(fmt.Sprintf("image-%d", e.image)))
		if err := storetest.PutImage(ctx, s.store, img); err != nil {
			return err
		}
		sheet.HeadshotImage = world.UploadedImagePrefix + img.Hash
	}
	// A change or a delete takes one of the cards that are there, a new card one of two new keys.
	pick := func(keys []string) string {
		if len(keys) == 0 {
			return "none"
		}
		return keys[e.card%len(keys)]
	}
	var characterIDs, personaKeys []string
	for _, id := range slices.Sorted(maps.Keys(contents.Characters)) {
		characterIDs = append(characterIDs, string(id))
	}
	for _, k := range slices.Sorted(maps.Keys(contents.Personas)) {
		personaKeys = append(personaKeys, string(k))
	}
	newKey := fmt.Sprintf("made%d", e.card%2)
	switch e.kind {
	case "new character":
		_, err = characters.Create(ctx, key, world.Character{ID: ident.CharacterID(newKey), CardSheet: sheet}, catalogue.PortraitUploads{})
	case "change character":
		id := ident.CharacterID(pick(characterIDs))
		card := world.Character{ID: id, WorldKey: key, CardSheet: contents.Characters[id].Clone()}
		card.Description, card.HeadshotImage, card.Colour = sheet.Description, sheet.HeadshotImage, sheet.Colour
		_, err = characters.Update(ctx, key, id, card, catalogue.PortraitUploads{})
	case "delete character":
		_, err = characters.Delete(ctx, key, ident.CharacterID(pick(characterIDs)))
	case "new persona":
		_, err = personas.Create(ctx, key, world.Persona{Key: ident.PersonaKey(newKey), CardSheet: sheet}, catalogue.PortraitUploads{})
	case "change persona":
		k := ident.PersonaKey(pick(personaKeys))
		card := world.Persona{Key: k, WorldKey: key, CardSheet: contents.Personas[k].Clone()}
		card.Description, card.HeadshotImage, card.Colour = sheet.Description, sheet.HeadshotImage, sheet.Colour
		_, err = personas.Update(ctx, key, k, card, catalogue.PortraitUploads{})
	case "delete persona":
		err = personas.Delete(ctx, key, ident.PersonaKey(pick(personaKeys)))
	default:
		meta := contents.World.WorldMeta.Clone()
		meta.Description = e.text
		err = worlds.Update(ctx, key, meta)
	}
	return err
}
