package games_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type stubGuard struct {
	mu sync.Mutex
}

func (g *stubGuard) HoldGameCreate(fn func() (jobspec.GameID, error)) (jobspec.GameID, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return fn()
}

func (g *stubGuard) HoldGameExport(_ jobspec.GameID, fn func() error) (bool, error) {
	return false, fn()
}

func setupLife(t *testing.T) (*games.Service, ports.Store, *stubGuard) {
	t.Helper()
	shipped := storetest.SampleShipped()
	shipped.Presets = append(shipped.Presets,
		preset.Preset{ID: "sys_if", Name: "IF System", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		preset.Preset{ID: "imp_if", Name: "IF Imp", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		preset.Preset{ID: "opt_if", Name: "IF Opt", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		preset.Preset{ID: "sys_both", Name: "Both System", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "quant_both", Name: "Both Quant", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "imp_both", Name: "Both Imp", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "opt_both", Name: "Both Opt", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "sys_novel_only", Name: "Novel Only System", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}},
	)
	shipped.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = settings.ModePresetBundle{
		System: "sys_if", Quantifier: "quant_both", Impersonate: "imp_if", Options: "opt_if",
	}
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: fixedClock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	guard := &stubGuard{}
	return games.New(store, fixedClock{}, guard, nil), store, guard
}

func TestSavedGamesPageClampsAndExcludesNamedGame(t *testing.T) {
	t.Parallel()
	svc, store, _ := setupLife(t)
	ctx := context.Background()
	var last ident.GameID
	for i := range 52 {
		id, err := svc.Create(ctx, games.CreateRequest{
			WorldKey: "tower", PersonaKey: "amy", DisplayName: fmt.Sprintf("G%02d", i),
		})
		if err != nil {
			t.Fatal(err)
		}
		last = id
	}
	p1, err := store.ListSavedGames(ctx, &last, 1, story.SavedGamesPageSize)
	if err != nil {
		t.Fatal(err)
	}
	if p1.Total != 51 || len(p1.Items) != 50 || p1.Page != 1 || p1.PageCount() != 2 {
		t.Fatalf("p1: %+v", p1)
	}
	p9, err := store.ListSavedGames(ctx, &last, 9, story.SavedGamesPageSize)
	if err != nil {
		t.Fatal(err)
	}
	if p9.Page != 2 || len(p9.Items) != 1 || p9.Items[0].DisplayName != "G00" {
		t.Fatalf("p9: %+v", p9)
	}
	all, err := store.ListSavedGames(ctx, nil, 1, story.SavedGamesPageSize)
	if err != nil {
		t.Fatal(err)
	}
	if all.Total != 52 || len(all.Items) != 50 || all.Items[0].ID != last {
		t.Fatalf("all: %+v", all)
	}
}
