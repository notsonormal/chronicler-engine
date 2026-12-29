package scenarios_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/visual_sidebar.md] SCENARIO: 24
func TestTheSidebarMapMarkupCarriesCellsWaysHighlightsAndScreenReaderText(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{{Key: "goal", Direction: "Go.", Place: "secret"}, {Key: "field_goal", Direction: "Go.", Place: "field"}}
	a := harness.New(t, rmWorld("here", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("here", "Town: Square", false, map[string]ident.RoomID{"east": "shop", "north": "secret"}),
			rmRoom("shop", "Town: Shop", false, map[string]ident.RoomID{"west": "here"}),
			rmRoom("secret", "Town: Secret", true, map[string]ident.RoomID{"south": "here"}),
		),
		rmRegion("field", "Field", false,
			rmRoom("meadow", "Field: Meadow", false, nil),
		),
	}, objectives...))
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"goal": rmCurrent(), "field_goal": rmCurrent()})
	body := a.Screen("visual-sidebar")

	rooms := regexp.MustCompile(`<li class="room-map-room" data-room-id="([^"]+)" data-column="(\d+)" data-row="(\d+)"([^>]*)>`).FindAllStringSubmatch(body, -1)
	if len(rooms) != 3 {
		t.Fatalf("room-map-room items = %d, want 3:\n%s", len(rooms), body)
	}
	attrs := map[string]string{}
	for _, m := range rooms {
		attrs[m[1]] = m[4]
	}
	if !strings.Contains(attrs["here"], "data-here") {
		t.Errorf("current Room has no data-here: %q", attrs["here"])
	}
	if strings.Contains(attrs["shop"], "data-highlight") || strings.Contains(attrs["shop"], "data-here") {
		t.Errorf("ordinary Room is marked: %q", attrs["shop"])
	}
	if !strings.Contains(attrs["secret"], "data-highlight") {
		t.Errorf("highlighted Room has no data-highlight: %q", attrs["secret"])
	}
	if !strings.Contains(body, `class="room-map-room" data-room-id="secret" data-column="`) {
		t.Errorf("hidden Room shown by the Objective has no cell:\n%s", body)
	}
	ways := strings.Count(body, `class="room-map-way"`)
	if ways != 2 {
		t.Errorf("room-map-way items = %d, want 2:\n%s", ways, body)
	}
	for _, want := range []string{
		`data-way-from="here" data-way-to="shop"`,
		`data-way-from="here" data-way-to="secret"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing way %s:\n%s", want, body)
		}
	}
	if !strings.Contains(body, `class="room-map-say visually-hidden"`) {
		t.Errorf("no visually hidden map text:\n%s", body)
	}
	say := regexp.MustCompile(`(?s)<p class="room-map-say visually-hidden">(.*?)</p>`).FindStringSubmatch(body)
	if say == nil {
		t.Fatalf("map text missing:\n%s", body)
	}
	for _, want := range []string{"Map of Town.", "You are in Square.", "The story points to Secret and Field.", "Rooms: Square, Shop, Secret.", "Other places: Field."} {
		if !strings.Contains(say[1], want) {
			t.Errorf("map text %q misses %q", say[1], want)
		}
	}
	if n := strings.Count(body, "the story points here"); n < 2 {
		t.Errorf("highlight is only a colour: %d mentions of the story pointing here:\n%s", n, body)
	}
	if !strings.Contains(body, `class="room-map-place room-map-place-highlight"`) || !strings.Contains(body, `Field`) {
		t.Errorf("highlighted place missing:\n%s", body)
	}
	if strings.Count(body, `<div class="room-map-view"></div>`) != 1 {
		t.Errorf("map needs one empty room-map-view element to keep across loads:\n%s", body)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 25
func TestTheOnTheRoadMarkupShowsTheWordsAndTheLineOfPlaces(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{{Key: "cave", Direction: "Go.", Place: "cave"}}
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false, rmRoom("a", "Town: Street", false, nil)),
		rmRegion("cave", "Cave", true, rmRoom("c1", "Cave: Mouth", false, nil)),
	}, objectives...))
	a.PutState(func(st *story.SwipeState) {
		st.CurrentRoomID = "added_on_the_road"
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"added_on_the_road": story.OnTheRoad(),
		}
		st.Objectives = rmProgress(objectives, map[ident.ObjectiveKey]story.ObjectiveState{"cave": rmCurrent()})
	})
	body := a.Screen("visual-sidebar")
	if !strings.Contains(body, `<p class="room-map-road">On the Road</p>`) {
		t.Fatalf("On the Road words missing:\n%s", body)
	}
	if strings.Contains(body, `class="room-map-room"`) {
		t.Errorf("On the Road shows Rooms:\n%s", body)
	}
	if strings.Contains(body, `class="room-map-way"`) {
		t.Errorf("On the Road shows ways:\n%s", body)
	}
	cave, town := strings.Index(body, `Cave`), strings.Index(body, `Town`)
	if cave < 0 || town < 0 || cave > town {
		t.Errorf("places line order wrong (cave %d, town %d):\n%s", cave, town, body)
	}
	if !strings.Contains(body, `class="room-map-place room-map-place-highlight"`) {
		t.Errorf("highlighted place not marked:\n%s", body)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 5
func TestThePictureTabShowsTheRoomImageOrTheWorldDefault(t *testing.T) {
	t.Parallel()
	withImage := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Map.Regions[0].Rooms[0].ImagePath = "data/images/roof.png"
	}))
	body := withImage.Screen("visual-sidebar")
	for _, want := range []string{
		`location-image"><img src="data/images/roof.png" alt="Roof"`,
		`role="tablist"`,
		`data-room-tab="map"`,
		`aria-selected="true"`,
		`data-room-tab="picture"`,
		`aria-selected="false"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("sidebar with a Room picture misses %s:\n%s", want, body)
		}
	}
	if strings.Contains(body, `class="placeholder"`) {
		t.Fatal(body)
	}
	if strings.Contains(body, "data-keep") {
		t.Errorf("sidebar markup carries data-keep; the script sets tab state after each load:\n%s", body)
	}

	withDefault := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Map.Regions[0].Rooms[0].ImagePath = ""
	}))
	body = withDefault.Screen("visual-sidebar")
	if !strings.Contains(body, `location-image"><img src="data/images/tower.png" alt="Roof"`) {
		t.Fatalf("default Room image not used:\n%s", body)
	}

	without := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.DefaultRoomImage = ""
		w.Map.Regions[0].Rooms[0].ImagePath = ""
	}))
	body = without.Screen("visual-sidebar")
	for _, gone := range []string{`role="tablist"`, `data-room-tab="picture"`, "location-image", `class="placeholder"`} {
		if strings.Contains(body, gone) {
			t.Errorf("sidebar without a picture holds %s:\n%s", gone, body)
		}
	}
	if !strings.Contains(body, `class="room-box-panel"`) || !strings.Contains(body, `class="room-map"`) {
		t.Errorf("sidebar without a picture has no map:\n%s", body)
	}
}
