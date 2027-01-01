// Package roommap works out the local Room map of a Game from its World and the active
// Swipe state of every Message. It knows no pixels, markup or storage.
package roommap

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// On the Road a Map has no Rooms and no Ways.
type Map struct {
	Title       string
	OnTheRoad   bool
	Rooms       []Room
	Ways        []Way
	OtherPlaces []OtherPlace
}

type Room struct {
	ID        ident.RoomID
	Name      string
	Column    int
	Row       int
	Here      bool
	Highlight bool
	// TravelExit marks a highlighted area off the map, drawn as one box beside the Room from which
	// the Persona leaves for it. Its ID is the first visible Room there.
	TravelExit bool
	// Hidden marks a Room that a player does not see at first. Only Whole sets it.
	Hidden bool
}

// A Way with Route leads from the current Room toward a highlight, and
// goes from From to To. So does a Way with OneWay, which only From has an exit for; only Whole
// sets it.
type Way struct {
	From, To ident.RoomID
	Route    bool
	OneWay   bool
}

type OtherPlace struct {
	Name      string
	Highlight bool
}

type mapRoom struct {
	id     ident.RoomID
	name   string
	region ident.RegionID
	added  bool
	exit   bool
}

// place is an area off the local map, named after its first visible Room.
type place struct {
	first     mapRoom
	highlight bool
}

type atlas struct {
	rooms     []mapRoom // the Rooms of the World in its order, then the added Rooms
	links     []link
	visible   map[ident.RoomID]bool
	regions   map[ident.RegionID]world.Region
	here      mapRoom
	highlight map[string]bool // the Room and Region ids that a current Objective names
}

// Build returns the Room map for the last of the active Swipe states, showing what all of
// them have revealed. It is empty when the current Room is unknown.
func Build(w world.World, states []story.SwipeState) Map {
	if len(states) == 0 {
		return Map{}
	}
	a := newAtlas(w, states)
	road := story.OnTheRoad()
	current := states[len(states)-1].CurrentRoomID
	var out Map
	var places []place
	if i := slices.IndexFunc(a.rooms, func(r mapRoom) bool { return r.id == current }); i >= 0 {
		a.here = a.rooms[i]
	} else if current == road.ID {
		out.Title, out.OnTheRoad = road.Name, true
	} else {
		return Map{}
	}
	var local, localVisible []int
	for _, area := range members(groups(len(a.rooms), a.together())) {
		visible := slices.DeleteFunc(slices.Clone(area), func(i int) bool { return !a.visible[a.rooms[i].id] })
		if len(visible) == 0 {
			continue
		}
		if !out.OnTheRoad && slices.ContainsFunc(area, func(i int) bool { return a.rooms[i].id == a.here.id }) {
			out.Title = a.areaName(a.rooms[visible[0]])
			if a.regions[a.here.region].Name != "" {
				out.Title = a.areaName(a.here)
			}
			local, localVisible = area, visible
			continue
		}
		places = append(places, place{
			first:     a.rooms[visible[0]],
			highlight: slices.ContainsFunc(visible, func(i int) bool { return a.highlighted(a.rooms[i]) }),
		})
	}
	from := slices.IndexFunc(a.rooms, func(r mapRoom) bool { return r.id == a.regions[a.here.region].TravelRoom })
	canLeave := slices.Contains(localVisible, from)
	for _, p := range places {
		name := a.areaName(p.first)
		if !p.highlight || !canLeave {
			out.OtherPlaces = append(out.OtherPlaces, OtherPlace{Name: name, Highlight: p.highlight})
			continue
		}
		exit := len(a.rooms)
		a.rooms = append(a.rooms, mapRoom{id: p.first.id, name: name, added: true, exit: true})
		a.links = append(a.links, link{from: from, to: exit, side: a.travelSide(p.first.region)})
		local, localVisible = append(local, exit), append(localVisible, exit)
	}
	if len(localVisible) > 0 {
		out.Rooms, out.Ways = a.draw(local, localVisible)
	}
	slices.SortStableFunc(out.OtherPlaces, func(p, q OtherPlace) int { return cmp.Compare(rank(p.Highlight), rank(q.Highlight)) })
	return out
}

func rank(first bool) int {
	if first {
		return 0
	}
	return 1
}

func newAtlas(w world.World, states []story.SwipeState) atlas {
	a := atlas{
		visible:   map[ident.RoomID]bool{},
		regions:   map[ident.RegionID]world.Region{},
		highlight: map[string]bool{},
	}
	index := map[ident.RoomID]int{}
	add := func(r mapRoom) bool {
		if _, known := index[r.id]; known {
			return false
		}
		index[r.id] = len(a.rooms)
		a.rooms = append(a.rooms, r)
		return true
	}
	for _, region := range w.Map.Regions {
		a.regions[region.ID] = region
		for _, room := range region.Rooms {
			if add(mapRoom{id: room.ID, name: room.Name, region: region.ID}) && !region.Hidden && !room.Hidden {
				a.visible[room.ID] = true
			}
		}
	}
	for _, state := range states {
		a.visible[state.CurrentRoomID] = true
	}
	a.applyObjectives(w, states)

	added := addedRooms(states)
	for _, room := range added {
		add(mapRoom{id: room.ID, name: room.Name, region: room.RegionID, added: true})
		a.visible[room.ID] = true
	}
	join := func(from, to ident.RoomID, side string) {
		i, okFrom := index[from]
		j, okTo := index[to]
		if okFrom && okTo && i != j {
			a.links = append(a.links, link{from: i, to: j, side: strings.ToLower(strings.TrimSpace(side))})
		}
	}
	for _, room := range w.Map.Rooms() {
		for _, side := range slices.Sorted(maps.Keys(room.Exits)) {
			join(room.ID, room.Exits[side], side)
		}
	}
	for _, room := range added {
		join(room.Joins, room.ID, room.Direction)
	}
	return a
}

// applyObjectives shows the place and the other Rooms of each Objective that has started, and
// marks the places of the current ones. A Region as the place leaves its own hidden Rooms hidden.
func (a *atlas) applyObjectives(w world.World, states []story.SwipeState) {
	for _, objective := range w.Objectives {
		progress := func(s story.SwipeState) story.ObjectiveState { return s.Objectives[objective.Key] }
		if progress(states[len(states)-1]).Status == story.ObjectiveCurrent && objective.Place != "" {
			a.highlight[string(objective.Place)] = true
		}
		if !slices.ContainsFunc(states, func(s story.SwipeState) bool { return hasStarted(progress(s)) }) {
			continue
		}
		for _, room := range w.Map.Rooms() {
			if string(room.ID) == objective.Place || string(room.RegionID) == objective.Place && !room.Hidden || slices.Contains(objective.Shows, room.ID) {
				a.visible[room.ID] = true
			}
		}
	}
}

// hasStarted is false for an Objective that went from waiting to skipped.
func hasStarted(s story.ObjectiveState) bool {
	return s.Status == story.ObjectiveCurrent || s.Status == story.ObjectiveDone || s.StartedAt != nil
}

// addedRooms lists the added Rooms of the last state in the order that the story added
// them, so that a new one never changes where the others go.
func addedRooms(states []story.SwipeState) []story.AddedRoom {
	last := states[len(states)-1].AddedRooms
	first := map[ident.RoomID]int{}
	for i, state := range states {
		for id := range state.AddedRooms {
			if _, seen := first[id]; !seen {
				first[id] = i
			}
		}
	}
	rooms := slices.DeleteFunc(slices.Collect(maps.Values(last)), func(r story.AddedRoom) bool {
		return r.ID == story.OnTheRoad().ID
	})
	slices.SortFunc(rooms, func(p, q story.AddedRoom) int {
		return cmp.Or(cmp.Compare(first[p.ID], first[q.ID]), cmp.Compare(p.ID, q.ID))
	})
	return rooms
}

// together pairs the Rooms that share a map: those of one Region, and those that a link joins.
func (a atlas) together() [][2]int {
	out := pairs(a.links)
	first := map[ident.RegionID]int{}
	for i, r := range a.rooms {
		if r.region == "" {
			continue
		}
		if _, seen := first[r.region]; !seen {
			first[r.region] = i
		}
		out = append(out, [2]int{first[r.region], i})
	}
	return out
}

func (a atlas) areaName(first mapRoom) string {
	if name := a.regions[first.region].Name; name != "" {
		return stripNamePrefix(name)
	}
	return stripNamePrefix(first.name)
}

// travelSide says on which side of the current Region another lies, or nothing when the
// World does not tell.
func (a atlas) travelSide(to ident.RegionID) string {
	if side := a.regions[a.here.region].TravelDirections[to]; side != "" {
		return side
	}
	return world.OppositeSide(a.regions[to].TravelDirections[a.here.region])
}

func (a atlas) highlighted(r mapRoom) bool {
	if r.id == a.here.id {
		return false
	}
	if r.exit {
		return true
	}
	inOtherRegion := r.region != "" && r.region != a.here.region
	return a.highlight[string(r.id)] || inOtherRegion && a.highlight[string(r.region)]
}

func (a atlas) draw(area, visible []int) ([]Room, []Way) {
	fixed := slices.DeleteFunc(slices.Clone(area), func(i int) bool { return a.rooms[i].added })
	cells := newDrawing(len(a.rooms), a.links).layout(fixed, area[len(fixed):], visible, a.together())
	rooms := make([]Room, 0, len(visible))
	for _, i := range visible {
		r := a.rooms[i]
		rooms = append(rooms, Room{
			ID: r.id, Name: stripNamePrefix(r.name), Column: cells[i].x, Row: cells[i].y,
			Here: r.id == a.here.id, Highlight: a.highlighted(r), TravelExit: r.exit,
		})
	}
	return rooms, a.ways(visible)
}

// ways lists the shortest routes from the current Room to the highlights first, from the
// near ways to the far ones, and then the other ways. A Region with several highlighted
// Rooms gets one route, to the nearest of them.
func (a atlas) ways(visible []int) []Way {
	joined := slices.DeleteFunc(pairs(a.links), func(p [2]int) bool {
		return !slices.Contains(visible, p[0]) || !slices.Contains(visible, p[1])
	})
	here := slices.IndexFunc(a.rooms, func(r mapRoom) bool { return r.id == a.here.id })
	cameFrom := map[int]int{here: here}
	var reached []int
	if here >= 0 {
		reached = append(reached, here)
	} // Without a current Room there is no route, as on the map of the author.
	for i := 0; i < len(reached); i++ {
		for _, p := range joined {
			for _, step := range [][2]int{p, {p[1], p[0]}} {
				if _, seen := cameFrom[step[1]]; step[0] == reached[i] && !seen {
					cameFrom[step[1]] = step[0]
					reached = append(reached, step[1])
				}
			}
		}
	}
	onRoute := map[int]bool{}
	led := map[ident.RegionID]bool{}
	for _, room := range reached {
		r := a.rooms[room]
		if !a.highlighted(r) {
			continue
		}
		asRegion := !r.exit && !a.highlight[string(r.id)]
		if !asRegion || !led[r.region] {
			led[r.region] = led[r.region] || asRegion
			for ; room != here; room = cameFrom[room] {
				onRoute[room] = true
			}
		}
	}
	var ways []Way
	for _, room := range reached {
		if onRoute[room] {
			ways = append(ways, Way{From: a.rooms[cameFrom[room]].id, To: a.rooms[room].id, Route: true})
		}
	}
	for _, p := range joined {
		if onRoute[p[0]] && cameFrom[p[0]] == p[1] || onRoute[p[1]] && cameFrom[p[1]] == p[0] {
			continue
		}
		ways = append(ways, Way{From: a.rooms[p[0]].id, To: a.rooms[p[1]].id})
	}
	return ways
}

func stripNamePrefix(name string) string {
	if i := strings.LastIndex(name, ": "); i >= 0 && i+2 < len(name) {
		return name[i+2:]
	}
	return name
}
