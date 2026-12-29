package roommap

import (
	"slices"
	"testing"
)

func TestTrimKeepsAnEmptyColumnThatKeepsAWayOffTheCornerOfARoom(t *testing.T) {
	t.Parallel()
	cellar, sideOffices, office := point{0, 0}, point{2, 1}, point{2, 2}
	d := newDrawing(3, []link{{from: 0, to: 2}, {from: 1, to: 2}})
	d.put(block{rooms: []int{0, 1, 2}, cells: []point{cellar, sideOffices, office}}, point{})
	d.trim([]int{0, 1, 2})
	if want := []point{cellar, sideOffices, office}; !slices.Equal(d.cells, want) {
		t.Errorf("%v, want %v", d.cells, want)
	}
}

func TestTrimRemovesAnEmptyRowUnlessAWayWouldRunThroughARoom(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		links []link
		want  []point
	}{
		"a way would run through a Room": {[]link{{from: 0, to: 1}}, []point{{0, 0}, {2, 3}, {1, 2}}},
		"no way":                         {nil, []point{{0, 0}, {2, 2}, {1, 1}}},
	} {
		d := newDrawing(3, c.links)
		d.put(block{rooms: []int{0, 1, 2}, cells: []point{{0, 0}, {2, 3}, {1, 2}}}, point{})
		d.trim([]int{0, 1, 2})
		if !slices.Equal(d.cells, c.want) {
			t.Errorf("%s: %v, want %v", name, d.cells, c.want)
		}
	}
}

// A long free Game adds many Rooms, and the dashboard asks for the map after every change.
func BenchmarkLayoutWithManyAddedRooms(b *testing.B) {
	const count = 100
	var links []link
	var added, visible []int
	for i := range count {
		visible = append(visible, i)
		if i > 0 {
			added = append(added, i)
		}
		if i > 0 && i%2 == 0 {
			links = append(links, link{from: i / 2, to: i})
		}
	}
	for b.Loop() {
		newDrawing(count, links).layout([]int{0}, added, visible, pairs(links))
	}
}
