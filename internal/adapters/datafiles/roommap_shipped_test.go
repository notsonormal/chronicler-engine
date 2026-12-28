package datafiles_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// TestRoomMapDrawsEveryRegionOfTheShippedWorldsWithAllRoomsVisible checks parts 1 to 3 on
// every Region of the three shipped Worlds with every hidden mark cleared.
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
			if testing.Verbose() {
				t.Logf("%s\n%s", name, Draw(m))
			}
		}
	}
}

// TestRoomMapGreyBuildingMatchesTheMock checks the hard layout case of the ticket:
// with every Room visible, the grey building has the mock's cells.
func TestRoomMapGreyBuildingMatchesTheMock(t *testing.T) {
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
		"bar":            {0, 0},
		"roadside":       {0, 1},
		"alley_east":     {1, 1},
		"security_check": {1, 2},
		"copy_room":      {1, 3},
		"cellar_main":    {0, 4},
		"side_room":      {1, 4},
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

// Draw is the grid as text: each cell holds the Room name, with * for the here Room
// and ! before a highlighted Room.
func Draw(m roommap.Map) string {
	maxCol, maxRow := 0, 0
	for _, r := range m.Rooms {
		if r.Column > maxCol {
			maxCol = r.Column
		}
		if r.Row > maxRow {
			maxRow = r.Row
		}
	}
	grid := make([][]string, maxRow+1)
	for r := range grid {
		grid[r] = make([]string, maxCol+1)
	}
	for _, room := range m.Rooms {
		label := room.Name
		if room.Highlight {
			label = "!" + label
		}
		if room.Here {
			label = "*" + label
		}
		grid[room.Row][room.Column] = label
	}
	widths := make([]int, maxCol+1)
	for c := range widths {
		for r := range grid {
			if len(grid[r][c]) > widths[c] {
				widths[c] = len(grid[r][c])
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Title: %s\n", m.Title)
	for r := range grid {
		for c := range grid[r] {
			cell := grid[r][c]
			b.WriteString(cell)
			b.WriteString(strings.Repeat(" ", widths[c]-len(grid[r][c])+1))
		}
		b.WriteString("\n")
	}
	for _, way := range m.Ways {
		mark := "-"
		if way.Stairs {
			mark = "stairs"
		}
		if way.Added {
			mark += "+added"
		}
		fmt.Fprintf(&b, "Way %s -- %s (%s)\n", way.From, way.To, mark)
	}
	if len(m.Places) > 0 {
		var places []string
		for _, p := range m.Places {
			s := p.Name
			if p.Highlight {
				s = "!" + s
			}
			places = append(places, s)
		}
		fmt.Fprintf(&b, "Places: %s\n", strings.Join(places, ", "))
	}
	return b.String()
}
