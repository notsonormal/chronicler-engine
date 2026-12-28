package views

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestPickPersonaListsTheWorldsEachPersonaFits(t *testing.T) {
	t.Parallel()
	firstKey := `first "world" & <one>`
	secondKey := `second world`
	worlds := []world.World{
		{WorldMeta: world.WorldMeta{Key: ident.WorldKey(firstKey)}},
		{WorldMeta: world.WorldMeta{Key: ident.WorldKey(secondKey)}},
	}
	personas := []world.Persona{
		{Key: "free_persona", CardSheet: world.CardSheet{Name: "Free", Description: "Free description."}},
		{Key: "home_persona", WorldKey: ident.WorldKey(firstKey), CardSheet: world.CardSheet{Name: "Home", Description: "Home description."}},
		{Key: ident.PersonaKey(`odd "persona"`), WorldKey: ident.WorldKey(secondKey), CardSheet: world.CardSheet{Name: "Odd"}},
		{Key: "gone_persona", WorldKey: "gone", CardSheet: world.CardSheet{Name: "Gone"}},
	}
	picker := pickPersona(personas, worlds)
	if !picker.HasAny || !picker.HasVisible || picker.WorldGroupHidden {
		t.Fatalf("picker flags = %+v", picker)
	}
	if len(picker.WorldGroup) != 3 || len(picker.FreeGroup) != 1 {
		t.Fatalf("groups = %+v %+v", picker.WorldGroup, picker.FreeGroup)
	}
	home, odd, gone := picker.WorldGroup[0], picker.WorldGroup[1], picker.WorldGroup[2]
	if home.Hidden || !odd.Hidden || !gone.Hidden {
		t.Errorf("hidden = %v %v %v", home.Hidden, odd.Hidden, gone.Hidden)
	}
	if !slices.Equal(home.FitsWorlds, []string{firstKey}) ||
		!slices.Equal(odd.FitsWorlds, []string{secondKey}) ||
		len(gone.FitsWorlds) != 0 {
		t.Errorf("world fits = %v %v %v", home.FitsWorlds, odd.FitsWorlds, gone.FitsWorlds)
	}
	free := picker.FreeGroup[0]
	if free.Hidden || !slices.Equal(free.FitsWorlds, []string{firstKey, secondKey}) {
		t.Errorf("free = %+v", free)
	}
	if picker.FirstDescription != "Home description." {
		t.Errorf("first description = %q", picker.FirstDescription)
	}
}
