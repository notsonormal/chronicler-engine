package storesuite

import (
	"database/sql"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func historyGroup() group {
	return group{
		Name: "history",
		Scenarios: []scenario{
			{Name: "the_edits_of_a_sitting_are_one_version", Run: testSittings},
			{Name: "a_restore_of_version_1_gives_the_shipped_world_with_its_cards_and_images", Run: testRestoreShipped},
			{Name: "undo_takes_back_the_last_twenty_edits_and_redo_makes_them_again", Run: testUndoAndRedo},
			{Name: "undo_redo_and_restore_bring_a_deleted_shipped_card_back", Run: testDeletedShippedCardComesBack},
			{Name: "a_refused_undo_redo_or_restore_changes_nothing_and_works_later", Run: testRefusedRevert},
			{Name: "an_image_stays_while_a_version_or_a_step_names_it", Run: testHistoryHoldsImages},
			{Name: "an_edit_whose_history_cannot_be_written_is_not_stored", Run: testHistoryWriteFails},
			{Name: "edits_at_the_same_time_are_all_in_the_history", Run: testHistoryOfEditsAtTheSameTime},
			{Name: "a_deleted_world_has_no_history", Run: testDeletedWorldHasNoHistory},
		},
	}
}

// editing is the core that a page calls, over the store of env.
type editing struct {
	t          *testing.T
	env        *storetest.Env
	worlds     *catalogue.Worlds
	characters *catalogue.Characters
	personas   *catalogue.Personas
}

func newEditing(t *testing.T, env *storetest.Env) *editing {
	worlds := catalogue.NewWorlds(env.Store, env.Clock)
	return &editing{t, env, worlds, catalogue.NewCharacters(worlds), catalogue.NewPersonas(worlds)}
}

func (e *editing) contents(key ident.WorldKey) world.Contents {
	e.t.Helper()
	contents, _, err := e.env.Store.WorldHistory(e.t.Context(), key)
	storetest.WantOK(e.t, "WorldHistory", err)
	return contents.Clone()
}

func (e *editing) history(key ident.WorldKey) world.History {
	e.t.Helper()
	_, history, err := e.env.Store.WorldHistory(e.t.Context(), key)
	storetest.WantOK(e.t, "WorldHistory", err)
	return history
}

func (e *editing) versions(key ident.WorldKey) []int {
	e.t.Helper()
	marks, err := e.worlds.Versions(e.t.Context(), key)
	storetest.WantOK(e.t, "Versions", err)
	var numbers []int
	for _, m := range marks {
		numbers = append(numbers, m.Number)
	}
	return numbers
}

func (e *editing) version(key ident.WorldKey, number int) world.Contents {
	e.t.Helper()
	contents, err := e.worlds.Version(e.t.Context(), key, number)
	storetest.WantOK(e.t, "Version", err)
	return contents.Clone()
}

func (e *editing) describe(key ident.WorldKey, text string) {
	e.t.Helper()
	storetest.WantOK(e.t, "describe", e.env.Store.UpdateWorld(e.t.Context(), key,
		func(c *world.Contents, h *world.History) error {
			before := c.Clone()
			c.World.Description = text
			h.Record(before, *c, e.env.Clock.Now())
			return nil
		}))
}

func (e *editing) undo(key ident.WorldKey) error {
	_, _, err := e.worlds.Undo(e.t.Context(), key)
	return err
}

func (e *editing) redo(key ident.WorldKey) error {
	_, _, err := e.worlds.Redo(e.t.Context(), key)
	return err
}

func (e *editing) want(what string, got, want world.Contents) {
	e.t.Helper()
	if !reflect.DeepEqual(got, want) {
		e.t.Fatalf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

func (e *editing) wantVersions(what string, key ident.WorldKey, want ...int) {
	e.t.Helper()
	if got := e.versions(key); !slices.Equal(got, want) {
		e.t.Fatalf("%s: versions %v, want %v", what, got, want)
	}
}

// reopen opens the store again, as a restart does.
func (e *editing) reopen(b storetest.Backend) {
	e.t.Helper()
	if !b.SQLite {
		store, err := e.env.Design.ReopenMemory(e.env.Store, e.env.Opts)
		storetest.WantOK(e.t, "reopen the memory store", err)
		e.env.Store = store
	} else {
		e.env.Reopen(e.t.Context(), e.t)
	}
	*e = *newEditing(e.t, e.env)
}

func testSittings(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		e := newEditing(t, env)
		const key = "alpha"
		start := e.contents(key)
		e.wantVersions("a World that was never edited", key)

		e.describe(key, "one")
		env.Clock.Advance(59 * time.Minute)
		e.describe(key, "two")
		first := e.contents(key)
		e.wantVersions("two edits of one sitting", key, 1, 2)
		e.want("version 1", e.version(key, 1), start)

		env.Clock.Advance(time.Hour)
		e.describe(key, "three")
		e.wantVersions("an edit after an hour", key, 1, 2, 3)
		e.reopen(b)
		e.want("version 2", e.version(key, 2), first)
		e.want("version 3", e.version(key, 3), e.contents(key))

		// A sitting runs on while its edits are less than an hour apart, however long it takes.
		for range 3 {
			env.Clock.Advance(45 * time.Minute)
			e.describe(key, "more "+env.Clock.Now().String())
		}
		e.wantVersions("one long sitting", key, 1, 2, 3)

		// Undo is an edit: within the sitting it changes the newest version, after an hour it starts one.
		storetest.WantOK(t, "Undo", e.undo(key))
		e.wantVersions("Undo in the sitting", key, 1, 2, 3)
		env.Clock.Advance(2 * time.Hour)
		before := e.contents(key)
		storetest.WantOK(t, "Undo after an hour", e.undo(key))
		e.wantVersions("Undo after an hour", key, 1, 2, 3, 4)
		e.want("the version before that Undo", e.version(key, 3), before)
		env.Clock.Advance(2 * time.Hour)
		storetest.WantOK(t, "Redo after an hour", e.redo(key))
		e.wantVersions("Redo after an hour", key, 1, 2, 3, 4, 5)
		e.want("version 2 after all that", e.version(key, 2), first)

		_, err := e.worlds.Version(t.Context(), key, 9)
		storetest.WantErr(t, "a version that is not there", err, errtext.ErrNotFound)
		storetest.WantErr(t, "a restore of it", e.worlds.Restore(t.Context(), key, 9), errtext.ErrNotFound)
	})
}

// uploaded puts an image into the store and gives the reference to it.
func (e *editing) uploaded(name string) string {
	e.t.Helper()
	img := storetest.MakeImage(world.ImagePNG, []byte(name))
	storetest.WantOK(e.t, "PutImage", e.env.Store.PutImage(e.t.Context(), img))
	return world.UploadedImagePrefix + img.Hash
}

func (e *editing) wantImage(what, ref string, want error) {
	e.t.Helper()
	_, err := e.env.Store.Image(e.t.Context(), strings.TrimPrefix(ref, world.UploadedImagePrefix))
	if want == nil {
		storetest.WantOK(e.t, what, err)
		return
	}
	storetest.WantErr(e.t, what, err, want)
}

func testRestoreShipped(t *testing.T, design storetest.Design) {
	portrait := storetest.MakeImage(world.ImagePNG, []byte("shipped-portrait"))
	shipped := storetest.DefaultShipped()
	shipped.Characters[0].ProfileImage = "data/images/aria.png"
	forEachBackendWith(t, design, shipped, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		ctx := t.Context()
		e := newEditing(t, env)
		const key = "alpha"
		start := e.contents(key)

		aria := start.Characters["aria"]
		aria.HeadshotImage = e.uploaded(string(portrait.Data))
		storetest.WantOK(t, "edit aria", env.Store.UpdateWorld(ctx, key, func(c *world.Contents, h *world.History) error {
			before := c.Clone()
			c.Characters["aria"] = aria
			h.Record(before, *c, env.Clock.Now())
			return nil
		}))
		env.Clock.Advance(2 * time.Hour)
		storetest.WantOK(t, "delete bram", e.characters.Delete(ctx, key, "bram"))
		storetest.WantOK(t, "delete a Persona", e.personas.Delete(ctx, key, "hero-alpha"))
		env.Clock.Advance(2 * time.Hour)
		e.describe(key, "Changed")
		edited := e.contents(key)

		e.reopen(b)
		storetest.WantOK(t, "Restore version 1", e.worlds.Restore(ctx, key, 1))
		e.want("the restored World", e.contents(key), start)
		e.wantImage("the image that a version names", aria.HeadshotImage, nil)
		// A restore is a new version: the World before it stays one.
		versions := e.versions(key)
		e.want("the version before the restore", e.version(key, versions[len(versions)-2]), edited)
		e.want("the newest version", e.version(key, versions[len(versions)-1]), start)

		storetest.WantOK(t, "Undo the restore", e.undo(key))
		e.want("after Undo of the restore", e.contents(key), edited)
		storetest.WantOK(t, "Redo the restore", e.redo(key))
		e.want("after Redo of the restore", e.contents(key), start)
		for i, n := range e.versions(key)[1:] {
			if n <= e.versions(key)[i] {
				t.Fatalf("version numbers %v", e.versions(key))
			}
		}
	})
}

func testUndoAndRedo(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		e := newEditing(t, env)
		const key = "alpha"
		var states []world.Contents
		for i := range world.UndoStepsKept + 5 {
			states = append(states, e.contents(key))
			e.describe(key, strings.Repeat("x", i+1))
		}
		last := e.contents(key)
		e.reopen(b)
		wantUndo := func(want bool) {
			t.Helper()
			has, err := e.env.Store.HasUndo(t.Context(), key)
			storetest.WantOK(t, "HasUndo", err)
			if has != want {
				t.Fatalf("HasUndo = %v, want %v", has, want)
			}
		}
		wantUndo(true)
		for i := range world.UndoStepsKept {
			storetest.WantOK(t, "Undo", e.undo(key))
			e.want("after Undo", e.contents(key), states[len(states)-1-i])
		}
		storetest.WantErr(t, "a twenty-first Undo", e.undo(key), errtext.ErrInvalidInput)
		wantUndo(false)
		e.reopen(b)
		for range world.UndoStepsKept {
			storetest.WantOK(t, "Redo", e.redo(key))
		}
		e.want("after every Redo", e.contents(key), last)
		storetest.WantErr(t, "Redo with nothing left", e.redo(key), errtext.ErrInvalidInput)

		storetest.WantOK(t, "Undo", e.undo(key))
		e.describe(key, "Another way")
		storetest.WantErr(t, "Redo after a new edit", e.redo(key), errtext.ErrInvalidInput)
	})
}

func testDeletedShippedCardComesBack(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		ctx := t.Context()
		e := newEditing(t, env)
		const key = "alpha"
		start := e.contents(key)
		storetest.WantOK(t, "delete bram", e.characters.Delete(ctx, key, "bram"))
		storetest.WantOK(t, "delete the Persona", e.personas.Delete(ctx, key, "hero-alpha"))
		without := e.contents(key)
		takeBram := func() error {
			return storetest.SaveCharacter(ctx, e.env.Store, world.Character{WorldKey: key, ID: "bram"})
		}
		storetest.WantErr(t, "a normal edit cannot take the key", takeBram(), errtext.ErrKeyReserved)

		e.reopen(b)
		storetest.WantOK(t, "Undo", e.undo(key))
		storetest.WantOK(t, "Undo", e.undo(key))
		e.want("after Undo", e.contents(key), start)
		storetest.WantOK(t, "Redo", e.redo(key))
		storetest.WantOK(t, "Redo", e.redo(key))
		e.want("after Redo", e.contents(key), without)
		storetest.WantErr(t, "the key is reserved again", takeBram(), errtext.ErrKeyReserved)
		storetest.WantOK(t, "Restore", e.worlds.Restore(ctx, key, 1))
		e.want("after the restore", e.contents(key), start)
	})
}

func testRefusedRevert(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		ctx := t.Context()
		e := newEditing(t, env)
		const key = "alpha"

		// Version 2 has a new Persona and a new Room, and a Game then uses both.
		storetest.WantOK(t, "add a Persona and a Room", env.Store.UpdateWorld(ctx, key,
			func(c *world.Contents, h *world.History) error {
				before := c.Clone()
				c.Personas["second"] = world.CardSheet{Name: "Second"}
				c.World.Map.Regions[0].Rooms = append(c.World.Map.Regions[0].Rooms, world.Room{ID: "tower", Name: "Tower"})
				h.Record(before, *c, env.Clock.Now())
				return nil
			}))
		game, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: key, PersonaKey: "second", Name: "g", DisplayName: "Voyage", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		refused := func(name string, revert func() error) {
			t.Helper()
			before, history := e.contents(key), e.history(key)
			env.Commits.Reset()
			err := revert()
			storetest.WantErr(t, name, err, errtext.ErrInUse)
			if !strings.Contains(err.Error(), "Voyage") {
				t.Errorf("%s does not name the Game: %v", name, err)
			}
			storetest.AssertCommits(t, name, env.Commits, 0)
			e.want(name, e.contents(key), before)
			if !reflect.DeepEqual(e.history(key), history) {
				t.Fatalf("%s changed the history", name)
			}
		}
		refused("Undo", func() error { return e.undo(key) })
		refused("Restore", func() error { return e.worlds.Restore(ctx, key, 1) })
		storetest.WantOK(t, "DeleteGame", env.Store.DeleteGame(ctx, game))
		storetest.WantOK(t, "the same Undo", e.undo(key))

		// The same for Redo: it removes what a Game uses when Undo brought it back.
		storetest.WantOK(t, "Redo", e.redo(key))
		env.Clock.Advance(2 * time.Hour)
		storetest.WantOK(t, "delete the Persona", e.personas.Delete(ctx, key, "second"))
		storetest.WantOK(t, "Undo the delete", e.undo(key))
		game, err = env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: key, PersonaKey: "second", Name: "g2", DisplayName: "Voyage", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		refused("Redo", func() error { return e.redo(key) })
		storetest.WantOK(t, "DeleteGame", env.Store.DeleteGame(ctx, game))
		storetest.WantOK(t, "the same Redo", e.redo(key))
	})
}

func testHistoryHoldsImages(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		ctx := t.Context()
		e := newEditing(t, env)
		storetest.WantOK(t, "Create", e.worlds.Create(ctx, world.WorldMeta{Key: "mine", Name: "Mine"}))
		ref := e.uploaded("cora")
		_, err := e.characters.Create(ctx, "mine",
			world.Character{ID: "cora", CardSheet: world.CardSheet{Name: "Cora", ProfileImage: ref}}, catalogue.PortraitUploads{})
		storetest.WantOK(t, "create cora", err)
		storetest.WantOK(t, "delete cora", e.characters.Delete(ctx, "mine", "cora"))
		e.wantImage("Undo can show it", ref, nil)
		storetest.WantOK(t, "DeleteImage", env.Store.DeleteImage(ctx, strings.TrimPrefix(ref, world.UploadedImagePrefix)))
		e.wantImage("an image that the history names is not deleted", ref, nil)
		e.reopen(b)
		storetest.WantOK(t, "Undo", e.undo("mine"))
		e.wantImage("the image of the card that Undo brought back", ref, nil)

		// A new edit drops the Redo step, and the history still names the image in a version.
		storetest.WantOK(t, "Redo", e.redo("mine"))
		e.describe("mine", "Changed")
		e.wantImage("a version names it", ref, nil)
		storetest.WantOK(t, "Delete", e.worlds.Delete(ctx, "mine"))
		e.wantImage("nothing names it any more", ref, errtext.ErrNotFound)
	})
}

func testHistoryWriteFails(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		if !b.SQLite {
			return // the memory store writes the records and the history under one lock, without a step that can fail
		}
		e := newEditing(t, env)
		const key = "alpha"
		before := e.contents(key)
		raw, err := sql.Open("sqlite", env.Path)
		storetest.WantOK(t, "open raw", err)
		defer func() { _ = raw.Close() }()
		_, err = raw.ExecContext(t.Context(), `CREATE TRIGGER no_history BEFORE INSERT ON world_history
			BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
		storetest.WantOK(t, "create trigger", err)
		env.Commits.Reset()
		if err := e.characters.Delete(t.Context(), key, "bram"); err == nil {
			t.Fatal("the edit was stored without its history")
		}
		storetest.AssertCommits(t, "a failed edit", env.Commits, 0)
		e.want("after the failed edit", e.contents(key), before)
		e.wantVersions("after the failed edit", key)
	})
}

func testHistoryOfEditsAtTheSameTime(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		e := newEditing(t, env)
		const key = "alpha"
		start := e.contents(key)
		errs := make(chan error)
		const editors = 8
		for i := range editors {
			go func() {
				_, err := e.characters.Create(t.Context(), key,
					world.Character{ID: ident.CharacterID("c" + string(rune('a'+i))), CardSheet: world.CardSheet{Name: "C" + string(rune('a'+i))}},
					catalogue.PortraitUploads{})
				errs <- err
			}()
		}
		for range editors {
			storetest.WantOK(t, "create", <-errs)
		}
		for range editors {
			storetest.WantOK(t, "Undo", e.undo(key))
		}
		e.want("after every Undo", e.contents(key), start)
	})
}

func testDeletedWorldHasNoHistory(t *testing.T, design storetest.Design) {
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		ctx := t.Context()
		e := newEditing(t, env)
		for range 2 {
			storetest.WantOK(t, "Create", e.worlds.Create(ctx, world.WorldMeta{Key: "mine", Name: "Mine"}))
			e.wantVersions("a new World", "mine")
			storetest.WantErr(t, "Undo in a new World", e.undo("mine"), errtext.ErrInvalidInput)
			e.describe("mine", "Changed")
			storetest.WantOK(t, "Delete", e.worlds.Delete(ctx, "mine"))
			_, _, err := env.Store.WorldHistory(ctx, "mine")
			storetest.WantErr(t, "the history of a deleted World", err, errtext.ErrNotFound)
			e.reopen(b)
		}
	})
}
