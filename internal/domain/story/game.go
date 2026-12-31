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

type NudgesMode string

const (
	NudgesOff     NudgesMode = "off"
	NudgesNormal  NudgesMode = "normal"
	NudgesInstant NudgesMode = "instant"
)

type EventsMode string

const (
	EventsManual  EventsMode = "manual"
	EventsNormal  EventsMode = "normal"
	EventsInstant EventsMode = "instant"
)

type GameSettings struct {
	NarratorMode    world.NarratorMode
	Perspective     world.Perspective
	Tense           world.Tense
	Presets         settings.ModePresetBundle
	OptionsAlwaysOn bool
	AllowRoomChange bool
	Nudges          NudgesMode
	Events          EventsMode
	AuthorsNote     string
}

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

// The Store constructs the opening Message from the World's Scenarios.
type NewGame struct {
	WorldKey    ident.WorldKey
	PersonaKey  ident.PersonaKey
	Name        string
	DisplayName string
	Settings    GameSettings
}

const SavedGamesPageSize = 50

// A page of saved Games, excluding the active Game.
type GamePage struct {
	Items    []Game
	Total    int
	Page     int
	PageSize int
}

// A size below 1 means SavedGamesPageSize, and a page outside the list becomes the nearest one.
func NewGamePage(requested, total, size int) GamePage {
	if size < 1 {
		size = SavedGamesPageSize
	}
	p := GamePage{Items: []Game{}, Total: total, PageSize: size}
	p.Page = min(max(requested, 1), p.PageCount())
	return p
}

func (p GamePage) Offset() int { return (p.Page - 1) * p.PageSize }

func (p GamePage) PageCount() int {
	return max(1, (p.Total+p.PageSize-1)/p.PageSize)
}

func (p GamePage) HasPrevious() bool { return p.Page > 1 }

func (p GamePage) HasNext() bool { return p.Page < p.PageCount() }

func (p GamePage) PreviousPage() int { return max(1, p.Page-1) }

func (p GamePage) NextPage() int { return min(p.PageCount(), p.Page+1) }
