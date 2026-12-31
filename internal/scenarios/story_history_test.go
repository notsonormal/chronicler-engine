package scenarios_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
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

	memstoreErr := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		stRoof := story.SwipeState{CurrentRoomID: "roof"}
		stHall := story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"bob"}}
		if _, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageTypedInput,
			Swipe: story.NewSwipe{Text: "Go down to the hall.", State: stRoof},
		}); err != nil {
			return err
		}
		if _, err := tx.AddEvent(story.NewMessage{
			Kind: story.MessageEventNarration,
			Swipe: story.NewSwipe{
				Text:        "A bell rings.",
				EventRecord: &story.EventRecord{TriggerKey: "bell", Name: "The Bell", Direction: "Ring."},
				State:       stHall,
			},
		}); err != nil {
			return err
		}
		_, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Bob nods from the doorway.", State: stHall},
		})
		return err
	})
	if memstoreErr != nil {
		t.Fatal(memstoreErr)
	}

	h, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	if h.Page != 1 || h.TotalPages != 1 || h.FirstIndex != 1 || h.LastIndex != 4 || len(h.Entries) != 4 {
		t.Fatalf("pagination = %+v", h)
	}
	if len(h.Timeline.RoomBands) != 2 || h.Timeline.RoomBands[0].RoomID != "roof" || h.Timeline.RoomBands[1].RoomID != "hall" {
		t.Fatalf("RoomBands = %+v", h.Timeline.RoomBands)
	}
	if len(h.Timeline.EventMarkers) != 1 || h.Timeline.EventMarkers[0].Index != 3 || h.Timeline.EventMarkers[0].EventName != "The Bell" {
		t.Fatalf("EventMarkers = %+v", h.Timeline.EventMarkers)
	}
	if h.Entries[0].StateHeader == nil || h.Entries[0].StateHeader.RoomID != "roof" {
		t.Fatalf("entry 1 state header = %+v", h.Entries[0].StateHeader)
	}
	if h.Entries[2].StateHeader == nil || h.Entries[2].StateHeader.RoomID != "hall" || len(h.Entries[2].StateHeader.CharactersPresent) != 1 {
		t.Fatalf("entry 3 state header = %+v", h.Entries[2].StateHeader)
	}
	if h.Entries[2].StateHeader.CharactersPresent[0].Color == "" {
		t.Fatalf("expected coloured character tag on entry 3: %+v", h.Entries[2].StateHeader.CharactersPresent)
	}
	if h.Entries[1].KindLabel != "Player Input" {
		t.Fatalf("entry 2 kind label = %q, want %q", h.Entries[1].KindLabel, "Player Input")
	}
	if h.Entries[3].Text != "Bob nods from the doorway." {
		t.Fatalf("entry 4 text = %q", h.Entries[3].Text)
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

	p1, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	if p1.TotalMessages != 55 || p1.FirstIndex != 1 || p1.LastIndex != 50 {
		t.Fatalf("p1 = %+v", p1)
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

	p1Again, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 50 {
		if p1.Entries[i].ID != p1Again.Entries[i].ID {
			t.Fatalf("entry %d shifted from %d to %d", i, p1.Entries[i].ID, p1Again.Entries[i].ID)
		}
	}

	p2, err := a.Reader.StoryHistory(ctx, a.Game, 2)
	if err != nil {
		t.Fatal(err)
	}
	if p2.FirstIndex != 51 || p2.LastIndex != 56 || len(p2.Entries) != 6 {
		t.Fatalf("p2 = %+v", p2)
	}
	if p2.Entries[0].StateHeader == nil || p2.Entries[0].StateHeader.RoomID != "hall" || len(p2.Entries[0].StateHeader.CharactersPresent) != 1 {
		t.Fatalf("entry 51 cross-page state header = %+v", p2.Entries[0].StateHeader)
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
	}`}, mock.Reply{Text: `{
		"entries": [{"from": 3, "to": 3, "time": "Night", "place": "Roof", "took_part": ["Amy"], "others": [], "what_happened": "Silence fell."}],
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

	h, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	var foundCut *struct {
		lore  []string
		chars []string
	}
	for _, e := range h.Entries {
		if e.MemoryWrite != nil && e.MemoryWrite.HistoryCut != nil {
			var ls, cs []string
			for _, d := range e.MemoryWrite.HistoryCut.DroppedLore {
				ls = append(ls, d.ID)
			}
			for _, d := range e.MemoryWrite.HistoryCut.DroppedCharacters {
				cs = append(cs, d.ID)
			}
			foundCut = &struct {
				lore  []string
				chars []string
			}{lore: ls, chars: cs}
			break
		}
	}
	if foundCut == nil {
		t.Fatalf("no entry carried MemoryWrite.HistoryCut: %+v", h.Timeline.MemoryMarkers)
	}
	if !slices.Contains(foundCut.lore, "sigil") || !slices.Contains(foundCut.chars, "bob") {
		t.Fatalf("dropped items = %+v, want sigil and bob", foundCut)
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

	h, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	mw := h.Entries[1].MemoryWrite
	if mw == nil || len(mw.Entries) != 1 || len(mw.CardChanges) != 1 || mw.HistoryCut != nil {
		t.Fatalf("pre-record MemoryWrite = %+v, want entries+cards and nil HistoryCut", mw)
	}
}

// [docs/specs/story_history.md] SCENARIO: 5
func TestStoryHistoryDividerMatchesNarratorCutAndHandlesUnconfigured(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	hFit, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	if hFit.HistoryStartMessageID != nil || hFit.Entries[0].StartsHistorySpace {
		t.Fatalf("expected no divider when whole story fits, got %v", hFit.HistoryStartMessageID)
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

	hCut, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	if hCut.HistoryStartMessageID == nil {
		t.Fatal("expected HistoryStartMessageID to be set after cut")
	}
	marked := 0
	for _, e := range hCut.Entries {
		if e.StartsHistorySpace {
			marked++
			if e.ID != *hCut.HistoryStartMessageID {
				t.Fatalf("StartsHistorySpace on %d, want %d", e.ID, *hCut.HistoryStartMessageID)
			}
		}
	}
	if marked != 1 {
		t.Fatalf("marked entries = %d, want 1", marked)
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
	if wantID := rows[res.Cut().KeptFrom()].ID; wantID != *hCut.HistoryStartMessageID {
		t.Fatalf("HistoryStartMessageID = %d, ReserveCut gave %d", *hCut.HistoryStartMessageID, wantID)
	}

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		msgs, _ := tx.Story()
		return tx.SaveSwipeState(msgs[len(msgs)-1].ID, story.SwipeState{CurrentRoomID: "missing_room"})
	}); err != nil {
		t.Fatal(err)
	}
	hMissingRoom, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil || hMissingRoom.HistoryStartMessageID != nil {
		t.Fatalf("missing room HistoryStartMessageID = (%v, %v), want (nil, nil)", hMissingRoom.HistoryStartMessageID, err)
	}
}

// [docs/specs/story_history.md] SCENARIO: 6
func TestStoryHistoryHandlesDeletedWorldRoomDeletedCharacterAndFailedQuantifier(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, storyHistoryWorldSeed())

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		stDeleted := story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"bob"}}
		stAdded := story.SwipeState{
			CurrentRoomID: "added_loft",
			AddedRooms:    map[ident.RoomID]story.AddedRoom{"added_loft": {ID: "added_loft", Name: "Dusty Loft"}},
		}
		_, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "In hall with Bob.", State: stDeleted}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Quantifier failed.", State: stDeleted}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "In added loft.", State: stAdded}},
		)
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

	h, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Entries) != 4 {
		t.Fatalf("entries = %d, want 4", len(h.Entries))
	}
	if h.Entries[1].StateHeader.RoomName != "hall" || h.Entries[1].StateHeader.CharactersPresent[0].Name != "bob" {
		t.Fatalf("deleted fallbacks = %+v", h.Entries[1].StateHeader)
	}
	page := a.Screen("story-history&history_page=1")
	tag := regexp.MustCompile(`<span class="story-history-char-dot" aria-hidden="true" style="background-color:#[0-9a-f]{6}"></span><span>bob</span>`)
	if !tag.MatchString(page) {
		t.Errorf("deleted Character lacks its coloured tag: %s", page)
	}
	if h.Entries[2].StateHeader != nil {
		t.Fatalf("failed quantifier repeated state should not emit header: %+v", h.Entries[2].StateHeader)
	}
	if h.Entries[3].StateHeader.RoomName != "Dusty Loft" || !h.Entries[3].StateHeader.AddedRoom {
		t.Fatalf("added room header = %+v", h.Entries[3].StateHeader)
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

	firstPage, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	if firstPage.TotalPages != 3 {
		t.Fatalf("TotalPages = %d, want 3", firstPage.TotalPages)
	}
	var seenIDs []ident.MessageID
	for page := 1; page <= firstPage.TotalPages; page++ {
		h, err := a.Reader.StoryHistory(ctx, a.Game, page)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range h.Entries {
			seenIDs = append(seenIDs, e.ID)
			if e.SwipeCount > 1 && strings.HasSuffix(e.Text, "v1") {
				t.Fatalf("multi-swipe message %d rendered inactive swipe text %q", e.ID, e.Text)
			}
		}
	}
	if !slices.Equal(seenIDs, expectedIDs) {
		t.Fatalf("paged IDs (%d) != expected IDs (%d)", len(seenIDs), len(expectedIDs))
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
	}`}, mock.Reply{Text: `{
		"entries": [{"from": 3, "to": 3, "time": "Night", "place": "Roof", "took_part": ["Amy"], "others": [], "what_happened": "Silence fell."}],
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
		`class="story-history-char-dot"`,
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

	// Compute the reference cut from the full story before arming the fault.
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
	h, err := a.Reader.StoryHistory(ctx, a.Game, 1)
	if err != nil {
		t.Fatalf("Reader.StoryHistory failed with Story fault armed: %v", err)
	}
	if h.HistoryStartMessageID == nil || *h.HistoryStartMessageID != wantID {
		t.Fatalf("HistoryStartMessageID = %v, want %d", h.HistoryStartMessageID, wantID)
	}
}
