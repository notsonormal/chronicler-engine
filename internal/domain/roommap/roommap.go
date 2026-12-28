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

// Map is the finished local Room map. On the Road it has no Rooms and no Ways.
type Map struct {
	Title     string
	OnTheRoad bool
	Rooms     []Room
	Ways      []Way
	Places    []Place
}

// Room is one visible Room, at a grid cell.
type Room struct {
	ID        ident.RoomID
	Name      string
	Column    int
	Row       int
	Here      bool
	Highlight bool
}

// Way is a line between two visible Rooms.
type Way struct{ From, To ident.RoomID }

// Place is another map that has a visible Room.
type Place struct {
	Name      string
	Highlight bool
}

// site is a Room of the World, or one that the Game added.
type site struct {
	id     ident.RoomID
	name   string
	region ident.RegionID
	added  bool
}

type atlas struct {
	sites     []site // the Rooms of the World in its order, then the added Rooms
	links     []link
	shown     map[ident.RoomID]bool
	regions   map[ident.RegionID]string
	here      site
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
	if i := slices.IndexFunc(a.sites, func(s site) bool { return s.id == current }); i >= 0 {
		a.here = a.sites[i]
	} else if current == road.ID {
		out.Title, out.OnTheRoad = road.Name, true
	} else {
		return Map{}
	}
	for _, area := range areas(a.sites, a.links) {
		visible := slices.DeleteFunc(slices.Clone(area), func(i int) bool { return !a.shown[a.sites[i].id] })
		if len(visible) == 0 {
			continue
		}
		name := a.areaName(a.sites[visible[0]])
		if !out.OnTheRoad && slices.ContainsFunc(area, func(i int) bool { return a.sites[i].id == a.here.id }) {
			out.Title = name
			out.Rooms, out.Ways = a.draw(area, visible)
			continue
		}
		highlighted := slices.ContainsFunc(visible, func(i int) bool { return a.highlighted(a.sites[i]) })
		out.Places = append(out.Places, Place{Name: name, Highlight: highlighted})
	}
	slices.SortStableFunc(out.Places, func(p, q Place) int { return cmp.Compare(rank(p.Highlight), rank(q.Highlight)) })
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
		shown:     map[ident.RoomID]bool{},
		regions:   map[ident.RegionID]string{},
		highlight: map[string]bool{},
	}
	index := map[ident.RoomID]int{}
	add := func(s site) bool {
		if _, known := index[s.id]; known {
			return false
		}
		index[s.id] = len(a.sites)
		a.sites = append(a.sites, s)
		return true
	}
	for _, region := range w.Map.Regions {
		a.regions[region.ID] = region.Name
		for _, room := range region.Rooms {
			if add(site{id: room.ID, name: room.Name, region: region.ID}) && !region.Hidden && !room.Hidden {
				a.shown[room.ID] = true
			}
		}
	}
	for _, state := range states {
		a.shown[state.CurrentRoomID] = true
	}
	a.applyObjectives(w, states)

	added := addedRooms(states)
	for _, room := range added {
		add(site{id: room.ID, name: room.Name, region: room.RegionID, added: true})
		a.shown[room.ID] = true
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

// applyObjectives shows the place of each Objective that has started, and marks the
// places of the current ones. A Region as the place leaves its own hidden Rooms hidden.
func (a *atlas) applyObjectives(w world.World, states []story.SwipeState) {
	for _, objective := range w.Objectives {
		if objective.Place == "" {
			continue
		}
		progress := func(s story.SwipeState) story.ObjectiveState { return s.Objectives[objective.Key] }
		if progress(states[len(states)-1]).Status == story.ObjectiveCurrent {
			a.highlight[string(objective.Place)] = true
		}
		if !slices.ContainsFunc(states, func(s story.SwipeState) bool { return hasStarted(progress(s)) }) {
			continue
		}
		for _, room := range w.Map.Rooms() {
			if string(room.ID) == string(objective.Place) || string(room.RegionID) == string(objective.Place) && !room.Hidden {
				a.shown[room.ID] = true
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

// areas groups the sites that share a map: those of one Region, and those that a link joins.
func areas(sites []site, links []link) [][]int {
	area := make([]int, len(sites))
	for i := range area {
		area[i] = i
	}
	merge := func(i, j int) {
		from, to := max(area[i], area[j]), min(area[i], area[j])
		for k := range area {
			if area[k] == from {
				area[k] = to
			}
		}
	}
	first := map[ident.RegionID]int{}
	for i, s := range sites {
		if s.region == "" {
			continue
		}
		if j, seen := first[s.region]; seen {
			merge(i, j)
		} else {
			first[s.region] = i
		}
	}
	for _, l := range links {
		merge(l.from, l.to)
	}
	members := map[int][]int{}
	for i, root := range area {
		members[root] = append(members[root], i)
	}
	var out [][]int
	for _, root := range slices.Sorted(maps.Keys(members)) {
		out = append(out, members[root])
	}
	return out
}

func (a atlas) areaName(first site) string {
	if name := a.regions[first.region]; name != "" {
		return Label(name)
	}
	return Label(first.name)
}

func (a atlas) highlighted(s site) bool {
	if s.id == a.here.id {
		return false
	}
	inOtherRegion := s.region != "" && s.region != a.here.region
	return a.highlight[string(s.id)] || inOtherRegion && a.highlight[string(s.region)]
}

func (a atlas) draw(area, visible []int) ([]Room, []Way) {
	fixed := slices.DeleteFunc(slices.Clone(area), func(i int) bool { return a.sites[i].added })
	cells := newDrawing(len(a.sites), a.links).layout(fixed, area[len(fixed):], visible)
	rooms := make([]Room, 0, len(visible))
	for _, i := range visible {
		s := a.sites[i]
		rooms = append(rooms, Room{
			ID: s.id, Name: Label(s.name), Column: cells[i].x, Row: cells[i].y,
			Here: s.id == a.here.id, Highlight: a.highlighted(s),
		})
	}
	var ways []Way
	for _, p := range pairs(a.links) {
		if slices.Contains(visible, p[0]) && slices.Contains(visible, p[1]) {
			ways = append(ways, Way{From: a.sites[p[0]].id, To: a.sites[p[1]].id})
		}
	}
	return rooms, ways
}

// Label leaves out the prefix before ": ", so "Grey Building: Street" is "Street".
func Label(name string) string {
	if i := strings.LastIndex(name, ": "); i >= 0 && i+2 < len(name) {
		return name[i+2:]
	}
	return name
}
