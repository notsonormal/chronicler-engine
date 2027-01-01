package catalogue_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func objectiveNames(t *testing.T, store ports.Store) string {
	t.Helper()
	w, err := store.World(t.Context(), "alpha")
	storetest.WantOK(t, "World", err)
	var names []string
	for _, o := range w.Objectives {
		names = append(names, o.Name)
	}
	return strings.Join(names, ", ")
}

func canUndo(t *testing.T, worlds *catalogue.Worlds, key ident.WorldKey) bool {
	t.Helper()
	can, err := worlds.CanUndo(t.Context(), key)
	storetest.WantOK(t, "CanUndo", err)
	return can
}

func undo(t *testing.T, worlds *catalogue.Worlds, key ident.WorldKey) error {
	t.Helper()
	_, _, err := worlds.Undo(t.Context(), key)
	return err
}

func TestUndoTakesBackTheEditsOfEveryFormOneByOne(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	triggers, objectives := catalogue.NewTriggers(worlds), catalogue.NewObjectives(worlds)
	first, err := store.World(ctx, "alpha")
	storetest.WantOK(t, "World", err)
	if canUndo(t, worlds, "alpha") || !errors.Is(undo(t, worlds, "alpha"), errtext.ErrInvalidInput) {
		t.Error("a World without edits must have nothing to undo")
	}

	storetest.WantOK(t, "rename", worlds.Update(ctx, "alpha", world.WorldMeta{Name: "Renamed", Map: first.Map, Scenarios: first.Scenarios}))
	key, _, err := objectives.Add(ctx, "alpha", "The gallery", world.ObjectiveSpot{})
	storetest.WantOK(t, "Add", err)
	storetest.WantOK(t, "Create", triggers.Create(ctx, "alpha", world.Trigger{
		Key: "bell", CharacterID: "aria", Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration: &world.TriggerNarration{Name: "Bell", Direction: "The bell rings."},
	}))
	_, err = objectives.Delete(ctx, "alpha", key)
	storetest.WantOK(t, "Delete", err)

	// An edit that is refused or changes nothing is no version.
	same := "nobody"
	if _, err := objectives.Update(ctx, "alpha", "gone", world.ObjectiveEdit{Name: &same}); !errors.Is(err, errtext.ErrNotFound) {
		t.Errorf("Update of a missing Objective: %v", err)
	}

	storetest.WantOK(t, "Undo the delete", undo(t, worlds, "alpha"))
	if got := objectiveNames(t, store); !strings.HasSuffix(got, "The gallery") {
		t.Errorf("after the first Undo: %q", got)
	}
	gallery := "The gallery"
	_, err = objectives.Update(ctx, "alpha", key, world.ObjectiveEdit{Name: &gallery})
	storetest.WantOK(t, "Update without a change", err)
	for range 3 {
		storetest.WantOK(t, "Undo", undo(t, worlds, "alpha"))
	}
	if canUndo(t, worlds, "alpha") {
		t.Error("every edit is taken back, and there is still something to undo")
	}
	last, err := store.World(ctx, "alpha")
	storetest.WantOK(t, "World", err)
	if !reflect.DeepEqual(last.Clone(), first.Clone()) {
		t.Errorf("the World after every Undo is not the first one: %+v", last)
	}
}

func TestUndoKeepsTheLastTwentyStepsAndForgetsADeletedWorld(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	storetest.WantOK(t, "Create", worlds.Create(ctx, world.WorldMeta{Key: "mine", Name: "Mine"}))
	name := func() string {
		w, err := store.World(ctx, "mine")
		storetest.WantOK(t, "World", err)
		return w.Name
	}
	for i := range 60 {
		storetest.WantOK(t, "Update", worlds.Update(ctx, "mine", world.WorldMeta{Name: fmt.Sprintf("Mine %d", i)}))
	}
	undone := 0
	for ; canUndo(t, worlds, "mine"); undone++ {
		storetest.WantOK(t, "Undo", undo(t, worlds, "mine"))
	}
	if undone != world.UndoStepsKept || name() != "Mine 39" {
		t.Errorf("%d steps, the oldest is %q", undone, name())
	}

	storetest.WantOK(t, "Update", worlds.Update(ctx, "mine", world.WorldMeta{Name: "Again"}))
	storetest.WantOK(t, "Delete", worlds.Delete(ctx, "mine"))
	storetest.WantOK(t, "Create", worlds.Create(ctx, world.WorldMeta{Key: "mine", Name: "Other"}))
	if canUndo(t, worlds, "mine") {
		t.Error("Undo would bring a deleted World back over a new one")
	}
}

func TestUndoBringsBackTheImagesThatTheEditDropped(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	img := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\nhall"))
	storetest.WantOK(t, "PutImage", store.PutImage(ctx, img))
	withImage := func(path string) world.WorldMeta {
		return world.WorldMeta{Name: "Mine", Map: world.Map{Regions: []world.Region{{
			ID: "house", Name: "House", Rooms: []world.Room{{ID: "hall", Name: "Hall", ImagePath: path}},
		}}}}
	}
	first := withImage(catalogue.PathFor(img.Hash))
	first.Key = "mine"
	storetest.WantOK(t, "Create", worlds.Create(ctx, first))
	storetest.WantOK(t, "Update", worlds.Update(ctx, "mine", withImage("")))
	_, err := store.Image(ctx, img.Hash)
	storetest.WantOK(t, "an image that Undo can show again stays", err)
	storetest.WantOK(t, "Undo", undo(t, worlds, "mine"))
	got, err := store.Image(ctx, img.Hash)
	storetest.WantOK(t, "Image", err)
	if !reflect.DeepEqual(got, img) {
		t.Errorf("Undo brought back %+v", got)
	}
}

func TestUndoTakesBackTheEditsOfCharactersAndWorldPersonas(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	characters, personas := catalogue.NewCharacters(worlds), catalogue.NewPersonas(worlds)
	cards := func() ([]world.Character, []world.Persona) {
		t.Helper()
		c, err := store.Characters(ctx, "alpha")
		storetest.WantOK(t, "Characters", err)
		p, err := store.Personas(ctx)
		storetest.WantOK(t, "Personas", err)
		return c, p
	}
	firstCharacters, firstPersonas := cards()

	_, err := characters.Create(ctx, "alpha", world.Character{ID: "cora", CardSheet: world.CardSheet{Name: "Cora"}}, catalogue.PortraitUploads{})
	storetest.WantOK(t, "create a Character", err)
	_, err = characters.Update(ctx, "alpha", "aria", world.Character{CardSheet: world.CardSheet{Name: "Aria the Elder"}}, catalogue.PortraitUploads{})
	storetest.WantOK(t, "edit a shipped Character", err)
	_, err = personas.Create(ctx, "alpha", world.Persona{Key: "second", CardSheet: world.CardSheet{Name: "Second"}}, catalogue.PortraitUploads{})
	storetest.WantOK(t, "create a Persona", err)
	storetest.WantOK(t, "delete a made Character", characters.Delete(ctx, "alpha", "cora"))

	for range 4 {
		storetest.WantOK(t, "Undo", undo(t, worlds, "alpha"))
	}
	lastCharacters, lastPersonas := cards()
	if !reflect.DeepEqual(lastCharacters, firstCharacters) || !reflect.DeepEqual(lastPersonas, firstPersonas) {
		t.Errorf("the cards after every Undo: %+v %+v", lastCharacters, lastPersonas)
	}
}

func TestUndoBringsBackADeletedShippedCard(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	characters := catalogue.NewCharacters(worlds)
	first, err := store.Characters(ctx, "alpha")
	storetest.WantOK(t, "Characters", err)

	storetest.WantOK(t, "delete a shipped Character", characters.Delete(ctx, "alpha", "bram"))
	storetest.WantOK(t, "Undo of the delete", undo(t, worlds, "alpha"))
	got, err := store.Characters(ctx, "alpha")
	storetest.WantOK(t, "Characters", err)
	if !reflect.DeepEqual(got, first) {
		t.Errorf("the Characters after Undo: %+v", got)
	}
}

func TestUndoIsRefusedForAPersonaInUse(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	personas := catalogue.NewPersonas(worlds)

	_, err := personas.Create(ctx, "beta", world.Persona{Key: "pilot", CardSheet: world.CardSheet{Name: "Pilot"}}, catalogue.PortraitUploads{})
	storetest.WantOK(t, "create a Persona", err)
	_, err = store.CreateGame(ctx, story.NewGame{
		WorldKey: "beta", PersonaKey: "pilot", Name: "g", DisplayName: "Voyage", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)
	err = undo(t, worlds, "beta")
	storetest.WantErr(t, "Undo of the new Persona", err, errtext.ErrInUse)
	if !strings.Contains(err.Error(), "Voyage") {
		t.Errorf("the refusal must name the Game: %v", err)
	}
	if !canUndo(t, worlds, "beta") {
		t.Error("a refused Undo must keep the step")
	}
}
