package rules_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func testWorld() world.World {
	var m world.Map
	m.Regions = []world.Region{{ID: "reg", Name: "Capital", Rooms: []world.Room{
		{ID: "dungeon", Name: "Estate Dungeon"},
		{ID: "estate", Name: "Blackwood Estate"},
	}}}
	return world.World{WorldMeta: world.WorldMeta{Map: m}, Characters: []world.Character{{ID: "alec"}, {ID: "lyra"}}}
}

func startState() story.SwipeState {
	w := testWorld()
	return story.StartingState(&world.Scenario{StartingRoomID: "dungeon", Characters: []ident.CharacterID{"alec"}}, w, "dungeon")
}

var leonPersona = world.Persona{CardSheet: world.CardSheet{Name: "Leon"}}

func apply(t *testing.T, state story.SwipeState, r rules.QuantifierResult) story.SwipeState {
	t.Helper()
	out, err := rules.Apply(rules.KindNarration, state, r, nil, "", testWorld(), world.Persona{}, "", "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	return out.State
}

func TestKeepingChangesNothing(t *testing.T) {
	t.Parallel()
	start := startState()
	out := apply(t, start, rules.Keeping(start))
	if out.CurrentRoomID != "dungeon" || len(out.CharactersPresent) != 1 || out.Encounters["alec"].TimesMet != 1 {
		t.Fatalf("%+v", out)
	}
}

func TestMovementByIdAndByNameFindsTheMapRoom(t *testing.T) {
	t.Parallel()
	for _, destination := range []string{"estate", "Blackwood Estate", "the blackwood estate", "  BLACKWOOD   estate "} {
		out := apply(t, startState(), rules.QuantifierResult{Present: []ident.CharacterID{"alec"}, Destination: destination})
		if out.CurrentRoomID != "estate" || len(out.AddedRooms) != 0 {
			t.Errorf("%q: %+v", destination, out)
		}
	}
}

func TestAnUnknownNameAddsARoomThatLaterMentionsFind(t *testing.T) {
	t.Parallel()
	read := rules.QuantifierResult{Destination: "The Rose's Garden", NewRoomDescription: " Roses everywhere. "}
	out := apply(t, startState(), read)
	room, ok := out.AddedRooms["added_roses_garden"]
	if out.CurrentRoomID != "added_roses_garden" || !ok || room.Name != "The Rose's Garden" ||
		room.Description != "Roses everywhere." || room.RegionID != "reg" {
		t.Fatalf("%+v", out)
	}
	back := apply(t, out, rules.QuantifierResult{Destination: "estate"})
	again := apply(t, back, rules.QuantifierResult{Destination: "roses garden"})
	if again.CurrentRoomID != "added_roses_garden" || len(again.AddedRooms) != 1 {
		t.Fatalf("%+v", again)
	}
}

func TestAnAddedRoomWithoutADescriptionLeavesItEmpty(t *testing.T) {
	t.Parallel()
	out := apply(t, startState(), rules.QuantifierResult{Destination: "Cellar"})
	if got := out.AddedRooms["added_cellar"].Description; got != "" {
		t.Fatalf("got %q, want empty description", got)
	}
}

func TestTwoNamesWithTheSameSlugGetNumberedIds(t *testing.T) {
	t.Parallel()
	state := apply(t, startState(), rules.QuantifierResult{Destination: "Cellar!"})
	state = apply(t, state, rules.QuantifierResult{Destination: "estate"})
	state = apply(t, state, rules.QuantifierResult{Destination: "Cellar?"})
	if len(state.AddedRooms) != 1 {
		t.Fatalf("%+v", state.AddedRooms)
	}
}

func TestMovementClearsThePlayerChosenFlagOnlyWhenTheRoomChanges(t *testing.T) {
	t.Parallel()
	start := startState()
	start.PlayerChosenRoom = true
	if out := apply(t, start, rules.QuantifierResult{Destination: "dungeon"}); !out.PlayerChosenRoom {
		t.Fatal("the flag was cleared without a move")
	}
	if out := apply(t, start, rules.QuantifierResult{Destination: "estate"}); out.PlayerChosenRoom {
		t.Fatal("the flag survived a move")
	}
}

func TestEntersAndLeavesCountEncounters(t *testing.T) {
	t.Parallel()
	out := apply(t, startState(), rules.QuantifierResult{Present: []ident.CharacterID{"lyra"}})
	if len(out.CharactersPresent) != 1 || out.CharactersPresent[0] != "lyra" {
		t.Fatalf("%+v", out.CharactersPresent)
	}
	if e := out.Encounters["lyra"]; e.TimesMet != 1 || !e.CurrentlyMeeting {
		t.Fatalf("lyra %+v", e)
	}
	if e := out.Encounters["alec"]; e.TimesMet != 1 || e.CurrentlyMeeting {
		t.Fatalf("alec %+v", e)
	}
	back := apply(t, out, rules.QuantifierResult{Present: []ident.CharacterID{"alec", "lyra"}})
	if e := back.Encounters["alec"]; e.TimesMet != 2 || !e.CurrentlyMeeting {
		t.Fatalf("alec again %+v", e)
	}
	if e := back.Encounters["lyra"]; e.TimesMet != 1 {
		t.Fatalf("lyra stayed %+v", e)
	}
}

func TestUnknownCharactersInQuantifierResultAreDropped(t *testing.T) {
	t.Parallel()
	out := apply(t, startState(), rules.QuantifierResult{Present: []ident.CharacterID{"alec", "ghost"}})
	if len(out.CharactersPresent) != 1 || len(out.Encounters) != 1 {
		t.Fatalf("%+v", out)
	}
}

func TestRepeatedCharacterInQuantifierResultIsPresentAndMetOnce(t *testing.T) {
	t.Parallel()
	out := apply(t, startState(), rules.QuantifierResult{Present: []ident.CharacterID{"lyra", "lyra"}})
	if len(out.CharactersPresent) != 1 || out.CharactersPresent[0] != "lyra" {
		t.Fatalf("present: %v, want [lyra]", out.CharactersPresent)
	}
	if e := out.Encounters["lyra"]; e.TimesMet != 1 || !e.CurrentlyMeeting {
		t.Fatalf("lyra encounter: %+v, want times_met=1 currently_meeting=true", e)
	}
}

func TestApplyDoesNotChangeTheStateItWasGiven(t *testing.T) {
	t.Parallel()
	start := startState()
	apply(t, start, rules.QuantifierResult{Present: []ident.CharacterID{"lyra"}, Destination: "Cellar"})
	if len(start.AddedRooms) != 0 || start.CharactersPresent[0] != "alec" || start.Encounters["alec"].TimesMet != 1 {
		t.Fatalf("%+v", start)
	}
}

func TestAStateThatNamesADeletedCharacterStillUpdates(t *testing.T) {
	t.Parallel()
	start := startState()
	start.CharactersPresent = []ident.CharacterID{"alec", "ghost"}
	start.Encounters["ghost"] = story.Encounter{TimesMet: 1, CurrentlyMeeting: true}

	left := apply(t, start, rules.QuantifierResult{Present: []ident.CharacterID{"alec", "ghost"}, Destination: "estate"})
	if left.CurrentRoomID != "estate" || !slices.Equal(left.CharactersPresent, []ident.CharacterID{"alec"}) {
		t.Fatalf("with the deleted Character present: %+v", left)
	}
	if e := left.Encounters["ghost"]; e.CurrentlyMeeting || e.TimesMet != 1 {
		t.Fatalf("the deleted Character's encounter: %+v", e)
	}

	later := apply(t, left, rules.QuantifierResult{Present: []ident.CharacterID{"lyra"}, Destination: "dungeon"})
	if later.CurrentRoomID != "dungeon" || !slices.Equal(later.CharactersPresent, []ident.CharacterID{"lyra"}) {
		t.Fatalf("with the deleted Character met earlier: %+v", later)
	}
}

func TestAStateInAnUnknownRoomIsAContradiction(t *testing.T) {
	t.Parallel()
	start := startState()
	start.CurrentRoomID = "nowhere"
	if _, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{}, nil, "", testWorld(), world.Persona{}, "", "", 0, 0); err == nil || !strings.Contains(err.Error(), "nowhere") {
		t.Fatalf("%v", err)
	}
}

func TestAnEventNarrationAppliesItsMovementAndItsCharacters(t *testing.T) {
	t.Parallel()
	start := startState()
	start.PlayerChosenRoom = true
	event, err := rules.Apply(rules.KindEvent, start, rules.QuantifierResult{
		Present:     []ident.CharacterID{"lyra"},
		Destination: "cellar",
	}, nil, "", testWorld(), world.Persona{}, "", "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := event.State
	if got.CurrentRoomID != "added_cellar" || got.PlayerChosenRoom {
		t.Fatalf("after the event the player stands in %q, chosen by the player %v", got.CurrentRoomID, got.PlayerChosenRoom)
	}
	if room := got.AddedRooms["added_cellar"]; room.RegionID != "reg" {
		t.Fatalf("event added rooms: %+v", got.AddedRooms)
	}
	if len(got.CharactersPresent) != 1 || got.CharactersPresent[0] != "lyra" {
		t.Fatalf("present = %+v, want [lyra]", got.CharactersPresent)
	}
	if got.Encounters["lyra"].TimesMet != 1 || !got.Encounters["lyra"].CurrentlyMeeting {
		t.Fatalf("lyra encounter = %+v", got.Encounters["lyra"])
	}
}

// [docs/specs/actions.md] SCENARIO: 45
func TestAnAddedRoomTakesTheRegionThatTheReadingNames(t *testing.T) {
	t.Parallel()
	w := testWorld()
	w.Map.Regions = append(w.Map.Regions, world.Region{ID: "valley", Name: "Valley"})
	for name, tc := range map[string]struct {
		region  rules.AddedRoomRegion
		want    ident.RegionID
		unknown ident.RegionID
	}{
		"none named":        {region: rules.AddedRoomRegion{}, want: "reg"},
		"outside every one": {region: rules.AddedRoomRegion{Outside: true}, want: ""},
		"a known one":       {region: rules.AddedRoomRegion{Named: "valley"}, want: "valley"},
		"an unknown one":    {region: rules.AddedRoomRegion{Named: "moon"}, want: "reg", unknown: "moon"},
		"another case":      {region: rules.AddedRoomRegion{Named: "Valley"}, want: "reg", unknown: "Valley"},
	} {
		read := rules.QuantifierResult{Destination: "Guard Shack", NewRoomRegion: tc.region}
		out, err := rules.Apply(rules.KindNarration, startState(), read, nil, "", w, leonPersona, "", "", 0, 0)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		room := out.State.AddedRooms[out.State.CurrentRoomID]
		if room.Name != "Guard Shack" || room.RegionID != tc.want || out.UnknownRegion != tc.unknown {
			t.Errorf("%s: Room %+v, unknown %q; want the Region %q and unknown %q", name, room, out.UnknownRegion, tc.want, tc.unknown)
		}
	}
}

// [docs/specs/actions.md] SCENARIO: 47
func TestAnAddedRoomJoinsTheRoomThatTheReadingNames(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		joins, direction string
		want             ident.RoomID
		unknown          string
	}{
		"none":                      {},
		"a map Room by id":          {joins: "estate", direction: "east", want: "estate"},
		"a map Room by name":        {joins: "the blackwood estate", want: "estate"},
		"an added Room":             {joins: "added_guard_shack", direction: "past the nets", want: "added_guard_shack"},
		"a direction with no Room":  {direction: "north"},
		"a Room that is not there":  {joins: "Moon Base", direction: "up", unknown: "Moon Base"},
		"the new Room itself":       {joins: "Pier", unknown: "Pier"},
		"blank around both answers": {joins: " estate ", direction: " east ", want: "estate"},
	} {
		start := apply(t, startState(), rules.QuantifierResult{Destination: "Guard Shack"})
		read := rules.QuantifierResult{Destination: "Pier", NewRoomJoins: tc.joins, NewRoomDirection: tc.direction}
		out, err := rules.Apply(rules.KindNarration, start, read, nil, "", testWorld(), leonPersona, "", "", 0, 0)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		room := out.State.AddedRooms["added_pier"]
		if room.Joins != tc.want || room.Direction != strings.TrimSpace(tc.direction) || out.UnknownJoin != tc.unknown {
			t.Errorf("%s: Room %+v, unknown %q; want it to join %q, unknown %q", name, room, out.UnknownJoin, tc.want, tc.unknown)
		}
	}
}

// [docs/specs/actions.md] SCENARIO: 48
func TestARideWithNoRegionInTheAnswerIsOutsideEveryRegion(t *testing.T) {
	t.Parallel()
	state := apply(t, startState(), rules.QuantifierResult{Destination: "on the road"})
	if room := state.AddedRooms[state.CurrentRoomID]; room != story.OnTheRoad() {
		t.Errorf("the player is in %+v, want %+v", room, story.OnTheRoad())
	}
}

// [docs/specs/actions.md] SCENARIO: 48
func TestAPlaceOfTheMapNamedLikeTheRoadIsThatPlace(t *testing.T) {
	t.Parallel()
	w := testWorld()
	w.Map.Regions[0].Rooms = append(w.Map.Regions[0].Rooms, world.Room{ID: "verge", Name: "On the Road"})
	out, err := rules.Apply(rules.KindNarration, startState(), rules.QuantifierResult{Destination: "On the Road"}, nil, "", w, leonPersona, "", "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if out.State.CurrentRoomID != "verge" || len(out.State.AddedRooms) != 0 {
		t.Errorf("the player is in %q with the added Rooms %+v, want the map Room verge", out.State.CurrentRoomID, out.State.AddedRooms)
	}
}

// [docs/specs/actions.md] SCENARIO: 45
func TestARegionBesideAKnownRoomChangesNothing(t *testing.T) {
	t.Parallel()
	w := testWorld()
	w.Map.Regions = append(w.Map.Regions, world.Region{ID: "valley", Name: "Valley"})
	added := apply(t, startState(), rules.QuantifierResult{Destination: "Guard Shack"})
	for _, destination := range []string{"Blackwood Estate", "guard shack"} {
		read := rules.QuantifierResult{Destination: destination, NewRoomRegion: rules.AddedRoomRegion{Named: "valley"}}
		out, err := rules.Apply(rules.KindNarration, added, read, nil, "", w, leonPersona, "", "", 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := out.State.AddedRooms["added_guard_shack"].RegionID; got != "reg" || len(out.State.AddedRooms) != 1 {
			t.Errorf("%s: added Rooms = %+v", destination, out.State.AddedRooms)
		}
		if room, ok := out.State.Room(w.Map); !ok || room.RegionID != "reg" {
			t.Errorf("%s: the Room %+v left the Region of the map", destination, room)
		}
	}
}
