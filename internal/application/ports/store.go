package ports

import (
	"context"
	"errors"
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

// A database at a Version skips every Migration up to and including it, so never edit one in
// place: a schema change adds a Migration with a higher Version. A folded schema is one Migration
// at the newest Version.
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
	// Runs once after each committed Store write after Open succeeds; nil is a no-op.
	OnCommit func()
	// Runs before OnCommit after committed writes that can change rendered story-log output; nil is a no-op.
	OnStoryCommit func()
	// Supplies UTC timestamps; nil defaults to time.Now().UTC().
	Clock func() time.Time
	Log   *slog.Logger
}

// StoryWindowQuery selects a contiguous slice of a Game's Messages ordered oldest-first.
// When FromID > 0, it selects Messages with ID >= FromID (and ID < BeforeID when BeforeID > 0),
// taking up to Limit oldest Messages when Limit > 0. When FromID == 0, it selects up to Limit
// newest Messages (with ID < BeforeID when BeforeID > 0), or all matching Messages when Limit <= 0.
// When EarlierLimit > 0 and earlier Messages precede the returned slice, EarlierFrom holds the
// first MessageID up to EarlierLimit Messages before the slice.
type StoryWindowQuery struct {
	FromID       ident.MessageID
	BeforeID     ident.MessageID
	Limit        int
	EarlierLimit int
}

type StoryWindow struct {
	Messages    []story.Message
	Total       int
	HasEarlier  bool
	EarlierFrom ident.MessageID
}

// A callback must not call back into Store (deadlocks SQLite); non-nil error rolls back.
type GameTx interface {
	Game() (story.Game, error)
	Cards() ([]world.Character, world.Persona, error)
	// Oldest-first, each Message with its Swipes in index order.
	Story() ([]story.Message, error)
	Dock() (story.Dock, error)
	// Active Swipe's Rewrite chat per Message; Messages with no requests are absent.
	RewriteChats() (map[ident.MessageID]story.RewriteChat, error)
	// Active Swipes' Memory entries only.
	MemoryEntries() ([]story.MemoryEntry, error)
	// Active Swipes' Card changes only.
	CardChanges() ([]story.CardChange, error)
	// Active Swipes' History-cut records only.
	HistoryCuts() ([]story.HistoryCutRecord, error)
	PlayerChanges() ([]story.PlayerChange, error)

	// Bumps UpdatedAt, and empties the dock if any entry is a Narration, event, or opening.
	SaveText(entries ...story.NewMessage) ([]ident.MessageID, error)
	// msgID must be the last Message; makes the new Swipe active, bumps UpdatedAt, and empties the dock for Narration kinds.
	AddSwipe(msgID ident.MessageID, swipe story.NewSwipe) (int, error)
	// Empties the dock and bumps UpdatedAt.
	AddEvent(msg story.NewMessage) (ident.MessageID, error)
	// Targets the active Swipe on msgID, bumps UpdatedAt, and returns ErrNotFound if foreign.
	SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error
	// Updates the active Swipe's text on any Message of this Game and bumps UpdatedAt.
	EditMessage(msgID ident.MessageID, text string) error
	// Last Message only; empties the dock, clears the failure line, and bumps UpdatedAt.
	SwitchSwipe(msgID ident.MessageID, swipeIndex int) error
	// Cascades Swipes, all Swipes' Rewrite chats, Memory entries, and Card changes; empties dock, clears failure, bumps UpdatedAt.
	// Returns ErrCannotDeleteOpening if only one Message exists.
	DeleteLast() error
	SetFailure(line *failure.Failure) error
	SetDock(dock story.Dock) error
	// Trims displayName and bumps UpdatedAt.
	UpdateGameSettings(displayName string, settings story.GameSettings) error

	// Creates the Rewrite chat if needed with ShownDraft = -1.
	AddChatRequest(msgID ident.MessageID, text string) (ident.RequestID, error)
	// Makes the new Draft the request's shown Draft without bumping UpdatedAt.
	StoreDraft(msgID ident.MessageID, reqID ident.RequestID, text string, llmMessageID *int64) (ident.DraftID, error)
	ShowDraft(msgID ident.MessageID, reqID ident.RequestID, draftIndex int) error
	// Promotes Draft to a new active Swipe (copying EventRecord, directions, SwipeState, and story.KeptByDraft records),
	// marks it used, empties the dock for Narration kinds, and bumps UpdatedAt.
	UseDraft(msgID ident.MessageID, draftID ident.DraftID) (int, error)
	// Removes reqID and all later requests; returns ErrNotFound if absent; does not bump UpdatedAt.
	RemoveChatRequest(msgID ident.MessageID, reqID ident.RequestID) error

	SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error)
	SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error)
	SaveHistoryCuts(msgID ident.MessageID, swipeIndex int, cuts []story.NewHistoryCutRecord) ([]ident.HistoryCutID, error)
	// Applies only to Card changes on an active Swipe.
	SetCardChangeUndone(id ident.CardChangeID, undone bool) error
	// Upserts per (card, field[, partner]) with CreatedAt = Clock().UTC().
	SavePlayerChanges(changes ...story.NewPlayerChange) error
}

// All methods are safe for concurrent use.
type Store interface {
	Close() error

	Update(ctx context.Context, gameID ident.GameID, fn func(GameTx) error) error

	Worlds(ctx context.Context) ([]world.World, error)
	World(ctx context.Context, key ident.WorldKey) (world.World, error)
	// Returns ErrKeyReserved if tombstoned, or ErrDuplicateName if already visible.
	// ImportWorld deletes the history that a World with the same key left behind.
	// UpdateWorld runs edit on the World with its Characters and World Personas, and saves what the
	// edit changed in one atomic transaction: the records, the images of Contents.NewImages that they
	// name, and the history of the World, which takes the change at the time of the Store's clock
	// (world.EditWrite). A Character or a World Persona is edited through it or RevertWorld. The first change
	// of a shipped World or card stores a user copy of that one record, which for a World is the whole
	// World without its cards. An image stays while a record or the history of a World names it. An
	// error of edit comes back unchanged. edit must not call the Store and must not change the World
	// key. Deleting a shipped card reserves its key.
	//
	// It fails, and writes nothing, with ErrKeyReserved for a deleted shipped World and for a card
	// with the key of a deleted shipped one, with ErrDuplicateName for a new Persona key that is not
	// free, with ErrInUse for an edit that removes a Persona that a Game uses or a map Room where a
	// Game of the World stands, and with ErrUnknownImage for an edit that adds a reference to an
	// uploaded image that is not there.
	UpdateWorld(ctx context.Context, key ident.WorldKey, edit func(*world.Contents) error) error
	// RevertWorld is UpdateWorld for an edit that brings an earlier state back (world.RevertWrite):
	// revert takes it from the history, which is the whole one, with the time of the Store's clock.
	// It can also bring back a deleted card that came with Chronicler, and it does not check image
	// references.
	RevertWorld(ctx context.Context, key ident.WorldKey, revert func(*world.Contents, *world.History, time.Time) error) error
	// WorldHistory reads the World with its cards and its history at one moment. A World that is not
	// there is ErrNotFound.
	WorldHistory(ctx context.Context, key ident.WorldKey) (world.Contents, world.History, error)
	// HistorySteps reports whether the history of the World has an Undo step and a Redo step,
	// without reading the history.
	HistorySteps(ctx context.Context, key ident.WorldKey) (undo, redo bool, err error)
	ImportWorld(ctx context.Context, imp WorldImport) error
	DeleteWorld(ctx context.Context, key ident.WorldKey) error

	Characters(ctx context.Context, worldKey ident.WorldKey) ([]world.Character, error)
	Character(ctx context.Context, worldKey ident.WorldKey, id ident.CharacterID) (world.Character, error)

	Personas(ctx context.Context) ([]world.Persona, error)
	Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error)
	// SavePersona and DeletePersona write free Personas only: a World Persona is part of UpdateWorld.
	// SavePersona stores, in the same transaction, the images that the Persona names.
	SavePersona(ctx context.Context, p world.Persona, images ...world.Image) error
	DeletePersona(ctx context.Context, key ident.PersonaKey) error

	Presets(ctx context.Context) ([]preset.Preset, error)
	Preset(ctx context.Context, id ident.PresetID) (preset.Preset, error)
	SavePreset(ctx context.Context, p preset.Preset) error
	DeletePreset(ctx context.Context, id ident.PresetID) error

	Settings(ctx context.Context) (settings.Settings, error)
	SaveSettings(ctx context.Context, s settings.Settings) error
	DeleteConnection(ctx context.Context, id ident.ConnectionID) error
	SetModeDefault(ctx context.Context, mode world.NarratorMode, presetID ident.PresetID) error

	InitialGame(ctx context.Context) (ident.GameID, bool, error)
	// SetInitialGame stores the Game a request opens when it names none.
	SetInitialGame(ctx context.Context, id ident.GameID) error
	Game(ctx context.Context, id ident.GameID) (story.Game, error)
	ListSavedGames(ctx context.Context, exclude *ident.GameID, page, pageSize int) (story.GamePage, error)
	ListAllGameIDs(ctx context.Context) ([]ident.GameID, error)
	// GamesPerWorld counts the Games of each World that has one.
	GamesPerWorld(ctx context.Context) (map[ident.WorldKey]int, error)
	CreateGame(ctx context.Context, g story.NewGame) (ident.GameID, error)
	ResetGame(ctx context.Context, id ident.GameID, newName string) (ident.GameID, error)
	DeleteGame(ctx context.Context, id ident.GameID) error

	Story(ctx context.Context, id ident.GameID) ([]story.Message, error)
	StoryWindow(ctx context.Context, id ident.GameID, query StoryWindowQuery) (StoryWindow, error)
	StoryOutline(ctx context.Context, id ident.GameID) ([]story.OutlineRow, error)
	Dock(ctx context.Context, id ident.GameID) (story.Dock, error)
	// Active Swipe's Rewrite chat per Message; Messages with no requests are absent.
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

	Image(ctx context.Context, hash string) (world.Image, error)
	ListImageHashes(ctx context.Context) ([]string, error)

	GameRecords(ctx context.Context, id ident.GameID) (GameRecords, error)
	GameFileRecords(ctx context.Context, id ident.GameID) (GameFileRecords, error)
	// Sets the imported Game as the stored Initial Game.
	ImportGame(ctx context.Context, imp GameImport) (ident.GameID, error)
}

type GameRecords struct {
	Game    story.Game
	World   world.World
	Persona world.Persona
	// World characters, ordered by ID ascending.
	Characters []world.Character
	Settings   settings.Settings
	// Named by the Game and still existing.
	Presets []preset.Preset
	Story   []story.Message
	// All Swipes, ordered by owning Message, Swipe, Position, then ID.
	MemoryEntries []story.MemoryEntry
	// All Swipes, ordered by CreatedAt, then ID.
	CardChanges []story.CardChange
	// All Swipes, ordered by owning Message, Swipe, then ID.
	HistoryCuts []story.HistoryCutRecord
	// Ordered by CreatedAt, then ID.
	PlayerChanges []story.PlayerChange
	// Ordered by ID ascending.
	LLMMessages []story.LLMMessage
}

type WorldImport struct {
	World      world.World
	Characters []world.Character
	Personas   []world.Persona
	Images     []world.Image
}

// A missing stored Initial Game falls back to the newest saved Game.
func ResolveInitialGame(ctx context.Context, s Store) (ident.GameID, bool, error) {
	id, ok, err := s.InitialGame(ctx)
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
