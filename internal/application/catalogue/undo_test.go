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

func undo(t *testing.T, worlds *catalogue.Worlds, key ident.WorldKey) error {
	t.Helper()
	_, _, err := worlds.Undo(t.Context(), key)
	return err
}

func TestUndoTakesBackTheEditsOfEveryFormOneByOne(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store)
	triggers, objectives := catalogue.NewTriggers(worlds), catalogue.NewObjectives(worlds)
	first, err := store.World(ctx, "alpha")
	storetest.WantOK(t, "World", err)
	if worlds.CanUndo("alpha") || !errors.Is(undo(t, worlds, "alpha"), errtext.ErrInvalidInput) {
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
	if worlds.CanUndo("alpha") {
		t.Error("every edit is taken back, and there is still something to undo")
	}
	last, err := store.World(ctx, "alpha")
	storetest.WantOK(t, "World", err)
	if !reflect.DeepEqual(last.Clone(), first.Clone()) {
		t.Errorf("the World after every Undo is not the first one: %+v", last)
	}
}

func TestUndoKeepsTheLastFiftyVersionsAndForgetsADeletedWorld(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store)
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
	for ; worlds.CanUndo("mine"); undone++ {
		storetest.WantOK(t, "Undo", undo(t, worlds, "mine"))
	}
	if undone != 50 || name() != "Mine 9" {
		t.Errorf("%d versions, the oldest is %q", undone, name())
	}

	storetest.WantOK(t, "Update", worlds.Update(ctx, "mine", world.WorldMeta{Name: "Again"}))
	storetest.WantOK(t, "Delete", worlds.Delete(ctx, "mine"))
	storetest.WantOK(t, "Create", worlds.Create(ctx, world.WorldMeta{Key: "mine", Name: "Other"}))
	if worlds.CanUndo(ident.WorldKey("mine")) {
		t.Error("Undo would bring a deleted World back over a new one")
	}
}

func TestTheUndoHistoryOfAllWorldsHasOneSizeLimit(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	worlds := catalogue.NewWorlds(openTestStore(t, storetest.DefaultShipped()))
	for _, key := range []ident.WorldKey{"small", "large"} {
		storetest.WantOK(t, "Create", worlds.Create(ctx, world.WorldMeta{Key: key, Name: string(key)}))
	}
	storetest.WantOK(t, "Update", worlds.Update(ctx, "small", world.WorldMeta{Name: "Small"}))
	for i := range 20 {
		text := strings.Repeat("a", 1<<20)
		storetest.WantOK(t, "Update", worlds.Update(ctx, "large", world.WorldMeta{Name: fmt.Sprintf("Large %d", i), Description: text}))
	}
	if worlds.CanUndo("small") {
		t.Error("the oldest version is still there")
	}
	undone := 0
	for ; worlds.CanUndo("large"); undone++ {
		storetest.WantOK(t, "Undo", undo(t, worlds, "large"))
	}
	if undone == 0 || undone > 8 {
		t.Errorf("%d versions of 1 MB are kept", undone)
	}

	huge := strings.Repeat("a", 20<<20)
	storetest.WantOK(t, "Update", worlds.Update(ctx, "large", world.WorldMeta{Name: "Huge", Description: huge}))
	storetest.WantOK(t, "Update", worlds.Update(ctx, "large", world.WorldMeta{Name: "Large"}))
	if !worlds.CanUndo("large") {
		t.Error("the last edit cannot be undone, because the World is large")
	}
}

func TestUndoBringsBackTheImagesThatTheEditDropped(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store)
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
	if _, err := store.Image(ctx, img.Hash); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("an image that nothing shows must be gone: %v", err)
	}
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
	worlds := catalogue.NewWorlds(store)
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

func TestUndoIsRefusedForADeletedShippedCardAndForAPersonaInUse(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store)
	characters, personas := catalogue.NewCharacters(worlds), catalogue.NewPersonas(worlds)

	storetest.WantOK(t, "delete a shipped Character", characters.Delete(ctx, "alpha", "bram"))
	for range 2 {
		err := undo(t, worlds, "alpha")
		storetest.WantErr(t, "Undo of the delete", err, errtext.ErrKeyReserved)
		if !strings.Contains(err.Error(), `the Character "Bram"`) || !worlds.CanUndo("alpha") {
			t.Errorf("the refusal must name the card and keep the version: %v", err)
		}
	}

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
}
