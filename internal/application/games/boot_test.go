package games_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type faultStore struct {
	ports.Store
	missing  map[ident.WorldKey]bool
	fail     map[ident.WorldKey]error
	personas map[ident.PersonaKey]error
	saved    error
}

func (s faultStore) Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	if err := s.personas[key]; err != nil {
		return world.Persona{}, err
	}
	return s.Store.Persona(ctx, key)
}

func (s faultStore) ListSavedGames(ctx context.Context, exclude *ident.GameID, page, size int) (story.GamePage, error) {
	if s.saved != nil {
		return story.GamePage{}, s.saved
	}
	return s.Store.ListSavedGames(ctx, exclude, page, size)
}

func (s faultStore) World(ctx context.Context, key ident.WorldKey) (world.World, error) {
	if s.missing[key] {
		return world.World{}, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
	}
	if err := s.fail[key]; err != nil {
		return world.World{}, err
	}
	return s.Store.World(ctx, key)
}

func openBootStore(t *testing.T) ports.Store {
	t.Helper()
	shipped := storetest.SampleShipped()
	death := world.World{WorldMeta: world.WorldMeta{
		Key: "death_flag", Name: "Death Flag", NarratorMode: world.ModeNovel,
		Perspective: world.PerspectiveSecond, Tense: world.TensePast,
	}}
	death.Map = world.Map{ID: "death_flag", Name: "Death Flag", Regions: []world.Region{{ID: "home", Name: "Home", Rooms: []world.Room{{ID: "start", Name: "Bedroom"}}}}}
	shipped.Worlds = append(shipped.Worlds, death)
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: fixedClock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func bootService(store ports.Store, log *bytes.Buffer) *games.Service {
	return games.New(store, fixedClock{}, nil, slog.New(slog.NewTextHandler(log, nil)))
}

func warningCount(log string) int {
	return strings.Count(log, "skipping a Game whose World is missing")
}

func TestBootOpensTheInitialGameFirstInAnyWorld(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	var log bytes.Buffer
	svc := bootService(store, &log)
	tower, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	cellar, err := svc.Create(ctx, games.CreateRequest{WorldKey: "cellar", PersonaKey: "zed"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetInitialGame(ctx, tower); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Boot(ctx, "", "zed")
	if err != nil {
		t.Fatal(err)
	}
	if got != tower {
		t.Fatalf("Boot opened Game %d, want the Initial Game %d (not the newer saved Game %d)", got, tower, cellar)
	}
	if log.Len() != 0 {
		t.Errorf("Boot logged with every World readable:\n%s", log.String())
	}
}

func TestBootSkipsAMissingWorldWithOneWarningAndOpensTheNewestSavedGame(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	svc := bootService(store, &bytes.Buffer{})
	first, err := svc.Create(ctx, games.CreateRequest{WorldKey: "cellar", PersonaKey: "zed", DisplayName: "Cellar One"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Create(ctx, games.CreateRequest{WorldKey: "cellar", PersonaKey: "zed", DisplayName: "Cellar Two"})
	if err != nil {
		t.Fatal(err)
	}
	active, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetInitialGame(ctx, active); err != nil {
		t.Fatal(err)
	}
	towerGame, err := store.Game(ctx, active)
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	faults := faultStore{Store: store, missing: map[ident.WorldKey]bool{"tower": true}}
	got, err := bootService(faults, &log).Boot(ctx, "", "zed")
	if err != nil {
		t.Fatal(err)
	}
	if got != second {
		t.Fatalf("Boot opened Game %d, want the newest saved Game %d (oldest saved %d)", got, second, first)
	}
	logged := log.String()
	if warningCount(logged) != 1 {
		t.Fatalf("warnings = %d, want 1:\n%s", warningCount(logged), logged)
	}
	for _, want := range []string{"game=" + active.String(), towerGame.Name, "world_key=tower"} {
		if !strings.Contains(logged, want) {
			t.Errorf("the warning lacks %q:\n%s", want, logged)
		}
	}
	if current, ok, err := store.InitialGame(ctx); err != nil || !ok || current != second {
		t.Fatalf("Initial Game = %d %v %v, want %d", current, ok, err, second)
	}
}

// The page cannot show a Game whose Persona is missing, so the start skips it too.
func TestBootSkipsAGameWhosePersonaIsMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	svc := bootService(store, &bytes.Buffer{})
	saved, err := svc.Create(ctx, games.CreateRequest{WorldKey: "cellar", PersonaKey: "zed"})
	if err != nil {
		t.Fatal(err)
	}
	active, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetInitialGame(ctx, active); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	got, err := bootService(faultStore{Store: store, personas: map[ident.PersonaKey]error{"amy": errtext.ErrNotFound}}, &log).Boot(ctx, "", "zed")
	if err != nil || got != saved {
		t.Fatalf("Boot = (%d, %v), want the Game %d whose Persona exists", got, err, saved)
	}
	if want := "skipping a Game whose Persona is missing"; strings.Count(log.String(), want) != 1 || !strings.Contains(log.String(), "persona_key=amy") {
		t.Errorf("the log lacks one %q that names the Persona:\n%s", want, log.String())
	}
}

func TestBootStopsOnAPersonaReadErrorThatIsNotMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	var log bytes.Buffer
	if _, err := bootService(store, &log).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	wantErr := errors.New("disk read failed")
	faults := faultStore{Store: store, personas: map[ident.PersonaKey]error{"amy": wantErr}}
	if got, err := bootService(faults, &log).Boot(ctx, "", "zed"); !errors.Is(err, wantErr) {
		t.Fatalf("Boot = (%d, %v), want the Persona read error", got, err)
	}
}

func TestBootOpensAHealthyInitialGameWhenTheSavedGamesCannotBeRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	var log bytes.Buffer
	active, err := bootService(store, &log).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	faults := faultStore{Store: store, saved: errors.New("a damaged row")}
	if got, err := bootService(faults, &log).Boot(ctx, "", "zed"); err != nil || got != active {
		t.Fatalf("Boot = (%d, %v), want the Initial Game %d", got, err, active)
	}
}

func TestBootStopsOnAWorldReadErrorThatIsNotMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	var log bytes.Buffer
	svc := bootService(store, &log)
	active, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	wantErr := errors.New("disk read failed")
	faults := faultStore{Store: store, fail: map[ident.WorldKey]error{"tower": wantErr}}
	got, err := bootService(faults, &log).Boot(ctx, "", "zed")
	if !errors.Is(err, wantErr) {
		t.Fatalf("Boot = (%d, %v), want the World read error", got, err)
	}
	if warningCount(log.String()) != 0 {
		t.Errorf("a read error was logged as a missing World:\n%s", log.String())
	}
	if ids, err := store.ListAllGameIDs(ctx); err != nil || len(ids) != 1 || ids[0] != active {
		t.Fatalf("Game IDs = %v (%v), want only the Initial Game %d", ids, err, active)
	}
}

func TestBootWithNoOpenCandidateMakesANewGameInDeathFlag(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	var log bytes.Buffer
	svc := bootService(store, &log)
	old, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	faults := faultStore{Store: store, missing: map[ident.WorldKey]bool{"tower": true}}
	got, err := bootService(faults, &log).Boot(ctx, "", "zed")
	if err != nil {
		t.Fatal(err)
	}
	if got == old {
		t.Fatalf("Boot opened the old Game %d whose World is missing", old)
	}
	game, err := store.Game(ctx, got)
	if err != nil {
		t.Fatal(err)
	}
	if game.WorldKey != "death_flag" {
		t.Fatalf("new Game is in World %q, want death_flag", game.WorldKey)
	}
	if warningCount(log.String()) != 1 {
		t.Errorf("warnings = %d, want 1 for the skipped Game:\n%s", warningCount(log.String()), log.String())
	}
	if ids, err := store.ListAllGameIDs(ctx); err != nil || len(ids) != 2 || ids[0] != old || ids[1] != got {
		t.Fatalf("Game IDs = %v (%v), want the old Game %d and the new Game %d", ids, err, old, got)
	}
}

func TestBootWithANamedWorldMakesANewGameThere(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	var log bytes.Buffer
	svc := bootService(store, &log)
	tower, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Boot(ctx, "cellar", "zed")
	if err != nil {
		t.Fatal(err)
	}
	if got == tower {
		t.Fatalf("Boot opened the Initial Game %d of another World", tower)
	}
	game, err := store.Game(ctx, got)
	if err != nil {
		t.Fatal(err)
	}
	if game.WorldKey != "cellar" {
		t.Fatalf("new Game is in World %q, want cellar", game.WorldKey)
	}
}

func TestBootStopsNamesTheMissingWorldListsTheWorldsAndSaysPassWorld(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openBootStore(t)
	svc := bootService(store, &bytes.Buffer{})
	active, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Boot(ctx, "nowhere", "zed"); err == nil {
		t.Fatal("want an error for an unknown World")
	} else {
		for _, want := range []string{"nowhere", "tower", "cellar", "death_flag", "-world"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("named World error %q lacks %q", err, want)
			}
		}
	}
	if ids, _ := store.ListAllGameIDs(ctx); len(ids) != 1 || ids[0] != active {
		t.Fatalf("the refused start made a Game: IDs = %v", ids)
	}

	faults := faultStore{Store: store, missing: map[ident.WorldKey]bool{"tower": true, "death_flag": true}}
	if _, err := bootService(faults, &bytes.Buffer{}).Boot(ctx, "", "zed"); err == nil {
		t.Fatal("want an error when the default World is missing")
	} else {
		for _, want := range []string{"death_flag", "tower", "cellar", "-world"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("default World error %q lacks %q", err, want)
			}
		}
	}
}
