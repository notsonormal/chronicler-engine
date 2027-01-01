package roommap_test

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"pgregory.net/rapid"
)

var propertyDirections = []string{"north", "south", "east", "west", "up", "down"}

type generatedMap struct {
	world  world.World
	states []story.SwipeState
}

// Independent exits let cycles and contradictory exits occur; the state may add Rooms.
func randomMap(rt *rapid.T) generatedMap {
	regionCounts := rapid.SliceOfN(rapid.IntRange(1, 4), 1, 3).Draw(rt, "roomCounts")
	var regions []world.Region
	allIDs := make([]ident.RoomID, 0)
	roomRegions := map[ident.RoomID]ident.RegionID{}
	roomExits := map[ident.RoomID]map[string]ident.RoomID{}
	roomNames := map[ident.RoomID]string{}
	for ri, count := range regionCounts {
		regionID := ident.RegionID(fmt.Sprintf("reg%d", ri))
		region := world.Region{ID: regionID, Name: fmt.Sprintf("Region %d", ri)}
		for j := 0; j < count; j++ {
			id := ident.RoomID(fmt.Sprintf("room%d_%d", ri, j))
			allIDs = append(allIDs, id)
			roomRegions[id] = regionID
			roomNames[id] = fmt.Sprintf("Room %d %d", ri, j)
		}
		regions = append(regions, region)
	}
	for _, id := range allIDs {
		deg := rapid.IntRange(0, 3).Draw(rt, fmt.Sprintf("deg_%s", id))
		exits := map[string]ident.RoomID{}
		for k := 0; k < deg; k++ {
			dir := propertyDirections[rapid.IntRange(0, len(propertyDirections)-1).Draw(rt, fmt.Sprintf("dir_%s_%d", id, k))]
			target := allIDs[rapid.IntRange(0, len(allIDs)-1).Draw(rt, fmt.Sprintf("to_%s_%d", id, k))]
			exits[dir] = target
		}
		roomExits[id] = exits
	}
	for ri := range regions {
		var rooms []world.Room
		for _, id := range allIDs {
			if roomRegions[id] != regions[ri].ID {
				continue
			}
			rooms = append(rooms, world.Room{
				ID: id, Name: roomNames[id], Exits: roomExits[id],
			})
		}
		regions[ri].Rooms = rooms
	}
	for ri := range regions {
		regions[ri].TravelRoom = rapid.SampledFrom(allIDs).Draw(rt, fmt.Sprintf("travelRoom%d", ri))
		if side := rapid.SampledFrom([]string{"", "north", "south", "east", "west"}).Draw(rt, fmt.Sprintf("travelSide%d", ri)); side != "" {
			regions[ri].TravelDirections = map[ident.RegionID]string{rapid.SampledFrom(regions).Draw(rt, fmt.Sprintf("travelTo%d", ri)).ID: side}
		}
	}
	w := testWorld(regions...)
	places := []string{"", string(rapid.SampledFrom(regions).Draw(rt, "Region as place").ID), string(rapid.SampledFrom(allIDs).Draw(rt, "Room as place"))}
	w.Objectives = []world.Objective{
		{Key: "one", Place: rapid.SampledFrom(places).Draw(rt, "place one")},
		{Key: "two", Place: rapid.SampledFrom(places).Draw(rt, "place two")},
	}
	current := allIDs[rapid.IntRange(0, len(allIDs)-1).Draw(rt, "current")]
	st := state(string(current), story.ObjectiveProgress{"one": {Status: story.ObjectiveCurrent}, "two": {Status: story.ObjectiveCurrent}})
	addedCount := rapid.IntRange(0, 2).Draw(rt, "added")
	if addedCount > 0 {
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{}
		for i := 0; i < addedCount; i++ {
			id := ident.RoomID(fmt.Sprintf("added%d", i))
			added := story.AddedRoom{ID: id, Name: fmt.Sprintf("Added %d", i)}
			if rapid.Bool().Draw(rt, fmt.Sprintf("addedRegion_%d", i)) {
				region := regions[rapid.IntRange(0, len(regions)-1).Draw(rt, fmt.Sprintf("addedRegPick_%d", i))].ID
				added.RegionID = region
			}
			if rapid.Bool().Draw(rt, fmt.Sprintf("addedJoin_%d", i)) {
				added.Joins = allIDs[rapid.IntRange(0, len(allIDs)-1).Draw(rt, fmt.Sprintf("addedJoinPick_%d", i))]
				if rapid.Bool().Draw(rt, fmt.Sprintf("addedDir_%d", i)) {
					added.Direction = propertyDirections[rapid.IntRange(0, len(propertyDirections)-1).Draw(rt, fmt.Sprintf("addedDirPick_%d", i))]
				}
			}
			st.AddedRooms[id] = added
		}
		if rapid.Bool().Draw(rt, "currentAdded") {
			st.CurrentRoomID = ident.RoomID(fmt.Sprintf("added%d", rapid.IntRange(0, addedCount-1).Draw(rt, "currentAddedPick")))
		}
	}
	if len(regions) > 1 && rapid.Bool().Draw(rt, "a travel exit") {
		here := 0
		for ri, region := range regions {
			if region.ID == roomRegions[current] {
				here = ri
			}
		}
		regions[here].TravelRoom = current
		w.Objectives[0].Place = string(regions[(here+1)%len(regions)].ID)
	}
	return generatedMap{world: w, states: []story.SwipeState{st}}
}

func TestPropertyNoSharedCell(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		m := roommap.Build(g.world, g.states)
		seen := map[[2]int]ident.RoomID{}
		for _, r := range m.Rooms {
			if r.Column < 0 || r.Row < 0 {
				rt.Fatalf("negative cell for %s: %+v", r.ID, r)
			}
			cell := [2]int{r.Column, r.Row}
			if other, ok := seen[cell]; ok {
				rt.Fatalf("Rooms %s and %s share cell %v", other, r.ID, cell)
			}
			seen[cell] = r.ID
		}
	})
}

func TestPropertyNoWayPassesThroughARoomItDoesNotJoin(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		m := roommap.Build(g.world, g.states)
		rooms := roomsByID(m)
		for _, way := range m.Ways {
			a, okA := rooms[way.From]
			b, okB := rooms[way.To]
			if !okA || !okB {
				rt.Fatalf("way %+v names a Room outside the map", way)
			}
			for _, r := range m.Rooms {
				if r.ID == way.From || r.ID == way.To {
					continue
				}
				if between(r, a, b) {
					rt.Fatalf("way %s-%s passes through %s: a=%+v b=%+v p=%+v", way.From, way.To, r.ID, a, b, r)
				}
			}
		}
	})
}

func TestPropertyUnconnectedRoomsAreNeverBesideEachOther(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		everyone := roommap.Build(g.world, g.states)
		for i := range g.world.Map.Regions {
			for j := range g.world.Map.Regions[i].Rooms {
				g.world.Map.Regions[i].Rooms[j].Hidden = rapid.Bool().Draw(rt, "hidden")
			}
		}
		some := roommap.Build(g.world, g.states)
		rooms := some.Rooms
		// Ways of hidden Rooms count, so the groups need the map with every Room. A travel exit has
		// the ID of the first visible Room of its area, so they need the map with hidden Rooms too.
		group := map[ident.RoomID]int{}
		for i, r := range slices.Concat(everyone.Rooms, rooms) {
			group[r.ID] = i
		}
		ways := slices.Concat(everyone.Ways, some.Ways)
		for range group {
			for _, w := range ways {
				group[w.From] = min(group[w.From], group[w.To])
				group[w.To] = group[w.From]
			}
		}
		for _, p := range rooms {
			for _, q := range rooms {
				if group[p.ID] != group[q.ID] && max(p.Column-q.Column, q.Column-p.Column)+max(p.Row-q.Row, q.Row-p.Row) == 1 {
					rt.Fatalf("%s and %s are side by side without a way: %+v", p.ID, q.ID, rooms)
				}
			}
		}
	})
}

func TestPropertyAGridComesBackAsDrawn(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		steps := map[string][2]int{"north": {0, -1}, "south": {0, 1}, "east": {1, 0}, "west": {-1, 0}}
		opposite := map[string]string{"north": "south", "south": "north", "east": "west", "west": "east"}
		cells := [][2]int{{0, 0}}
		rooms := []world.Room{{ID: "r0", Name: "R0", Exits: map[string]ident.RoomID{}}}
		for range rapid.IntRange(1, 14).Draw(rt, "steps") {
			from := rapid.IntRange(0, len(cells)-1).Draw(rt, "from")
			side := rapid.SampledFrom(propertyDirections[:4]).Draw(rt, "side")
			cell := [2]int{cells[from][0] + steps[side][0], cells[from][1] + steps[side][1]}
			to := slices.Index(cells, cell)
			if to < 0 {
				to = len(cells)
				cells = append(cells, cell)
				id := fmt.Sprintf("r%d", to)
				rooms = append(rooms, world.Room{ID: ident.RoomID(id), Name: id, Exits: map[string]ident.RoomID{}})
			}
			rooms[from].Exits[side] = rooms[to].ID
			if rapid.Bool().Draw(rt, "both ways") {
				rooms[to].Exits[opposite[side]] = rooms[from].ID
			}
		}
		m := roommap.Build(testWorld(region("reg", "Grid", false, rooms...)), []story.SwipeState{state("r0")})
		left, top := cells[0][0], cells[0][1]
		for _, c := range cells {
			left, top = min(left, c[0]), min(top, c[1])
		}
		for i, r := range m.Rooms {
			if want := [2]int{cells[i][0] - left, cells[i][1] - top}; want != [2]int{r.Column, r.Row} {
				rt.Fatalf("%s is at %d,%d, want %v", r.ID, r.Column, r.Row, want)
			}
		}
	})
}

func TestPropertyARoomThatAppearsKeepsTheOrderOfTheOthers(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		here := g.states[0].CurrentRoomID
		var before, after []story.SwipeState
		if rapid.Bool().Draw(rt, "the story adds it") {
			later := state(string(here), g.states[0].Objectives)
			later.AddedRooms = maps.Clone(g.states[0].AddedRooms)
			if later.AddedRooms == nil {
				later.AddedRooms = map[ident.RoomID]story.AddedRoom{}
			}
			added := story.AddedRoom{ID: "a_new_one", Name: "A New One"}
			if rapid.Bool().Draw(rt, "it has a Region") {
				added.RegionID = rapid.SampledFrom(g.world.Map.Regions).Draw(rt, "Region").ID
			}
			if rapid.Bool().Draw(rt, "it joins") {
				added.Joins = here
				added.Direction = rapid.SampledFrom(append([]string{""}, propertyDirections...)).Draw(rt, "side")
			}
			later.AddedRooms[added.ID] = added
			before, after = g.states, append(slices.Clone(g.states), later)
		} else {
			ids := g.world.Map.Rooms()
			appears := rapid.SampledFrom(ids).Draw(rt, "appears").ID
			for i := range g.world.Map.Regions {
				for j := range g.world.Map.Regions[i].Rooms {
					g.world.Map.Regions[i].Rooms[j].Hidden = rapid.Bool().Draw(rt, "hidden")
				}
			}
			seen := g.states[0]
			seen.CurrentRoomID = appears
			before, after = g.states, append([]story.SwipeState{seen}, g.states...)
		}
		old, now := roommap.Build(g.world, before), roomsByID(roommap.Build(g.world, after))
		for _, p := range old.Rooms {
			for _, q := range old.Rooms {
				// A travel exit goes where the Rooms leave space.
				if p.TravelExit || q.TravelExit {
					continue
				}
				if cmp.Compare(p.Column, q.Column) != cmp.Compare(now[p.ID].Column, now[q.ID].Column) ||
					cmp.Compare(p.Row, q.Row) != cmp.Compare(now[p.ID].Row, now[q.ID].Row) {
					rt.Fatalf("%s and %s changed their order:\n%+v\n%+v", p.ID, q.ID, old.Rooms, now)
				}
			}
		}
	})
}

func TestPropertyATravelExitKeepsTheOrderOfTheRooms(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		now := roomsByID(roommap.Build(g.world, g.states))
		g.world.Objectives = nil
		old := roommap.Build(g.world, g.states)
		for _, p := range old.Rooms {
			for _, q := range old.Rooms {
				if cmp.Compare(p.Column, q.Column) != cmp.Compare(now[p.ID].Column, now[q.ID].Column) ||
					cmp.Compare(p.Row, q.Row) != cmp.Compare(now[p.ID].Row, now[q.ID].Row) {
					rt.Fatalf("%s and %s changed their order:\n%+v\n%+v", p.ID, q.ID, old.Rooms, now)
				}
			}
		}
	})
}

func TestPropertyTheRouteLeadsFromTheCurrentRoomToEachHighlightThatWaysReach(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		m := roommap.Build(g.world, g.states)
		rooms := roomsByID(m)
		onRoute := map[ident.RoomID]bool{g.states[0].CurrentRoomID: true}
		leaves := map[ident.RoomID]bool{}
		for _, way := range m.Ways {
			if !way.Route {
				continue
			}
			if !onRoute[way.From] || onRoute[way.To] {
				rt.Fatalf("route way %+v does not go on from the current Room: %+v", way, m.Ways)
			}
			onRoute[way.To] = true
			leaves[way.From], leaves[way.To] = false, true
		}
		for id, last := range leaves {
			if last && !rooms[id].Highlight {
				rt.Fatalf("the route ends in %s, which has no highlight: %+v", id, m.Ways)
			}
		}
		reached := map[ident.RoomID]bool{g.states[0].CurrentRoomID: true}
		for range m.Rooms {
			for _, way := range m.Ways {
				if reached[way.From] || reached[way.To] {
					reached[way.From], reached[way.To] = true, true
				}
			}
		}
		for _, r := range m.Rooms {
			named := r.TravelExit || slices.ContainsFunc(g.world.Objectives, func(o world.Objective) bool { return o.Place == string(r.ID) })
			if r.Highlight && named && reached[r.ID] && !onRoute[r.ID] {
				rt.Fatalf("no route to %s: %+v", r.ID, m.Ways)
			}
		}
	})
}

func TestPropertySameInputGivesTheSameMap(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		want := roommap.Build(g.world, g.states)
		for i := 0; i < 5; i++ {
			if got := roommap.Build(g.world, g.states); !reflect.DeepEqual(got, want) {
				rt.Fatalf("run %d differs:\n got %+v\nwant %+v", i, got, want)
			}
		}
	})
}

func denseMap(rt *rapid.T) generatedMap {
	const count = 12
	allIDs := make([]ident.RoomID, count)
	for i := range allIDs {
		allIDs[i] = ident.RoomID(fmt.Sprintf("room%d", i))
	}
	rooms := make([]world.Room, count)
	for i, id := range allIDs {
		exits := map[string]ident.RoomID{}
		for _, dir := range propertyDirections {
			if rapid.Bool().Draw(rt, fmt.Sprintf("has_%s_%d", dir, i)) {
				exits[dir] = allIDs[rapid.IntRange(0, count-1).Draw(rt, fmt.Sprintf("to_%s_%d", dir, i))]
			}
		}
		rooms[i] = world.Room{ID: id, Name: fmt.Sprintf("Room %d", i), Exits: exits}
	}
	w := testWorld(region("reg", "Dense", false, rooms...))
	return generatedMap{world: w, states: []story.SwipeState{state("room0")}}
}

func TestPropertyBuildEnds(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := denseMap(rt)
		roommap.Build(g.world, g.states)
	})
}

func TestPropertyTheWholeMapShowsEveryRoomOnce(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		w := randomMap(rt).world
		times := map[ident.RoomID]int{}
		for _, area := range roommap.Whole(w) {
			cells := map[[2]int]ident.RoomID{}
			for _, r := range area.Rooms {
				times[r.ID]++
				cell := [2]int{r.Column, r.Row}
				if other, taken := cells[cell]; taken || r.Column < 0 || r.Row < 0 {
					rt.Fatalf("Room %s is in cell %v, with %q", r.ID, cell, other)
				}
				cells[cell] = r.ID
			}
		}
		for _, room := range w.Map.Rooms() {
			if times[room.ID] != 1 {
				rt.Fatalf("Room %s is on the map %d times", room.ID, times[room.ID])
			}
		}
		if len(times) != len(w.Map.Rooms()) {
			rt.Fatalf("%d Rooms on the map, %d in the World", len(times), len(w.Map.Rooms()))
		}
	})
}
