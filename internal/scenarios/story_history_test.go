package scenarios_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	historyMsgIDRe   = regexp.MustCompile(`id="history-msg-(\d+)"`)
	historyCutoffRe  = regexp.MustCompile(`<div class="story-history-cutoff"[^>]*>.*?</div>\s*<div class="story-history-msg-block">.*?id="history-msg-(\d+)"`)
	historyBandCount = regexp.MustCompile(`<span class="story-history-band `)
)

func historyMsgIDs(t *testing.T, body string) []ident.MessageID {
	t.Helper()
	var ids []ident.MessageID
	for _, m := range historyMsgIDRe.FindAllStringSubmatch(body, -1) {
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, ident.MessageID(n))
	}
	return ids
}

func historyMsgBlock(t *testing.T, body string, id ident.MessageID) string {
	t.Helper()
	blocks := strings.Split(body, `<div class="story-history-msg-block">`)
	marker := fmt.Sprintf(`id="history-msg-%d"`, id)
	for _, b := range blocks[1:] {
		if strings.Contains(b, marker) {
			return b
		}
	}
	t.Fatalf("message block for id=%d not found in:\n%s", id, body)
	return ""
}

func storyHistoryWorldSeed() harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Map = world.Map{
			ID:   "m1",
			Name: "Tower Map",
			Regions: []world.Region{
				{
					ID:   "upper",
					Name: "Upper Keep",
					Rooms: []world.Room{
						{ID: "roof", Name: "Roof", Description: "Windy roof."},
						{ID: "hall", Name: "Main Hall", Description: "Wide hall."},
					},
				},
			},
		}
		w.Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "bob", Mode: world.LoadKeyed, Keys: []string{"Bob"}},
			},
			Entries: []world.LoreEntry{
				{Key: "sigil", Name: "Tower Sigil", Mode: world.LoadKeyed, Keys: []string{"sigil"}, Text: "An ancient sigil."},
			},
		}
		s.Characters = append(s.Characters, world.Character{
			WorldKey: w.Key,
			ID:       "bob",
			CardSheet: world.CardSheet{
				Name:          "Bob",
				Description:   "Watchman.",
				HeadshotImage: "/images/should-not-appear",
			},
		})
	})
}

// [docs/specs/story_history.md] SCENARIO: 1
func TestStoryHistoryPage1ShowsTimelineStateHeaderAndActiveSwipes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	var ids [4]ident.MessageID
	msgs, err := a.Store.Story(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	ids[0] = msgs[0].ID

	memstoreErr := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		stRoof := story.SwipeState{CurrentRoomID: "roof"}
		stHall := story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"bob"}}
		inIDs, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageTypedInput,
			Swipe: story.NewSwipe{Text: "Go down to the hall.", State: stRoof},
		})
		if err != nil {
			return err
		}
		ids[1] = inIDs[0]
		evID, err := tx.AddEvent(story.NewMessage{
			Kind: story.MessageEventNarration,
			Swipe: story.NewSwipe{
				Text:        "A bell rings.",
				EventRecord: &story.EventRecord{TriggerKey: "bell", Name: "The Bell", Direction: "Ring."},
				State:       stHall,
			},
		})
		if err != nil {
			return err
		}
		ids[2] = evID
		narrIDs, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Bob nods from the doorway.", State: stHall},
		})
		if err != nil {
			return err
		}
		ids[3] = narrIDs[0]
		return nil
	})
	if memstoreErr != nil {
		t.Fatal(memstoreErr)
	}

	body := a.Screen("story-history&history_page=1")
	for _, want := range []string{
		`Page <strong>1</strong> of <strong>1</strong> (Messages #1–#4)`,
		`data-jump-index="3"`,
		`The Bell`,
		`Player Input`,
		`Bob nods from the doorway.`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page 1 missing %q\nin %s", want, body)
		}
	}
	if !slices.Equal(historyMsgIDs(t, body), ids[:]) {
		t.Fatalf("message IDs = %v, want %v", historyMsgIDs(t, body), ids[:])
	}
	if got := len(historyBandCount.FindAllStringIndex(body, -1)); got != 2 {
		t.Fatalf("RoomBands count = %d, want 2", got)
	}
	b1 := historyMsgBlock(t, body, ids[0])
	if !strings.Contains(b1, `<span class="story-history-room">Roof</span>`) {
		t.Fatalf("entry 1 state header = %s", b1)
	}
	b3 := historyMsgBlock(t, body, ids[2])
	if !strings.Contains(b3, `<span class="story-history-room">Main Hall</span>`) ||
		!strings.Contains(b3, `story-history-char-dot-`) ||
		!strings.Contains(b3, `<span>Bob</span>`) {
		t.Fatalf("entry 3 state header = %s", b3)
	}
	for _, forbid := range []string{`/images/should-not-appear`, `<img`} {
		if strings.Contains(body, forbid) {
			t.Fatalf("story-history must not contain %q", forbid)
		}
	}
}

// [docs/specs/story_history.md] SCENARIO: 2
func TestStoryHistoryMultiPageStabilityAndCrossPageBoundaryHeader(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		stRoof := story.SwipeState{CurrentRoomID: "roof"}
		stHall := story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"bob"}}
		for i := 2; i <= 55; i++ {
			st := stRoof
			if i >= 51 {
				st = stHall
			}
			if _, err := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Turn %d", i), State: st},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	p1Body := a.Screen("story-history&history_page=1")
	p1IDs := historyMsgIDs(t, p1Body)
	if len(p1IDs) != 50 || !strings.Contains(p1Body, `data-total-messages="55"`) || !strings.Contains(p1Body, `(Messages #1–#50)`) {
		t.Fatalf("p1 len=%d body=%s", len(p1IDs), p1Body)
	}

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Turn 56", State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"bob"}}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	p1AgainBody := a.Screen("story-history&history_page=1")
	if !slices.Equal(p1IDs, historyMsgIDs(t, p1AgainBody)) {
		t.Fatalf("page 1 shifted after append: %v != %v", p1IDs, historyMsgIDs(t, p1AgainBody))
	}

	p2Body := a.Screen("story-history&history_page=2")
	p2IDs := historyMsgIDs(t, p2Body)
	if len(p2IDs) != 6 || !strings.Contains(p2Body, `(Messages #51–#56)`) {
		t.Fatalf("p2 len=%d body=%s", len(p2IDs), p2Body)
	}
	b51 := historyMsgBlock(t, p2Body, p2IDs[0])
	if !strings.Contains(b51, `<span class="story-history-room">Main Hall</span>`) || !strings.Contains(b51, `<span>Bob</span>`) {
		t.Fatalf("entry 51 cross-page state header = %s", b51)
	}
}

// [docs/specs/story_history.md] SCENARIO: 3
func TestStoryHistoryPersistsHistoryCutOnStoryMemoryWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	editHistorySpace(t, a, 700)

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		st := story.SwipeState{
			CurrentRoomID:     "roof",
			CharactersPresent: []ident.CharacterID{"bob"},
			LoadedEntries: story.LoadedEntries{
				Characters: map[ident.CharacterID]ident.MessageID{"bob": 2},
				Lore:       map[ident.LoreKey]ident.MessageID{"sigil": 2},
			},
		}
		_, err := tx.SaveText(
			story.NewMessage{
				Kind:  story.MessageTypedInput,
				Swipe: story.NewSwipe{Text: "Examine the sigil with Bob. " + strings.Repeat("wind ", 200), State: st},
			},
			story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: "The wind howls across the roof. " + strings.Repeat("stone ", 220), State: st},
			},
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	a.Model.Queue("memory", mock.Reply{Text: `{
		"entries": [{"from": 1, "to": 2, "time": "Dusk", "place": "Roof", "took_part": ["Amy"], "others": [], "what_happened": "Checked the roof."}],
		"card_changes": []
	}`})
	a.Model.Queue("narration", mock.Reply{Text: "Night settles over the tower."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"room":"roof"}`})
	a.Run("look around")

	cuts, err := a.Store.HistoryCuts(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	if len(cuts) == 0 {
		t.Fatal("expected HistoryCutRecord rows after story memory write")
	}

	body := a.Screen("story-history&history_page=1")
	for _, want := range []string{
		`class="story-history-memory-card"`,
		`Checked the roof.`,
		`− Tower Sigil`,
		`− Bob`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("story-history missing %q\nin %s", want, body)
		}
	}
	if strings.Contains(body, "lore-diff-strip") {
		t.Fatalf("regular Messages carried lore-diff-strip:\n%s", body)
	}
}

// [docs/specs/story_history.md] SCENARIO: 4
func TestStoryHistoryPreRecordGameOmitsDropOffs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	var msg2 ident.MessageID
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Wind blows.", State: story.SwipeState{CurrentRoomID: "roof"}},
		})
		if err != nil {
			return err
		}
		msg2 = ids[0]
		if _, err := tx.SaveMemoryEntries(msg2, 0, []story.NewMemoryEntry{{
			FirstMessageID: 1, LastMessageID: 1, StoryTime: "Dawn", Place: "Roof", TookPart: []string{"Amy"}, WhatHappened: "Stood on the roof.",
		}}); err != nil {
			return err
		}
		_, err = tx.SaveCardChanges(msg2, 0, []story.NewCardChange{{
			SourceMessageID: 1, TargetKind: story.CardPersona, TargetName: "Amy", Field: story.FieldScenario, ReplacedText: "a", NewText: "b",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	body := a.Screen("story-history&history_page=1")
	for _, want := range []string{
		fmt.Sprintf(`id="history-mw-%d"`, msg2),
		`Stood on the roof.`,
		`Card changes`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("pre-record story-history missing %q\nin %s", want, body)
		}
	}
	if strings.Contains(body, "story-history-mw-cut-grid") {
		t.Fatalf("pre-record Game rendered History-cut drop-off grid:\n%s", body)
	}
}

// [docs/specs/story_history.md] SCENARIO: 5
func TestStoryHistoryDividerMatchesNarratorCutAndHandlesUnconfigured(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	fitBody := a.Screen("story-history&history_page=1")
	if strings.Contains(fitBody, "story-history-cutoff") {
		t.Fatalf("expected no divider when whole story fits:\n%s", fitBody)
	}

	editHistorySpace(t, a, 1200)
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		st := story.SwipeState{CurrentRoomID: "roof"}
		for i := range 8 {
			if _, err := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Passage %d %s", i, strings.Repeat("alpha ", 160)), State: st},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	cutBody := a.Screen("story-history&history_page=1")
	if count := strings.Count(cutBody, `class="story-history-cutoff"`); count != 1 {
		t.Fatalf("cutoff divider count = %d, want 1", count)
	}

	g, _ := a.Store.Game(ctx, a.Game)
	cfg, _ := a.Store.Settings(ctx)
	w, _ := a.Store.World(ctx, g.WorldKey)
	per, _ := a.Store.Persona(ctx, g.PersonaKey)
	msgs, _ := a.Store.Story(ctx, a.Game)
	p, _ := a.Store.Preset(ctx, g.Settings.Presets.System)
	conn, _ := cfg.SlotConnection("System")
	rows := story.Rows(msgs)
	hist := make([]prompt.HistoryMessage, len(rows), len(rows)+1)
	for i, r := range rows {
		role := ports.RoleAssistant
		if !story.IsNarrationKind(r.Kind) {
			role = ports.RoleUser
		}
		hist[i] = prompt.HistoryMessage{ID: r.ID, Role: role, Text: r.Text}
	}
	standIn := strings.Repeat("x", prompt.StandInInputTokens*4)
	hist = append(hist, prompt.HistoryMessage{ID: rows[len(rows)-1].ID + 1, Role: ports.RoleUser, Text: standIn})
	room, _ := rows[len(rows)-1].State.Room(w.Map)
	res := prompt.ReserveCut(prompt.Narration{
		World: w, Persona: per, Perspective: string(g.Settings.Perspective), Tense: string(g.Settings.Tense),
		Room: room, History: hist, Action: standIn, Preset: p,
	}, prompt.BudgetOf(conn))
	wantID := rows[res.Cut().KeptFrom()].ID
	match := historyCutoffRe.FindStringSubmatch(cutBody)
	if match == nil || match[1] != strconv.FormatInt(int64(wantID), 10) {
		t.Fatalf("cutoff divider placed before %v, want %d", match, wantID)
	}

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		msgs, _ := tx.Story()
		return tx.SaveSwipeState(msgs[len(msgs)-1].ID, story.SwipeState{CurrentRoomID: "missing_room"})
	}); err != nil {
		t.Fatal(err)
	}
	missingBody := a.Screen("story-history&history_page=1")
	if strings.Contains(missingBody, "story-history-cutoff") {
		t.Fatalf("missing room should omit cutoff divider:\n%s", missingBody)
	}
}

// [docs/specs/story_history.md] SCENARIO: 6
func TestStoryHistoryHandlesDeletedWorldRoomDeletedCharacterAndFailedQuantifier(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	var msgIDs []ident.MessageID
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		stDeleted := story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"bob"}}
		stAdded := story.SwipeState{
			CurrentRoomID: "added_loft",
			AddedRooms:    map[ident.RoomID]story.AddedRoom{"added_loft": {ID: "added_loft", Name: "Dusty Loft"}},
		}
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "In hall with Bob.", State: stDeleted}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Quantifier failed.", State: stDeleted}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "In added loft.", State: stAdded}},
		)
		msgIDs = ids
		return err
	}); err != nil {
		t.Fatal(err)
	}

	w, err := a.Store.World(ctx, "tower")
	if err != nil {
		t.Fatal(err)
	}
	w.Map.Regions[0].Rooms = w.Map.Regions[0].Rooms[:1] // keep only roof, delete hall
	if err := a.Store.UpdateWorld(ctx, "tower", func(stored *world.World) error {
		stored.WorldMeta = w.WorldMeta
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := a.Store.DeleteCharacter(ctx, "tower", "bob"); err != nil {
		t.Fatal(err)
	}

	page := a.Screen("story-history&history_page=1")
	if got := historyMsgIDs(t, page); len(got) != 4 {
		t.Fatalf("entries = %d, want 4 (%v)", len(got), got)
	}
	deletedBlock := historyMsgBlock(t, page, msgIDs[0])
	if !strings.Contains(deletedBlock, `<span class="story-history-room">hall</span>`) {
		t.Fatalf("deleted room fallback missing: %s", deletedBlock)
	}
	tag := regexp.MustCompile(`<span class="story-history-char-dot story-history-char-dot-(?:10|[1-9])" aria-hidden="true"></span><span>bob</span>`)
	if !tag.MatchString(deletedBlock) {
		t.Errorf("deleted Character lacks its coloured tag: %s", deletedBlock)
	}
	if strings.Contains(page, "/images/should-not-appear") {
		t.Errorf("deleted Character leaked portrait URL: %s", page)
	}
	failedBlock := historyMsgBlock(t, page, msgIDs[1])
	if strings.Contains(failedBlock, `class="story-history-state-header"`) {
		t.Fatalf("failed quantifier repeated state should not emit header: %s", failedBlock)
	}
	addedBlock := historyMsgBlock(t, page, msgIDs[2])
	if !strings.Contains(addedBlock, `<span class="story-history-room">Dusty Loft</span>`) ||
		!strings.Contains(addedBlock, `<span class="story-history-added-tag">Added Room</span>`) {
		t.Fatalf("added room header = %s", addedBlock)
	}
}

// [docs/specs/story_history.md] SCENARIO: 7
func TestStoryHistoryEveryMessageAppearsOnceInOrderAcrossSwipesEventsAndMemoryWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	var expectedIDs []ident.MessageID
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		msgs, err := tx.Story()
		if err != nil {
			return err
		}
		expectedIDs = append(expectedIDs, msgs[0].ID)
		for i := 2; i <= 105; i++ {
			st := story.SwipeState{CurrentRoomID: "roof"}
			if i%15 == 0 {
				evID, err := tx.AddEvent(story.NewMessage{
					Kind: story.MessageEventNarration,
					Swipe: story.NewSwipe{
						Text:        fmt.Sprintf("Event %d", i),
						EventRecord: &story.EventRecord{TriggerKey: "ev", Name: fmt.Sprintf("Event %d", i), Direction: "Go."},
						State:       st,
					},
				})
				if err != nil {
					return err
				}
				expectedIDs = append(expectedIDs, evID)
			} else {
				ids, err := tx.SaveText(story.NewMessage{
					Kind:  story.MessageNarration,
					Swipe: story.NewSwipe{Text: fmt.Sprintf("Msg %d v1", i), State: st},
				})
				if err != nil {
					return err
				}
				if i%12 == 0 {
					if _, err := tx.AddSwipe(ids[0], story.NewSwipe{Text: fmt.Sprintf("Msg %d v2", i), State: st}); err != nil {
						return err
					}
					if _, err := tx.SaveMemoryEntries(ids[0], 1, []story.NewMemoryEntry{{
						FirstMessageID: expectedIDs[0], LastMessageID: ids[0] - 1, StoryTime: "Day", Place: "Roof", WhatHappened: "Scene.",
					}}); err != nil {
						return err
					}
				}
				expectedIDs = append(expectedIDs, ids[0])
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	firstBody := a.Screen("story-history&history_page=1")
	if !strings.Contains(firstBody, `data-total-pages="3"`) {
		t.Fatalf("expected 3 total pages:\n%s", firstBody)
	}
	var seenIDs []ident.MessageID
	var allBodies strings.Builder
	for page := 1; page <= 3; page++ {
		body := a.Screen(fmt.Sprintf("story-history&history_page=%d", page))
		seenIDs = append(seenIDs, historyMsgIDs(t, body)...)
		allBodies.WriteString(body)
	}
	if !slices.Equal(seenIDs, expectedIDs) {
		t.Fatalf("paged IDs (%d) != expected IDs (%d)", len(seenIDs), len(expectedIDs))
	}
	joined := allBodies.String()
	for i := 12; i <= 105; i += 12 {
		if i%15 == 0 {
			continue
		}
		if strings.Contains(joined, fmt.Sprintf("Msg %d v1", i)) || !strings.Contains(joined, fmt.Sprintf("Msg %d v2", i)) {
			t.Fatalf("multi-swipe message %d did not show active swipe v2 only", i)
		}
	}
}

// [docs/specs/story_history.md] SCENARIO: 8
func TestStoryHistoryHTTPScreenPartPagingGameScopingDividerAndTags(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	editHistorySpace(t, a, 700)
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		st := story.SwipeState{
			CurrentRoomID:     "roof",
			CharactersPresent: []ident.CharacterID{"bob"},
			LoadedEntries: story.LoadedEntries{
				Characters: map[ident.CharacterID]ident.MessageID{"bob": 2},
				Lore:       map[ident.LoreKey]ident.MessageID{"sigil": 2},
			},
		}
		_, err := tx.SaveText(
			story.NewMessage{
				Kind:  story.MessageTypedInput,
				Swipe: story.NewSwipe{Text: "Examine the sigil with Bob. " + strings.Repeat("wind ", 200), State: st},
			},
			story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: "The wind howls across the roof. " + strings.Repeat("stone ", 220), State: st},
			},
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	a.Model.Queue("memory", mock.Reply{Text: `{
		"entries": [{"from": 1, "to": 2, "time": "Dusk", "place": "Roof", "took_part": ["Amy"], "others": [], "what_happened": "Checked the roof."}],
		"card_changes": []
	}`})
	a.Model.Queue("narration", mock.Reply{Text: "Night settles over the tower."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":["bob"],"room":"roof"}`})
	a.Run("look around")

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		st := story.SwipeState{CurrentRoomID: "roof", CharactersPresent: []ident.CharacterID{"bob"}}
		for i := range 14 {
			if _, err := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Later passage %d %s", i, strings.Repeat("alpha ", 20)), State: st},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	secondGame, err := a.Games.Create(ctx, games.CreateRequest{
		WorldKey: "tower", PersonaKey: "amy", DisplayName: "Short Second Game",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Store.Update(ctx, secondGame, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Quiet second game line.", State: story.SwipeState{CurrentRoomID: "roof"}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	g1Res := a.Get("/screen?parts=story-history&history_page=1", "X-Chronicler-Game", a.Game.String())
	if g1Res.Code != 200 {
		t.Fatalf("G1 status = %d: %s", g1Res.Code, g1Res.Body)
	}
	g1Body := g1Res.Body.String()
	for _, want := range []string{
		`class="story-history-scrubber"`,
		`class="story-history-char-dot `,
		`class="story-history-cutoff"`,
		`class="story-history-memory-card"`,
		`data-keep="open"`,
		`Bob`,
	} {
		if !strings.Contains(g1Body, want) {
			t.Errorf("G1 story-history missing %s\nin %s", want, g1Body)
		}
	}
	for _, forbid := range []string{`/images/should-not-appear`, `<img`, `lore-diff-strip`} {
		if strings.Contains(g1Body, forbid) {
			t.Errorf("G1 story-history must not contain %q\nin %s", forbid, g1Body)
		}
	}
	if strings.Contains(g1Body, `class="story-history-memory-card" open`) || strings.Contains(g1Body, `open data-keep`) {
		t.Errorf("memory write card must start collapsed: %s", g1Body)
	}

	g2Res := a.Get("/screen?parts=story-history&history_page=1", "X-Chronicler-Game", secondGame.String())
	if g2Res.Code != 200 {
		t.Fatalf("G2 status = %d: %s", g2Res.Code, g2Res.Body)
	}
	g2Body := g2Res.Body.String()
	if !strings.Contains(g2Body, "Quiet second game line.") {
		t.Errorf("G2 story-history missing G2 text: %s", g2Body)
	}
	if strings.Contains(g2Body, `class="story-history-cutoff"`) {
		t.Errorf("G2 fits in History space so must show no cutoff divider: %s", g2Body)
	}
}

// [docs/specs/story_history.md] SCENARIO: 9
func TestStoryHistoryDoesNotCallFullStoryRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	editHistorySpace(t, a, 700)
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		st := story.SwipeState{CurrentRoomID: "roof", CharactersPresent: []ident.CharacterID{"bob"}}
		for i := 2; i <= 115; i++ {
			if _, err := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Turn %d %s", i, strings.Repeat("alpha ", 60)), State: st},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	g, _ := a.Store.Game(ctx, a.Game)
	cfg, _ := a.Store.Settings(ctx)
	w, _ := a.Store.World(ctx, g.WorldKey)
	per, _ := a.Store.Persona(ctx, g.PersonaKey)
	msgs, _ := a.Store.Story(ctx, a.Game)
	p, _ := a.Store.Preset(ctx, g.Settings.Presets.System)
	conn, _ := cfg.SlotConnection("System")
	rows := story.Rows(msgs)
	hist := make([]prompt.HistoryMessage, len(rows), len(rows)+1)
	for i, r := range rows {
		role := ports.RoleAssistant
		if !story.IsNarrationKind(r.Kind) {
			role = ports.RoleUser
		}
		hist[i] = prompt.HistoryMessage{ID: r.ID, Role: role, Text: r.Text}
	}
	standIn := strings.Repeat("x", prompt.StandInInputTokens*4)
	hist = append(hist, prompt.HistoryMessage{ID: rows[len(rows)-1].ID + 1, Role: ports.RoleUser, Text: standIn})
	room, _ := rows[len(rows)-1].State.Room(w.Map)
	res := prompt.ReserveCut(prompt.Narration{
		World: w, Persona: per, Perspective: string(g.Settings.Perspective), Tense: string(g.Settings.Tense),
		Room: room, History: hist, Action: standIn, Preset: p,
	}, prompt.BudgetOf(conn))
	wantID := rows[res.Cut().KeptFrom()].ID

	a.Faults.Fail("FullStory", errors.New("StoryHistory must not call Story"))

	rec := a.Get("/screen?parts=story-history&history_page=1")
	if rec.Code != 200 {
		t.Fatalf("GET /screen?parts=story-history = %d: %s", rec.Code, rec.Body)
	}
	recPage3 := a.Get("/screen?parts=story-history&history_page=3")
	if recPage3.Code != 200 {
		t.Fatalf("GET /screen?parts=story-history&history_page=3 = %d: %s", recPage3.Code, recPage3.Body)
	}
	match := historyCutoffRe.FindStringSubmatch(recPage3.Body.String())
	if match == nil || match[1] != strconv.FormatInt(int64(wantID), 10) {
		t.Fatalf("cutoff divider placed before %v, want %d", match, wantID)
	}
}
