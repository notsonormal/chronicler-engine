package ports

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const DefaultLLMMessagesLimit = 50

// Versions are numbered 1..N with no gaps. Never edit a shipped step: a database that already
// ran it does not run it again.
type Migration struct {
	Version int
	Name    string
	SQL     string
}

type Shipped struct {
	Worlds          []world.World
	Characters      []world.Character
	Personas        []world.Persona
	Presets         []preset.Preset
	DefaultSettings settings.Settings
}

type Options struct {
	Shipped Shipped
	// Runs once per committed write after Open succeeds.
	OnCommit func()
	Clock    func() time.Time
	Log      *slog.Logger
}

// Callbacks must not call back into Store.
type GameTx interface {
	Game() (story.Game, error)
	// Oldest-first, with Swipes in index order.
	Story() ([]story.Message, error)
	Dock() (story.Dock, error)
	RewriteChats() (map[ident.MessageID]story.RewriteChat, error)
	MemoryEntries() ([]story.MemoryEntry, error)

	SaveText(entries ...story.NewMessage) ([]ident.MessageID, error)
	AddSwipe(msgID ident.MessageID, swipe story.NewSwipe) (int, error)
	AddEvent(msg story.NewMessage) (ident.MessageID, error)
	SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error
	EditMessage(msgID ident.MessageID, text string) error
	SwitchSwipe(msgID ident.MessageID, swipeIndex int) error
	DeleteLast() error
	SetFailure(line *failure.Failure) error
	SetDock(dock story.Dock) error
	UpdateGameSettings(displayName string, settings story.GameSettings) error

	AddChatRequest(msgID ident.MessageID, text string) (ident.RequestID, error)
	StoreDraft(msgID ident.MessageID, reqID ident.RequestID, text string) (ident.DraftID, error)
	ShowDraft(msgID ident.MessageID, reqID ident.RequestID, draftIndex int) error
	UseDraft(msgID ident.MessageID, draftID ident.DraftID) (int, error)
	RemoveChatRequest(msgID ident.MessageID, reqID ident.RequestID) error

	SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error)
	SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error)
	SaveManualCardChange(change story.NewCardChange) (ident.CardChangeID, error)
}

// All methods are safe for concurrent use.
type Store interface {
	Close() error

	Update(ctx context.Context, gameID ident.GameID, fn func(GameTx) error) error

	Worlds(ctx context.Context) ([]world.World, error)
	World(ctx context.Context, key ident.WorldKey) (world.World, error)
	CreateWorld(ctx context.Context, w world.WorldMeta) error
	SaveWorld(ctx context.Context, w world.WorldMeta) error
	SaveTriggers(ctx context.Context, worldKey ident.WorldKey, triggers []world.Trigger) error
	ImportWorld(ctx context.Context, imp WorldImport) error
	DeleteWorld(ctx context.Context, key ident.WorldKey) error

	Characters(ctx context.Context, worldKey ident.WorldKey) ([]world.Character, error)
	Character(ctx context.Context, worldKey ident.WorldKey, id ident.CharacterID) (world.Character, error)
	SaveCharacter(ctx context.Context, c world.Character) error
	DeleteCharacter(ctx context.Context, worldKey ident.WorldKey, id ident.CharacterID) error

	Personas(ctx context.Context) ([]world.Persona, error)
	Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error)
	SavePersona(ctx context.Context, p world.Persona) error
	DeletePersona(ctx context.Context, key ident.PersonaKey) error

	Presets(ctx context.Context) ([]preset.Preset, error)
	Preset(ctx context.Context, id ident.PresetID) (preset.Preset, error)
	SavePreset(ctx context.Context, p preset.Preset) error
	DeletePreset(ctx context.Context, id ident.PresetID) error

	Settings(ctx context.Context) (settings.Settings, error)
	SaveSettings(ctx context.Context, s settings.Settings) error
	DeleteConnection(ctx context.Context, id ident.ConnectionID) error
	SetModeDefault(ctx context.Context, mode world.NarratorMode, presetID ident.PresetID) error

	ActiveGame(ctx context.Context) (ident.GameID, bool, error)
	SetActiveGame(ctx context.Context, id ident.GameID) error
	Game(ctx context.Context, id ident.GameID) (story.Game, error)
	ListSavedGames(ctx context.Context, exclude *ident.GameID, page, pageSize int) (story.GamePage, error)
	ListAllGameIDs(ctx context.Context) ([]ident.GameID, error)
	CreateGame(ctx context.Context, g story.NewGame) (ident.GameID, error)
	ResetGame(ctx context.Context, id ident.GameID, newName string) (ident.GameID, error)
	DeleteGame(ctx context.Context, id ident.GameID) error

	Story(ctx context.Context, id ident.GameID) ([]story.Message, error)
	Dock(ctx context.Context, id ident.GameID) (story.Dock, error)
	RewriteChats(ctx context.Context, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error)
	MemoryEntries(ctx context.Context, id ident.GameID) ([]story.MemoryEntry, error)
	CardChanges(ctx context.Context, id ident.GameID) ([]story.CardChange, error)

	RecordCall(ctx context.Context, msg story.LLMMessage) (int64, error)
	LLMMessage(ctx context.Context, id int64) (story.LLMMessage, error)
	ListLLMMessages(ctx context.Context, gameFilter *ident.GameID, limit int) ([]story.LLMMessage, error)
	ListAllLLMMessages(ctx context.Context) ([]story.LLMMessage, error)
	NewestPerRole(ctx context.Context) (map[failure.Role]story.LLMMessage, error)
	PruneLLMMessages(ctx context.Context, keepPerGame int) (int, error)
	PurgeLLMPrompts(ctx context.Context, sanitizeError func(string) string) (int, error)

	PutImage(ctx context.Context, img world.Image) error
	Image(ctx context.Context, hash string) (world.Image, error)
	DeleteImage(ctx context.Context, hash string) error
	ListImageHashes(ctx context.Context) ([]string, error)

	GameRecords(ctx context.Context, id ident.GameID) (GameRecords, error)
	GameFileRecords(ctx context.Context, id ident.GameID) (GameFileRecords, error)
	// Sets the imported Game as the active Game.
	ImportGame(ctx context.Context, imp GameImport) (ident.GameID, error)
}

func SanitizePurgedError(errText string, fn func(string) string) string {
	if errText == "" {
		return ""
	}
	var next string
	if fn != nil {
		next = fn(errText)
	}
	if next == "" {
		return "LLM call failed"
	}
	return next
}

type GameRecords struct {
	Game    story.Game
	World   world.World
	Persona world.Persona
	// Ordered by ID ascending.
	Characters []world.Character
	Settings   settings.Settings
	Presets    []preset.Preset
	Story      []story.Message
	// Every Swipe's entries, ordered by Message, Swipe, Position, then ID.
	MemoryEntries []story.MemoryEntry
	// Every Swipe's and unowned changes, ordered by CreatedAt, then ID.
	CardChanges []story.CardChange
	// Ordered by ID ascending.
	LLMMessages []story.LLMMessage
}

type WorldImport struct {
	World      world.World
	Characters []world.Character
	Personas   []world.Persona
	Images     []world.Image
}

func (imp WorldImport) Validate() error {
	if imp.World.Key == "" {
		return fmt.Errorf("%w: world key is empty", errtext.ErrInvalidInput)
	}
	seenChars := make(map[ident.CharacterID]bool, len(imp.Characters))
	for _, ch := range imp.Characters {
		if ch.ID == "" || ch.WorldKey != imp.World.Key {
			return fmt.Errorf("%w: character needs the imported world key and an id", errtext.ErrInvalidInput)
		}
		if seenChars[ch.ID] {
			return fmt.Errorf("%w: duplicate character %q", errtext.ErrInvalidInput, ch.ID)
		}
		seenChars[ch.ID] = true
	}
	seenPers := make(map[ident.PersonaKey]bool, len(imp.Personas))
	for _, p := range imp.Personas {
		if p.Key == "" || p.WorldKey != imp.World.Key {
			return fmt.Errorf("%w: persona needs the imported world key and a key", errtext.ErrInvalidInput)
		}
		if seenPers[p.Key] {
			return fmt.Errorf("%w: duplicate persona %q", errtext.ErrInvalidInput, p.Key)
		}
		seenPers[p.Key] = true
	}
	for _, img := range imp.Images {
		if err := img.Validate(); err != nil {
			return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
	}
	return nil
}

func InitialGame(ctx context.Context, s Store) (ident.GameID, bool, error) {
	id, ok, err := s.ActiveGame(ctx)
	if err == nil && ok {
		return id, true, nil
	}
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return 0, false, err
	}
	page, err := s.ListSavedGames(ctx, nil, 1, 1)
	if err != nil || len(page.Items) == 0 {
		return 0, false, err
	}
	return page.Items[0].ID, true, nil
}

func GameExists(ctx context.Context, s Store, id ident.GameID) (bool, error) {
	if _, err := s.Game(ctx, id); err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
