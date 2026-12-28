package views

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
)

const (
	// NewRoomOptionValue is the select value that creates a new added Room.
	NewRoomOptionValue      = "__new__"
	emptyDescriptionPreview = "No description."
)

// ErrLastMessageChanged reports that the Message named by the Room dialog is no longer the last.
var ErrLastMessageChanged = errors.New("last message changed")

// RoomOption is one selectable Room inside the Change Room dialog.
type RoomOption struct {
	ID          string
	Name        string
	Description string
	Selected    bool
}

// RoomDialog is the read model of the Change Room dialog opened from the story log.
type RoomDialog struct {
	MessageID           ident.MessageID
	MapRooms            []RoomOption
	AddedRooms          []RoomOption
	SelectedDescription string
	NewRoomValue        string
	EmptyDescription    string
	NameMaxChars        int
	DescriptionMaxChars int
}

// RoomDialog builds the Change Room picker for the active Game's last Message.
func (r *Reader) RoomDialog(ctx context.Context, gameID ident.GameID, messageID ident.MessageID) (RoomDialog, error) {
	msgs, err := r.store.Story(ctx, gameID)
	if errors.Is(err, errtext.ErrNotFound) {
		return RoomDialog{}, ErrLastMessageChanged
	}
	if err != nil {
		return RoomDialog{}, err
	}
	if len(msgs) == 0 || msgs[len(msgs)-1].ID != messageID {
		return RoomDialog{}, ErrLastMessageChanged
	}
	last := msgs[len(msgs)-1]
	if last.ActiveSwipeIndex < 0 || last.ActiveSwipeIndex >= len(last.Swipes) {
		return RoomDialog{}, errors.New("stories_tail: the current state is missing")
	}
	state := last.Swipes[last.ActiveSwipeIndex].State
	game, err := r.store.Game(ctx, gameID)
	if err != nil {
		return RoomDialog{}, err
	}
	w, err := r.store.World(ctx, game.WorldKey)
	if err != nil {
		return RoomDialog{}, err
	}
	currentID := string(state.CurrentRoomID)
	mapRooms := make([]RoomOption, 0)
	for _, rm := range w.Map.Rooms() {
		id := string(rm.ID)
		mapRooms = append(mapRooms, RoomOption{
			ID: id, Name: rm.Name, Description: rm.Description, Selected: id == currentID,
		})
	}
	addedRooms := make([]RoomOption, 0, len(state.AddedRooms))
	for _, rm := range state.AddedRooms {
		id := string(rm.ID)
		addedRooms = append(addedRooms, RoomOption{
			ID: id, Name: rm.Name, Description: rm.Description, Selected: id == currentID,
		})
	}
	slices.SortFunc(addedRooms, func(a, b RoomOption) int {
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	selectedDesc := emptyDescriptionPreview
	for _, list := range [][]RoomOption{mapRooms, addedRooms} {
		found := false
		for _, rm := range list {
			if !rm.Selected {
				continue
			}
			if trimmed := strings.TrimSpace(rm.Description); trimmed != "" {
				selectedDesc = trimmed
			}
			found = true
			break
		}
		if found {
			break
		}
	}
	return RoomDialog{
		MessageID:           last.ID,
		MapRooms:            mapRooms,
		AddedRooms:          addedRooms,
		SelectedDescription: selectedDesc,
		NewRoomValue:        NewRoomOptionValue,
		EmptyDescription:    emptyDescriptionPreview,
		NameMaxChars:        rules.RoomNameMaxChars,
		DescriptionMaxChars: rules.RoomDescriptionMaxChars,
	}, nil
}
