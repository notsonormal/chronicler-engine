package story

import (
	"fmt"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type ActiveGameRoom struct {
	GameID      ident.GameID
	DisplayName string
	State       SwipeState
}

// RemovedMapRooms returns the map Rooms of before whose IDs are absent from after.
func RemovedMapRooms(before, after world.Map) []world.Room {
	var removed []world.Room
	for _, room := range before.Rooms() {
		if _, ok := after.Room(room.ID); !ok {
			removed = append(removed, room)
		}
	}
	return removed
}

// CheckWorldMapEdit refuses a World map edit when any existing Game of the World stands in a
// map Room removed by the edit. Games standing in a kept Room or an added Room are allowed.
func CheckWorldMapEdit(before, after world.Map, games []ActiveGameRoom) error {
	if len(games) == 0 || len(RemovedMapRooms(before, after)) == 0 {
		return nil
	}
	type stranded struct {
		room  world.Room
		games []ActiveGameRoom
	}
	byRoom := make(map[ident.RoomID]*stranded)
	for _, g := range games {
		if _, ok := g.State.Room(after); ok {
			continue
		}
		beforeRoom, inBefore := before.Room(g.State.CurrentRoomID)
		if !inBefore {
			continue
		}
		entry, ok := byRoom[beforeRoom.ID]
		if !ok {
			entry = &stranded{room: beforeRoom}
			byRoom[beforeRoom.ID] = entry
		}
		entry.games = append(entry.games, g)
	}
	if len(byRoom) == 0 {
		return nil
	}
	rooms := make([]*stranded, 0, len(byRoom))
	for _, entry := range byRoom {
		sort.Slice(entry.games, func(i, j int) bool {
			return entry.games[i].GameID < entry.games[j].GameID
		})
		rooms = append(rooms, entry)
	}
	sort.Slice(rooms, func(i, j int) bool {
		return rooms[i].room.ID < rooms[j].room.ID
	})

	if len(rooms) == 1 {
		entry := rooms[0]
		names := gameDisplayNames(entry.games)
		if len(names) == 1 {
			return errtext.Wrapf(errtext.ErrInUse, "Cannot remove Room %s while Game %s stands in it",
				formatRoomLabel(entry.room), names[0])
		}
		return errtext.Wrapf(errtext.ErrInUse, "Cannot remove Room %s while Games %s stand in it",
			formatRoomLabel(entry.room), strings.Join(names, ", "))
	}

	parts := make([]string, len(rooms))
	for i, entry := range rooms {
		parts[i] = fmt.Sprintf("Room %s (%s)", formatRoomLabel(entry.room), strings.Join(gameDisplayNames(entry.games), ", "))
	}
	return errtext.Wrapf(errtext.ErrInUse, "Cannot remove Rooms used by existing Games: %s", strings.Join(parts, "; "))
}

func gameDisplayNames(games []ActiveGameRoom) []string {
	out := make([]string, len(games))
	for i, g := range games {
		name := strings.TrimSpace(g.DisplayName)
		if name == "" {
			out[i] = fmt.Sprintf("Game %d", g.GameID)
		} else {
			out[i] = fmt.Sprintf("%q", name)
		}
	}
	return out
}

func formatRoomLabel(r world.Room) string {
	name := strings.TrimSpace(r.Name)
	if name == "" || name == string(r.ID) {
		return fmt.Sprintf("%q", r.ID)
	}
	return fmt.Sprintf("%q (%s)", name, r.ID)
}
