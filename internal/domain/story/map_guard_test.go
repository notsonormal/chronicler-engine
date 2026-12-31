package story_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func testMap(rooms ...world.Room) world.Map {
	return world.Map{
		ID:      "keep",
		Name:    "Keep",
		Regions: []world.Region{{ID: "main", Name: "Main", Rooms: rooms}},
	}
}

func TestCheckWorldMapEditGuardsRemovedRoomsAndAllowsKeptAndAdded(t *testing.T) {
	t.Parallel()
	hall := world.Room{ID: "hall", Name: "Great Hall"}
	cellar := world.Room{ID: "cellar", Name: "Wine Cellar"}
	tower := world.Room{ID: "tower", Name: "Watchtower"}

	before := testMap(hall, cellar, tower)
	after := testMap(hall)

	t.Run("kept room and added room are allowed", func(t *testing.T) {
		games := []story.ActiveGameRoom{
			{GameID: 1, DisplayName: "Kept Run", State: story.SwipeState{CurrentRoomID: "hall"}},
			{GameID: 2, DisplayName: "Added Run", State: story.SwipeState{
				CurrentRoomID: "added_alley",
				AddedRooms: map[ident.RoomID]story.AddedRoom{
					"added_alley": {ID: "added_alley", Name: "Side Alley"},
				},
			}},
			{GameID: 3, DisplayName: "Unmapped Run", State: story.SwipeState{CurrentRoomID: "external_start"}},
		}
		if err := story.CheckWorldMapEdit(before, after, games); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("single removed room with one game", func(t *testing.T) {
		games := []story.ActiveGameRoom{
			{GameID: 1, DisplayName: "Kept Run", State: story.SwipeState{CurrentRoomID: "hall"}},
			{GameID: 2, DisplayName: "Cellar Run", State: story.SwipeState{CurrentRoomID: "cellar"}},
		}
		err := story.CheckWorldMapEdit(before, after, games)
		if !errors.Is(err, errtext.ErrInUse) {
			t.Fatalf("err = %v, want ErrInUse", err)
		}
		msg := err.Error()
		for _, want := range []string{"Wine Cellar", "cellar", "Cellar Run"} {
			if !strings.Contains(msg, want) {
				t.Errorf("error %q missing %q", msg, want)
			}
		}
	})

	t.Run("single removed room with multiple games", func(t *testing.T) {
		games := []story.ActiveGameRoom{
			{GameID: 5, DisplayName: "Second Run", State: story.SwipeState{CurrentRoomID: "cellar"}},
			{GameID: 2, DisplayName: "First Run", State: story.SwipeState{CurrentRoomID: "cellar"}},
		}
		err := story.CheckWorldMapEdit(before, after, games)
		if !errors.Is(err, errtext.ErrInUse) {
			t.Fatalf("err = %v, want ErrInUse", err)
		}
		msg := err.Error()
		for _, want := range []string{"Wine Cellar", "cellar", "First Run", "Second Run"} {
			if !strings.Contains(msg, want) {
				t.Errorf("error %q missing %q", msg, want)
			}
		}
	})

	t.Run("multiple removed rooms with games", func(t *testing.T) {
		games := []story.ActiveGameRoom{
			{GameID: 1, DisplayName: "Cellar Run", State: story.SwipeState{CurrentRoomID: "cellar"}},
			{GameID: 2, DisplayName: "Tower Run", State: story.SwipeState{CurrentRoomID: "tower"}},
		}
		err := story.CheckWorldMapEdit(before, after, games)
		if !errors.Is(err, errtext.ErrInUse) {
			t.Fatalf("err = %v, want ErrInUse", err)
		}
		msg := err.Error()
		for _, want := range []string{"Wine Cellar", "cellar", "Cellar Run", "Watchtower", "tower", "Tower Run"} {
			if !strings.Contains(msg, want) {
				t.Errorf("error %q missing %q", msg, want)
			}
		}
	})
}
