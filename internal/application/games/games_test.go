package games_test

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return storetest.Now }

type bumps struct{ n atomic.Int32 }

func (b *bumps) Bump() { b.n.Add(1) }

func setup(t *testing.T) (*games.Service, ports.Store, *bumps) {
	t.Helper()
	b := &bumps{}
	store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), OnCommit: b.Bump, Clock: fixedClock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	return games.New(store, fixedClock{}, nil, nil), store, b
}

func TestCreateMakesTheOpeningGameActiveAndBumps(t *testing.T) {
	t.Parallel()
	svc, store, b := setup(t)
	ctx := context.Background()
	id, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	if active, ok, _ := svc.Initial(ctx); !ok || active != id {
		t.Fatalf("initial %d %v", active, ok)
	}
	if b.n.Load() < 1 {
		t.Fatalf("bumps %d", b.n.Load())
	}
	game, _ := store.Game(ctx, id)
	if game.Name != "The Tower_2026-05-17_1" || game.DisplayName != "The Tower — 17 May 2026 (1)" {
		t.Fatalf("%q / %q", game.Name, game.DisplayName)
	}
	if game.Settings.Presets.System != "system_default" || game.Settings.Perspective != "second" {
		t.Fatalf("%+v", game.Settings)
	}
	msgs, _ := store.Story(ctx, id)
	if len(msgs) != 1 || msgs[0].Swipes[0].Text != "You stand on the roof." {
		t.Fatalf("%+v", msgs)
	}
}

func TestASecondGameOfTheDayCountsUpAndAChosenDisplayNameIsKept(t *testing.T) {
	t.Parallel()
	svc, store, _ := setup(t)
	ctx := context.Background()
	_, _ = svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	id, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy", DisplayName: "  Mine "})
	if err != nil {
		t.Fatal(err)
	}
	game, _ := store.Game(ctx, id)
	if game.Name != "The Tower_2026-05-17_2" || game.DisplayName != "Mine" {
		t.Fatalf("%q / %q", game.Name, game.DisplayName)
	}
}

func TestACreateThatCannotBeUsedMakesNoGame(t *testing.T) {
	t.Parallel()
	svc, store, b := setup(t)
	ctx := context.Background()
	for name, req := range map[string]games.CreateRequest{
		"no World":      {WorldKey: "nope", PersonaKey: "amy"},
		"no Persona":    {WorldKey: "tower", PersonaKey: "nope"},
		"other World's": {WorldKey: "cellar", PersonaKey: "amy"},
	} {
		_, err := svc.Create(ctx, req)
		var invalid *games.InvalidError
		if !errors.As(err, &invalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if ids, _ := store.ListAllGameIDs(ctx); len(ids) != 0 || b.n.Load() != 0 {
		t.Fatalf("games %v, bumps %d", ids, b.n.Load())
	}
	if _, ok, _ := svc.Initial(ctx); ok {
		t.Fatal("a refused create made a Game active")
	}
}

func TestSettingsFieldsReadDefaultsAndValidatesNudgesAndEvents(t *testing.T) {
	t.Parallel()
	strPtr := func(s string) *string { return &s }
	base := func() games.SettingsFields {
		return games.SettingsFields{
			NarratorMode: strPtr("novel"),
			Perspective:  strPtr("second"),
			Tense:        strPtr("past"),
			System:       strPtr("s"),
			Quantifier:   strPtr("q"),
			Impersonate:  strPtr("i"),
			Options:      strPtr("o"),
		}
	}

	got, err := base().Read()
	if err != nil {
		t.Fatalf("omitted nudges/events failed: %v", err)
	}
	if got.Nudges != story.NudgesNormal || got.Events != story.EventsNormal {
		t.Fatalf("omitted defaulted to (%q, %q), want normal/normal", got.Nudges, got.Events)
	}

	empty := base()
	empty.Nudges, empty.Events = strPtr(""), strPtr("  ")
	got, err = empty.Read()
	if err != nil || got.Nudges != story.NudgesNormal || got.Events != story.EventsNormal {
		t.Fatalf("empty defaulted to (%+v, %v)", got, err)
	}

	custom := base()
	custom.Nudges, custom.Events = strPtr("off"), strPtr("manual")
	got, err = custom.Read()
	if err != nil || got.Nudges != story.NudgesOff || got.Events != story.EventsManual {
		t.Fatalf("explicit values = (%+v, %v)", got, err)
	}

	badNudge := base()
	badNudge.Nudges = strPtr("fast")
	if _, err := badNudge.Read(); err == nil {
		t.Fatal("expected error for invalid nudges")
	}
	badEvent := base()
	badEvent.Events = strPtr("auto")
	if _, err := badEvent.Read(); err == nil {
		t.Fatal("expected error for invalid events")
	}
}

func TestBootOpensTheNewestGameAndOtherwiseMakesOne(t *testing.T) {
	t.Parallel()
	svc, _, _ := setup(t)
	ctx := context.Background()
	first, err := svc.Boot(ctx, "tower", "zed") // zed is free: it fits
	if err != nil {
		t.Fatal(err)
	}
	again, err := svc.Boot(ctx, "tower", "")
	if err != nil || again != first {
		t.Fatalf("a second boot must open the same Game: %d %d %v", first, again, err)
	}
}

func TestBootFallsBackToTheFirstPersonaOfTheWorld(t *testing.T) {
	t.Parallel()
	svc, store, _ := setup(t)
	ctx := context.Background()
	id, err := svc.Boot(ctx, "tower", "")
	if err != nil {
		t.Fatal(err)
	}
	game, _ := store.Game(ctx, id)
	if game.PersonaKey != "amy" {
		t.Fatalf("persona %q", game.PersonaKey)
	}
	if _, err := svc.Boot(ctx, "missing", ""); err == nil || !strings.Contains(err.Error(), "World") {
		t.Fatalf("%v", err)
	}
}

type failingPersonaStore struct {
	ports.Store
	err error
}

func (s failingPersonaStore) Persona(context.Context, ident.PersonaKey) (world.Persona, error) {
	return world.Persona{}, s.err
}

func TestExpandUserReplacesPlaceholderAndPropagatesStoreErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, store, _ := setup(t)
	id, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.ExpandUser(ctx, id, "{{user}} waves")
	if err != nil || got != "Amy waves" {
		t.Fatalf("ExpandUser = (%q, %v), want (%q, nil)", got, err, "Amy waves")
	}
	wantErr := errors.New("persona read failed")
	failSvc := games.New(failingPersonaStore{Store: store, err: wantErr}, fixedClock{}, nil, nil)
	if got, err := failSvc.ExpandUser(ctx, id, "look around"); err != nil || got != "look around" {
		t.Fatalf("ExpandUser without placeholder = (%q, %v), want (%q, nil)", got, err, "look around")
	}
	if _, err := failSvc.ExpandUser(ctx, id, "{{user}} waves"); !errors.Is(err, wantErr) {
		t.Fatalf("ExpandUser error = %v, want %v", err, wantErr)
	}
}
