package sqlite

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestMapAndObjectiveFieldsSurviveTheStoredForm(t *testing.T) {
	t.Parallel()
	m := world.Map{
		ID: "m", Name: "M",
		Regions: []world.Region{{
			ID: "r", Name: "R", Hidden: true,
			Rooms: []world.Room{{ID: "a", Name: "A", Hidden: true}},
		}},
	}
	raw, err := encodeMap(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, `"hidden":true`) {
		t.Fatalf("stored map lost hidden: %s", raw)
	}
	got, err := decodeMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Regions[0].Hidden || !got.Regions[0].Rooms[0].Hidden {
		t.Fatalf("decoded map = %+v", got)
	}

	objectives := []world.Objective{{Key: "o", Direction: "D.", Place: "r"}}
	raw, err = encodeObjectives(objectives)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, `"place":"r"`) {
		t.Fatalf("stored objectives lost place: %s", raw)
	}
	gotObjectives, err := decodeObjectives(raw)
	if err != nil {
		t.Fatal(err)
	}
	if gotObjectives[0].Place != "r" {
		t.Fatalf("decoded objectives = %+v", gotObjectives)
	}

	if gotObjectives[0].Key != ident.ObjectiveKey("o") {
		t.Fatalf("key = %q", gotObjectives[0].Key)
	}
}
