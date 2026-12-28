package roommap

import "testing"

func TestTrimKeepsAnEmptyRowThatWouldPutAWayThroughARoom(t *testing.T) {
	t.Parallel()
	m := mapModel{edges: []edge{{a: 0, b: 1}}}
	coords := map[int]point{0: {0, 0}, 1: {2, 3}, 2: {1, 2}}
	got := m.trim(coords)
	if got[0] != (point{0, 0}) || got[1] != (point{2, 3}) || got[2] != (point{1, 2}) {
		t.Fatalf("trim changed a needed row: %+v", got)
	}
}

func TestTrimRemovesAnEmptyRowWhenTheHardRuleHolds(t *testing.T) {
	t.Parallel()
	m := mapModel{}
	coords := map[int]point{0: {0, 0}, 1: {2, 3}, 2: {1, 2}}
	got := m.trim(coords)
	if got[0] != (point{0, 0}) || got[1] != (point{2, 2}) || got[2] != (point{1, 1}) {
		t.Fatalf("trim left the empty row: %+v", got)
	}
}
