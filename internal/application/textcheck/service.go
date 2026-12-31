// Package textcheck checks a typed Action before it is sent, and offers a corrected text when the
// checker finds issues.
package textcheck

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/action"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
)

type Issue struct {
	Kind    string
	Message string
}

type Preview struct {
	Original  string
	Corrected string
	Issues    []Issue
}

type Decision struct {
	Preview *Preview
	Action  action.Action
}

type Service struct {
	store              ports.Store
	checker            ports.TextChecker
	log                *slog.Logger
	browserStorageMode bool
}

func New(store ports.Store, checker ports.TextChecker, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{store: store, checker: checker, log: log}
}

func (s *Service) WithBrowserStorageMode(enabled bool) *Service {
	s.browserStorageMode = enabled
	return s
}

// Parse trimmed before ReplaceUserPlaceholder so a Persona name cannot turn free text into an engine command.
func (s *Service) BeforeSend(ctx context.Context, gameID ident.GameID, command string) (Decision, error) {
	trimmed := strings.TrimSpace(command)
	parsed := action.Parse(trimmed)
	if trimmed == "" || parsed.IsEngineCommand() {
		return Decision{Action: parsed}, nil
	}

	cfg, err := s.store.Settings(ctx)
	if err != nil {
		s.log.Error("failed to read settings for text check", "err", err)
		return Decision{Action: parsed}, nil
	}
	if !cfg.TextCheck.Mode.Enabled() {
		return Decision{Action: parsed}, nil
	}
	if s.browserStorageMode {
		return Decision{}, fmt.Errorf("%w: Text check is unavailable in browser storage mode", errtext.ErrInvalidInput)
	}
	if s.checker == nil {
		return Decision{Action: parsed}, nil
	}

	personaName, ignoredNames := s.gameNames(ctx, gameID)
	checkedText := preset.ReplaceUserPlaceholder(trimmed, personaName)
	ignored := slices.Concat(cfg.TextCheck.IgnoredWords, ignoredNames)

	res, err := s.checker.Check(ctx, checkedText, cfg.TextCheck.Mode, ignored)
	if err != nil {
		return Decision{}, err
	}
	if len(res.Issues) == 0 {
		return Decision{Action: parsed}, nil
	}
	issues := make([]Issue, len(res.Issues))
	for i, iss := range res.Issues {
		issues[i] = Issue{
			Kind:    string(iss.Kind),
			Message: iss.Message,
		}
	}
	preview := Preview{
		Original:  res.Original,
		Corrected: res.Corrected,
		Issues:    issues,
	}
	return Decision{Preview: &preview, Action: parsed}, nil
}

func (s *Service) gameNames(ctx context.Context, gameID ident.GameID) (personaName string, ignored []string) {
	game, err := s.store.Game(ctx, gameID)
	if err != nil {
		s.log.Error("failed to read game for text check names", "game_id", gameID, "err", err)
		return "", nil
	}
	if p, perr := s.store.Persona(ctx, game.PersonaKey); perr == nil {
		personaName = p.Name
		ignored = append(ignored, p.Name)
	} else {
		s.log.Error("failed to read persona for text check names", "game_id", gameID, "err", perr)
	}
	if w, werr := s.store.World(ctx, game.WorldKey); werr == nil {
		ignored = append(ignored, w.Name)
		for _, room := range w.Map.Rooms() {
			ignored = append(ignored, room.Name)
		}
	} else {
		s.log.Error("failed to read world for text check names", "game_id", gameID, "err", werr)
	}
	if chars, cerr := s.store.Characters(ctx, game.WorldKey); cerr == nil {
		for _, ch := range chars {
			ignored = append(ignored, ch.Name)
		}
	} else {
		s.log.Error("failed to read characters for text check names", "game_id", gameID, "err", cerr)
	}
	if msgs, merr := s.store.Story(ctx, gameID); merr == nil {
		if len(msgs) > 0 {
			last := msgs[len(msgs)-1]
			if last.ActiveSwipeIndex >= 0 && last.ActiveSwipeIndex < len(last.Swipes) {
				for _, room := range last.Swipes[last.ActiveSwipeIndex].State.AddedRooms {
					ignored = append(ignored, room.Name)
				}
			}
		}
	} else {
		s.log.Error("failed to read story for text check room names", "game_id", gameID, "err", merr)
	}
	return personaName, ignored
}
