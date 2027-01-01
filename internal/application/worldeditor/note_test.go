package worldeditor_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestTheNoteSaysWhichPartUndoAndRedoChanged(t *testing.T) {
	t.Parallel()
	contents := func(name string, objectives ...world.Objective) world.Contents {
		return world.Contents{World: world.World{WorldMeta: world.WorldMeta{Key: "w", Name: name}, Objectives: objectives}}
	}
	alpha := world.Objective{Key: "a", Name: "Alpha", Direction: "One"}
	changed := world.Objective{Key: "a", Name: "Alpha", Direction: "Two"}
	beta := world.Objective{Key: "b", Name: "Beta"}
	one, two := contents("W", alpha), contents("W", alpha, beta)

	for _, tc := range []struct{ got, want string }{
		{worldeditor.UndoneNote(one, two), "Undone: The Objective “Beta” is back."},
		{worldeditor.UndoneNote(two, one), "Undone: The Objective “Beta” is gone again."},
		{worldeditor.UndoneNote(contents("W", changed), one), "Undone: The Objective “Alpha” is as it was."},
		{worldeditor.UndoneNote(contents("New", alpha), one), "Undone: The World settings are as they were."},
		{worldeditor.UndoneNote(one, one), "Undone: the last change."},
		{worldeditor.RedoneNote(one, two), "Redone: The Objective “Beta” is back."},
		{worldeditor.RedoneNote(two, one), "Redone: The Objective “Beta” is gone."},
		{worldeditor.RedoneNote(one, contents("W", changed)), "Redone: The Objective “Alpha” is changed again."},
	} {
		if tc.got != tc.want {
			t.Errorf("note = %q, want %q", tc.got, tc.want)
		}
	}
}

func TestTheNoteNamesEveryKindOfPart(t *testing.T) {
	t.Parallel()
	base := world.Contents{World: world.World{WorldMeta: world.WorldMeta{Key: "w", Name: "W"}}}
	for _, tc := range []struct {
		add  func(*world.Contents)
		want string
	}{
		{func(c *world.Contents) {
			c.World.Scenarios = []world.Scenario{{ID: "s", Name: "Dawn"}}
		}, "the starting scenario “Dawn”"},
		{func(c *world.Contents) {
			c.World.Map.Regions = []world.Region{{ID: "r", Name: "Coast"}}
		}, "the Region “Coast”"},
		{func(c *world.Contents) { c.Characters = map[ident.CharacterID]world.CardSheet{"m": {Name: "Mara"}} }, "the Character “Mara”"},
		{func(c *world.Contents) { c.Personas = map[ident.PersonaKey]world.CardSheet{"i": {Name: "Ilan"}} }, "the World Persona “Ilan”"},
		{func(c *world.Contents) {
			c.World.Lorebook.Entries = []world.LoreEntry{{Key: "l", Name: "Tides"}}
		}, "the Lore entry “Tides”"},
	} {
		changed := base.Clone()
		tc.add(&changed)
		if got, want := worldeditor.RedoneNote(changed, base), "Redone: The"+strings.TrimPrefix(tc.want, "the")+" is gone."; got != want {
			t.Errorf("note = %q, want %q", got, want)
		}
	}

	room := base.Clone()
	room.World.Map.Regions = []world.Region{{ID: "r", Name: "Coast"}}
	withRoom := room.Clone()
	withRoom.World.Map.Regions[0].Rooms = []world.Room{{ID: "q", Name: "Quay"}}
	if got, want := worldeditor.UndoneNote(room, withRoom), "Undone: The Room “Quay” is back."; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
}
