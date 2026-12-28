package rules

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	RoomNameMaxChars        = 120
	RoomDescriptionMaxChars = 2000
)

// RoomChoiceError carries the exact player-facing refusal text for an invalid Room choice.
type RoomChoiceError struct {
	Message string
}

func (e RoomChoiceError) Error() string { return e.Message }

type RoomChoice struct {
	IsNew          bool
	ExistingRoomID ident.RoomID
	Name           string
	Description    string
}

func ApplyRoomChoice(state story.SwipeState, m world.Map, choice RoomChoice) (story.SwipeState, error) {
	next := story.CloneSwipeState(state)
	if choice.IsNew {
		name := strings.TrimSpace(choice.Name)
		if name == "" {
			return story.SwipeState{}, RoomChoiceError{Message: "Room name cannot be empty"}
		}
		if utf8.RuneCountInString(name) > RoomNameMaxChars {
			return story.SwipeState{}, RoomChoiceError{Message: fmt.Sprintf("Room name must be %d characters or fewer", RoomNameMaxChars)}
		}
		description := strings.TrimSpace(choice.Description)
		if utf8.RuneCountInString(description) > RoomDescriptionMaxChars {
			return story.SwipeState{}, RoomChoiceError{Message: fmt.Sprintf("Room description must be %d characters or fewer", RoomDescriptionMaxChars)}
		}
		next.CurrentRoomID = addRoom(&next, m, story.AddedRoom{Name: name, Description: description, RegionID: currentRegion(next, m)})
	} else {
		roomID := ident.RoomID(strings.TrimSpace(string(choice.ExistingRoomID)))
		if roomID == "" || !roomExists(next, m, roomID) {
			return story.SwipeState{}, RoomChoiceError{Message: "Room not found"}
		}
		next.CurrentRoomID = roomID
	}
	next.PlayerChosenRoom = true
	return next, nil
}
