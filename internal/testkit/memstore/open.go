package memstore

import (
	"context"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type tombKey struct {
	kind  string
	scope string
	id    string
}

type charKey struct {
	world ident.WorldKey
	id    ident.CharacterID
}

type memStore struct {
	clock         func() time.Time
	onCommit      func()
	onStoryCommit func()

	// Shipped resources are cloned once at Open and never mutated afterwards.
	shippedWorlds   map[ident.WorldKey]world.World
	shippedChars    map[ident.WorldKey]map[ident.CharacterID]world.Character
	shippedPersonas map[ident.PersonaKey]world.Persona
	shippedPresets  map[ident.PresetID]preset.Preset

	mu          sync.RWMutex
	worlds      map[ident.WorldKey]world.World
	chars       map[charKey]world.Character
	personas    map[ident.PersonaKey]world.Persona
	presets     map[ident.PresetID]preset.Preset
	tombstones  map[tombKey]bool
	images      map[string]world.Image
	imageOrder  []string
	hasSettings bool
	settings    settings.Settings
	games       *playEngine
	llmMessages []story.LLMMessage
	nextLLMID   int64
}

var _ ports.Store = (*memStore)(nil)

func Open(opts ports.Options) (ports.Store, error) {
	if def := opts.Shipped.DefaultSettings; !def.IsZero() {
		if err := def.Check(); err != nil {
			return nil, bad("the default Settings: %v", err)
		}
	}
	clock := opts.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	s := &memStore{
		clock:           clock,
		onCommit:        opts.OnCommit,
		onStoryCommit:   opts.OnStoryCommit,
		shippedWorlds:   make(map[ident.WorldKey]world.World, len(opts.Shipped.Worlds)),
		shippedChars:    map[ident.WorldKey]map[ident.CharacterID]world.Character{},
		shippedPersonas: make(map[ident.PersonaKey]world.Persona, len(opts.Shipped.Personas)),
		shippedPresets:  make(map[ident.PresetID]preset.Preset, len(opts.Shipped.Presets)),
		worlds:          map[ident.WorldKey]world.World{},
		chars:           map[charKey]world.Character{},
		personas:        map[ident.PersonaKey]world.Persona{},
		presets:         map[ident.PresetID]preset.Preset{},
		tombstones:      map[tombKey]bool{},
		images:          map[string]world.Image{},
	}
	s.games = newPlayEngine(s.now)
	for _, w := range opts.Shipped.Worlds {
		s.shippedWorlds[w.Key] = w.Clone()
	}
	for _, ch := range opts.Shipped.Characters {
		m := s.shippedChars[ch.WorldKey]
		if m == nil {
			m = map[ident.CharacterID]world.Character{}
			s.shippedChars[ch.WorldKey] = m
		}
		m[ch.ID] = ch.Clone()
	}
	for _, p := range opts.Shipped.Personas {
		s.shippedPersonas[p.Key] = p.Clone()
	}
	for _, p := range opts.Shipped.Presets {
		cp := p.Clone()
		cp.IsDefault = true
		s.shippedPresets[cp.ID] = cp
	}
	if len(opts.Shipped.DefaultSettings.Connections) > 0 {
		s.settings = normalizedSettings(opts.Shipped.DefaultSettings)
		s.hasSettings = true
	}
	return s, nil
}

func (s *memStore) Close() error { return nil }

func (s *memStore) now() time.Time { return normTime(s.clock()) }

func (s *memStore) notify(changed, storyChanged bool) {
	if storyChanged && s.onStoryCommit != nil {
		s.onStoryCommit()
	}
	if changed && s.onCommit != nil {
		s.onCommit()
	}
}

func (s *memStore) write(fn func() (bool, error)) error {
	s.mu.Lock()
	changed, err := fn()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	s.notify(changed, false)
	return nil
}

func (s *memStore) writeStory(fn func() (bool, error)) error {
	s.mu.Lock()
	changed, err := fn()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	s.notify(changed, changed)
	return nil
}

func (s *memStore) Update(_ context.Context, gameID ident.GameID, fn func(ports.GameTx) error) error {
	s.mu.Lock()
	tx, err := s.games.BeginTx(gameID)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	tx.checkSlot = s.checkPresetSlotLocked
	committed := false
	defer func() {
		if !committed {
			s.mu.Unlock()
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	storyMutated := tx.storyMutated
	mutated := tx.Commit()
	committed = true
	s.mu.Unlock()
	s.notify(mutated, storyMutated)
	return nil
}
