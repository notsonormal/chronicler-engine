package catalogue

import (
	"context"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// WorldDetails bundles a resolved World with its visible Characters.
type WorldDetails struct {
	World      world.World
	Characters []world.Character
}

// Worlds reads and mutates Worlds over ports.Store.
type Worlds struct {
	store        ports.Store
	codec        WorldFileCodec
	staticImages StaticImageReader
}

// NewWorlds constructs a Worlds catalogue service backed by store.
func NewWorlds(store ports.Store) *Worlds {
	return &Worlds{store: store}
}

// WithWorldFiles configures the zip World file codec and static image reader used by Export and Import.
func (s *Worlds) WithWorldFiles(codec WorldFileCodec, staticImages StaticImageReader) *Worlds {
	s.codec = codec
	s.staticImages = staticImages
	return s
}

// ListDetails returns all visible Worlds together with their visible Characters.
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

// Get returns a single visible World, wrapping missing entries with the World key.
func (s *Worlds) Get(ctx context.Context, key ident.WorldKey) (world.World, error) {
	w, err := s.store.World(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.World{}, worldNotFound(key)
	}
	return w, err
}

// Details returns one visible World and its visible Characters.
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
	existing, err := s.Get(ctx, key)
	if err != nil {
		return err
	}
	meta.Key = key
	meta.DefaultScenarioID = ""
	if existing.DefaultScenarioID != "" {
		for _, sc := range meta.Scenarios {
			if sc.ID == existing.DefaultScenarioID {
				meta.DefaultScenarioID = existing.DefaultScenarioID
				break
			}
		}
	}
	return s.store.SaveWorld(ctx, meta)
}

// Delete removes a World with no Games. Deleting an unknown key is a no-op.
// When Games still reference the World, the returned error wraps errtext.ErrInUse with a
// singular or plural Game count.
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

// GamesPerWorld counts stored Games grouped by WorldKey, failing if any Game cannot be read.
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
