package scenarios_test

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	rmTitlePattern = regexp.MustCompile(`data-map-title="([^"]*)"`)
	rmRoomPattern  = regexp.MustCompile(`<li class="room-map-room" data-room-id="([^"]+)" data-column="(\d+)" data-row="(\d+)"([^>]*)><span class="room-map-label">([^<]*)</span>`)
	rmWayPattern   = regexp.MustCompile(`<li class="room-map-way" data-way-from="([^"]+)" data-way-to="([^"]+)"( data-route)?></li>`)
	rmAlsoPattern  = regexp.MustCompile(`(?s)<p class="room-map-also">(.*?)</p>`)
	rmPlacePattern = regexp.MustCompile(`<span class="room-map-place([^"]*)">([^<]*)`)
)

func rmMap(t *testing.T, a *harness.App) roommap.Map {
	t.Helper()
	body := a.Screen("visual-sidebar")
	var m roommap.Map
	if match := rmTitlePattern.FindStringSubmatch(body); match != nil {
		m.Title = html.UnescapeString(match[1])
	}
	m.OnTheRoad = strings.Contains(body, `<p class="room-map-road">`)
	for _, match := range rmRoomPattern.FindAllStringSubmatch(body, -1) {
		column, err := strconv.Atoi(match[2])
		if err != nil {
			t.Fatal(err)
		}
		row, err := strconv.Atoi(match[3])
		if err != nil {
			t.Fatal(err)
		}
		m.Rooms = append(m.Rooms, roommap.Room{
			ID:         ident.RoomID(match[1]),
			Name:       html.UnescapeString(match[5]),
			Column:     column,
			Row:        row,
			Here:       strings.Contains(match[4], "data-here"),
			Highlight:  strings.Contains(match[4], "data-highlight"),
			TravelExit: strings.Contains(match[4], "data-travel-exit"),
		})
	}
	for _, match := range rmWayPattern.FindAllStringSubmatch(body, -1) {
		m.Ways = append(m.Ways, roommap.Way{From: ident.RoomID(match[1]), To: ident.RoomID(match[2]), Route: match[3] != ""})
	}
	if also := rmAlsoPattern.FindStringSubmatch(body); also != nil {
		for _, match := range rmPlacePattern.FindAllStringSubmatch(also[1], -1) {
			m.OtherPlaces = append(m.OtherPlaces, roommap.OtherPlace{
				Name:      html.UnescapeString(match[2]),
				Highlight: strings.Contains(match[1], "room-map-place-highlight"),
			})
		}
	}
	return m
}

func rmWorld(start string, regions []world.Region, objectives ...world.Objective) harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Map.Regions = regions
		w.Objectives = objectives
		w.Scenarios[0].StartingRoomID = ident.RoomID(start)
		w.Scenarios[0].Objectives = nil
	})
}

func rmRoom(id, name string, hidden bool, exits map[string]ident.RoomID) world.Room {
	return world.Room{ID: ident.RoomID(id), Name: name, Hidden: hidden, Exits: exits}
}

func rmRegion(id, name string, hidden bool, rooms ...world.Room) world.Region {
	return world.Region{ID: ident.RegionID(id), Name: name, Hidden: hidden, Rooms: rooms}
}

func rmProgress(objectives []world.Objective, states map[ident.ObjectiveKey]story.ObjectiveState) story.ObjectiveProgress {
	p := story.ObjectiveProgress{}
	for _, o := range objectives {
		if st, ok := states[o.Key]; ok {
			p[o.Key] = st
		} else {
			p[o.Key] = story.ObjectiveState{Status: story.ObjectiveWaiting}
		}
	}
	return p
}

func rmCurrent() story.ObjectiveState {
	at := ident.MessageID(1)
	return story.ObjectiveState{Status: story.ObjectiveCurrent, StartedAt: &at}
}

func rmDone() story.ObjectiveState { return story.ObjectiveState{Status: story.ObjectiveDone} }

func rmSkipped(fromCurrent bool) story.ObjectiveState {
	st := story.ObjectiveState{Status: story.ObjectiveSkipped, EndedAt: new(ident.MessageID)}
	if fromCurrent {
		st.StartedAt = new(ident.MessageID)
	}
	return st
}

func rmSetObjectives(t *testing.T, a *harness.App, objectives []world.Objective, states map[ident.ObjectiveKey]story.ObjectiveState) {
	t.Helper()
	a.PutState(func(st *story.SwipeState) {
		st.Objectives = rmProgress(objectives, states)
	})
}

func rmRoomByID(m roommap.Map, id ident.RoomID) (roommap.Room, bool) {
	for _, r := range m.Rooms {
		if r.ID == id {
			return r, true
		}
	}
	return roommap.Room{}, false
}

func rmPlaceByName(m roommap.Map, name string) (roommap.OtherPlace, bool) {
	for _, p := range m.OtherPlaces {
		if p.Name == name {
			return p, true
		}
	}
	return roommap.OtherPlace{}, false
}

func rmHasWay(m roommap.Map, from, to ident.RoomID) bool {
	for _, w := range m.Ways {
		if (w.From == from && w.To == to) || (w.From == to && w.To == from) {
			return true
		}
	}
	return false
}

func rmCheckCells(t *testing.T, m roommap.Map) {
	t.Helper()
	cells := map[[2]int]ident.RoomID{}
	maxC, maxR := -1, -1
	cols, rows := map[int]bool{}, map[int]bool{}
	for _, r := range m.Rooms {
		cell := [2]int{r.Column, r.Row}
		if other, ok := cells[cell]; ok {
			t.Fatalf("%s and %s share cell %v", other, r.ID, cell)
		}
		cells[cell] = r.ID
		if r.Column < 0 || r.Row < 0 {
			t.Fatalf("negative cell %+v", r)
		}
		cols[r.Column], rows[r.Row] = true, true
		if r.Column > maxC {
			maxC = r.Column
		}
		if r.Row > maxR {
			maxR = r.Row
		}
	}
	for c := 0; c <= maxC; c++ {
		if !cols[c] {
			t.Errorf("empty column %d in %+v", c, m.Rooms)
		}
	}
	for r := 0; r <= maxR; r++ {
		if !rows[r] {
			t.Errorf("empty row %d in %+v", r, m.Rooms)
		}
	}
	for _, way := range m.Ways {
		a, okA := rmRoomByID(m, way.From)
		b, okB := rmRoomByID(m, way.To)
		if !okA || !okB {
			t.Fatalf("way %+v names a hidden Room", way)
		}
		for _, r := range m.Rooms {
			if r.ID == way.From || r.ID == way.To {
				continue
			}
			if rmBetween(r, a, b) {
				t.Errorf("way %s-%s passes through %s", way.From, way.To, r.ID)
			}
		}
	}
}

func rmBetween(p, a, b roommap.Room) bool {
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

func rmOrthAdjacent(a, b roommap.Room) bool {
	d := a.Column - b.Column
	if d < 0 {
		d = -d
	}
	e := a.Row - b.Row
	if e < 0 {
		e = -e
	}
	return d+e == 1
}

// [docs/specs/visual_sidebar.md] SCENARIO: 6
func TestRoomMapShowsTheCurrentRegionRoomsWaysAndOtherPlaces(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("a", "Town: Square", false, map[string]ident.RoomID{"east": "b"}),
			rmRoom("b", "Town: Shop", false, map[string]ident.RoomID{"west": "a"}),
		),
		rmRegion("field", "Field", false,
			rmRoom("meadow", "Field: Meadow", false, nil),
		),
	}))
	m := rmMap(t, a)
	if m.Title != "Town" {
		t.Fatalf("title = %q", m.Title)
	}
	aRoom, okA := rmRoomByID(m, "a")
	bRoom, okB := rmRoomByID(m, "b")
	if !okA || !okB || !aRoom.Here || aRoom.Name != "Square" || bRoom.Name != "Shop" {
		t.Fatalf("rooms = %+v", m.Rooms)
	}
	if bRoom.Column != aRoom.Column+1 || bRoom.Row != aRoom.Row {
		t.Errorf("east Room = %+v, here = %+v", bRoom, aRoom)
	}
	if len(m.Ways) != 1 || !rmHasWay(m, "a", "b") {
		t.Fatalf("ways = %+v", m.Ways)
	}
	if len(m.OtherPlaces) != 1 || m.OtherPlaces[0].Name != "Field" || m.OtherPlaces[0].Highlight {
		t.Fatalf("places = %+v", m.OtherPlaces)
	}
	rmCheckCells(t, m)
}

// [docs/specs/visual_sidebar.md] SCENARIO: 7
func TestRoomMapFollowsAMoveIntoAHiddenRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("room_1", []world.Region{
		rmRegion("r1", "Top", false,
			rmRoom("room_1", "First", false, map[string]ident.RoomID{"east": "room2"}),
			rmRoom("room2", "Second", true, map[string]ident.RoomID{"west": "room_1"}),
		),
	}))
	before := rmMap(t, a)
	if _, ok := rmRoomByID(before, "room2"); ok {
		t.Fatalf("hidden Room shown before visit: %+v", before.Rooms)
	}
	a.Model.Queue("narration", mock.Reply{Text: "You go east."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	a.Run("go east")
	m := rmMap(t, a)
	here, okHere := rmRoomByID(m, "room2")
	first, okFirst := rmRoomByID(m, "room_1")
	if !okHere || !here.Here || !okFirst || here.Column != first.Column+1 {
		t.Fatalf("rooms after move = %+v", m.Rooms)
	}
	if !rmHasWay(m, "room_1", "room2") {
		t.Errorf("ways = %+v", m.Ways)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 8
func TestRoomMapFollowsASwipeSwitch(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("room_1", []world.Region{
		rmRegion("r1", "Top", false,
			rmRoom("room_1", "First", false, map[string]ident.RoomID{"east": "room2"}),
			rmRoom("room2", "Second", true, map[string]ident.RoomID{"west": "room_1"}),
		),
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You go east."}, mock.Reply{Text: "You stay."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"), harness.QuantifierResult("", "", "ann"))
	a.Run("go east")
	last := a.Last()
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	if m := rmMap(t, a); !rmHereIs(m, "room_1") {
		t.Fatalf("swipe 1 map = %+v", m)
	}
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", last.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch = %d %s", rec.Code, rec.Body)
	}
	m := rmMap(t, a)
	if !rmHereIs(m, "room2") {
		t.Fatalf("swipe 0 map = %+v", m)
	}
	if _, ok := rmRoomByID(m, "room2"); !ok {
		t.Errorf("room2 missing after switch: %+v", m.Rooms)
	}
}

func rmHereIs(m roommap.Map, id ident.RoomID) bool {
	for _, r := range m.Rooms {
		if r.Here && r.ID == id {
			return true
		}
	}
	return false
}

// [docs/specs/visual_sidebar.md] SCENARIO: 9
func TestRoomMapForgetsTheRoomOfADeletedMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("room_1", []world.Region{
		rmRegion("r1", "Top", false,
			rmRoom("room_1", "First", false, map[string]ident.RoomID{"east": "room2"}),
			rmRoom("room2", "Second", true, map[string]ident.RoomID{"west": "room_1"}),
		),
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You go east."})
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	a.Run("go east")
	if m := rmMap(t, a); !rmHereIs(m, "room2") {
		t.Fatalf("map before delete = %+v", m)
	}
	if rec := a.Post("/history/delete", msgForm(a.Last().ID)); rec.Code != 200 {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	m := rmMap(t, a)
	if !rmHereIs(m, "room_1") {
		t.Fatalf("map after delete = %+v", m)
	}
	if _, ok := rmRoomByID(m, "room2"); ok {
		t.Errorf("deleted visit still shown: %+v", m.Rooms)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 10
func TestRoomMapKeepsARoomVisitedEarlierVisible(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("room_1", []world.Region{
		rmRegion("r1", "Top", false,
			rmRoom("room_1", "First", false, map[string]ident.RoomID{"north": "secret"}),
			rmRoom("secret", "Secret", true, map[string]ident.RoomID{"south": "room_1"}),
		),
	}))
	if m := rmMap(t, a); func() bool { _, ok := rmRoomByID(m, "secret"); return ok }() {
		t.Fatal("hidden Room shown before visit")
	}
	a.Model.Queue("narration", mock.Reply{Text: "You go in."}, mock.Reply{Text: "You come back."})
	a.Model.Queue("quantifier", harness.QuantifierResult("secret", "", "ann"), harness.QuantifierResult("room_1", "", "ann"))
	a.Run("go north")
	a.Run("go south")
	m := rmMap(t, a)
	if _, ok := rmRoomByID(m, "secret"); !ok {
		t.Fatalf("visited Room disappeared: %+v", m.Rooms)
	}
	if !rmHereIs(m, "room_1") || !rmHasWay(m, "room_1", "secret") {
		t.Fatalf("map after visit and return = %+v", m)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 11
func TestRoomMapShowsOnlyTheVisitedRoomOfAHiddenRegion(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("a", "Town: Street", false, map[string]ident.RoomID{"east": "c1"}),
		),
		rmRegion("cave", "Cave", true,
			rmRoom("c1", "Cave: Mouth", false, nil),
			rmRoom("c2", "Cave: Deep", true, nil),
		),
	}))
	before := rmMap(t, a)
	if len(before.Rooms) != 1 || before.Rooms[0].ID != "a" || len(before.OtherPlaces) != 0 {
		t.Fatalf("hidden Region shown before visit: %+v", before)
	}
	a.Model.Queue("narration", mock.Reply{Text: "You go in."})
	a.Model.Queue("quantifier", harness.QuantifierResult("c1", "", "ann"))
	a.Run("go east")
	m := rmMap(t, a)
	if !rmHereIs(m, "c1") {
		t.Fatalf("map after visit = %+v", m)
	}
	if _, ok := rmRoomByID(m, "c2"); ok {
		t.Errorf("unvisited hidden Room shown: %+v", m.Rooms)
	}
	if !rmHasWay(m, "a", "c1") {
		t.Errorf("ways = %+v", m.Ways)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 12
func TestRoomMapShowsAndHighlightsAnObjectivePlaceWhileCurrent(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{{Key: "spot", Direction: "Find it.", Place: "h"}}
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("a", "Town: Street", false, nil),
			rmRoom("h", "Town: Hidden", true, nil),
		),
	}, objectives...))
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"spot": {Status: story.ObjectiveWaiting}})
	if m := rmMap(t, a); func() bool { _, ok := rmRoomByID(m, "h"); return ok }() {
		t.Fatal("waiting Objective showed its place")
	}
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"spot": rmCurrent()})
	m := rmMap(t, a)
	h, ok := rmRoomByID(m, "h")
	if !ok || !h.Highlight {
		t.Fatalf("current Objective Room = %+v, ok %v", h, ok)
	}
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"spot": rmDone()})
	m = rmMap(t, a)
	h, ok = rmRoomByID(m, "h")
	if !ok || h.Highlight {
		t.Fatalf("done Objective Room = %+v, ok %v", h, ok)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 13
func TestRoomMapShowsASkippedObjectivePlaceOnlyAfterItWasCurrent(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{{Key: "spot", Direction: "Find it.", Place: "h"}}
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("a", "Town: Street", false, nil),
			rmRoom("h", "Town: Hidden", true, nil),
		),
	}, objectives...))
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"spot": rmSkipped(false)})
	if m := rmMap(t, a); func() bool { _, ok := rmRoomByID(m, "h"); return ok }() {
		t.Fatal("skipped waiting Objective showed its place")
	}
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"spot": rmSkipped(true)})
	m := rmMap(t, a)
	if h, ok := rmRoomByID(m, "h"); !ok || h.Highlight {
		t.Fatalf("skipped current Objective Room = %+v, ok %v", h, ok)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 14
func TestRoomMapRegionPlaceShowsOpenRoomsAndNoHighlightWhileInsideIt(t *testing.T) {
	t.Parallel()
	caveObjective := []world.Objective{{Key: "cave", Direction: "Go down.", Place: "cave"}}
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("a", "Town: Street", false, map[string]ident.RoomID{"east": "c1"}),
		),
		rmRegion("cave", "Cave", true,
			rmRoom("c1", "Cave: Mouth", false, map[string]ident.RoomID{"east": "c3"}),
			rmRoom("c2", "Cave: Deep", true, nil),
			rmRoom("c3", "Cave: Side", false, nil),
		),
	}, caveObjective...))
	rmSetObjectives(t, a, caveObjective, map[ident.ObjectiveKey]story.ObjectiveState{"cave": rmCurrent()})
	m := rmMap(t, a)
	c1, ok1 := rmRoomByID(m, "c1")
	c3, ok3 := rmRoomByID(m, "c3")
	if !ok1 || !ok3 {
		t.Fatalf("open Rooms of named Region missing: %+v", m.Rooms)
	}
	if _, ok := rmRoomByID(m, "c2"); ok {
		t.Fatalf("own hidden Room shown by Region place: %+v", m.Rooms)
	}
	if !c1.Highlight || !c3.Highlight {
		t.Errorf("Rooms in other Region not highlighted: c1=%+v c3=%+v", c1, c3)
	}
	a.PutState(func(st *story.SwipeState) {
		st.CurrentRoomID = "c1"
		st.Objectives = rmProgress(caveObjective, map[ident.ObjectiveKey]story.ObjectiveState{"cave": rmCurrent()})
	})
	m = rmMap(t, a)
	c1, ok1 = rmRoomByID(m, "c1")
	c3, ok3 = rmRoomByID(m, "c3")
	if _, ok := rmRoomByID(m, "c2"); ok || !ok1 || !ok3 {
		t.Fatalf("Rooms inside the named Region = %+v", m.Rooms)
	}
	if c1.Highlight || c3.Highlight {
		t.Errorf("highlight inside named Region: c1=%+v c3=%+v", c1, c3)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 15
func TestRoomMapHighlightsOnlyCurrentPlacesAndNeverTheCurrentRoomAndOrdersPlaces(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{
		{Key: "here", Direction: "Here.", Place: "a"},
		{Key: "shop", Direction: "Shop.", Place: "b"},
		{Key: "hill", Direction: "Hill.", Place: "hill"},
	}
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("a", "Town: Street", false, nil),
			rmRoom("b", "Town: Shop", false, nil),
		),
		rmRegion("field", "Field", false,
			rmRoom("meadow", "Field: Meadow", false, nil),
		),
		rmRegion("hill", "Hill", true,
			rmRoom("top", "Hill: Top", false, nil),
		),
	}, objectives...))
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{
		"here": rmCurrent(), "shop": rmCurrent(), "hill": rmCurrent(),
	})
	m := rmMap(t, a)
	aRoom, _ := rmRoomByID(m, "a")
	bRoom, _ := rmRoomByID(m, "b")
	if aRoom.Highlight || !bRoom.Highlight {
		t.Errorf("highlight here=%v shop=%v", aRoom.Highlight, bRoom.Highlight)
	}
	if len(m.OtherPlaces) != 2 || m.OtherPlaces[0].Name != "Hill" || !m.OtherPlaces[0].Highlight || m.OtherPlaces[1].Name != "Field" || m.OtherPlaces[1].Highlight {
		t.Fatalf("places = %+v", m.OtherPlaces)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 16
func TestRoomMapShowsAnAddedRoomThatJoinsARoomWithAWay(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false, rmRoom("a", "Town: Street", false, nil)),
	}))
	a.PutState(func(st *story.SwipeState) {
		st.CurrentRoomID = "side_office"
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"side_office": {ID: "side_office", Name: "Side Office", Joins: "a", Direction: "east"},
		}
	})
	m := rmMap(t, a)
	if m.Title != "Town" {
		t.Fatalf("title = %q", m.Title)
	}
	aRoom, okA := rmRoomByID(m, "a")
	side, okS := rmRoomByID(m, "side_office")
	if !okA || !okS || !side.Here || side.Column != aRoom.Column+1 || side.Row != aRoom.Row {
		t.Fatalf("rooms = %+v", m.Rooms)
	}
	if len(m.Ways) != 1 || !rmHasWay(m, "a", "side_office") {
		t.Fatalf("ways = %+v", m.Ways)
	}
	if len(m.OtherPlaces) != 0 {
		t.Fatalf("joined added Room became another place: %+v", m.OtherPlaces)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 17
func TestRoomMapShowsAnAddedRoomWithARegionAndNoJoinOnThatRegionMapWithoutAWay(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false, rmRoom("a", "Town: Street", false, nil)),
	}))
	a.PutState(func(st *story.SwipeState) {
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"boiler_shed": {ID: "boiler_shed", Name: "Boiler Shed", RegionID: "town"},
		}
	})
	m := rmMap(t, a)
	if m.Title != "Town" {
		t.Fatalf("title = %q", m.Title)
	}
	aRoom, okA := rmRoomByID(m, "a")
	shed, okS := rmRoomByID(m, "boiler_shed")
	if !okA || !okS {
		t.Fatalf("rooms = %+v", m.Rooms)
	}
	if len(m.Ways) != 0 {
		t.Fatalf("way to Room with no join: %+v", m.Ways)
	}
	if rmOrthAdjacent(aRoom, shed) {
		t.Errorf("Room with no way is beside another Room: a=%+v shed=%+v", aRoom, shed)
	}
	if len(m.OtherPlaces) != 0 {
		t.Fatalf("places = %+v", m.OtherPlaces)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 18
func TestRoomMapShowsAnAddedRoomWithNoRegionAndNoJoinAsItsOwnPlace(t *testing.T) {
	t.Parallel()
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false, rmRoom("a", "Town: Street", false, nil)),
	}))
	a.PutState(func(st *story.SwipeState) {
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"tower": {ID: "tower", Name: "Tower"},
		}
	})
	m := rmMap(t, a)
	if _, ok := rmRoomByID(m, "tower"); ok {
		t.Fatalf("lonely added Room on the local map: %+v", m.Rooms)
	}
	if place, ok := rmPlaceByName(m, "Tower"); !ok || place.Highlight {
		t.Fatalf("places = %+v", m.OtherPlaces)
	}
	a.PutState(func(st *story.SwipeState) {
		st.CurrentRoomID = "tower"
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"tower": {ID: "tower", Name: "Tower"},
		}
	})
	m = rmMap(t, a)
	if m.Title != "Tower" || len(m.Rooms) != 1 || !m.Rooms[0].Here {
		t.Fatalf("map in new area = %+v", m)
	}
	if place, ok := rmPlaceByName(m, "Town"); !ok || place.Highlight {
		t.Fatalf("other places = %+v", m.OtherPlaces)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 19
func TestRoomMapOnTheRoadHasNoRoomsAndStillShowsTheLineOfPlaces(t *testing.T) {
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
	m := rmMap(t, a)
	if !m.OnTheRoad || m.Title != "On the Road" || len(m.Rooms) != 0 || len(m.Ways) != 0 {
		t.Fatalf("On the Road map = %+v", m)
	}
	if len(m.OtherPlaces) != 2 || m.OtherPlaces[0].Name != "Cave" || !m.OtherPlaces[0].Highlight || m.OtherPlaces[1].Name != "Town" {
		t.Fatalf("places line on the road = %+v", m.OtherPlaces)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 20
func TestRoomMapIgnoresAnUnknownObjectivePlace(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{{Key: "gone", Direction: "Go.", Place: "nowhere"}}
	a := harness.New(t, rmWorld("a", []world.Region{
		rmRegion("town", "Town", false,
			rmRoom("a", "Town: Street", false, nil),
			rmRoom("h", "Town: Hidden", true, nil),
		),
	}, objectives...))
	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"gone": rmCurrent()})
	m := rmMap(t, a)
	if m.Title != "Town" || len(m.Rooms) != 1 || m.Rooms[0].ID != "a" || m.Rooms[0].Highlight {
		t.Fatalf("map with unknown place = %+v", m)
	}
	if len(m.OtherPlaces) != 0 {
		t.Fatalf("places = %+v", m.OtherPlaces)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 26
func TestRoomMapLeadsToAnObjectiveInAnotherRegionThroughTheTravelRoom(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{
		{Key: "event", Direction: "It leaves.", Place: "lot"},
		{Key: "chase", Direction: "Follow it.", Place: "bridge"},
	}
	mall := rmRegion("mall", "Mall", false,
		rmRoom("a", "Mall: Center", false, map[string]ident.RoomID{"south": "lot"}),
		rmRoom("lot", "Mall: Lot", false, map[string]ident.RoomID{"north": "a"}),
	)
	mall.TravelRoom, mall.TravelDirections = "lot", map[ident.RegionID]string{"bridge": "west"}
	a := harness.New(t, rmWorld("a", []world.Region{mall, rmRegion("bridge", "Bridge", true, rmRoom("street", "Bridge: Street", false, nil))}, objectives...))

	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"event": rmCurrent()})
	if body := a.Screen("visual-sidebar"); strings.Contains(body, "Bridge") || strings.Contains(body, "street") {
		t.Fatalf("the Region shows before its Objective starts: %s", body)
	}
	if m := rmMap(t, a); !slices.Equal(m.Ways, []roommap.Way{{From: "a", To: "lot", Route: true}}) {
		t.Fatalf("ways = %+v", m.Ways)
	}

	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"event": rmDone(), "chase": rmCurrent()})
	m := rmMap(t, a)
	exit, ok := rmRoomByID(m, "street")
	lot, _ := rmRoomByID(m, "lot")
	if !ok || !exit.TravelExit || !exit.Highlight || exit.Name != "Bridge" || exit.Column != lot.Column-1 || exit.Row != lot.Row {
		t.Fatalf("exit = %+v, lot = %+v", exit, lot)
	}
	if want := []roommap.Way{{From: "a", To: "lot", Route: true}, {From: "lot", To: "street", Route: true}}; !slices.Equal(m.Ways, want) {
		t.Errorf("ways = %+v, want %+v", m.Ways, want)
	}
	if len(m.OtherPlaces) != 0 {
		t.Errorf("other places = %+v", m.OtherPlaces)
	}
	if body := a.Screen("visual-sidebar"); !strings.Contains(body, "The way there: Center to Lot, Lot to Bridge. Rooms: Center, Lot.") {
		t.Errorf("screen reader text: %s", body)
	}

	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"event": rmDone(), "chase": rmDone()})
	if m := rmMap(t, a); len(m.Rooms) != 2 || len(m.OtherPlaces) != 1 || m.OtherPlaces[0].Highlight {
		t.Errorf("after the Objective: %+v", m)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 27
func TestRoomMapShowsTheWayOutThatAnObjectiveShows(t *testing.T) {
	t.Parallel()
	objectives := []world.Objective{{Key: "away", Direction: "Leave.", Place: "house", Shows: []ident.RoomID{"passage"}}}
	building := rmRegion("building", "Building", true,
		rmRoom("office", "Building: Office", false, map[string]ident.RoomID{"down": "cellar"}),
		rmRoom("cellar", "Building: Cellar", false, map[string]ident.RoomID{"north": "passage"}),
		rmRoom("passage", "Building: Passage", false, map[string]ident.RoomID{"south": "cellar", "up": "street"}),
	)
	building.TravelRoom = "street"
	a := harness.New(t, rmWorld("cellar", []world.Region{
		rmRegion("bridge", "Bridge", false, rmRoom("street", "Bridge: Street", false, map[string]ident.RoomID{"down": "passage"})),
		building,
		rmRegion("house", "House", true, rmRoom("porch", "House: Porch", false, nil)),
	}, objectives...))

	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"away": {Status: story.ObjectiveWaiting}})
	if body := a.Screen("visual-sidebar"); strings.Contains(body, "Passage") || strings.Contains(body, "passage") {
		t.Fatalf("the passage shows before the Objective starts: %s", body)
	}

	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"away": rmCurrent()})
	m := rmMap(t, a)
	if passage, ok := rmRoomByID(m, "passage"); !ok || passage.Highlight {
		t.Fatalf("passage = %+v, found %v", passage, ok)
	}
	if _, ok := rmRoomByID(m, "office"); ok {
		t.Errorf("the office shows although no Objective shows it: %+v", m.Rooms)
	}
	want := []roommap.Way{{From: "cellar", To: "passage", Route: true}, {From: "passage", To: "street", Route: true}, {From: "street", To: "porch", Route: true}}
	if !slices.Equal(m.Ways, want) {
		t.Errorf("ways = %+v, want %+v", m.Ways, want)
	}

	rmSetObjectives(t, a, objectives, map[ident.ObjectiveKey]story.ObjectiveState{"away": rmDone()})
	if _, ok := rmRoomByID(rmMap(t, a), "passage"); !ok {
		t.Error("the passage is gone after the Objective")
	}
}
