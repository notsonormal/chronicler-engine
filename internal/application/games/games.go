package games

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

type InvalidError struct{ Reason string }

func (e *InvalidError) Error() string { return e.Reason }

type CreateGuard interface {
	HoldGameCreate(create func() (jobspec.GameID, error)) (jobspec.GameID, error)
	HoldGameExport(id jobspec.GameID, fn func() error) (busy bool, err error)
}

type Service struct {
	store        ports.Store
	clock        ports.Clock
	guard        CreateGuard
	log          *slog.Logger
	codec        GameFileCodec
	staticImages catalogue.StaticImageReader
}

func New(store ports.Store, clock ports.Clock, guard CreateGuard, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{store: store, clock: clock, guard: guard, log: log}
}

func (s *Service) WithGameFiles(codec GameFileCodec, staticImages catalogue.StaticImageReader) *Service {
	s.codec = codec
	s.staticImages = staticImages
	return s
}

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

func (s *Service) Initial(ctx context.Context) (ident.GameID, bool, error) {
	return ports.ResolveInitialGame(ctx, s.store)
}

func (s *Service) Exists(ctx context.Context, id ident.GameID) (bool, error) {
	return ports.GameExists(ctx, s.store, id)
}

type CreateRequest struct {
	WorldKey    ident.WorldKey
	PersonaKey  ident.PersonaKey
	DisplayName string
	Settings    *story.GameSettings
}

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
	if stops := worldcheck.Stops(w); len(stops) > 0 {
		return 0, &InvalidError{fmt.Sprintf("The World '%s' cannot be played yet. %s", w.Name, stops[0].Text)}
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
		var normErr error
		if sent, normErr = sent.NormalizeAndCheck(); normErr != nil {
			return 0, &InvalidError{normErr.Error()}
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

const DefaultWorldKey ident.WorldKey = "death_flag"

func MissingWorldError(worldKey ident.WorldKey, worlds []world.World) error {
	keys := make([]string, len(worlds))
	for i, w := range worlds {
		keys[i] = string(w.Key)
	}
	available := "none"
	if len(keys) > 0 {
		available = strings.Join(keys, ", ")
	}
	return fmt.Errorf("the World %q does not exist; the Worlds that exist are: %s; pass -world with the key of one of them", worldKey, available)
}

func RequireShippedWorld(worlds []world.World, worldKey ident.WorldKey) error {
	if worldKey == "" {
		worldKey = DefaultWorldKey
	}
	for _, w := range worlds {
		if w.Key == worldKey {
			return nil
		}
	}
	return MissingWorldError(worldKey, worlds)
}

func (s *Service) Boot(ctx context.Context, worldKey ident.WorldKey, personaKey ident.PersonaKey) (ident.GameID, error) {
	// Saved Games are read lazily so a damaged save cannot block a healthy Initial Game.
	seen := map[ident.GameID]bool{}
	for _, candidates := range []func(context.Context) ([]story.Game, error){s.initialGame, s.savedGames} {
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
				return g.ID, s.store.SetInitialGame(ctx, g.ID)
			}
		}
	}
	return s.newBootGame(ctx, worldKey, personaKey)
}

func (s *Service) initialGame(ctx context.Context) ([]story.Game, error) {
	id, ok, err := s.store.InitialGame(ctx)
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
		worldKey = DefaultWorldKey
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
	return MissingWorldError(worldKey, all)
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
