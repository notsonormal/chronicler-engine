package worldeditor

import "testing"

func TestAWarningAboutAnExitStaysSilentWhenTheTextCanMeanIt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		text, side, name string
		want             bool
	}{
		{"A door leads north.", "north", "Study", true},
		{"The northern wall has an arch.", "north", "Study", true},
		{"Stairs lead to the rooms.", "up", "Attic", true},
		{"The kitchens smell of bread.", "east", "Kitchen", true},
		{"Two long galleries open here.", "west", "The Gallery", true},
		{"A way to the hall.", "west", "Entrance Hall", true},
		{"The stable is quiet.", "south", "Stables", true},
		{"Somebody left the den open.", "south", "Den", true},
		{"A quiet room with a fire.", "south", "Dining Room", false},
		{"The air is dry.", "east", "Wine Cellar", false},
		{"Nothing here of it.", "west", "The Office", false},
	}
	for _, c := range cases {
		if got := mentions(c.text, c.side, c.name); got != c.want {
			t.Errorf("mentions(%q, %s, %q) = %v, want %v", c.text, c.side, c.name, got, c.want)
		}
	}
}
