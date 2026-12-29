// Package story holds a Game and its story: Messages, Swipes, the state that
// each Swipe carries, Rewrite chats, Memory entries, Card changes and LLM call records.
package story

import (
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// GameSettings holds the per-Game settings stored on the Game record.
type GameSettings struct {
	NarratorMode    world.NarratorMode
	Perspective     world.Perspective
	Tense           world.Tense
	Presets         settings.ModePresetBundle
	OptionsAlwaysOn bool
	AllowRoomChange bool
	AuthorsNote     string
}

// Game is one play of a World by one Persona.
type Game struct {
	ID          ident.GameID
	WorldKey    ident.WorldKey
	PersonaKey  ident.PersonaKey
	Name        string
	DisplayName string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Settings    GameSettings
	Failure     *failure.Failure
}

// NewGame carries the inputs to create a new Game. The Store constructs its opening Message from
// the World's Scenarios.
type NewGame struct {
	WorldKey    ident.WorldKey
	PersonaKey  ident.PersonaKey
	Name        string
	DisplayName string
	Settings    GameSettings
}

// SavedGamesPageSize is the number of saved Games listed on each page.
const SavedGamesPageSize = 50

// GamePage is one page of saved Games (excluding the active Game).
type GamePage struct {
	Items    []Game
	Total    int
	Page     int
	PageSize int
}

// NewGamePage is page requested of total saved Games, still without Items. A size below 1 means
// SavedGamesPageSize, and a page outside the list becomes the nearest one.
func NewGamePage(requested, total, size int) GamePage {
	if size < 1 {
		size = SavedGamesPageSize
	}
	p := GamePage{Items: []Game{}, Total: total, PageSize: size}
	p.Page = min(max(requested, 1), p.PageCount())
	return p
}

// Offset is the number of saved Games before this page.
func (p GamePage) Offset() int { return (p.Page - 1) * p.PageSize }

// PageCount returns the total number of pages for this GamePage (at least 1).
func (p GamePage) PageCount() int {
	return max(1, (p.Total+p.PageSize-1)/p.PageSize)
}

// HasPrevious reports whether a page exists before this page.
func (p GamePage) HasPrevious() bool { return p.Page > 1 }

// HasNext reports whether a page exists after this page.
func (p GamePage) HasNext() bool { return p.Page < p.PageCount() }

// PreviousPage returns the previous page number, clamped to 1.
func (p GamePage) PreviousPage() int { return max(1, p.Page-1) }

// NextPage returns the next page number, clamped to PageCount.
func (p GamePage) NextPage() int { return min(p.PageCount(), p.Page+1) }
