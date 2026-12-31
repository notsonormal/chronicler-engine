package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

type debugRoomState struct {
	CurrentRoomID     string   `json:"current_room_id"`
	CharactersPresent []string `json:"characters_present"`
	AddedRooms        []string `json:"added_rooms"`
	AddedRoomCount    int      `json:"added_room_count"`
	Encounters        map[string]struct {
		TimesMet int `json:"times_met"`
	} `json:"encounters"`
}

func readDebugState(t *testing.T, a *harness.App) debugRoomState {
	t.Helper()
	rec := a.Get("/debug/state")
	if rec.Code != 200 {
		t.Fatalf("GET /debug/state = %d: %s", rec.Code, rec.Body)
	}
	var out debugRoomState
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode /debug/state: %v (%s)", err, rec.Body)
	}
	return out
}

func addedRoomsSection(body string) string {
	_, rest, ok := strings.Cut(body, `<optgroup label="Added Rooms">`)
	if !ok {
		return ""
	}
	section, _, _ := strings.Cut(rest, `</optgroup>`)
	return section
}

var optionValueRe = regexp.MustCompile(`<option value="([^"]+)"`)

func enableRoomChange(t *testing.T, a *harness.App) {
	t.Helper()
	ctx := context.Background()
	g, err := a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	g.Settings.AllowRoomChange = true
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
}

// [docs/specs/room.md] SCENARIO: 1
func TestSelectWorldMapRoomUpdatesLastMessageWithoutTriggersOrClearingState(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:         "room2_entry",
		RoomID:      "room2",
		CharacterID: "ann",
		Narration:   &world.TriggerNarration{Name: "Room2 Event", Direction: "Should not fire."},
	}
	a := harness.New(t,
		harness.WithSeed(harness.TwoRoomsSeed(false)),
		harness.WithSeed(triggerSeed(tr)),
	)
	enableRoomChange(t, a)
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Offered: []string{"Check the window", "Stay put"}})
	}); err != nil {
		t.Fatal(err)
	}
	open := a.Last()
	dlg := a.Get(fmt.Sprintf("/fragment/message/%d/room", open.ID))
	if dlg.Code != 200 {
		t.Fatalf("GET room dialog = %d %s", dlg.Code, dlg.Body)
	}
	dlgBody := dlg.Body.String()
	for _, want := range []string{
		`<option value="room_1" data-description="The first room." selected>Room room_1</option>`,
		`<option value="room2" data-description="The second room.">Room room2</option>`,
		`<p class="room-description" id="room-select-description">The first room.</p>`,
	} {
		if !strings.Contains(dlgBody, want) {
			t.Errorf("dialog missing %s\nin %s", want, dlgBody)
		}
	}

	rec := a.Post(fmt.Sprintf("/message/%d/room", open.ID), url.Values{"room_id": {"room2"}})
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST room = %d %q", rec.Code, rec.Body)
	}
	if a.Get("/debug/is_busy").Body.String() != "false" || len(a.Rows()) != 1 || len(a.Model.Requests()) != 0 {
		t.Fatalf("expected idle, 1 message, 0 calls; got busy=%s rows=%d calls=%d",
			a.Get("/debug/is_busy").Body, len(a.Rows()), len(a.Model.Requests()))
	}
	logBody := a.Screen("story-log")
	if !strings.Contains(logBody, `<span class="location-header">Room room2</span>`) ||
		!strings.Contains(logBody, `<span class="room-btn-label">Room room2</span>`) {
		t.Fatalf("story-log missing Room room2 heading/button: %s", logBody)
	}
	dbg := readDebugState(t, a)
	if len(dbg.CharactersPresent) != 1 || dbg.CharactersPresent[0] != "ann" {
		t.Fatalf("characters present changed: %+v", dbg.CharactersPresent)
	}
	dockBody := a.Screen("options-dock")
	if !strings.Contains(dockBody, "Check the window") || !strings.Contains(dockBody, "Stay put") {
		t.Fatalf("options dock cleared: %s", dockBody)
	}
	const disabledButton = `aria-label="Change Room: Room room2" disabled>`
	release := a.Held("look", mock.Reply{Text: "You look around."})
	if held := a.Screen("story-log"); !strings.Contains(held, disabledButton) {
		t.Errorf("Room button not disabled while the Game is busy: %s", held)
	}
	release()
	a.Done()
	if idle := a.Screen("story-log"); !strings.Contains(idle, `class="action-btn room-btn"`) || strings.Contains(idle, `" disabled><svg class="icon" aria-hidden="true"><use href="#i-map-pin"`) {
		t.Errorf("Room button not enabled while the Game is idle: %s", idle)
	}
	reqs := a.RequestTexts("narration")
	if len(reqs) == 0 || !strings.Contains(reqs[0], "Current Room: Room room2") {
		t.Fatalf("narrator prompt missing Current Room: Room room2:\n%v", reqs)
	}
}

// [docs/specs/room.md] SCENARIO: 2
func TestCreateNewAddedRoomStoresDescriptionAndSelectsIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	open := a.Last()
	rec := a.Post(fmt.Sprintf("/message/%d/room", open.ID), url.Values{
		"room_id":     {"__new__"},
		"name":        {"Downtown Café"},
		"description": {"Warm espresso and rain on the glass."},
	})
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST new room = %d %q", rec.Code, rec.Body)
	}
	logBody := a.Screen("story-log")
	if !strings.Contains(logBody, `<span class="location-header">Downtown Café</span>`) ||
		!strings.Contains(logBody, `<span class="room-btn-label">Downtown Café</span>`) {
		t.Fatalf("story-log missing Downtown Café: %s", logBody)
	}
	dlg := a.Get(fmt.Sprintf("/fragment/message/%d/room", open.ID))
	added := addedRoomsSection(dlg.Body.String())
	if !strings.Contains(added, "Downtown Café") || !strings.Contains(added, " selected>") ||
		!strings.Contains(dlg.Body.String(), "Warm espresso and rain on the glass.") {
		t.Fatalf("dialog missing selected added room:\n%s", dlg.Body)
	}
	a.Run("order coffee")
	reqs := a.RequestTexts("narration")
	if len(reqs) == 0 || !strings.Contains(reqs[0], "Current Room: Downtown Café") ||
		!strings.Contains(reqs[0], "Warm espresso and rain on the glass.") {
		t.Fatalf("narrator prompt missing added room/description:\n%v", reqs)
	}
}

// [docs/specs/room.md] SCENARIO: 3
func TestPlayerChosenRoomOnOpeningCarriesIntoRetry(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	open := a.Last()
	if rec := a.Post(fmt.Sprintf("/message/%d/room", open.ID), url.Values{
		"room_id":     {"__new__"},
		"name":        {"Downtown Café"},
		"description": {"Quiet booths."},
	}); rec.Code != 200 {
		t.Fatalf("POST new room = %d %s", rec.Code, rec.Body)
	}
	a.Model.Queue("narration", mock.Reply{Text: "Drafted café opening."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(open.ID)}, "request": {"Add rain."}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	chats, err := a.Store.RewriteChats(context.Background(), a.Game)
	if err != nil || len(chats[open.ID].Requests) == 0 || len(chats[open.ID].Requests[0].Drafts) == 0 {
		t.Fatalf("expected rewrite draft: %v %+v", err, chats)
	}
	draftID := chats[open.ID].Requests[0].Drafts[0].ID

	a.Model.Queue("quantifier", harness.QuantifierResult("", ""))
	if rec := a.Post("/rewrite/use", url.Values{"message": {fmt.Sprint(open.ID)}, "draft": {fmt.Sprint(draftID)}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite/use = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	if !strings.Contains(a.Screen("story-log"), `<span class="room-btn-label">Downtown Café</span>`) {
		t.Fatalf("story-log lost Downtown Café after using Draft")
	}

	a.Model.Queue("narration", mock.Reply{Text: "Second drafted opening."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(open.ID)}, "request": {"Warmer lighting."}}); rec.Code != 200 {
		t.Fatalf("second POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	a.Model.Queue("narration", mock.Reply{Text: "Rain taps the café glass."}).
		Queue("quantifier", harness.QuantifierResult("", ""))
	if rec := a.Post("/swipe/new", msgForm(open.ID)); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	nReqs := a.RequestTexts("narration")
	qReqs := a.RequestTexts("quantifier")
	if len(nReqs) != 3 {
		t.Fatalf("expected 3 narrator/draft calls, got %d", len(nReqs))
	}
	for i, text := range nReqs {
		if !strings.Contains(text, "Current Room: Downtown Café") {
			t.Errorf("narrator/draft call %d missing Current Room: Downtown Café:\n%s", i, text)
		}
	}
	if len(qReqs) == 0 || !strings.Contains(qReqs[0], "<Name>Downtown Café</Name>") {
		t.Fatalf("draft-use quantifier prompt missing <Name>Downtown Café</Name>:\n%v", qReqs)
	}
	if !strings.Contains(a.Screen("story-log"), `<span class="room-btn-label">Downtown Café</span>`) {
		t.Fatalf("story-log lost Downtown Café after retry")
	}
}

// [docs/specs/room.md] SCENARIO: 4
func TestSwitchingSwipesRestoresEarlierSwipesRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	a.Run("look")
	last := a.Last()
	a.Model.Queue("narration", mock.Reply{Text: "Second swipe."}).
		Queue("quantifier", harness.QuantifierResult("", ""))
	if rec := a.Post("/swipe/new", msgForm(last.ID)); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if rec := a.Post(fmt.Sprintf("/message/%d/room", last.ID), url.Values{"room_id": {"room2"}}); rec.Code != 200 {
		t.Fatalf("POST room = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", last.ID), url.Values{}); rec.Code != 200 {
		t.Fatalf("POST swipe/0 = %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(a.Screen("story-log"), `<span class="room-btn-label">Room room_1</span>`) {
		t.Fatalf("story-log did not restore Room room_1")
	}
	if got := readDebugState(t, a).CurrentRoomID; got != "room_1" {
		t.Fatalf("debug state room = %q, want room_1", got)
	}
}

// [docs/specs/room.md] SCENARIO: 5
func TestInvalidRoomChoicesAndStaleMessageIDsRefused(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	open := a.Last()
	a.Run("look")
	second := a.Last()

	rec := a.Post(fmt.Sprintf("/message/%d/room", second.ID), url.Values{"room_id": {"no_such_room"}})
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The Room was not changed: Room not found.") {
		t.Fatalf("unknown room = %d %s", rec.Code, rec.Body)
	}
	rec = a.Post(fmt.Sprintf("/message/%d/room", second.ID), url.Values{"room_id": {"__new__"}, "name": {"  "}})
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The Room was not changed: Room name cannot be empty.") {
		t.Fatalf("empty name = %d %s", rec.Code, rec.Body)
	}
	stalePost := a.Post(fmt.Sprintf("/message/%d/room", open.ID), url.Values{"room_id": {"room_1"}})
	if stalePost.Code != 409 {
		t.Fatalf("stale POST = %d %s", stalePost.Code, stalePost.Body)
	}
	if lines := errorLines(t, stalePost.Body.String()); lines[0] != "The last Message changed, so the Room was not changed." {
		t.Fatalf("stale POST lines = %q", lines)
	}
	staleGet := a.Get(fmt.Sprintf("/fragment/message/%d/room", open.ID))
	if staleGet.Code != 409 {
		t.Fatalf("stale GET = %d %s", staleGet.Code, staleGet.Body)
	}
	if lines := errorLines(t, staleGet.Body.String()); lines[0] != "The last Message changed, so the form was not opened." {
		t.Fatalf("stale GET lines = %q", lines)
	}
}

// [docs/specs/room.md] SCENARIO: 6
func TestQuickWalksToUnknownPlacesKeepEveryAddedRoomDistinct(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	places := []string{"Foggy Dock", "Salt Lane", "Old Lighthouse", "Sea Cave"}
	for _, place := range places {
		a.Model.Queue("narration", mock.Reply{Text: "You enter " + place + "."}).
			Queue("quantifier", harness.QuantifierResult(place, "Desc of "+place))
		a.Run("go to " + place)
	}
	last := a.Last()
	dlg := a.Get(fmt.Sprintf("/fragment/message/%d/room", last.ID))
	if dlg.Code != 200 {
		t.Fatalf("GET room dialog = %d %s", dlg.Code, dlg.Body)
	}
	added := addedRoomsSection(dlg.Body.String())
	ids := optionValueRe.FindAllStringSubmatch(added, -1)
	seen := map[string]bool{}
	for _, m := range ids {
		seen[m[1]] = true
	}
	if len(ids) != 4 || len(seen) != 4 {
		t.Fatalf("expected 4 distinct added rooms, got %v in %s", ids, added)
	}
	dbg := readDebugState(t, a)
	if dbg.AddedRoomCount != 4 || len(dbg.AddedRooms) != 4 || last.State.AddedRooms[ident.RoomID(dbg.CurrentRoomID)].Name != "Sea Cave" {
		t.Fatalf("unexpected debug state: %+v lastRoom=%+v", dbg, last.State.AddedRooms[ident.RoomID(dbg.CurrentRoomID)])
	}
	if !strings.Contains(a.Screen("story-log"), `<span class="room-btn-label">Sea Cave</span>`) {
		t.Fatalf("story-log missing fourth Room button label")
	}
}

// [docs/specs/room.md] SCENARIO: 7
func TestCreateAddedRoomWithBlankDescriptionPreviewsAndOmitsFiller(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	open := a.Last()
	rec := a.Post(fmt.Sprintf("/message/%d/room", open.ID), url.Values{
		"room_id": {"__new__"}, "name": {"Side Alley"}, "description": {""},
	})
	if rec.Code != 200 {
		t.Fatalf("POST new room = %d %s", rec.Code, rec.Body)
	}
	dlg := a.Get(fmt.Sprintf("/fragment/message/%d/room", open.ID))
	if !strings.Contains(dlg.Body.String(), "No description.") {
		t.Fatalf("expected No description. preview:\n%s", dlg.Body)
	}
	a.Run("look")
	reqs := a.RequestTexts("narration")
	if len(reqs) == 0 || !strings.Contains(reqs[0], "<GameState>\nCurrent Room: Side Alley\n</GameState>") {
		t.Fatalf("narrator prompt missing bare Side Alley GameState:\n%v", reqs)
	}
}

// [docs/specs/room.md] SCENARIO: 8
func TestPlayerChosenRoomOnLaterMessageCarriesIntoRetryWithoutDoubleCounting(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	a.Model.Queue("narration", mock.Reply{Text: "Ann stands near the stairs."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	a.Run("look")
	second := a.Last()
	beforeEnc := readDebugState(t, a).Encounters["ann"].TimesMet

	if rec := a.Post(fmt.Sprintf("/message/%d/room", second.ID), url.Values{"room_id": {"room2"}}); rec.Code != 200 {
		t.Fatalf("POST room = %d %s", rec.Code, rec.Body)
	}
	a.Model.Queue("narration", mock.Reply{Text: "Ann waits in room two."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rec := a.Post("/swipe/new", msgForm(second.ID)); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	reqs := a.RequestTexts("narration")
	if len(reqs) < 2 || !strings.Contains(reqs[1], "Current Room: Room room2") {
		t.Fatalf("retry narrator prompt missing Current Room: Room room2:\n%v", reqs)
	}
	dbg := readDebugState(t, a)
	if dbg.CurrentRoomID != "room2" {
		t.Fatalf("current room = %q, want room2", dbg.CurrentRoomID)
	}
	if got := dbg.Encounters["ann"].TimesMet; got != beforeEnc {
		t.Fatalf("encounter count changed from %d to %d", beforeEnc, got)
	}
}

// [docs/specs/room.md] SCENARIO: 9
func TestDeleteLastMessageRestoresPreviousMessageRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	a.Run("look")
	second := a.Last()
	if rec := a.Post(fmt.Sprintf("/message/%d/room", second.ID), url.Values{"room_id": {"room2"}}); rec.Code != 200 {
		t.Fatalf("POST room = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/history/delete", msgForm(second.ID)); rec.Code != 200 {
		t.Fatalf("POST /history/delete = %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(a.Screen("story-log"), `<span class="room-btn-label">Room room_1</span>`) {
		t.Fatalf("story-log did not restore Room room_1")
	}
	if got := readDebugState(t, a).CurrentRoomID; got != "room_1" {
		t.Fatalf("current room = %q, want room_1", got)
	}
}

// [docs/specs/room.md] SCENARIO: 10
func TestLegacyAddedRoomIDSurvivesNewAddedRoomAndRemainsWalkable(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	enableRoomChange(t, a)
	a.PutState(func(s *story.SwipeState) {
		s.AddedRooms = map[ident.RoomID]story.AddedRoom{
			"dynamic_1700000000": {ID: "dynamic_1700000000", Name: "Old Pier", Description: "Creaking planks."},
			"added_harbor":       {ID: "added_harbor", Name: "Harbor", Description: "Salt spray."},
		}
	})
	a.Model.Queue("narration", mock.Reply{Text: "You enter the market."}).
		Queue("quantifier", harness.QuantifierResult("New Market", "Stalls and lanterns."))
	a.Run("walk to market")

	last := a.Last()
	dbg := readDebugState(t, a)
	dlg := a.Get(fmt.Sprintf("/fragment/message/%d/room", last.ID))
	added := addedRoomsSection(dlg.Body.String())
	for _, want := range []string{"dynamic_1700000000", "added_harbor", "added_new_market"} {
		if !slices.Contains(dbg.AddedRooms, want) {
			t.Errorf("debug state missing added room %q: %+v", want, dbg.AddedRooms)
		}
		if !strings.Contains(added, `value="`+want+`"`) {
			t.Errorf("dialog missing added room %q: %s", want, added)
		}
	}

	a.Model.Queue("narration", mock.Reply{Text: "You return to the pier."}).
		Queue("quantifier", harness.QuantifierResult("dynamic_1700000000", ""))
	a.Run("return to pier")
	if got := readDebugState(t, a).CurrentRoomID; got != "dynamic_1700000000" {
		t.Fatalf("current room = %q, want dynamic_1700000000", got)
	}
}

// [docs/specs/screen.md] SCENARIO: 22
func TestNonNumericMessageFieldAnswers422(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Run("look")
	before := len(a.Rows())
	for _, tc := range []struct {
		uri      string
		sentence string
	}{
		{"/history/delete", "The Message was not deleted."},
		{"/swipe/new", "The Retry was not started."},
		{"/retrigger", "The Retrigger was not started."},
		{"/events/trigger", "The event was not started."},
		{"/rewrite", "The Draft was not started."},
		{"/rewrite/new-draft", "The Draft was not started."},
		{"/rewrite/show", "The Draft was not shown."},
		{"/rewrite/use", "The Draft was not used."},
		{"/rewrite/remove", "The request was not removed."},
	} {
		rec := a.Post(tc.uri, url.Values{"message": {"latest"}})
		if rec.Code != 422 {
			t.Errorf("POST %s = %d, want 422: %s", tc.uri, rec.Code, rec.Body)
			continue
		}
		lines := errorLines(t, rec.Body.String())
		if len(lines) != 2 || lines[0] != tc.sentence || strings.TrimSpace(lines[1]) == "" {
			t.Errorf("POST %s lines = %q, want [%q, <rejection>]", tc.uri, lines, tc.sentence)
		}
	}
	if len(a.Rows()) != before {
		t.Fatalf("story log changed: %d -> %d", before, len(a.Rows()))
	}
}

// [docs/specs/room.md] SCENARIO: 11
func TestAllowChangingRoomDecidesLastMessageRoomButton(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	ctx := context.Background()
	open := a.Last()

	offRec := a.Get("/screen?parts=story-log")
	if offRec.Code != 200 {
		t.Fatalf("story-log = %d %s", offRec.Code, offRec.Body)
	}
	off := offRec.Body.String()
	contains(t, off,
		`<span class="location-header">Room room_1</span>`,
		`<span class="room-name"`,
		`<use href="#i-map-pin"/>`,
		`<span class="room-name-label">Room room_1</span>`,
	)
	for _, forbidden := range []string{`room-btn`, `Change Room`, `hx-get="/fragment/message/`} {
		if strings.Contains(off, forbidden) {
			t.Errorf("off story-log unexpectedly contains %q: %s", forbidden, off)
		}
	}
	dlg := a.Get(fmt.Sprintf("/fragment/message/%d/room", open.ID))
	if dlg.Code != 200 || !strings.Contains(dlg.Body.String(), `<option value="room2"`) {
		t.Fatalf("Room route while setting off = %d %s", dlg.Code, dlg.Body)
	}

	g, err := a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	onForm := settingsFormValues(g)
	onForm.Set("allow_room_change", "true")
	onRec := a.Post("/games/"+a.Game.String()+"/settings", onForm)
	if onRec.Code != 200 {
		t.Fatalf("POST settings on = %d %s", onRec.Code, onRec.Body)
	}
	beforeOnRev := offRec.Header().Get("X-Revision")
	if onRec.Header().Get("X-Revision") == "" || onRec.Header().Get("X-Revision") == beforeOnRev {
		t.Fatalf("save revision = %q, previous screen revision = %q", onRec.Header().Get("X-Revision"), beforeOnRev)
	}
	onRec2 := a.Get("/screen?parts=story-log")
	if onRec2.Code != 200 || onRec2.Header().Get("X-Revision") != onRec.Header().Get("X-Revision") {
		t.Fatalf("story-log after on = %d rev=%q, want %q", onRec2.Code, onRec2.Header().Get("X-Revision"), onRec.Header().Get("X-Revision"))
	}
	on := onRec2.Body.String()
	contains(t, on,
		`<button type="button" class="action-btn room-btn" id="room-btn-`+fmt.Sprint(open.ID)+`"`,
		`hx-get="/fragment/message/`+fmt.Sprint(open.ID)+`/room"`,
		`title="Change Room: Room room_1"`,
		`aria-label="Change Room: Room room_1"`,
		`<span class="room-btn-label">Room room_1</span>`,
	)
	if strings.Contains(on, `class="room-name"`) {
		t.Errorf("on story-log still shows the plain Room name: %s", on)
	}

	g, err = a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	offForm := settingsFormValues(g)
	offForm.Del("allow_room_change")
	offRec2 := a.Post("/games/"+a.Game.String()+"/settings", offForm)
	if offRec2.Code != 200 {
		t.Fatalf("POST settings off = %d %s", offRec2.Code, offRec2.Body)
	}
	if offRec2.Header().Get("X-Revision") == "" || offRec2.Header().Get("X-Revision") == onRec2.Header().Get("X-Revision") {
		t.Fatalf("off save revision %q did not move past %q", offRec2.Header().Get("X-Revision"), onRec2.Header().Get("X-Revision"))
	}
	offRec3 := a.Get("/screen?parts=story-log")
	if offRec3.Code != 200 || offRec3.Header().Get("X-Revision") != offRec2.Header().Get("X-Revision") {
		t.Fatalf("story-log after off = %d rev=%q, want %q", offRec3.Code, offRec3.Header().Get("X-Revision"), offRec2.Header().Get("X-Revision"))
	}
	offAgain := offRec3.Body.String()
	contains(t, offAgain,
		`<span class="room-name-label">Room room_1</span>`,
		`<use href="#i-map-pin"/>`,
	)
	for _, forbidden := range []string{`room-btn`, `Change Room`, `hx-get="/fragment/message/`} {
		if strings.Contains(offAgain, forbidden) {
			t.Errorf("off-again story-log unexpectedly contains %q: %s", forbidden, offAgain)
		}
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/room", open.ID), url.Values{"room_id": {"room2"}}); rec.Code != 200 {
		t.Fatalf("POST Room while setting off = %d %s", rec.Code, rec.Body)
	}
	finalLog := a.Screen("story-log")
	contains(t, finalLog, `<span class="room-name-label">Room room2</span>`)
	if strings.Contains(finalLog, `room-btn`) || strings.Contains(finalLog, "Change Room") {
		t.Errorf("off story-log after Room change shows a Room button: %s", finalLog)
	}
}
