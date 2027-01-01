package server_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

var quickForm = world.QuickSetup{
	Name: " The Lighthouse ", Description: "A lonely rock.", Room: "Lamp room", RoomDescription: "Glass and brass.",
	Character: "Mara", CharacterDescription: "The keeper.", Opening: "The lamp is dark tonight.",
}

// freePersona makes a Persona that plays in any World, because the Quick setup gives a World none.
func freePersona(t *testing.T, a *harness.App) string {
	t.Helper()
	p, err := a.Personas.Create(context.Background(), "", world.Persona{Key: "wanderer", CardSheet: world.CardSheet{Name: "Wanderer"}}, catalogue.PortraitUploads{})
	storetest.WantOK(t, "Create a Persona", err)
	return string(p.Key)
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
	a.StartGame(string(key), freePersona(t, a), nil)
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
		{Room: "Lamp room", Character: "Mara"},
		{Name: "Rock", Character: "Mara"},
		{Name: "Rock", Room: "Lamp room"},
	} {
		_, err := a.Worlds.QuickSetup(ctx, form)
		storetest.WantErr(t, "QuickSetup", err, errtext.ErrInvalidInput)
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

func TestARoomWhereAGameStandsCannotBeDeleted(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	key, w := quickWorld(t, a)
	region := w.Map.Regions[0].ID
	empty, err := a.Worlds.AddRoom(ctx, key, region, "Cellar")
	storetest.WantOK(t, "AddRoom", err)
	a.StartGame(string(key), freePersona(t, a), nil)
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
