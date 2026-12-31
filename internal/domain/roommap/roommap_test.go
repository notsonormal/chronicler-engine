package roommap_test

import (
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func testWorld(regions ...world.Region) world.World {
	return world.World{WorldMeta: world.WorldMeta{
		Map: world.Map{ID: "m", Name: "Map", Regions: regions},
	}}
}

func room(id, name string, hidden bool, exits map[string]ident.RoomID) world.Room {
	return world.Room{ID: ident.RoomID(id), Name: name, Hidden: hidden, Exits: exits}
}

func region(id, name string, hidden bool, rooms ...world.Room) world.Region {
	return world.Region{ID: ident.RegionID(id), Name: name, Hidden: hidden, Rooms: rooms}
}

func state(roomID string, objectives ...story.ObjectiveProgress) story.SwipeState {
	s := story.SwipeState{CurrentRoomID: ident.RoomID(roomID)}
	if len(objectives) > 0 {
		s.Objectives = objectives[0]
	}
	return s
}

func at(id ident.MessageID) *ident.MessageID { return &id }

func roomsByID(m roommap.Map) map[ident.RoomID]roommap.Room {
	out := make(map[ident.RoomID]roommap.Room, len(m.Rooms))
	for _, r := range m.Rooms {
		out[r.ID] = r
	}
	return out
}

func TestLabelLeavesOutThePrefixBeforeColonSpace(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Grey Building: Street": "Street",
		"Street":                "Street",
		"A: B: C":               "C",
	}
	for in, want := range cases {
		w := testWorld(region("reg", "Region", false, world.Room{ID: "a", Name: in}))
		if got := roommap.Build(w, []story.SwipeState{state("a")}).Rooms[0].Name; got != want {
			t.Errorf("%q has the label %q, want %q", in, got, want)
		}
	}
}

func TestExitsSetDirectionAndWays(t *testing.T) {
	t.Parallel()
	w := testWorld(region("town", "Town Hall", false,
		room("hall", "Town Hall: Hall", false, map[string]ident.RoomID{"east": "kitchen", "north": "garden", "down": "cellar"}),
		room("kitchen", "Town Hall: Kitchen", false, map[string]ident.RoomID{"west": "hall"}),
		room("garden", "Town Hall: Garden", false, map[string]ident.RoomID{"south": "hall"}),
		room("cellar", "Town Hall: Cellar", false, map[string]ident.RoomID{"up": "hall"}),
	))
	got := roommap.Build(w, []story.SwipeState{state("hall")})
	if got.Title != "Town Hall" || got.OnTheRoad {
		t.Fatalf("title = %q, road = %v", got.Title, got.OnTheRoad)
	}
	rooms := roomsByID(got)
	if len(rooms) != 4 {
		t.Fatalf("rooms = %+v", got.Rooms)
	}
	hall, kitchen, garden, cellar := rooms["hall"], rooms["kitchen"], rooms["garden"], rooms["cellar"]
	if !hall.Here || hall.Name != "Hall" {
		t.Fatalf("hall = %+v", hall)
	}
	if kitchen.Column != hall.Column+1 || kitchen.Row != hall.Row {
		t.Errorf("east room = %+v, hall = %+v", kitchen, hall)
	}
	if garden.Row != hall.Row-1 || garden.Column != hall.Column {
		t.Errorf("north room = %+v, hall = %+v", garden, hall)
	}
	if cellar.Column != hall.Column || cellar.Row != hall.Row+1 {
		t.Errorf("down room = %+v, hall = %+v", cellar, hall)
	}
	wantWays := []roommap.Way{
		{From: "hall", To: "kitchen"},
		{From: "hall", To: "garden"},
		{From: "hall", To: "cellar"},
	}
	if !reflect.DeepEqual(got.Ways, wantWays) {
		t.Errorf("ways = %+v, want %+v", got.Ways, wantWays)
	}
}

func TestHiddenRoomAndRegionVisibility(t *testing.T) {
	t.Parallel()
	w := testWorld(
		region("town", "Town", false,
			room("a", "Town: Square", false, map[string]ident.RoomID{"east": "b"}),
			room("b", "Town: Shop", false, map[string]ident.RoomID{"west": "a"}),
			room("secret", "Town: Secret", true, map[string]ident.RoomID{"north": "a"}),
		),
		region("cave", "Cave", true,
			room("c1", "Cave: Mouth", false, map[string]ident.RoomID{}),
			room("c2", "Cave: Deep", true, map[string]ident.RoomID{}),
		),
	)
	t.Run("default shows only open rooms", func(t *testing.T) {
		got := roommap.Build(w, []story.SwipeState{state("a")})
		rooms := roomsByID(got)
		if len(rooms) != 2 || rooms["a"].ID == "" || rooms["b"].ID == "" {
			t.Fatalf("rooms = %+v", got.Rooms)
		}
		if got.Title != "Town" {
			t.Errorf("title = %q", got.Title)
		}
		if len(got.Ways) != 1 || got.Ways[0].From != "a" || got.Ways[0].To != "b" {
			t.Errorf("ways = %+v", got.Ways)
		}
	})
	t.Run("a Room visited in an earlier active swipe shows", func(t *testing.T) {
		got := roommap.Build(w, []story.SwipeState{state("secret"), state("a")})
		rooms := roomsByID(got)
		if _, ok := rooms["secret"]; !ok {
			t.Fatalf("secret room hidden: %+v", got.Rooms)
		}
		if _, ok := rooms["c1"]; ok {
			t.Fatalf("hidden Region room shown: %+v", got.Rooms)
		}
		found := false
		for _, way := range got.Ways {
			if (way.From == "a" && way.To == "secret") || (way.From == "secret" && way.To == "a") {
				found = true
			}
		}
		if !found {
			t.Errorf("way to visited hidden Room missing: %+v", got.Ways)
		}
	})
	t.Run("visiting one Room of a hidden Region shows only that Room", func(t *testing.T) {
		got := roommap.Build(w, []story.SwipeState{state("c1"), state("a")})
		rooms := roomsByID(got)
		if _, ok := rooms["c1"]; ok {
			t.Fatalf("c1 is on another map: %+v", got.Rooms)
		}
		if len(got.OtherPlaces) != 1 || got.OtherPlaces[0].Name != "Cave" {
			t.Fatalf("places = %+v", got.OtherPlaces)
		}
	})
}

func TestObjectiveRevealAndHighlight(t *testing.T) {
	t.Parallel()
	w := testWorld(
		region("town", "Town", false,
			room("a", "Town: Square", false, nil),
			room("b", "Town: Shop", true, nil),
		),
		region("cave", "Cave", true,
			room("c1", "Cave: Mouth", false, nil),
			room("c2", "Cave: Deep", true, nil),
		),
	)
	w.Objectives = []world.Objective{
		{Key: "shop", Place: "b"},
		{Key: "cave", Place: "cave"},
		{Key: "deep", Place: "c2"},
		{Key: "missing", Place: "nowhere"},
	}
	cases := []struct {
		name                 string
		objective            story.ObjectiveProgress
		visible              map[ident.RoomID]bool
		highlight            map[ident.RoomID]bool
		cavePlaceHighlighted bool
		deepVisibleFromC1    bool
	}{
		{
			name:      "waiting shows nothing",
			objective: story.ObjectiveProgress{"shop": {Status: story.ObjectiveWaiting}},
			visible:   map[ident.RoomID]bool{"a": true, "b": false},
		},
		{
			name:      "current shows and highlights a Room",
			objective: story.ObjectiveProgress{"shop": {Status: story.ObjectiveCurrent, StartedAt: at(1)}},
			visible:   map[ident.RoomID]bool{"a": true, "b": true},
			highlight: map[ident.RoomID]bool{"a": false, "b": true},
		},
		{
			name:      "done shows without a highlight",
			objective: story.ObjectiveProgress{"shop": {Status: story.ObjectiveDone}},
			visible:   map[ident.RoomID]bool{"a": true, "b": true},
			highlight: map[ident.RoomID]bool{"a": false, "b": false},
		},
		{
			name:      "skipped after current shows",
			objective: story.ObjectiveProgress{"shop": {Status: story.ObjectiveSkipped, StartedAt: at(1)}},
			visible:   map[ident.RoomID]bool{"a": true, "b": true},
		},
		{
			name:      "skipped from waiting shows nothing",
			objective: story.ObjectiveProgress{"shop": {Status: story.ObjectiveSkipped}},
			visible:   map[ident.RoomID]bool{"a": true, "b": false},
		},
		{
			name: "a Region as place shows open Rooms but not a Room hidden on its own",
			objective: story.ObjectiveProgress{
				"cave": {Status: story.ObjectiveCurrent, StartedAt: at(1)},
			},
			visible:              map[ident.RoomID]bool{"a": true, "c1": false, "c2": false},
			cavePlaceHighlighted: true,
		},
		{
			name: "a Room as place shows it even inside a hidden Region and when hidden on its own",
			objective: story.ObjectiveProgress{
				"deep": {Status: story.ObjectiveCurrent, StartedAt: at(1)},
			},
			visible:              map[ident.RoomID]bool{"a": true, "c1": false, "c2": false},
			cavePlaceHighlighted: true,
			deepVisibleFromC1:    true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := roommap.Build(w, []story.SwipeState{state("a", tc.objective)})
			rooms := roomsByID(got)
			for id, want := range tc.visible {
				if _, ok := rooms[id]; ok != want {
					t.Errorf("room %s visible = %v, want %v (map %+v)", id, ok, want, got.Rooms)
				}
			}
			for id, want := range tc.highlight {
				if r, ok := rooms[id]; ok && r.Highlight != want {
					t.Errorf("room %s highlight = %v, want %v", id, r.Highlight, want)
				}
			}
			if place, ok := findPlace(got, "Cave"); ok != tc.cavePlaceHighlighted || place.Highlight != tc.cavePlaceHighlighted {
				t.Errorf("Cave place = %+v, found %v, want %v", got.OtherPlaces, ok, tc.cavePlaceHighlighted)
			}
			inside := roomsByID(roommap.Build(w, []story.SwipeState{state("c1", tc.objective)}))
			if _, ok := inside["c2"]; ok != tc.deepVisibleFromC1 {
				t.Errorf("c2 is visible from c1: %v, want %v", ok, tc.deepVisibleFromC1)
			}
		})
	}
}

func findPlace(m roommap.Map, name string) (roommap.OtherPlace, bool) {
	for _, p := range m.OtherPlaces {
		if p.Name == name {
			return p, true
		}
	}
	return roommap.OtherPlace{}, false
}

func TestRegionAsPlaceDoesNotRevealOwnHiddenRoomOnAnotherMap(t *testing.T) {
	t.Parallel()
	w := testWorld(region("town", "Town", false,
		room("a", "Town: Square", false, nil),
		room("b", "Town: Secret", true, nil),
	))
	w.Objectives = []world.Objective{{Key: "town", Place: "town"}}
	got := roommap.Build(w, []story.SwipeState{state("a", story.ObjectiveProgress{
		"town": {Status: story.ObjectiveCurrent, StartedAt: at(1)},
	})})
	rooms := roomsByID(got)
	if _, ok := rooms["b"]; ok {
		t.Fatalf("own hidden Room revealed by Region place: %+v", got.Rooms)
	}
	if len(got.OtherPlaces) != 0 {
		t.Fatalf("places = %+v", got.OtherPlaces)
	}
}

func TestRegionPlaceHasNoHighlightWhileInThatRegion(t *testing.T) {
	t.Parallel()
	w := testWorld(
		region("town", "Town", false,
			room("a", "Town: Square", false, nil),
			room("street", "Town: Street", false, nil),
		),
		region("hill", "Hill", false,
			room("top", "Hill: Top", false, nil),
		),
	)
	w.Objectives = []world.Objective{{Key: "town", Place: "town"}, {Key: "top", Place: "top"}}
	progress := story.ObjectiveProgress{"town": {Status: story.ObjectiveCurrent, StartedAt: at(1)}}
	got := roommap.Build(w, []story.SwipeState{state("a", progress)})
	for _, r := range got.Rooms {
		if r.Highlight {
			t.Errorf("Room in the named Region highlighted while there: %+v", r)
		}
	}
	if place, ok := findPlace(got, "Hill"); ok && place.Highlight {
		t.Errorf("Hill highlighted by Town objective: %+v", got.OtherPlaces)
	}
	got = roommap.Build(w, []story.SwipeState{state("a", story.ObjectiveProgress{
		"top": {Status: story.ObjectiveCurrent, StartedAt: at(1)},
	})})
	if roomsByID(got)["a"].Highlight {
		t.Error("the Room he is in is highlighted")
	}
	if place, ok := findPlace(got, "Hill"); !ok || !place.Highlight {
		t.Errorf("Hill place should be highlighted: %+v", got.OtherPlaces)
	}
}

func TestHiddenRoomIsPlacedBeforeTrimming(t *testing.T) {
	t.Parallel()
	w := testWorld(region("town", "Town", false,
		room("a", "Town: Square", false, map[string]ident.RoomID{"east": "b", "north": "secret"}),
		room("b", "Town: Shop", false, map[string]ident.RoomID{"west": "a"}),
		room("secret", "Town: Secret", true, map[string]ident.RoomID{"south": "a"}),
	))
	hidden := roommap.Build(w, []story.SwipeState{state("a")})
	shown := roommap.Build(w, []story.SwipeState{state("a"), state("secret")})
	hr, sr := roomsByID(hidden), roomsByID(shown)
	if _, ok := sr["secret"]; !ok {
		t.Fatal("secret not shown after visit")
	}
	if relative(hr["a"], hr["b"]) != relative(sr["a"], sr["b"]) {
		t.Errorf("a/b ordering changed: hidden %+v %+v, shown %+v %+v", hr["a"], hr["b"], sr["a"], sr["b"])
	}
	if sr["b"].Column != sr["a"].Column+1 || sr["b"].Row != sr["a"].Row {
		t.Errorf("b moved west/row when secret appeared: a=%+v b=%+v", sr["a"], sr["b"])
	}
	if !hasNoEmptyColumnsOrRows(shown) {
		t.Errorf("empty row/column left: %+v", shown.Rooms)
	}
}

func relative(a, b roommap.Room) [2]int {
	return [2]int{sign(b.Column - a.Column), sign(b.Row - a.Row)}
}

func sign(v int) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}

func hasNoEmptyColumnsOrRows(m roommap.Map) bool {
	maxC, maxR := -1, -1
	cols, rows := map[int]bool{}, map[int]bool{}
	for _, r := range m.Rooms {
		if r.Column < 0 || r.Row < 0 {
			return false
		}
		cols[r.Column] = true
		rows[r.Row] = true
		if r.Column > maxC {
			maxC = r.Column
		}
		if r.Row > maxR {
			maxR = r.Row
		}
	}
	for c := 0; c <= maxC; c++ {
		if !cols[c] {
			return false
		}
	}
	for r := 0; r <= maxR; r++ {
		if !rows[r] {
			return false
		}
	}
	return true
}

func TestAreasPlacesAndAddedRooms(t *testing.T) {
	t.Parallel()
	w := testWorld(
		region("town", "Town", false,
			room("square", "Town: Square", false, map[string]ident.RoomID{"east": "meadow"}),
			room("barn", "Town: Barn", false, nil),
			room("attic", "Town: Attic", false, nil),
		),
		region("field", "Field", false,
			room("meadow", "Field: Meadow", false, map[string]ident.RoomID{"west": "square"}),
		),
		region("hill", "Hill", false,
			room("top", "Hill: Top", false, nil),
		),
	)
	t.Run("an exit joins Regions into one map", func(t *testing.T) {
		got := roommap.Build(w, []story.SwipeState{state("square")})
		if got.Title != "Town" {
			t.Errorf("title = %q", got.Title)
		}
		if _, ok := roomsByID(got)["meadow"]; !ok {
			t.Errorf("meadow missing from joined map: %+v", got.Rooms)
		}
		if place, ok := findPlace(got, "Hill"); !ok || place.Highlight {
			t.Errorf("places = %+v", got.OtherPlaces)
		}
		if _, ok := findPlace(got, "Field"); ok {
			t.Errorf("joined Region shown as other place: %+v", got.OtherPlaces)
		}
	})
	t.Run("Rooms of one Region share a map without exits", func(t *testing.T) {
		got := roommap.Build(w, []story.SwipeState{state("barn")})
		rooms := roomsByID(got)
		if _, ok := rooms["square"]; !ok {
			t.Errorf("square missing from Region map: %+v", got.Rooms)
		}
		for _, way := range got.Ways {
			if way.From == "barn" || way.To == "barn" {
				t.Errorf("unjoined Room in Region has a way: %+v", way)
			}
		}
	})
	t.Run("added Room with Region stays on that map without a join", func(t *testing.T) {
		st := state("square")
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"added_tower": {ID: "added_tower", Name: "Town: Tower", RegionID: "town"},
		}
		got := roommap.Build(w, []story.SwipeState{st})
		r, ok := roomsByID(got)["added_tower"]
		if !ok || r.Name != "Tower" {
			t.Fatalf("added room = %+v, ok %v", r, ok)
		}
		for _, way := range got.Ways {
			if way.From == "added_tower" || way.To == "added_tower" {
				t.Errorf("added Room with Region but no join has a line: %+v", way)
			}
		}
	})
	t.Run("added Room with join has a way", func(t *testing.T) {
		st := state("square")
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"added_tower": {ID: "added_tower", Name: "Tower", Joins: "square", Direction: "north"},
		}
		got := roommap.Build(w, []story.SwipeState{st})
		rooms := roomsByID(got)
		r, ok := rooms["added_tower"]
		if !ok {
			t.Fatalf("added room = %+v", got.Rooms)
		}
		if r.Row != rooms["square"].Row-1 || r.Column != rooms["square"].Column {
			t.Errorf("added Room not north: added %+v, square %+v", r, rooms["square"])
		}
		found := false
		for _, way := range got.Ways {
			if way.From == "square" && way.To == "added_tower" {
				found = true
			}
		}
		if !found {
			t.Errorf("ways = %+v", got.Ways)
		}
	})
	t.Run("added Room without Region and join is its own place", func(t *testing.T) {
		st := state("square")
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"added_tower": {ID: "added_tower", Name: "Lonely: Tower"},
		}
		got := roommap.Build(w, []story.SwipeState{st})
		if _, ok := roomsByID(got)["added_tower"]; ok {
			t.Errorf("lonely added Room on local map: %+v", got.Rooms)
		}
		if place, ok := findPlace(got, "Tower"); !ok || place.Highlight {
			t.Errorf("places = %+v", got.OtherPlaces)
		}
		st.CurrentRoomID = "added_tower"
		got = roommap.Build(w, []story.SwipeState{st})
		if got.Title != "Tower" || len(got.Rooms) != 1 || !got.Rooms[0].Here {
			t.Errorf("map in lonely added Room = %+v", got)
		}
		if _, ok := findPlace(got, "Town"); !ok {
			t.Errorf("other places = %+v", got.OtherPlaces)
		}
	})
	t.Run("On the Road has no Rooms and no Ways", func(t *testing.T) {
		st := state("added_on_the_road")
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"added_on_the_road": story.OnTheRoad(),
		}
		got := roommap.Build(w, []story.SwipeState{st})
		if !got.OnTheRoad || got.Title != "On the Road" || len(got.Rooms) != 0 || len(got.Ways) != 0 {
			t.Fatalf("on road map = %+v", got)
		}
		if len(got.OtherPlaces) == 0 {
			t.Errorf("On the Road should still show the line of places: %+v", got.OtherPlaces)
		}
	})
}

func TestPlacesPutHighlightedFirstAndNameTheFirstVisibleRoomRegion(t *testing.T) {
	t.Parallel()
	w := testWorld(
		region("town", "Town", false,
			room("square", "Town: Square", false, nil),
		),
		region("hill", "Hill", true,
			room("top", "Hill: Top", false, nil),
		),
		region("field", "Field", false,
			room("meadow", "Field: Meadow", false, nil),
		),
	)
	w.Objectives = []world.Objective{{Key: "hill", Place: "hill"}}
	got := roommap.Build(w, []story.SwipeState{state("square", story.ObjectiveProgress{
		"hill": {Status: story.ObjectiveCurrent, StartedAt: at(1)},
	})})
	if len(got.OtherPlaces) != 2 || !got.OtherPlaces[0].Highlight || got.OtherPlaces[0].Name != "Hill" || got.OtherPlaces[1].Name != "Field" {
		t.Fatalf("places = %+v", got.OtherPlaces)
	}
}

func TestUnknownObjectivePlaceAndContradictingExitsDoNotBreakTheMap(t *testing.T) {
	t.Parallel()
	w := testWorld(region("town", "Town", false,
		room("a", "Town: A", false, map[string]ident.RoomID{"north": "b", "east": "b", "self": "a", "gone": "missing"}),
		room("b", "Town: B", false, map[string]ident.RoomID{"north": "a", "south": "a"}),
		room("c", "Town: C", false, map[string]ident.RoomID{"north": "a"}),
	))
	w.Objectives = []world.Objective{{Key: "x", Place: "nowhere"}}
	got := roommap.Build(w, []story.SwipeState{state("a", story.ObjectiveProgress{
		"x": {Status: story.ObjectiveCurrent, StartedAt: at(1)},
	})})
	rooms := roomsByID(got)
	if len(rooms) != 3 {
		t.Fatalf("rooms = %+v", got.Rooms)
	}
	if !hasNoEmptyColumnsOrRows(got) {
		t.Errorf("grid has empty row or column: %+v", got.Rooms)
	}
	seen := map[[2]int]bool{}
	for _, r := range got.Rooms {
		cell := [2]int{r.Column, r.Row}
		if seen[cell] {
			t.Fatalf("two Rooms share cell %v", cell)
		}
		seen[cell] = true
	}
	for _, way := range got.Ways {
		a, b := gotRoom(t, rooms, way.From), gotRoom(t, rooms, way.To)
		for _, r := range got.Rooms {
			if r.ID == way.From || r.ID == way.To {
				continue
			}
			if between(r, a, b) {
				t.Errorf("way %v-%v passes through %s", way.From, way.To, r.ID)
			}
		}
	}
}

func gotRoom(t *testing.T, rooms map[ident.RoomID]roommap.Room, id ident.RoomID) roommap.Room {
	t.Helper()
	r, ok := rooms[id]
	if !ok {
		t.Fatalf("way names hidden room %s", id)
	}
	return r
}

func between(p, a, b roommap.Room) bool {
	if p.ID == a.ID || p.ID == b.ID {
		return false
	}
	minC, maxC := a.Column, b.Column
	if minC > maxC {
		minC, maxC = maxC, minC
	}
	minR, maxR := a.Row, b.Row
	if minR > maxR {
		minR, maxR = maxR, minR
	}
	if p.Column < minC || p.Column > maxC || p.Row < minR || p.Row > maxR {
		return false
	}
	return (b.Column-a.Column)*(p.Row-a.Row)-(b.Row-a.Row)*(p.Column-a.Column) == 0
}

func TestDeterministicWithMapOrder(t *testing.T) {
	t.Parallel()
	w := testWorld(
		region("town", "Town", false,
			room("a", "A", false, map[string]ident.RoomID{"east": "b", "north": "c"}),
			room("b", "B", false, map[string]ident.RoomID{"west": "a"}),
			room("c", "C", false, map[string]ident.RoomID{"south": "a"}),
		),
	)
	states := []story.SwipeState{state("a")}
	first := roommap.Build(w, states)
	for i := 0; i < 20; i++ {
		if got := roommap.Build(w, states); !reflect.DeepEqual(got, first) {
			t.Fatalf("run %d differs: %+v != %+v", i, got, first)
		}
	}
}

func TestTheTitleNamesTheRegionOfTheCurrentRoomWhenRegionsShareAMap(t *testing.T) {
	t.Parallel()
	w := world.World{Map: world.Map{Regions: []world.Region{
		{ID: "bridge", Name: "Bridge", Rooms: []world.Room{{ID: "street", Name: "Street", Exits: map[string]ident.RoomID{"down": "cellar"}}}},
		{ID: "building", Name: "Building", Rooms: []world.Room{{ID: "cellar", Name: "Cellar"}}},
	}}}
	for room, want := range map[ident.RoomID]string{"street": "Bridge", "cellar": "Building"} {
		if got := roommap.Build(w, []story.SwipeState{{CurrentRoomID: room}}).Title; got != want {
			t.Errorf("title in %s = %q, want %q", room, got, want)
		}
	}
}

func travelWorld() world.World {
	mall := region("mall", "Mall", false,
		room("lot", "Mall: Lot", false, map[string]ident.RoomID{"north": "center"}),
		room("center", "Mall: Center", false, map[string]ident.RoomID{"south": "lot", "west": "parlor"}),
		room("parlor", "Mall: Parlor", false, map[string]ident.RoomID{"east": "center"}),
	)
	mall.TravelRoom, mall.TravelDirections = "lot", map[ident.RegionID]string{"bridge": "west"}
	bridge := region("bridge", "Bridge", true, room("street", "Bridge: Street", false, nil))
	bridge.TravelRoom = "street"
	w := testWorld(mall, bridge)
	w.Objectives = []world.Objective{{Key: "helicopter", Place: "lot"}, {Key: "chase", Place: "bridge"}}
	return w
}

func TestAHighlightedAreaIsAnExitOfTheRoomToTravelFrom(t *testing.T) {
	t.Parallel()
	now := func(helicopter, chase story.ObjectiveStatus) story.ObjectiveProgress {
		return story.ObjectiveProgress{"helicopter": {Status: helicopter}, "chase": {Status: chase}}
	}
	t.Run("before the area is known the route ends in the Room", func(t *testing.T) {
		got := roommap.Build(travelWorld(), []story.SwipeState{state("parlor", now(story.ObjectiveCurrent, story.ObjectiveWaiting))})
		want := []roommap.Way{{From: "parlor", To: "center", Route: true}, {From: "center", To: "lot", Route: true}}
		if len(got.Rooms) != 3 || !reflect.DeepEqual(got.Ways, want) || len(got.OtherPlaces) != 0 {
			t.Fatalf("map = %+v", got)
		}
	})
	t.Run("the area lies on its side of that Room and the route goes on to it", func(t *testing.T) {
		got := roommap.Build(travelWorld(), []story.SwipeState{state("center", now(story.ObjectiveDone, story.ObjectiveCurrent))})
		rooms := roomsByID(got)
		exit, lot := rooms["street"], rooms["lot"]
		if !exit.TravelExit || !exit.Highlight || exit.Name != "Bridge" || exit.Row != lot.Row || exit.Column != lot.Column-1 {
			t.Errorf("exit = %+v, lot = %+v", exit, lot)
		}
		want := []roommap.Way{{From: "center", To: "lot", Route: true}, {From: "lot", To: "street", Route: true}, {From: "center", To: "parlor"}}
		if !reflect.DeepEqual(got.Ways, want) {
			t.Errorf("ways = %+v, want %+v", got.Ways, want)
		}
		if len(got.OtherPlaces) != 0 {
			t.Errorf("other places = %+v", got.OtherPlaces)
		}
	})
	t.Run("a direction counts in reverse", func(t *testing.T) {
		w := travelWorld()
		w.Objectives = []world.Objective{{Key: "chase", Place: "mall"}}
		rooms := roomsByID(roommap.Build(w, []story.SwipeState{state("street", now("", story.ObjectiveCurrent))}))
		if exit, street := rooms["lot"], rooms["street"]; !exit.TravelExit || exit.Column != street.Column+1 || exit.Row != street.Row {
			t.Errorf("exit = %+v, street = %+v", exit, street)
		}
	})
	t.Run("an area without a highlight is only named", func(t *testing.T) {
		got := roommap.Build(travelWorld(), []story.SwipeState{state("center", now(story.ObjectiveDone, story.ObjectiveDone))})
		if len(got.Rooms) != 3 || !reflect.DeepEqual(got.OtherPlaces, []roommap.OtherPlace{{Name: "Bridge"}}) {
			t.Errorf("map = %+v", got)
		}
	})
	t.Run("without a visible Room to travel from the area is only named", func(t *testing.T) {
		for _, from := range []ident.RoomID{"", "center"} {
			w := travelWorld()
			w.Map.Regions[0].TravelRoom = from
			w.Map.Regions[0].Rooms[1].Hidden = true
			got := roommap.Build(w, []story.SwipeState{state("lot", now(story.ObjectiveDone, story.ObjectiveCurrent))})
			if len(got.Rooms) != 2 || !reflect.DeepEqual(got.OtherPlaces, []roommap.OtherPlace{{Name: "Bridge", Highlight: true}}) {
				t.Errorf("travel Room %q: map = %+v", from, got)
			}
		}
	})
}

func TestARegionAsPlaceGetsOneRouteToItsNearestRoom(t *testing.T) {
	t.Parallel()
	w := testWorld(
		region("cellar", "Cellar", false, room("deep", "Deep", false, map[string]ident.RoomID{"up": "street"})),
		region("bridge", "Bridge", false,
			room("street", "Street", false, map[string]ident.RoomID{"north": "bar", "east": "alley"}),
			room("bar", "Bar", false, nil), room("alley", "Alley", false, nil)),
	)
	w.Objectives = []world.Objective{{Key: "o", Place: "bridge"}}
	got := roommap.Build(w, []story.SwipeState{state("deep", story.ObjectiveProgress{"o": {Status: story.ObjectiveCurrent}})})
	var route []roommap.Way
	for _, way := range got.Ways {
		if way.Route {
			route = append(route, way)
		}
	}
	if want := []roommap.Way{{From: "deep", To: "street", Route: true}}; !reflect.DeepEqual(route, want) {
		t.Errorf("route = %+v, want %+v", route, want)
	}
}

func TestLayoutStartsABlockOnAClashAndKeepsExitDirectionOrder(t *testing.T) {
	t.Parallel()
	w := testWorld(region("reg", "Layout", false,
		room("a", "A", false, map[string]ident.RoomID{"east": "b", "south": "c"}),
		room("b", "B", false, map[string]ident.RoomID{"west": "a", "south": "d"}),
		room("c", "C", false, map[string]ident.RoomID{"east": "e"}),
		room("d", "D", false, map[string]ident.RoomID{"north": "b"}),
		room("e", "E", false, map[string]ident.RoomID{"west": "c"}),
		room("loose", "Loose", false, nil),
	))
	got := roommap.Build(w, []story.SwipeState{state("a")})
	if got.Title != "Layout" || len(got.Rooms) != 6 {
		t.Fatalf("map = %+v", got)
	}
	rooms := roomsByID(got)
	aRoom, bRoom, cRoom, dRoom, eRoom, loose := rooms["a"], rooms["b"], rooms["c"], rooms["d"], rooms["e"], rooms["loose"]
	if bRoom.Column <= aRoom.Column {
		t.Errorf("east exit not to the right: a=%+v b=%+v", aRoom, bRoom)
	}
	if cRoom.Row <= aRoom.Row {
		t.Errorf("south exit not below: a=%+v c=%+v", aRoom, cRoom)
	}
	if dRoom.Row <= bRoom.Row {
		t.Errorf("south exit not below: b=%+v d=%+v", bRoom, dRoom)
	}
	if eRoom.Column <= cRoom.Column {
		t.Errorf("clashing east exit lost order: c=%+v e=%+v", cRoom, eRoom)
	}
	for _, r := range got.Rooms {
		if r.ID == "loose" {
			continue
		}
		dc := r.Column - loose.Column
		dr := r.Row - loose.Row
		if dc < 0 {
			dc = -dc
		}
		if dr < 0 {
			dr = -dr
		}
		if dc+dr == 1 {
			t.Errorf("Room with no way is beside %s: %+v %+v", r.ID, loose, r)
		}
	}
	if len(got.Ways) != 4 {
		t.Fatalf("ways = %+v, want 4", got.Ways)
	}
	for _, way := range got.Ways {
		if way.From == "loose" || way.To == "loose" {
			t.Fatalf("loose Room has a way: %+v", way)
		}
	}
}
