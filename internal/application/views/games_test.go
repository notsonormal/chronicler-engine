package views_test

import (
	"context"
	"fmt"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestGamesPanelPaginationAndActiveExclusion(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	var lastID ident.GameID
	for i := range 52 {
		id, err := store.CreateGame(ctx, story.NewGame{
			WorldKey: "tower", PersonaKey: "amy",
			Name:        fmt.Sprintf("Tower_%03d", i),
			DisplayName: fmt.Sprintf("Game %02d", i),
			Settings:    story.GameSettings{NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePast},
		})
		if err != nil {
			t.Fatal(err)
		}
		lastID = id
	}
	reader := views.NewReader(store, catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)), nil)
	panel, err := reader.GamesPanel(ctx, &lastID, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if panel.ActiveGame == nil || panel.ActiveGame.ID != lastID || panel.ActiveGame.WorldName != "The Tower" || panel.ActiveGame.PersonaName != "Amy" {
		t.Fatalf("active game row: %+v", panel.ActiveGame)
	}
	if len(panel.SavedGames) != 50 || !panel.Pager.Show || panel.Pager.Page != 1 || panel.Pager.PageCount != 2 || panel.Pager.HasPrevious || !panel.Pager.HasNext {
		t.Fatalf("page 1 panel: len=%d pager=%+v", len(panel.SavedGames), panel.Pager)
	}
	page2, err := reader.GamesPanel(ctx, &lastID, 9, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.SavedGames) != 1 || page2.Pager.Page != 2 || !page2.Pager.HasPrevious || page2.Pager.HasNext {
		t.Fatalf("page 2 panel: len=%d pager=%+v", len(page2.SavedGames), page2.Pager)
	}
}

func TestGameSettingsFormShowsMissingPresetAndStatus(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.CreateGame(ctx, story.NewGame{
		WorldKey: "tower", PersonaKey: "amy", Name: "Tower_1", DisplayName: "My Game",
		Settings: story.GameSettings{
			NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePresent,
			OptionsAlwaysOn: true,
			AuthorsNote:     "  Stay quiet.\n  ",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	st := story.GameSettings{
		NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePresent,
		OptionsAlwaysOn: true,
		AuthorsNote:     "  Stay quiet.\n  ",
	}
	st.Presets.System = "missing_sys"
	if err := memstore.SetLegacyGamePresets(store, id, st.NarratorMode, st.Presets); err != nil {
		t.Fatal(err)
	}
	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {SendHeld: true},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)), eng)
	form, found, err := reader.GameSettingsForm(ctx, id)
	if err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if !form.SettingsHeld || form.AuthorsNote != "  Stay quiet.\n  " || form.WorldName != "The Tower" || form.PersonaName != "Amy" {
		t.Fatalf("form: %+v", form)
	}
	if len(form.System) == 0 || form.System[0].Label != "(missing) missing_sys" || !form.System[0].Selected {
		t.Fatalf("system options: %+v", form.System)
	}
}
