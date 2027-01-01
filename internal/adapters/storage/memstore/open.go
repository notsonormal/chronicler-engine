package memstore

import (
	"context"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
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

// Shared read-only copy of shipped data so per-visitor stores do not duplicate it.
type ShippedCache struct {
	worlds          map[ident.WorldKey]world.World
	chars           map[ident.WorldKey]map[ident.CharacterID]world.Character
	personas        map[ident.PersonaKey]world.Persona
	presets         map[ident.PresetID]preset.Preset
	hasSettings     bool
	defaultSettings settings.Settings
}

func PrepareShipped(in ports.Shipped) (*ShippedCache, error) {
	if def := in.DefaultSettings; !def.IsZero() {
		if err := def.Check(); err != nil {
			return nil, bad("the default Settings: %v", err)
		}
		if err := def.CheckModeDefaults(settings.PresetLookup(in.Presets)); err != nil {
			return nil, bad("the default Settings: %v", err)
		}
	}
	c := &ShippedCache{
		worlds:   make(map[ident.WorldKey]world.World, len(in.Worlds)),
		chars:    map[ident.WorldKey]map[ident.CharacterID]world.Character{},
		personas: make(map[ident.PersonaKey]world.Persona, len(in.Personas)),
		presets:  make(map[ident.PresetID]preset.Preset, len(in.Presets)),
	}
	for _, w := range in.Worlds {
		c.worlds[w.Key] = w.Clone()
	}
	for _, ch := range in.Characters {
		m := c.chars[ch.WorldKey]
		if m == nil {
			m = map[ident.CharacterID]world.Character{}
			c.chars[ch.WorldKey] = m
		}
		m[ch.ID] = ch.Clone()
	}
	for _, p := range in.Personas {
		c.personas[p.Key] = p.Clone()
	}
	for _, p := range in.Presets {
		cp := p.Clone()
		cp.IsDefault = true
		c.presets[cp.ID] = cp
	}
	if !in.DefaultSettings.IsZero() {
		c.defaultSettings = normalizedSettings(in.DefaultSettings)
		c.hasSettings = true
	}
	return c, nil
}

type Config struct {
	Options                 ports.Options
	Shipped                 *ShippedCache
	MaxBytes                int64
	ForceStopStoringPrompts bool
}

type Store struct {
	*memStore
}

var _ ports.Store = (*Store)(nil)

type memStore struct {
	clock         func() time.Time
	onCommit      func()
	onStoryCommit func()
	maxBytes      int64

	shippedWorlds   map[ident.WorldKey]world.World
	shippedChars    map[ident.WorldKey]map[ident.CharacterID]world.Character
	shippedPersonas map[ident.PersonaKey]world.Persona
	shippedPresets  map[ident.PresetID]preset.Preset

	mu          sync.RWMutex
	dataVer     uint64
	worlds      map[ident.WorldKey]world.World
	chars       map[charKey]world.Character
	personas    map[ident.PersonaKey]world.Persona
	presets     map[ident.PresetID]preset.Preset
	tombstones  map[tombKey]bool
	images      map[string]world.Image
	histories   map[ident.WorldKey]world.History
	meters      map[ident.WorldKey]historyMeter
	imageOrder  []string
	hasSettings bool
	settings    settings.Settings
	games       *playEngine
	llmMessages []story.LLMMessage
	nextLLMID   int64

	imagesBytes   int64
	worldsBytes   int64
	charsBytes    int64
	personasBytes int64
	presetsBytes  int64
	settingsBytes int64
	gamesBytes    int64
	llmBytes      int64
	historyBytes  int64
}

var _ ports.Store = (*memStore)(nil)

func Open(opts ports.Options) (ports.Store, error) {
	return OpenWithConfig(Config{Options: opts})
}

func OpenWithConfig(cfg Config) (ports.Store, error) {
	st, err := OpenSnapshotStore(cfg)
	if err != nil {
		return nil, err
	}
	return st, nil
}

func OpenSnapshotStore(cfg Config) (*Store, error) {
	shipped := cfg.Shipped
	if shipped == nil {
		var err error
		shipped, err = PrepareShipped(cfg.Options.Shipped)
		if err != nil {
			return nil, err
		}
	}
	s := newStore(cfg, shipped)
	if shipped.hasSettings {
		s.settings = cloneSettings(shipped.defaultSettings)
		if cfg.ForceStopStoringPrompts {
			s.settings.StopStoringPrompts = true
		}
		s.hasSettings = true
		s.settingsBytes = settingsBytes(s.settings)
	}
	return &Store{memStore: s}, nil
}

// newStore gives a store that holds the shipped data and nothing else.
func newStore(cfg Config, shipped *ShippedCache) *memStore {
	clock := cfg.Options.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	s := &memStore{
		clock:           clock,
		onCommit:        cfg.Options.OnCommit,
		onStoryCommit:   cfg.Options.OnStoryCommit,
		maxBytes:        cfg.MaxBytes,
		shippedWorlds:   shipped.worlds,
		shippedChars:    shipped.chars,
		shippedPersonas: shipped.personas,
		shippedPresets:  shipped.presets,
		worlds:          map[ident.WorldKey]world.World{},
		chars:           map[charKey]world.Character{},
		personas:        map[ident.PersonaKey]world.Persona{},
		presets:         map[ident.PresetID]preset.Preset{},
		tombstones:      map[tombKey]bool{},
		images:          map[string]world.Image{},
		histories:       map[ident.WorldKey]world.History{},
	}
	s.games = newPlayEngine(s.now)
	return s
}

func (s *memStore) Close() error { return nil }

func (s *memStore) now() time.Time { return normTime(s.clock()) }

func (s *memStore) usedBytesLocked() int64 {
	return s.imagesBytes + s.worldsBytes + s.charsBytes + s.personasBytes +
		s.presetsBytes + s.settingsBytes + s.gamesBytes + s.llmBytes + s.historyBytes
}

func (s *memStore) notify(changed, storyChanged bool) {
	if storyChanged && s.onStoryCommit != nil {
		s.onStoryCommit()
	}
	if changed && s.onCommit != nil {
		s.onCommit()
	}
}

func (s *memStore) write(fn func() (bool, error)) error {
	return s.commit(func() (bool, bool, error) {
		changed, err := fn()
		return changed, false, err
	})
}

func (s *memStore) writeStory(fn func() (bool, error)) error {
	return s.commit(func() (bool, bool, error) {
		changed, err := fn()
		return changed, changed, err
	})
}

// commit runs fn under the write lock and calls the commit callbacks outside it. fn says whether it
// changed anything, and whether the story log can show the change.
func (s *memStore) commit(fn func() (changed, story bool, err error)) error {
	changed, story, err := s.locked(fn)
	if err != nil {
		return err
	}
	s.notify(changed, story)
	return nil
}

// locked unlocks in a defer: fn runs an edit of the caller, which can panic.
func (s *memStore) locked(fn func() (changed, story bool, err error)) (changed, story bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed, story, err = fn()
	if err == nil && changed {
		s.dataVer++
	}
	return changed, story, err
}

func (s *memStore) Update(_ context.Context, gameID ident.GameID, fn func(ports.GameTx) error) error {
	s.mu.Lock()
	tx, err := s.games.BeginTx(gameID)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	tx.lookupPreset = s.presetLookup(nil)
	tx.loadCards = func(wk ident.WorldKey, pk ident.PersonaKey) ([]world.Character, world.Persona, error) {
		if !s.worldVisibleLocked(wk) {
			return nil, world.Persona{}, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
		}
		chars := s.charactersLocked(wk)
		persona, err := s.personaLocked(pk)
		if err != nil {
			return nil, world.Persona{}, err
		}
		return chars, persona, nil
	}
	committed := false
	defer func() {
		if !committed {
			s.mu.Unlock()
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if tx.mutated {
		oldBytes := s.games.Games[gameID].bytes
		newBytes := gameRecBytes(tx.game)
		if err := s.checkLimitLocked(newBytes - oldBytes); err != nil {
			return err
		}
		tx.game.bytes = newBytes
		s.gamesBytes += newBytes - oldBytes
	}
	storyMutated := tx.storyMutated
	mutated := tx.Commit()
	if mutated {
		s.dataVer++
	}
	committed = true
	s.mu.Unlock()
	s.notify(mutated, storyMutated)
	return nil
}
