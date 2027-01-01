package catalogue

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type WorldDetails struct {
	World      world.World
	Characters []world.Character
}

type Worlds struct {
	store        ports.Store
	past         *pastVersions
	codec        WorldFileCodec
	staticImages StaticImageReader
}

func NewWorlds(store ports.Store) *Worlds {
	return &Worlds{store: store, past: newPastVersions()}
}

func (s *Worlds) WithWorldFiles(codec WorldFileCodec, staticImages StaticImageReader) *Worlds {
	s.codec = codec
	s.staticImages = staticImages
	return s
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

func (s *Worlds) Create(ctx context.Context, meta world.WorldMeta) error {
	if _, err := world.ValidateCardKey(string(meta.Key), "World"); err != nil {
		return invalid(err.Error())
	}
	if err := s.checkSystemPreset(ctx, meta.SystemPreset, meta.NarratorMode); err != nil {
		return err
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

func (s *Worlds) Update(ctx context.Context, key ident.WorldKey, meta world.WorldMeta) error {
	current, err := s.Get(ctx, key)
	if err != nil {
		return err
	}
	if meta.SystemPreset != current.SystemPreset || meta.NarratorMode != current.NarratorMode {
		if err := s.checkSystemPreset(ctx, meta.SystemPreset, meta.NarratorMode); err != nil {
			return err
		}
	}
	return s.edit(ctx, key, func(w *world.World) error {
		meta.Key = key
		meta.DefaultScenarioID = ""
		if slices.ContainsFunc(meta.Scenarios, func(sc world.Scenario) bool { return sc.ID == w.DefaultScenarioID }) {
			meta.DefaultScenarioID = w.DefaultScenarioID
		}
		w.WorldMeta = meta
		return nil
	})
}

func (s *Worlds) checkSystemPreset(ctx context.Context, id ident.PresetID, mode world.NarratorMode) error {
	if id == "" {
		return nil
	}
	p, err := s.store.Preset(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return fmt.Errorf("%w: Preset not found: %s", errtext.ErrNotFound, id)
	}
	if err != nil {
		return err
	}
	return p.CheckSlot(preset.System, mode)
}

func (s *Worlds) Delete(ctx context.Context, key ident.WorldKey) error {
	s.past.editing.Lock()
	defer s.past.editing.Unlock()
	err := s.store.DeleteWorld(ctx, key)
	if err == nil {
		s.past.forget(key)
	}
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
