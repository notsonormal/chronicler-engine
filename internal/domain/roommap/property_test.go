package roommap_test

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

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

// randomMap draws a small World with independent random exits, so cycles and exits
// that contradict each other occur, and a state that may add Rooms.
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
	// Random exits are drawn after every Room id is known.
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
	w := testWorld(regions...)
	current := allIDs[rapid.IntRange(0, len(allIDs)-1).Draw(rt, "current")]
	st := state(string(current))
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
				t.Fatalf("negative cell for %s: %+v", r.ID, r)
			}
			cell := [2]int{r.Column, r.Row}
			if other, ok := seen[cell]; ok {
				t.Fatalf("Rooms %s and %s share cell %v", other, r.ID, cell)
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
				t.Fatalf("way %+v names a Room outside the map", way)
			}
			for _, r := range m.Rooms {
				if r.ID == way.From || r.ID == way.To {
					continue
				}
				if between(r, a, b) {
					t.Fatalf("way %s-%s passes through %s: a=%+v b=%+v p=%+v", way.From, way.To, r.ID, a, b, r)
				}
			}
		}
	})
}

func TestPropertyOrderKeptWhenExitsAgree(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		constraints, acyclic := agreedOrders(g.world)
		if !acyclic {
			// Contradicting exits can make the agreed orders impossible to all hold.
			return
		}
		m := roommap.Build(g.world, g.states)
		rooms := roomsByID(m)
		for _, c := range constraints {
			a, okA := rooms[c.less]
			b, okB := rooms[c.greater]
			if !okA || !okB {
				continue
			}
			if c.axis == 0 && a.Column >= b.Column {
				t.Fatalf("%s must stay left of %s; a=%+v b=%+v all=%+v", c.less, c.greater, a, b, g.world.Map)
			}
			if c.axis == 1 && a.Row >= b.Row {
				t.Fatalf("%s must stay above %s; a=%+v b=%+v all=%+v", c.less, c.greater, a, b, g.world.Map)
			}
		}
	})
}

type testConstraint struct {
	less, greater ident.RoomID
	axis          int
}

// agreedOrders returns the cardinal orders that both exits of a Room pair state, and
// whether those orders can all hold at once.
func agreedOrders(w world.World) ([]testConstraint, bool) {
	byID := map[ident.RoomID]world.Room{}
	for _, r := range w.Map.Rooms() {
		byID[r.ID] = r
	}
	dirOf := func(from ident.RoomID, to ident.RoomID) []string {
		var out []string
		for d, target := range byID[from].Exits {
			if target == to {
				out = append(out, strings.ToLower(d))
			}
		}
		return out
	}
	var constraints []testConstraint
	seen := map[testConstraint]bool{}
	for _, source := range byID {
		for dir, target := range source.Exits {
			if source.ID == target {
				continue
			}
			if _, ok := byID[target]; !ok {
				continue
			}
			rev := reverseTestDirection(dir)
			if rev == "" {
				continue
			}
			found := false
			for _, back := range dirOf(target, source.ID) {
				if back == rev {
					found = true
				}
			}
			if !found {
				continue
			}
			var c testConstraint
			switch strings.ToLower(dir) {
			case "east":
				c = testConstraint{less: source.ID, greater: target, axis: 0}
			case "west":
				c = testConstraint{less: target, greater: source.ID, axis: 0}
			case "south":
				c = testConstraint{less: source.ID, greater: target, axis: 1}
			case "north":
				c = testConstraint{less: target, greater: source.ID, axis: 1}
			default:
				continue
			}
			if !seen[c] {
				seen[c] = true
				constraints = append(constraints, c)
			}
		}
	}
	for axis := 0; axis < 2; axis++ {
		if !testAcyclic(byID, constraints, axis) {
			return constraints, false
		}
	}
	return constraints, true
}

func testAcyclic(byID map[ident.RoomID]world.Room, constraints []testConstraint, axis int) bool {
	indeg := map[ident.RoomID]int{}
	out := map[ident.RoomID][]ident.RoomID{}
	for id := range byID {
		indeg[id] = 0
	}
	for _, c := range constraints {
		if c.axis != axis {
			continue
		}
		out[c.less] = append(out[c.less], c.greater)
		indeg[c.greater]++
	}
	var queue []ident.RoomID
	for id, d := range indeg {
		if d == 0 {
			queue = append(queue, id)
		}
	}
	seen := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		seen++
		for _, next := range out[id] {
			indeg[next]--
			if indeg[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return seen == len(byID)
}

func reverseTestDirection(dir string) string {
	switch strings.ToLower(dir) {
	case "north":
		return "south"
	case "south":
		return "north"
	case "east":
		return "west"
	case "west":
		return "east"
	case "up":
		return "down"
	case "down":
		return "up"
	}
	return ""
}

func TestPropertySameInputGivesTheSameMap(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		g := randomMap(rt)
		want := roommap.Build(g.world, g.states)
		for i := 0; i < 5; i++ {
			if got := roommap.Build(g.world, g.states); !reflect.DeepEqual(got, want) {
				t.Fatalf("run %d differs:\n got %+v\nwant %+v", i, got, want)
			}
		}
	})
}

// denseMap draws 12 Rooms in one Region with up to six contradicting exits each.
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

// buildEndsWithin runs Build in a goroutine and fails if it does not return inside
// the limit, so a loop that never ends fails the test instead of hanging it.
func buildEndsWithin(rt *rapid.T, g generatedMap, limit time.Duration) {
	done := make(chan struct{})
	go func() {
		_ = roommap.Build(g.world, g.states)
		close(done)
	}()
	deadline := time.Now().Add(limit)
	for {
		select {
		case <-done:
			return
		default:
		}
		if time.Now().After(deadline) {
			rt.Fatalf("Build did not end within %s", limit)
		}
		runtime.Gosched()
	}
}

// TestPropertyBuildEnds runs Build on dense, contradicting maps of up to 12 Rooms
// and fails when one Build does not end within two seconds.
func TestPropertyBuildEnds(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		buildEndsWithin(rt, denseMap(rt), 2*time.Second)
	})
}
