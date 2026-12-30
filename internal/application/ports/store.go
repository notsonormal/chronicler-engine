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
	// OnCommit runs once after each committed Store write returned after Open succeeds. Nil is a no-op.
	OnCommit func()
	// OnStoryCommit runs once before OnCommit after committed Store writes that can change
	// rendered story-log output. Nil is a no-op.
	OnStoryCommit func()
	// Clock supplies UTC timestamps. Nil defaults to a clock returning time.Now().UTC().
	Clock func() time.Time
	// Log receives database lifecycle events. Nil discards.
	Log *slog.Logger
}

// StoryWindowQuery selects a contiguous slice of a Game's Messages ordered oldest-first.
// When FromID > 0, it selects Messages with ID >= FromID (and ID < BeforeID when BeforeID > 0),
// taking up to Limit oldest Messages when Limit > 0. When FromID == 0, it selects up to Limit
// newest Messages (with ID < BeforeID when BeforeID > 0), or all matching Messages when Limit <= 0.
type StoryWindowQuery struct {
	FromID   ident.MessageID
	BeforeID ident.MessageID
	Limit    int
}

type StoryWindow struct {
	Messages   []story.Message
	Total      int
	HasEarlier bool
}

// GameTx performs reads and atomic writes scoped to the single Game named by Store.Update.
// Returning a non-nil error rolls back every write in the transaction. A callback must not call
// back into Store.
type GameTx interface {
	Game() (story.Game, error)
	// Story reads all Messages of the Game oldest-first, each with its Swipes in index order.
	Story() ([]story.Message, error)
	Dock() (story.Dock, error)
	// RewriteChats reads the Rewrite chat of each Message's active Swipe. A Message whose
	// active Swipe has no requests is absent.
	RewriteChats() (map[ident.MessageID]story.RewriteChat, error)
	// MemoryEntries reads all Memory entries owned by the active Swipes of the Game's Messages.
	MemoryEntries() ([]story.MemoryEntry, error)
	// CardChanges reads all Card changes owned by the active Swipes of the Game's Messages.
	CardChanges() ([]story.CardChange, error)
	// HistoryCuts reads all History-cut records owned by the active Swipes of the Game's Messages.
	HistoryCuts() ([]story.HistoryCutRecord, error)
	// PlayerChanges reads all Player changes of the Game.
	PlayerChanges() ([]story.PlayerChange, error)

	// SaveText appends one or more Messages (each with one Swipe indexed 0) atomically and bumps
	// UpdatedAt. If any entry is a Narration, event Narration or opening Narration, it empties
	// the dock.
	SaveText(entries ...story.NewMessage) ([]ident.MessageID, error)
	// AddSwipe appends the next contiguous Swipe to msgID (which must be the last Message),
	// makes it active, bumps UpdatedAt, and empties the dock for Narration, event Narration or
	// opening Narration Messages. Returns the new Swipe index.
	AddSwipe(msgID ident.MessageID, swipe story.NewSwipe) (int, error)
	// AddEvent appends an event Narration Message with one Swipe, empties the dock and bumps
	// UpdatedAt.
	AddEvent(msg story.NewMessage) (ident.MessageID, error)
	// SaveSwipeState replaces the active Swipe's SwipeState on msgID and bumps UpdatedAt. Returns
	// ErrNotFound if msgID does not belong to this Game.
	SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error
	// EditMessage updates the active Swipe's text on any Message of this Game and bumps UpdatedAt.
	EditMessage(msgID ident.MessageID, text string) error
	// SwitchSwipe sets the active Swipe on the last Message, empties the dock, clears the Game's
	// failure line and bumps UpdatedAt.
	SwitchSwipe(msgID ident.MessageID, swipeIndex int) error
	// DeleteLast deletes the last Message, the Rewrite chats of all its Swipes, and its cascaded
	// Swipes, Memory entries and Card changes, empties the dock, clears the failure line and
	// bumps UpdatedAt. Refuses with ErrCannotDeleteOpening if only one Message exists.
	DeleteLast() error
	// SetFailure writes or clears (when nil) the Game's failure line.
	SetFailure(line *failure.Failure) error
	SetDock(dock story.Dock) error
	// UpdateGameSettings trims displayName, updates Display name and Game settings, and bumps
	// UpdatedAt.
	UpdateGameSettings(displayName string, settings story.GameSettings) error

	// AddChatRequest appends a player Rewrite request (creating the Rewrite chat if needed) with
	// ShownDraft set to -1.
	AddChatRequest(msgID ident.MessageID, text string) (ident.RequestID, error)
	// StoreDraft appends an unused Draft to reqID of the active Swipe's Rewrite chat on msgID,
	// makes it the request's shown Draft, and does not bump UpdatedAt.
	StoreDraft(msgID ident.MessageID, reqID ident.RequestID, text string, llmMessageID *int64) (ident.DraftID, error)
	// ShowDraft selects draftIndex on the last Rewrite request of the active Swipe's chat on
	// msgID.
	ShowDraft(msgID ident.MessageID, reqID ident.RequestID, draftIndex int) error
	// UseDraft promotes an unused Draft of the active Swipe's chat on the last Message into a new
	// active Swipe with an empty chat (copying the prior active Swipe's EventRecord, directions,
	// SwipeState, and the Memory entries and Card changes that story.KeptByDraft keeps), marks
	// the Draft used on the old Swipe, empties the dock for Narration kinds, and bumps
	// UpdatedAt. Returns the new Swipe index.
	UseDraft(msgID ident.MessageID, draftID ident.DraftID) (int, error)
	// RemoveChatRequest removes reqID and every later request of the active Swipe's chat on
	// msgID, with their Drafts. Returns ErrNotFound if reqID is not in that chat. Clear chat is
	// this method with the first request. Does not bump UpdatedAt.
	RemoveChatRequest(msgID ident.MessageID, reqID ident.RequestID) error

	// Memory entries are immutable.
	SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error)
	SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error)
	SaveHistoryCuts(msgID ident.MessageID, swipeIndex int, cuts []story.NewHistoryCutRecord) ([]ident.HistoryCutID, error)
	// SetCardChangeUndone marks a Card change on an active Swipe as undone or restored.
	SetCardChangeUndone(id ident.CardChangeID, undone bool) error
	// SavePlayerChanges upserts one Player change per (card, field[, partner]) with CreatedAt = Clock().UTC().
	SavePlayerChanges(changes ...story.NewPlayerChange) error
}

// All methods are safe for concurrent use.
type Store interface {
	// Close releases the database handles and, for file-backed SQLite, the exclusive OS file lock.
	Close() error

	// Update runs fn inside one atomic transaction scoped to gameID.
	Update(ctx context.Context, gameID ident.GameID, fn func(GameTx) error) error

	// Worlds, Characters, Personas and Presets resolve user copies over shipped resources while
	// hiding tombstoned shipped entries.
	Worlds(ctx context.Context) ([]world.World, error)
	World(ctx context.Context, key ident.WorldKey) (world.World, error)
	// CreateWorld atomically inserts a new World when key is neither tombstoned (ErrKeyReserved)
	// nor already visible as a shipped or user World (ErrDuplicateName).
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
	StoryWindow(ctx context.Context, id ident.GameID, query StoryWindowQuery) (StoryWindow, error)
	StoryOutline(ctx context.Context, id ident.GameID) ([]story.OutlineRow, error)
	ActiveSwipeStates(ctx context.Context, id ident.GameID) ([]story.SwipeState, error)
	Dock(ctx context.Context, id ident.GameID) (story.Dock, error)
	// RewriteChats reads the Rewrite chat of each Message's active Swipe. A Message whose active
	// Swipe has no requests is absent.
	RewriteChats(ctx context.Context, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error)
	MemoryEntries(ctx context.Context, id ident.GameID) ([]story.MemoryEntry, error)
	CardChanges(ctx context.Context, id ident.GameID) ([]story.CardChange, error)
	HistoryCuts(ctx context.Context, id ident.GameID) ([]story.HistoryCutRecord, error)
	PlayerChanges(ctx context.Context, id ident.GameID) ([]story.PlayerChange, error)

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

	// GameRecords reads everything about one Game in one consistent snapshot, for the export.
	GameRecords(ctx context.Context, id ident.GameID) (GameRecords, error)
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
	// Characters are those of the World, by ID ascending.
	Characters []world.Character
	Settings   settings.Settings
	// Presets are those that the Game names and that still exist.
	Presets []preset.Preset
	Story   []story.Message
	// MemoryEntries are those of every Swipe, by owning Message, Swipe, Position, then ID.
	MemoryEntries []story.MemoryEntry
	// CardChanges are those of every Swipe, by CreatedAt, then ID.
	CardChanges []story.CardChange
	// HistoryCuts are those of every Swipe, by owning Message, Swipe, then ID.
	HistoryCuts []story.HistoryCutRecord
	// PlayerChanges are those of the Game, by CreatedAt, then ID.
	PlayerChanges []story.PlayerChange
	// LLMMessages are by ID ascending.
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

// InitialGame chooses the initial Game when a tab names none, falling back to the newest saved
// Game when no stored active pointer is set.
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
