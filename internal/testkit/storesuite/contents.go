package storesuite

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func contentsGroup() group {
	return group{
		Name: "contents",
		Scenarios: []scenario{
			{Name: "an_edit_sees_the_world_with_its_cards", Run: testEditSeesCards},
			{Name: "only_changed_records_are_stored", Run: testOnlyChangedRecordsAreStored},
			{Name: "a_refused_card_stores_nothing_of_the_edit", Run: testRefusedEditStoresNothing},
			{Name: "an_edit_is_refused_only_for_a_missing_image_that_it_adds", Run: testAddedImagesAreChecked},
			{Name: "edits_at_the_same_time_are_all_kept", Run: testEditsAtTheSameTime},
			{Name: "a_panic_in_an_edit_leaves_the_store_working", Run: testPanicInEdit},
			{Name: "the_story_commit_follows_what_the_story_log_shows", Run: testCardStoryCommits},
			{Name: "free_persona_writes_refuse_world_personas", Run: testFreePersonaWrites},
		},
	}
}

func readContents(ctx context.Context, t *testing.T, store ports.Store) world.Contents {
	t.Helper()
	const key = ident.WorldKey("alpha")
	w, err := store.World(ctx, key)
	storetest.WantOK(t, "World", err)
	characters, err := store.Characters(ctx, key)
	storetest.WantOK(t, "Characters", err)
	personas, err := store.Personas(ctx)
	storetest.WantOK(t, "Personas", err)
	return world.NewContents(w, characters, personas).Clone()
}

func testEditSeesCards(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		storetest.WantOK(t, "UpdateWorld", env.Store.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
			characters, personas := slices.Sorted(maps.Keys(c.Characters)), slices.Sorted(maps.Keys(c.Personas))
			if !slices.Equal(characters, []ident.CharacterID{"aria", "bram"}) || !slices.Equal(personas, []ident.PersonaKey{"hero-alpha"}) {
				t.Errorf("the edit sees %v and %v", characters, personas)
			}
			if c.World.Key != "alpha" || c.World.Characters != nil || c.Characters["aria"].Name != "Aria" {
				t.Errorf("the edit sees %+v", c)
			}
			c.Characters["cora"] = world.CardSheet{Name: "Cora", Colour: "#ff9ecb"}
			c.Personas["second"] = world.CardSheet{Name: "Second", Colour: "#7fd9ff"}
			delete(c.Characters, "bram")
			return nil
		}))
		got := readContents(ctx, t, env.Store)
		if !slices.Equal(slices.Sorted(maps.Keys(got.Characters)), []ident.CharacterID{"aria", "cora"}) ||
			got.Characters["cora"].Colour != "#ff9ecb" ||
			got.Personas["second"].Name != "Second" ||
			got.Personas["second"].Colour != "#7fd9ff" {
			t.Fatalf("stored cards = %+v", got)
		}
		p, err := env.Store.Persona(ctx, "second")
		storetest.WantOK(t, "Persona", err)
		if p.WorldKey != "alpha" {
			t.Fatalf("a new World Persona belongs to %q", p.WorldKey)
		}
		storetest.WantErr(t, "a deleted shipped card keeps its key",
			storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "bram"}), errtext.ErrKeyReserved)
	})
}

func testOnlyChangedRecordsAreStored(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		storetest.WantOK(t, "an edit without a change", env.Store.UpdateWorld(ctx, "alpha", noEdit))
		storetest.AssertCommits(t, "an edit without a change", env.Commits, 0)
		storetest.WantOK(t, "one Character", env.Store.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
			sheet := c.Characters["aria"]
			sheet.Description = "Edited"
			c.Characters["aria"] = sheet
			return nil
		}))
		if !b.SQLite {
			return
		}
		// What the store did not copy still follows the shipped files.
		shipped := storetest.DefaultShipped()
		shipped.Worlds[0].Name = "Shipped again"
		shipped.Characters[0].Description = "Shipped again"
		shipped.Characters[1].Description = "Shipped again"
		shipped.Personas[0].Description = "Shipped again"
		env.Opts.Shipped = shipped
		env.Reopen(ctx, t)
		got := readContents(ctx, t, env.Store)
		if got.World.Name != "Shipped again" || got.Characters["aria"].Description != "Edited" ||
			got.Characters["bram"].Description != "Shipped again" || got.Personas["hero-alpha"].Description != "Shipped again" {
			t.Fatalf("contents = %+v", got)
		}
	})
}

func testRefusedEditStoresNothing(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		_, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g", DisplayName: "G", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		storetest.WantOK(t, "delete bram", storetest.DeleteCharacter(ctx, env.Store, "alpha", "bram"))
		storetest.WantOK(t, "a Persona of beta", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "of-beta", WorldKey: "beta"}))
		before := readContents(ctx, t, env.Store)
		env.Commits.Reset()

		cases := []struct {
			name string
			last func(*world.Contents)
			want error
		}{
			{"a reserved key", func(c *world.Contents) { c.Characters["bram"] = world.CardSheet{Name: "Bram"} }, errtext.ErrKeyReserved},
			{"the key of a free Persona", func(c *world.Contents) { c.Personas["traveler-free"] = world.CardSheet{} }, errtext.ErrDuplicateName},
			{"the key of a Persona elsewhere", func(c *world.Contents) { c.Personas["of-beta"] = world.CardSheet{} }, errtext.ErrDuplicateName},
			{"a Persona that a Game uses", func(c *world.Contents) { delete(c.Personas, "hero-alpha") }, errtext.ErrInUse},
			{"a missing image", func(c *world.Contents) {
				c.Characters["zed"] = world.CardSheet{HeadshotImage: world.UploadedImagePrefix + storetest.HashBytes([]byte("none"))}
			}, ports.ErrUnknownImage},
		}
		for _, tc := range cases {
			err := env.Store.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
				c.World.Name = "Renamed"
				c.Characters["cora"] = world.CardSheet{Name: "Cora"}
				delete(c.Characters, "aria")
				tc.last(c)
				return nil
			})
			storetest.WantErr(t, tc.name, err, tc.want)
			storetest.AssertCommits(t, tc.name, env.Commits, 0)
			if got := readContents(ctx, t, env.Store); !reflect.DeepEqual(got, before) {
				t.Fatalf("%s: the refused edit left %+v", tc.name, got)
			}
		}
		if b.SQLite {
			env.Reopen(ctx, t)
			if got := readContents(ctx, t, env.Store); !reflect.DeepEqual(got, before) {
				t.Fatalf("after reopen: %+v", got)
			}
		}
	})
}

func testAddedImagesAreChecked(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	gone := world.UploadedImagePrefix + storetest.HashBytes([]byte("gone"))
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Description = "![x](" + gone + ")"
	shipped.Characters[0].ProfileImage = gone
	for _, b := range storetest.BothBackends() {
		t.Run(b.Name, func(t *testing.T) {
			env := storetest.OpenEnv(ctx, t, design, b, shipped)
			storetest.WantOK(t, "edit a World and a card that name a missing image",
				env.Store.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
					c.World.Name = "Renamed"
					sheet := c.Characters["aria"]
					sheet.Description = "Edited"
					c.Characters["aria"] = sheet
					// A reference that the World has already is no new one in another place.
					c.Characters["bram"] = world.CardSheet{Name: "Bram", HeadshotImage: gone}
					return nil
				}))

			other := world.UploadedImagePrefix + storetest.HashBytes([]byte("other"))
			for name, add := range map[string]func(*world.Contents){
				"in the World text": func(c *world.Contents) { c.World.Description += " ![y](" + other + ")" },
				"on a Character":    func(c *world.Contents) { c.Characters["cora"] = world.CardSheet{ProfileImage: other} },
				"on a Persona":      func(c *world.Contents) { c.Personas["second"] = world.CardSheet{HeadshotImage: other} },
			} {
				storetest.WantErr(t, name, env.Store.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
					add(c)
					return nil
				}), ports.ErrUnknownImage)
			}

			// A revert brings a state back as it was, also with an image that is not there.
			storetest.WantOK(t, "a revert that names a missing image", env.Store.RevertWorld(ctx, "alpha",
				func(c *world.Contents, _ *world.History, _ time.Time) error {
					c.Characters["cora"] = world.CardSheet{Name: "Cora", ProfileImage: other}
					return nil
				}))
			storetest.WantOK(t, "delete cora", storetest.DeleteCharacter(ctx, env.Store, "alpha", "cora"))

			img := storetest.MakeImage(world.ImagePNG, []byte("portrait"))
			path := world.UploadedImagePrefix + img.Hash
			storetest.WantOK(t, "add", storetest.SaveCharacter(ctx, env.Store, world.Character{
				WorldKey: "alpha", ID: "cora", CardSheet: world.CardSheet{ProfileImage: path},
			}, img))
			storetest.WantOK(t, "drop", storetest.DeleteCharacter(ctx, env.Store, "alpha", "cora"))
			// The store holds its own copy of the bytes that the caller gave.
			img.Data[0] ^= 0xff
			held, err := env.Store.Image(ctx, img.Hash)
			storetest.WantOK(t, "the history names the image", err)
			if storetest.HashBytes(held.Data) != img.Hash {
				t.Error("a change of the caller's bytes changed the stored image")
			}
			storetest.WantOK(t, "delete the World", env.Store.DeleteWorld(ctx, "alpha"))
			_, err = env.Store.Image(ctx, img.Hash)
			storetest.WantErr(t, "an image that nothing names is gone", err, errtext.ErrNotFound)
		})
	}
}

func testEditsAtTheSameTime(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		const editors = 8
		var wg sync.WaitGroup
		errs := make([]error, editors+1)
		for i := range editors {
			wg.Go(func() {
				errs[i] = storetest.SaveCharacter(ctx, env.Store, world.Character{
					WorldKey: "alpha", ID: ident.CharacterID(fmt.Sprintf("c%d", i)),
				})
			})
		}
		wg.Go(func() { errs[editors] = env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(renameWorld)) })
		wg.Wait()
		storetest.WantOK(t, "edits", errors.Join(errs...))
		got := readContents(ctx, t, env.Store)
		if got.World.Name != "Renamed" || len(got.Characters) != editors+2 {
			t.Fatalf("an edit is lost: %+v", got)
		}
	})
}

func testPanicInEdit(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		before := readContents(ctx, t, env.Store)
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_ = env.Store.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
				c.World.Name = "Ghost"
				c.Characters["ghost"] = world.CardSheet{Name: "Ghost"}
				panic("boom")
			})
		}()
		if recovered != "boom" {
			t.Fatalf("recovered %v", recovered)
		}
		storetest.AssertCommits(t, "a panic", env.Commits, 0)
		if got := readContents(ctx, t, env.Store); !reflect.DeepEqual(got, before) {
			t.Fatalf("the World after the panic: %+v", got)
		}
		storetest.WantOK(t, "a write after the panic", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(renameWorld)))
	})
}

func testCardStoryCommits(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		character := func(description string) func() error {
			return func() error {
				return storetest.SaveCharacter(ctx, env.Store, world.Character{
					WorldKey: "alpha", ID: "cora", CardSheet: world.CardSheet{Name: "Cora", Description: description},
				})
			}
		}
		persona := func(description string) func() error {
			return func() error {
				return storetest.SavePersona(ctx, env.Store, world.Persona{
					WorldKey: "alpha", Key: "second", CardSheet: world.CardSheet{Name: "Second", Description: description},
				})
			}
		}
		for _, w := range []struct {
			name  string
			write func() error
			story int
		}{
			{"a new Character", character(""), 0},
			{"an edited Character", character("Tall"), 0},
			{"a deleted Character", func() error { return storetest.DeleteCharacter(ctx, env.Store, "alpha", "cora") }, 0},
			{"a new Persona", persona(""), 1},
			{"an edited Persona", persona("Tall"), 1},
			{"a deleted Persona", func() error { return storetest.DeletePersona(ctx, env.Store, "second") }, 0},
			{"the World", func() error { return env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(renameWorld)) }, 1},
		} {
			env.Commits.Reset()
			env.StoryCommits.Reset()
			storetest.WantOK(t, w.name, w.write())
			storetest.AssertCommits(t, w.name, env.Commits, 1)
			storetest.AssertCommits(t, w.name+" for the story log", env.StoryCommits, w.story)
		}
	})
}

func testFreePersonaWrites(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		storetest.WantErr(t, "save a World Persona alone",
			env.Store.SavePersona(ctx, world.Persona{Key: "new", WorldKey: "alpha"}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "a free Persona with the key of a World Persona",
			env.Store.SavePersona(ctx, world.Persona{Key: "hero-alpha"}), errtext.ErrDuplicateName)
		storetest.WantErr(t, "delete a World Persona alone", env.Store.DeletePersona(ctx, "hero-alpha"), errtext.ErrInvalidInput)
	})
}
