package catalogue

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type WorldDetails struct {
	World      world.World
	Characters []world.Character
}

type Worlds struct {
	store ports.Store
}

func NewWorlds(store ports.Store) *Worlds {
	return &Worlds{store: store}
}

func (s *Worlds) ListDetails(ctx context.Context) ([]WorldDetails, error) {
	worlds, err := s.store.Worlds(ctx)
	if err != nil {
		return nil, err
	}
	details := make([]WorldDetails, 0, len(worlds))
	for _, w := range worlds {
		chars, err := s.store.Characters(ctx, w.Key)
		if errors.Is(err, errtext.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		details = append(details, WorldDetails{World: w, Characters: chars})
	}
	return details, nil
}

func (s *Worlds) Get(ctx context.Context, key ident.WorldKey) (world.World, error) {
	w, err := s.store.World(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.World{}, worldNotFound(key)
	}
	return w, err
}

func (s *Worlds) Details(ctx context.Context, key ident.WorldKey) (WorldDetails, error) {
	w, err := s.Get(ctx, key)
	if err != nil {
		return WorldDetails{}, err
	}
	chars, err := s.store.Characters(ctx, w.Key)
	if err != nil {
		return WorldDetails{}, err
	}
	return WorldDetails{World: w, Characters: chars}, nil
}

// Create atomically stores a new World when its key is non-empty, not tombstoned, and not already
// visible. A key already in use fails with errtext.ErrDuplicateName; a key reserved by deleting a
// shipped World fails with errtext.ErrKeyReserved.
func (s *Worlds) Create(ctx context.Context, meta world.WorldMeta) error {
	if meta.Key == "" {
		return invalid("World key cannot be empty")
	}
	meta.DefaultScenarioID = ""
	if err := s.store.CreateWorld(ctx, meta); err != nil {
		if errors.Is(err, errtext.ErrDuplicateName) {
			return fmt.Errorf("%w: A world with key '%s' already exists", errtext.ErrDuplicateName, meta.Key)
		}
		if errors.Is(err, errtext.ErrKeyReserved) {
			return fmt.Errorf("%w: World key '%s' was deleted and cannot be reused", errtext.ErrKeyReserved, meta.Key)
		}
		return err
	}
	return nil
}

// Update saves a World's metadata, Map and Scenarios while preserving its stored Triggers,
// Lorebook, Objectives and (when still present in meta.Scenarios) DefaultScenarioID.
func (s *Worlds) Update(ctx context.Context, key ident.WorldKey, meta world.WorldMeta) error {
	return editWorld(ctx, s.store, key, func(w *world.World) error {
		meta.Key = key
		meta.DefaultScenarioID = ""
		if slices.ContainsFunc(meta.Scenarios, func(sc world.Scenario) bool { return sc.ID == w.DefaultScenarioID }) {
			meta.DefaultScenarioID = w.DefaultScenarioID
		}
		w.WorldMeta = meta
		return nil
	})
}

// editWorld runs edit on the stored World and saves the result as one write. A World that is not
// there, or that was deleted, is "not found".
func editWorld(ctx context.Context, store ports.Store, key ident.WorldKey, edit func(*world.World) error) error {
	found := false
	err := store.UpdateWorld(ctx, key, func(w *world.World) error {
		found = true
		return edit(w)
	})
	if !found && (errors.Is(err, errtext.ErrNotFound) || errors.Is(err, errtext.ErrKeyReserved)) {
		return worldNotFound(key)
	}
	return err
}

// An unknown key is a no-op. When Games still use the World, the returned error wraps
// errtext.ErrInUse.
func (s *Worlds) Delete(ctx context.Context, key ident.WorldKey) error {
	err := s.store.DeleteWorld(ctx, key)
	if err == nil || errors.Is(err, errtext.ErrNotFound) {
		return nil
	}
	if errors.Is(err, errtext.ErrInUse) {
		counts, cerr := s.GamesPerWorld(ctx)
		if cerr != nil {
			return cerr
		}
		n := counts[key]
		noun := "games"
		if n == 1 {
			noun = "game"
		}
		return fmt.Errorf("%w: Cannot delete world with %d %s", errtext.ErrInUse, n, noun)
	}
	return err
}

func (s *Worlds) GamesPerWorld(ctx context.Context) (map[ident.WorldKey]int, error) {
	ids, err := s.store.ListAllGameIDs(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[ident.WorldKey]int)
	for _, id := range ids {
		g, err := s.store.Game(ctx, id)
		if err != nil {
			return nil, err
		}
		counts[g.WorldKey]++
	}
	return counts, nil
}
