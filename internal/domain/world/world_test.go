package world_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestPersonaFitsItsWorldAndFreeOnesFitAll(t *testing.T) {
	t.Parallel()
	owned := world.Persona{Key: "a", WorldKey: "w"}
	free := world.Persona{Key: "b"}
	if !owned.FitsWorld("w") || owned.FitsWorld("x") || !free.FitsWorld("x") || !free.IsFree() || owned.IsFree() {
		t.Fatal("fits")
	}
}

func TestPreferredImageIsTheHeadshotElseTheProfile(t *testing.T) {
	t.Parallel()
	if (world.CardSheet{HeadshotImage: "h", ProfileImage: "p"}).PreferredImage() != "h" ||
		(world.CardSheet{ProfileImage: "p"}).PreferredImage() != "p" ||
		(world.CardSheet{}).PreferredImage() != "" {
		t.Fatal("image")
	}
}

func TestRoomLookupFindsTheRegionToo(t *testing.T) {
	t.Parallel()
	var m world.Map
	m.Regions = []world.Region{{ID: "r", Rooms: []world.Room{{ID: "a", Name: "A"}}}}
	room, ok := m.Room("a")
	if !ok || room.RegionID != "r" {
		t.Fatalf("%+v %v", room, ok)
	}
	if _, ok := m.Room("zz"); ok {
		t.Fatal("found a Room that is not there")
	}
}

func TestDefaultScenarioIsTheNamedOneElseTheFirst(t *testing.T) {
	t.Parallel()
	w := world.World{WorldMeta: world.WorldMeta{Scenarios: []world.Scenario{{ID: "a"}, {ID: "b"}}}}
	if s, _ := w.DefaultScenario(); s.ID != "a" {
		t.Fatal(s.ID)
	}
	w.DefaultScenarioID = "b"
	if s, _ := w.DefaultScenario(); s.ID != "b" {
		t.Fatal(s.ID)
	}
	if _, ok := (world.World{}).DefaultScenario(); ok {
		t.Fatal("no scenarios")
	}
}
