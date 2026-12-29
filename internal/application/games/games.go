// Package games holds the active Game and the lifecycle operations of a Game: create, boot,
// Save of Game settings, Room change, and saved-Game paging.
package games

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// InvalidError is a request that the engine cannot use: the cause is the text for the
// client, and the HTTP adapter answers it with 400.
type InvalidError struct{ Reason string }

func (e *InvalidError) Error() string { return e.Reason }

// CreateGuard runs the create of a Game with no request of the Job engine between its steps.
type CreateGuard interface {
	HoldGameCreate(create func() (jobspec.GameID, error)) (jobspec.GameID, error)
}

// Service manages Game lifecycle operations and reading the persisted active Game.
type Service struct {
	store ports.Store
	clock ports.Clock
	guard CreateGuard
	log   *slog.Logger
}

// New constructs a Service. Pass a non-nil CreateGuard (implemented by *jobs.Engine) whenever
// Game creation must serialize against running Jobs. A nil log discards.
func New(store ports.Store, clock ports.Clock, guard CreateGuard, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{store: store, clock: clock, guard: guard, log: log}
}

// ExpandUser replaces `{{user}}` placeholders in text with the Game's Persona name.
// When text contains no `{{user}}` placeholder, no store read is performed.
func (s *Service) ExpandUser(ctx context.Context, id ident.GameID, text string) (string, error) {
	if !strings.Contains(text, "{{user}}") {
		return text, nil
	}
	g, err := s.store.Game(ctx, id)
	if err != nil {
		return "", err
	}
	p, err := s.store.Persona(ctx, g.PersonaKey)
	if err != nil {
		return "", err
	}
	return preset.ReplaceUserPlaceholder(text, p.Name), nil
}

// Initial chooses the initial Game when a tab names none, falling back to the newest saved
// Game when no stored active pointer is set.
func (s *Service) Initial(ctx context.Context) (ident.GameID, bool) {
	id, ok, err := ports.InitialGame(ctx, s.store)
	if err != nil {
		return 0, false
	}
	return id, ok
}

// Exists reports whether id names a stored Game.
func (s *Service) Exists(ctx context.Context, id ident.GameID) (bool, error) {
	return ports.GameExists(ctx, s.store, id)
}

// CreateRequest is the Games tab's form, reduced to what the slice reads.
type CreateRequest struct {
	WorldKey    ident.WorldKey
	PersonaKey  ident.PersonaKey
	DisplayName string
	// Settings are the Game settings that the player chose; nil starts from the World's.
	Settings *story.GameSettings
}

// Create makes a Game with the opening Message of the World's default Scenario and makes
// it the active Game.
func (s *Service) Create(ctx context.Context, req CreateRequest) (ident.GameID, error) {
	w, err := s.store.World(ctx, req.WorldKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return 0, &InvalidError{"World not found"}
	}
	if err != nil {
		return 0, err
	}
	persona, err := s.store.Persona(ctx, req.PersonaKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return 0, &InvalidError{"Persona not found"}
	}
	if err != nil {
		return 0, err
	}
	if !persona.FitsWorld(w.Key) {
		return 0, &InvalidError{fmt.Sprintf("Persona '%s' belongs to another World and cannot play in '%s'", persona.Name, w.Name)}
	}
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return 0, err
	}
	bundle, ok := cfg.PresetsOf(w.NarratorMode)
	if !ok {
		return 0, &InvalidError{"The Game settings are incomplete"}
	}
	chosen := story.SettingsOf(w, bundle)
	if req.Settings != nil {
		sent := *req.Settings
		if sent.Presets.ObjectiveCheck == "" {
			sent.Presets.ObjectiveCheck = settings.DefaultObjectiveCheckPreset
		}
		unusable, err := presets.Unusable(ctx, s.store, chosen, sent)
		if err != nil {
			return 0, err
		}
		if unusable != "" {
			return 0, &InvalidError{unusable}
		}
		chosen = sent
	}
	var id ident.GameID
	create := func() (jobspec.GameID, error) {
		names, err := s.gameNames(ctx)
		if err != nil {
			return 0, err
		}
		now := s.clock.Now()
		name := story.GenerateName(w.Name, names, now)
		display, hasDisplay := story.ParseDisplayName(req.DisplayName)
		if !hasDisplay {
			display = story.DefaultDisplayName(name)
		}
		// CreateGame persists the opening Message, dock, and active Game pointer atomically.
		created, err := s.store.CreateGame(ctx, story.NewGame{
			WorldKey: w.Key, PersonaKey: persona.Key,
			Name: name, DisplayName: display,
			Settings: chosen,
		})
		if err != nil {
			if errors.Is(err, errtext.ErrNotFound) || errors.Is(err, errtext.ErrPresetModeNotAllowed) {
				return 0, &InvalidError{err.Error()}
			}
			return 0, err
		}
		id = created
		return created, nil
	}
	if s.guard != nil {
		_, err = s.guard.HoldGameCreate(create)
	} else {
		_, err = create()
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Service) gameNames(ctx context.Context) ([]string, error) {
	ids, err := s.store.ListAllGameIDs(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		g, err := s.store.Game(ctx, id)
		if err != nil {
			return nil, err
		}
		names = append(names, g.Name)
	}
	return names, nil
}

// defaultWorldKey is the World of a new Game when the start names no World.
const defaultWorldKey ident.WorldKey = "death_flag"

// Boot makes a Game active and returns it. It tries the active Game, then the saved Games newest
// first, and takes the first whose World and Persona exist; a named worldKey leaves out the Games
// of other Worlds. When none opens, it makes a new Game in worldKey, else in defaultWorldKey, with
// the requested Persona, else the first Persona of the World by key, else the first free Persona.
func (s *Service) Boot(ctx context.Context, worldKey ident.WorldKey, personaKey ident.PersonaKey) (ident.GameID, error) {
	// The saved Games are read only when the active one does not open, so a damaged saved Game
	// cannot stop the start of a healthy active one.
	seen := map[ident.GameID]bool{}
	for _, candidates := range []func(context.Context) ([]story.Game, error){s.activeGame, s.savedGames} {
		list, err := candidates(ctx)
		if err != nil {
			return 0, err
		}
		for _, g := range list {
			if seen[g.ID] {
				continue
			}
			seen[g.ID] = true
			if worldKey != "" && g.WorldKey != worldKey {
				continue
			}
			ok, err := s.openable(ctx, g)
			if err != nil {
				return 0, err
			}
			if ok {
				return g.ID, s.store.SetActiveGame(ctx, g.ID)
			}
		}
	}
	return s.newBootGame(ctx, worldKey, personaKey)
}

func (s *Service) activeGame(ctx context.Context) ([]story.Game, error) {
	id, ok, err := s.store.ActiveGame(ctx)
	if err != nil || !ok {
		return nil, err
	}
	g, err := s.store.Game(ctx, id)
	if err != nil {
		return nil, err
	}
	return []story.Game{g}, nil
}

func (s *Service) savedGames(ctx context.Context) ([]story.Game, error) {
	page, err := s.store.ListSavedGames(ctx, nil, 1, 1_000_000)
	return page.Items, err
}

// openable reports whether the World and the Persona of g exist: without one of them the page
// cannot show the Game. Only a missing record skips g; any other read error stops the start.
func (s *Service) openable(ctx context.Context, g story.Game) (bool, error) {
	if _, err := s.store.World(ctx, g.WorldKey); errors.Is(err, errtext.ErrNotFound) {
		s.log.Warn("skipping a Game whose World is missing", "game", g.ID, "game_name", g.Name, "world_key", g.WorldKey)
		return false, nil
	} else if err != nil {
		return false, err
	}
	if _, err := s.store.Persona(ctx, g.PersonaKey); errors.Is(err, errtext.ErrNotFound) {
		s.log.Warn("skipping a Game whose Persona is missing", "game", g.ID, "game_name", g.Name, "persona_key", g.PersonaKey)
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) newBootGame(ctx context.Context, worldKey ident.WorldKey, personaKey ident.PersonaKey) (ident.GameID, error) {
	if worldKey == "" {
		worldKey = defaultWorldKey
	}
	if _, err := s.store.World(ctx, worldKey); err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			return 0, s.missingWorldError(ctx, worldKey)
		}
		return 0, err
	}
	persona, err := s.bootPersona(ctx, worldKey, personaKey)
	if err != nil {
		return 0, err
	}
	return s.Create(ctx, CreateRequest{WorldKey: worldKey, PersonaKey: persona})
}

func (s *Service) missingWorldError(ctx context.Context, worldKey ident.WorldKey) error {
	all, err := s.store.Worlds(ctx)
	if err != nil {
		return err
	}
	keys := make([]string, len(all))
	for i, w := range all {
		keys[i] = string(w.Key)
	}
	available := "none"
	if len(keys) > 0 {
		available = strings.Join(keys, ", ")
	}
	return fmt.Errorf("the World %q does not exist; the Worlds that exist are: %s; pass -world with the key of one of them", worldKey, available)
}

func (s *Service) bootPersona(ctx context.Context, worldKey ident.WorldKey, requested ident.PersonaKey) (ident.PersonaKey, error) {
	if p, err := s.store.Persona(ctx, requested); err == nil && p.FitsWorld(worldKey) {
		return p.Key, nil
	} else if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return "", err
	}
	all, err := s.store.Personas(ctx)
	if err != nil {
		return "", err
	}
	for _, p := range all {
		if p.BelongsToWorld(worldKey) {
			return p.Key, nil
		}
	}
	for _, p := range all {
		if p.IsFree() {
			return p.Key, nil
		}
	}
	return "", fmt.Errorf("no Personas are available for the World %q", worldKey)
}
