package roommap

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Area is the Rooms of a World that share one Room map, with the Regions that they lie in.
type Area struct {
	Regions []ident.RegionID
	Rooms   []Room
	Ways    []Way
}

// Whole returns the maps of a World as its author sees them: every Room, the hidden ones marked,
// with the layout that a player gets once he knows them all. Rooms that share no map come in
// areas of their own, in the order of the World. A Way that only one of its two Rooms has is
// marked, and leads from that Room.
func Whole(w world.World) []Area {
	a := newAtlas(w, []story.SwipeState{{}})
	for i := range a.rooms {
		a.visible[a.rooms[i].id] = true
	}
	hidden := map[ident.RoomID]bool{}
	exits := map[[2]ident.RoomID]bool{}
	for _, room := range w.Map.Rooms() {
		hidden[room.ID] = room.Hidden || a.regions[room.RegionID].Hidden
		for _, to := range room.Exits {
			exits[[2]ident.RoomID{room.ID, to}] = true
		}
	}
	var out []Area
	for _, members := range members(groups(len(a.rooms), a.together())) {
		var area Area
		area.Rooms, area.Ways = a.draw(members, members)
		for i, r := range area.Rooms {
			area.Rooms[i].Hidden = hidden[r.ID]
		}
		for i, way := range area.Ways {
			there, back := exits[[2]ident.RoomID{way.From, way.To}], exits[[2]ident.RoomID{way.To, way.From}]
			if back && !there {
				area.Ways[i].From, area.Ways[i].To = way.To, way.From
			}
			area.Ways[i].OneWay = there != back
		}
		for _, i := range members {
			if region := a.rooms[i].region; !slices.Contains(area.Regions, region) {
				area.Regions = append(area.Regions, region)
			}
		}
		out = append(out, area)
	}
	return out
}
