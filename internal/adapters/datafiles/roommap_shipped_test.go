package datafiles_test

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestRoomMapDrawsEveryRegionOfTheShippedWorldsWithAllRoomsVisible(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	for _, original := range shipped.Worlds {
		w := original.Clone()
		for ri := range w.Map.Regions {
			w.Map.Regions[ri].Hidden = false
			for mi := range w.Map.Regions[ri].Rooms {
				w.Map.Regions[ri].Rooms[mi].Hidden = false
			}
		}
		for _, region := range w.Map.Regions {
			if len(region.Rooms) == 0 {
				continue
			}
			start := region.Rooms[0].ID
			name := fmt.Sprintf("%s/%s", w.Key, region.ID)
			m := roommap.Build(w, []story.SwipeState{{CurrentRoomID: start}})
			checkAnswer(t, name, region, m)
		}
	}
}

func TestRoomMapPutsEachRoomOfTheGreyBuildingInItsCell(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	var w world.World
	for _, original := range shipped.Worlds {
		if original.Key == "the_pk_girl" {
			w = original.Clone()
			break
		}
	}
	if w.Key != "the_pk_girl" {
		t.Fatal("the_pk_girl not loaded")
	}
	for ri := range w.Map.Regions {
		w.Map.Regions[ri].Hidden = false
		for mi := range w.Map.Regions[ri].Rooms {
			w.Map.Regions[ri].Rooms[mi].Hidden = false
		}
	}
	m := roommap.Build(w, []story.SwipeState{{CurrentRoomID: "security_check"}})
	want := map[ident.RoomID][2]int{
		"bar":                   {2, 0},
		"roadside":              {2, 1},
		"alley_east":            {3, 1},
		"passage_to_the_street": {0, 3},
		"front_entrance":        {2, 2},
		"security_check":        {3, 2},
		"cellar_main":           {0, 4},
		"side_room":             {1, 3},
		"long_hall":             {3, 3},
		"copy_room":             {3, 4},
	}
	if len(m.Rooms) != len(want) {
		t.Fatalf("grey building has %d Rooms, want %d: %+v", len(m.Rooms), len(want), m.Rooms)
	}
	for _, r := range m.Rooms {
		cell, ok := want[r.ID]
		if !ok {
			t.Errorf("unexpected Room on the grey building map: %+v", r)
			continue
		}
		if r.Column != cell[0] || r.Row != cell[1] {
			t.Errorf("Room %s at (%d,%d), want (%d,%d)", r.ID, r.Column, r.Row, cell[0], cell[1])
		}
	}
}

func TestRoomMapArrowsOfTheSecondMorningOpenOneAfterTheOther(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	w := shipped.Worlds[slices.IndexFunc(shipped.Worlds, func(w world.World) bool { return w.Key == "the_pk_girl" })]
	scenario := w.Scenarios[slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return s.ID == "the_second_morning" })]

	progress := story.StartingObjectives(w.Objectives, scenario.Objectives)
	var states []story.SwipeState
	for i, step := range []struct {
		ends    ident.ObjectiveKey
		current ident.ObjectiveKey
		// room is away from the place of the current Objective, so that it can be marked.
		room   ident.RoomID
		arrows []string
	}{
		{"", "a_name_at_breakfast", scenario.StartingRoomID, nil},
		{"a_name_at_breakfast", "ethan_and_rosa", "living_room", []string{"Ethan's Building"}},
		{"ethan_and_rosa", "word_of_a_silo", "ethans_den", []string{"Monika's House"}},
		{"word_of_a_silo", "the_plaza", "living_room", []string{"Plaza District"}},
		{"the_plaza", "home_for_dinner", "intersection", []string{"Monika's House"}},
	} {
		if step.ends != "" {
			progress = progress.Clone()
			progress.MarkDoneAndPromote(w.Objectives, []story.CompletedObjective{{Key: step.ends}}, ident.MessageID(i))
		}
		var current []ident.ObjectiveKey
		for _, o := range progress.Current(w.Objectives) {
			current = append(current, o.Key)
		}
		if !slices.Equal(current, []ident.ObjectiveKey{step.current}) {
			t.Errorf("after %q: current = %v, want %s", step.ends, current, step.current)
		}
		states = append(states, story.SwipeState{CurrentRoomID: step.room, Objectives: progress})
		m := roommap.Build(w, states)
		var arrows []string
		for _, r := range m.Rooms {
			if r.Highlight {
				arrows = append(arrows, r.Name)
			}
		}
		for _, p := range m.OtherPlaces {
			if p.Highlight {
				arrows = append(arrows, p.Name)
			}
		}
		if !slices.Equal(arrows, step.arrows) {
			t.Errorf("after %q: arrows = %q, want %q", step.ends, arrows, step.arrows)
		}
	}
}

func checkAnswer(t *testing.T, name string, region world.Region, m roommap.Map) {
	t.Helper()
	if m.Title == "" || m.OnTheRoad {
		t.Fatalf("%s: title %q, on road %v", name, m.Title, m.OnTheRoad)
	}
	rooms := map[ident.RoomID]roommap.Room{}
	cells := map[[2]int]ident.RoomID{}
	maxCol, maxRow := -1, -1
	cols, rows := map[int]bool{}, map[int]bool{}
	for _, r := range m.Rooms {
		rooms[r.ID] = r
		cell := [2]int{r.Column, r.Row}
		if other, ok := cells[cell]; ok {
			t.Fatalf("%s: %s and %s share cell %v", name, other, r.ID, cell)
		}
		cells[cell] = r.ID
		if r.Column < 0 || r.Row < 0 {
			t.Fatalf("%s: %s has negative cell %+v", name, r.ID, r)
		}
		cols[r.Column], rows[r.Row] = true, true
		if r.Column > maxCol {
			maxCol = r.Column
		}
		if r.Row > maxRow {
			maxRow = r.Row
		}
	}
	for c := 0; c <= maxCol; c++ {
		if !cols[c] {
			t.Errorf("%s: column %d is empty", name, c)
		}
	}
	for r := 0; r <= maxRow; r++ {
		if !rows[r] {
			t.Errorf("%s: row %d is empty", name, r)
		}
	}
	for _, rm := range region.Rooms {
		if _, ok := rooms[rm.ID]; !ok {
			t.Errorf("%s: Room %s of the Region is missing from its map: %+v", name, rm.ID, m.Rooms)
		}
	}
	for _, way := range m.Ways {
		a, okA := rooms[way.From]
		b, okB := rooms[way.To]
		if !okA || !okB {
			t.Errorf("%s: way %+v names a Room outside the map", name, way)
			continue
		}
		for _, r := range m.Rooms {
			if r.ID == way.From || r.ID == way.To {
				continue
			}
			if between(r, a, b) {
				t.Errorf("%s: way %s-%s passes through %s", name, way.From, way.To, r.ID)
			}
		}
	}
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
