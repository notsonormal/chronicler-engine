package ports

import (
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type SwipeRewriteChat struct {
	MessageID  ident.MessageID
	SwipeIndex int
	Requests   []story.RewriteRequest
}

type GameFileRecords struct {
	Game          story.Game
	World         world.World
	Characters    []world.Character
	WorldPersonas []world.Persona
	FreePersona   *world.Persona
	Images        map[string]world.Image
	Presets       []preset.Preset
	Dock          story.Dock
	Story         []story.Message
	RewriteChats  []SwipeRewriteChat
	MemoryEntries []story.MemoryEntry
	CardChanges   []story.CardChange
	HistoryCuts   []story.HistoryCutRecord
	PlayerChanges []story.PlayerChange
}

type ImportedCardChange struct {
	Change    story.NewCardChange
	Undone    bool
	CreatedAt time.Time
}

type ImportedHistoryCut struct {
	Cut       story.NewHistoryCutRecord
	CreatedAt time.Time
}

type ImportedSwipe struct {
	Swipe         story.NewSwipe
	Edited        bool
	RewriteChat   []story.RewriteRequest
	MemoryEntries []story.NewMemoryEntry
	CardChanges   []ImportedCardChange
	HistoryCuts   []ImportedHistoryCut
}

type ImportedMessage struct {
	SourceID         ident.MessageID
	Kind             story.MessageKind
	Timestamp        time.Time
	ActiveSwipeIndex int
	Swipes           []ImportedSwipe
}

type GameImport struct {
	ReuseWorld    bool
	World         WorldImport
	FreePersona   *world.Persona
	Presets       []preset.Preset
	Game          story.Game
	Dock          story.Dock
	Messages      []ImportedMessage
	PlayerChanges []story.PlayerChange
}
