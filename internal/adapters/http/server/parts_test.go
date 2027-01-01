package server_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

var quickForm = world.QuickSetup{
	Name: " The Lighthouse ", Description: "A lonely rock.", Room: "Lamp room", RoomDescription: "Glass and brass.",
	Character: "Mara", CharacterDescription: "The keeper.", Opening: "The lamp is dark tonight.",
	Persona: "Ines", PersonaDescription: " A sailor. ",
}

// worldPersona is the World Persona that the Quick setup made.
func worldPersona(t *testing.T, a *harness.App, key ident.WorldKey) world.Persona {
	t.Helper()
	all, err := a.Store.Personas(context.Background())
	storetest.WantOK(t, "Personas", err)
	own := slices.DeleteFunc(all, func(p world.Persona) bool { return p.WorldKey != key })
	if len(own) != 1 {
		t.Fatalf("World Personas = %+v", own)
	}
	return own[0]
}

func quickWorld(t *testing.T, a *harness.App) (ident.WorldKey, world.World) {
	t.Helper()
	ctx := context.Background()
	key, err := a.Worlds.QuickSetup(ctx, quickForm)
	storetest.WantOK(t, "QuickSetup", err)
	stored, err := a.Store.World(ctx, key)
	storetest.WantOK(t, "World", err)
	return key, stored
}

func TestAGameStartsInAWorldOfTheQuickSetupAndNarrates(t *testing.T) {
	t.Parallel()
	a := harness.New(t)

	key, w := quickWorld(t, a)
	a.StartGame(string(key), string(worldPersona(t, a, key).Key), nil)
	a.Model.Queue("narration", mock.Reply{Text: "Mara strikes a match."})
	a.Run("look around")

	if !strings.HasPrefix(string(key), "the_lighthouse_") {
		t.Errorf("key = %q", key)
	}
	region := w.Map.Regions[0]
	scenario := w.Scenarios[0]
	if w.Name != "The Lighthouse" || region.Name != "The Lighthouse" || region.Rooms[0].Name != "Lamp room" ||
		scenario.Text != quickForm.Opening || scenario.StartingRoomID != region.Rooms[0].ID ||
		w.DefaultScenarioID != scenario.ID || len(scenario.Characters) != 1 {
		t.Errorf("World = %+v", w)
	}
	persona := worldPersona(t, a, key)
	if !strings.HasPrefix(string(persona.Key), "ines_") || persona.Name != "Ines" || persona.Description != "A sailor." {
		t.Errorf("Persona = %+v", persona)
	}
	rows := a.Rows()
	if got := rows[len(rows)-1].Text; got != "Mara strikes a match." {
		t.Errorf("the last row = %q", got)
	}
}

func TestTheQuickSetupNeedsEachNameAndStoresNothingWithout(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	before, err := a.Store.Worlds(ctx)
	storetest.WantOK(t, "Worlds", err)
	a.Commits.Store(0)

	for _, form := range []world.QuickSetup{
		{Room: "Lamp room", Character: "Mara", Persona: "Ines"},
		{Name: "Rock", Character: "Mara", Persona: "Ines"},
		{Name: "Rock", Room: "Lamp room", Persona: "Ines"},
		{Name: "Rock", Room: "Lamp room", Character: "Mara", Persona: " "},
	} {
		_, err := a.Worlds.QuickSetup(ctx, form)
		storetest.WantErr(t, "QuickSetup", err, errtext.ErrInvalidInput)
		if form.Persona == " " && !strings.Contains(err.Error(), "Persona name cannot be empty.") {
			t.Errorf("refusal = %v", err)
		}
	}

	after, err := a.Store.Worlds(ctx)
	storetest.WantOK(t, "Worlds", err)
	if len(after) != len(before) || a.Commits.Load() != 0 {
		t.Errorf("%d Worlds, %d commits", len(after), a.Commits.Load())
	}
}

func TestTwoWorldsOfOneQuickSetupGetTheirOwnKeys(t *testing.T) {
	t.Parallel()
	a := harness.New(t)

	first, _ := quickWorld(t, a)
	second, _ := quickWorld(t, a)

	if first == second {
		t.Errorf("both keys are %q", first)
	}
}

func TestTheCharacterAndThePersonaOfTheQuickSetupMayShareAName(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	form := quickForm
	form.Persona = form.Character

	key, err := a.Worlds.QuickSetup(context.Background(), form)

	storetest.WantOK(t, "QuickSetup", err)
	if got := worldPersona(t, a, key).Name; got != "Mara" {
		t.Errorf("Persona = %q", got)
	}
}

// takesKey is a store in which another writer gets a key of the first World that is imported,
// before that import.
type takesKey struct {
	ports.Store
	take    func(ports.Store, ports.WorldImport) error
	imports []ports.WorldImport
}

func (s *takesKey) ImportWorld(ctx context.Context, imp ports.WorldImport) error {
	if s.imports = append(s.imports, imp); len(s.imports) == 1 {
		if err := s.take(s.Store, imp); err != nil {
			return err
		}
	}
	return s.Store.ImportWorld(ctx, imp)
}

func TestTheQuickSetupTakesOtherKeysWhenOneIsTaken(t *testing.T) {
	t.Parallel()
	for name, take := range map[string]func(ports.Store, ports.WorldImport) error{
		"World key": func(store ports.Store, imp ports.WorldImport) error {
			return store.ImportWorld(context.Background(), ports.WorldImport{World: imp.World})
		},
		"Persona key": func(store ports.Store, imp ports.WorldImport) error {
			first := world.Persona{Key: imp.Personas[0].Key, CardSheet: world.CardSheet{Name: "First"}}
			return store.SavePersona(context.Background(), first)
		},
		// Only a deleted shipped Persona reserves its key, and no test can ship a random one.
		"reserved Persona key": func(_ ports.Store, imp ports.WorldImport) error {
			return &ports.ImportCollisionError{Record: failure.RecordPersona, Key: string(imp.Personas[0].Key), Err: errtext.ErrKeyReserved}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			store := &takesKey{Store: a.Store, take: take}

			key, err := catalogue.NewWorlds(store).QuickSetup(context.Background(), quickForm)

			storetest.WantOK(t, "QuickSetup", err)
			if len(store.imports) != 2 {
				t.Fatalf("%d imports", len(store.imports))
			}
			first := store.imports[0]
			if got := worldPersona(t, a, key).Key; key == first.World.Key || got == first.Personas[0].Key {
				t.Errorf("keys %q and %q are those of the refused import", key, got)
			}
		})
	}
}

func TestACharacterEditThatNamesAMissingImageIsInvalidInput(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	key, w := quickWorld(t, a)
	gone := "/images/" + strings.Repeat("a", 64)

	_, err := a.Characters.Edit(ctx, key, w.Scenarios[0].Characters[0], world.CharacterEdit{ProfileImage: &gone}, catalogue.PortraitUploads{})

	storetest.WantErr(t, "Edit", err, errtext.ErrInvalidInput)
	if !strings.Contains(err.Error(), "no longer stored") {
		t.Errorf("error = %v", err)
	}
}

func TestARoomWhereAGameStandsCannotBeDeleted(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	key, w := quickWorld(t, a)
	region := w.Map.Regions[0].ID
	empty, err := a.Worlds.AddRoom(ctx, key, region, "Cellar")
	storetest.WantOK(t, "AddRoom", err)
	a.StartGame(string(key), string(worldPersona(t, a, key).Key), nil)
	// Neither the starting scenario nor a Region keeps the Room, so only the Game does.
	_, err = a.Worlds.DeleteScenario(ctx, key, w.Scenarios[0].ID)
	storetest.WantOK(t, "DeleteScenario", err)

	_, err = a.Worlds.DeleteRoom(ctx, key, w.Map.Regions[0].Rooms[0].ID)

	if !errors.Is(err, errtext.ErrInUse) {
		t.Fatalf("got %v, want in use", err)
	}
	_, err = a.Worlds.DeleteRoom(ctx, key, empty)
	storetest.WantOK(t, "delete the empty Room", err)
}

func TestAPartThatAnotherTabDeletedIsNotFoundAndNothingIsStored(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	key, _ := quickWorld(t, a)
	entry, err := a.Worlds.AddLoreEntry(ctx, key, "Tides")
	storetest.WantOK(t, "AddLoreEntry", err)
	_, err = a.Worlds.DeleteLoreEntry(ctx, key, entry)
	storetest.WantOK(t, "DeleteLoreEntry", err)
	a.Commits.Store(0)
	name := "New"

	edits := map[string]func() error{
		"EditRoom": func() error { _, err := a.Worlds.EditRoom(ctx, key, "gone", world.RoomEdit{Name: &name}); return err },
		"EditRegion": func() error {
			_, err := a.Worlds.EditRegion(ctx, key, "gone", world.RegionEdit{Name: &name})
			return err
		},
		"EditScenario": func() error {
			_, err := a.Worlds.EditScenario(ctx, key, "gone", world.ScenarioEdit{Name: &name})
			return err
		},
		"EditLoreEntry": func() error {
			_, err := a.Worlds.EditLoreEntry(ctx, key, entry, world.LoreEdit{Name: &name})
			return err
		},
		"Characters.Edit": func() error {
			_, err := a.Characters.Edit(ctx, key, "gone", world.CharacterEdit{Name: &name}, catalogue.PortraitUploads{})
			return err
		},
		"a World that is gone": func() error { _, err := a.Worlds.AddRegion(ctx, "gone", name); return err },
	}
	for what, edit := range edits {
		if err := edit(); !errors.Is(err, errtext.ErrNotFound) {
			t.Errorf("%s: got %v, want not found", what, err)
		}
	}
	if n := a.Commits.Load(); n != 0 {
		t.Errorf("%d commits", n)
	}
}

func TestAWorldWithoutAStartingScenarioCanBeSaved(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	key, w := quickWorld(t, a)

	_, err := a.Worlds.DeleteScenario(ctx, key, w.Scenarios[0].ID)

	storetest.WantOK(t, "DeleteScenario", err)
	stored, err := a.Store.World(ctx, key)
	storetest.WantOK(t, "World", err)
	if len(stored.Scenarios) != 0 || stored.DefaultScenarioID != "" {
		t.Errorf("stored %+v, default %q", stored.Scenarios, stored.DefaultScenarioID)
	}
}

func TestEachServiceEditOfAPartIsStored(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	key, w := quickWorld(t, a)
	name := "Renamed"

	region, err := a.Worlds.AddRegion(ctx, key, "Shore")
	storetest.WantOK(t, "AddRegion", err)
	_, err = a.Worlds.EditRegion(ctx, key, region, world.RegionEdit{Name: &name})
	storetest.WantOK(t, "EditRegion", err)
	room, err := a.Worlds.AddRoom(ctx, key, region, "Cove")
	storetest.WantOK(t, "AddRoom", err)
	_, err = a.Worlds.EditRoom(ctx, key, room, world.RoomEdit{Name: &name})
	storetest.WantOK(t, "EditRoom", err)
	scenario, err := a.Worlds.AddScenario(ctx, key, "Night", room)
	storetest.WantOK(t, "AddScenario", err)
	_, err = a.Worlds.EditScenario(ctx, key, scenario, world.ScenarioEdit{Name: &name})
	storetest.WantOK(t, "EditScenario", err)
	entry, err := a.Worlds.AddLoreEntry(ctx, key, "Tides")
	storetest.WantOK(t, "AddLoreEntry", err)
	_, err = a.Worlds.EditLoreEntry(ctx, key, entry, world.LoreEdit{Name: &name})
	storetest.WantOK(t, "EditLoreEntry", err)
	character, err := a.Characters.Add(ctx, key, "Finn")
	storetest.WantOK(t, "Characters.Add", err)
	_, err = a.Characters.Edit(ctx, key, character, world.CharacterEdit{Name: &name},
		catalogue.PortraitUploads{Headshot: &catalogue.PortraitUpload{Data: testimages.PNG("finn")}})
	storetest.WantOK(t, "Characters.Edit", err)

	stored, err := a.Store.World(ctx, key)
	storetest.WantOK(t, "World", err)
	card, err := a.Store.Character(ctx, key, character)
	storetest.WantOK(t, "Character", err)
	added := stored.Map.Regions[1]
	lore, _ := stored.Lorebook.Entry(entry)
	for what, got := range map[string]string{
		"Region": added.Name, "Room": added.Rooms[0].Name, "scenario": stored.Scenarios[1].Name,
		"Lore entry": lore.Name, "Character": card.Name,
	} {
		if got != name {
			t.Errorf("%s name = %q", what, got)
		}
	}
	if !strings.HasPrefix(card.HeadshotImage, "/images/") {
		t.Errorf("headshot = %q", card.HeadshotImage)
	}

	_, err = a.Characters.Delete(ctx, key, character)
	storetest.WantOK(t, "Characters.Delete", err)
	_, err = a.Worlds.DeleteLoreEntry(ctx, key, entry)
	storetest.WantOK(t, "DeleteLoreEntry", err)
	_, err = a.Worlds.DeleteScenario(ctx, key, scenario)
	storetest.WantOK(t, "DeleteScenario", err)
	_, err = a.Worlds.DeleteRoom(ctx, key, room)
	storetest.WantOK(t, "DeleteRoom", err)
	_, err = a.Worlds.DeleteRegion(ctx, key, region)
	storetest.WantOK(t, "DeleteRegion", err)
	stored, err = a.Store.World(ctx, key)
	storetest.WantOK(t, "World", err)
	if len(stored.Map.Regions) != 1 || len(stored.Scenarios) != len(w.Scenarios) || len(stored.Lorebook.Entries) != 0 {
		t.Errorf("after the deletes: %+v", stored)
	}
}
