package views_test

import (
	"context"
	"fmt"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func newHistoryFixture(t *testing.T) fixture {
	t.Helper()
	f := newFixture(t)
	f.reader = views.NewReader(f.store, catalogue.NewWorlds(f.store), f.engine)
	return f
}

func TestStoryHistoryFailureModesNeverDropMessages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shipped := storetest.SampleShipped()
	shipped.Characters = append(shipped.Characters, world.Character{
		WorldKey: "tower",
		ID:       "ghost_char",
		CardSheet: world.CardSheet{
			Name:          "Ghost",
			HeadshotImage: "/images/deadbeef",
		},
	})
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	storetest.WantOK(t, "Open", err)
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	storetest.WantOK(t, "Create", err)

	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store), eng)

	var msgAdded, msgDeletedRoom, msgQuantFail ident.MessageID
	addedState := story.SwipeState{
		CurrentRoomID: "added_balcony",
		AddedRooms: map[ident.RoomID]story.AddedRoom{
			"added_balcony": {ID: "added_balcony", Name: "Stone Balcony", Description: "High ledge."},
		},
		CharactersPresent: []ident.CharacterID{"ghost_char"},
	}
	deletedRoomState := story.SwipeState{
		CurrentRoomID:     "roof",
		CharactersPresent: []ident.CharacterID{"ghost_char"},
	}
	storetest.WantOK(t, "seed added room message", store.Update(ctx, id, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Step onto balcony.", State: addedState}},
		)
		if e != nil {
			return e
		}
		msgAdded = ids[0]
		return nil
	}))

	w, err := store.World(ctx, "tower")
	storetest.WantOK(t, "World", err)
	w.Map = world.Map{
		ID:      w.Map.ID,
		Name:    w.Map.Name,
		Regions: []world.Region{{ID: "r_cellar", Name: "Cellar", Rooms: []world.Room{{ID: "cellar", Name: "Cellar"}}}},
	}
	storetest.WantOK(t, "UpdateWorld", store.UpdateWorld(ctx, "tower", storetest.OnWorld(func(stored *world.World) error {
		stored.WorldMeta = w.WorldMeta
		return nil
	})))
	storetest.WantOK(t, "seed deleted room messages", store.Update(ctx, id, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Back to roof.", State: deletedRoomState}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Quantifier failed here.", State: deletedRoomState}},
		)
		if e != nil {
			return e
		}
		msgDeletedRoom, msgQuantFail = ids[0], ids[1]
		return nil
	}))
	storetest.WantOK(t, "DeleteCharacter", storetest.DeleteCharacter(ctx, store, "tower", "ghost_char"))

	h, err := reader.StoryHistory(ctx, id, 1)
	storetest.WantOK(t, "StoryHistory", err)
	if len(h.Entries) != 4 {
		t.Fatalf("entries = %d, want 4", len(h.Entries))
	}
	if h.HistoryStartMessageID != nil {
		t.Fatalf("HistoryStartMessageID = %v, want nil when current Room is deleted", h.HistoryStartMessageID)
	}

	e2 := h.Entries[1]
	if e2.ID != msgAdded || e2.StateHeader == nil || e2.StateHeader.RoomName != "Stone Balcony" || !e2.StateHeader.AddedRoom {
		t.Fatalf("added room entry = %+v", e2.StateHeader)
	}
	if len(e2.StateHeader.CharactersPresent) != 1 ||
		e2.StateHeader.CharactersPresent[0].ID != "ghost_char" ||
		e2.StateHeader.CharactersPresent[0].Name != "ghost_char" ||
		e2.StateHeader.CharactersPresent[0].ColorSlot == 0 {
		t.Fatalf("deleted char tag = %+v", e2.StateHeader.CharactersPresent)
	}

	e3 := h.Entries[2]
	if e3.ID != msgDeletedRoom || e3.StateHeader == nil || e3.StateHeader.RoomName != "roof" || e3.StateHeader.AddedRoom {
		t.Fatalf("deleted room entry = %+v", e3.StateHeader)
	}

	e4 := h.Entries[3]
	if e4.ID != msgQuantFail || e4.StateHeader != nil {
		t.Fatalf("failed quantifier entry = %+v", e4)
	}
}

func TestStoryHistoryMissingPresetOrConnectionReturnsNilDivider(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHistoryFixture(t)

	if err := f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		st := story.SwipeState{CurrentRoomID: "roof"}
		var msgs []story.NewMessage
		for i := range 25 {
			msgs = append(msgs, story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Long passage %d: %s", i, strings.Repeat("stone ", 120)), State: st},
			})
		}
		_, err := tx.SaveText(msgs...)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	cfg, err := f.store.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	cfg.Connections[0].MaxContextTokens = 2000
	cfg.Connections[0].MaxHistoryTokens = 500
	cfg.Connections[0].MaxOutputTokens = 200
	storetest.WantOK(t, "SaveSettings", f.store.SaveSettings(ctx, cfg))

	h1, err := f.reader.StoryHistory(ctx, f.game, 1)
	storetest.WantOK(t, "StoryHistory with cut", err)
	if h1.HistoryStartMessageID == nil {
		t.Fatal("expected non-nil HistoryStartMessageID when story exceeds History space")
	}

	// SaveSettings rejects an empty slot, so SetLegacyGamePresets injects a missing preset.
	cfg.Slots.Narration = ""
	storetest.WantOK(t, "UpdateGameSettings missing preset", f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		g, e := tx.Game()
		if e != nil {
			return e
		}
		g.Settings.Presets.System = "deleted-preset-id"
		return nil
	}))
	g, err := f.store.Game(ctx, f.game)
	storetest.WantOK(t, "Game", err)
	b := g.Settings.Presets
	b.System = "missing-system-preset"
	storetest.WantOK(t, "SetLegacyGamePresets", memstore.SetLegacyGamePresets(f.store, f.game, g.Settings.NarratorMode, b))

	h2, err := f.reader.StoryHistory(ctx, f.game, 1)
	storetest.WantOK(t, "StoryHistory with missing preset", err)
	if h2.HistoryStartMessageID != nil {
		t.Fatalf("HistoryStartMessageID = %v, want nil when preset is missing", h2.HistoryStartMessageID)
	}
	if h2.TotalMessages != 26 || len(h2.Entries) != 26 {
		t.Fatalf("entries = %d / %d, want 26", len(h2.Entries), h2.TotalMessages)
	}
}

func TestStoryHistoryPreRecordGameOmitsDropOffsAndCrossPageStateHeaderWorks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHistoryFixture(t)

	var msg30, msg51 ident.MessageID
	storetest.WantOK(t, "seed 55 messages", f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		stRoof := story.SwipeState{CurrentRoomID: "roof"}
		stHall := story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"bob"}}
		for i := 2; i <= 55; i++ {
			st := stRoof
			if i >= 51 {
				st = stHall
			}
			ids, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Msg %d", i), State: st},
			})
			if e != nil {
				return e
			}
			if i == 30 {
				msg30 = ids[0]
			}
			if i == 51 {
				msg51 = ids[0]
			}
		}
		if _, e := tx.SaveMemoryEntries(msg30, 0, []story.NewMemoryEntry{{
			FirstMessageID: 1, LastMessageID: 20, StoryTime: "Day 1", Place: "Roof", TookPart: []string{"Amy"}, WhatHappened: "Watched the sky.",
		}}); e != nil {
			return e
		}
		_, e := tx.SaveCardChanges(msg30, 0, []story.NewCardChange{{
			SourceMessageID: 10, TargetKind: story.CardPersona, TargetName: "Amy", Field: story.FieldScenario, ReplacedText: "old", NewText: "new",
		}})
		return e
	}))

	p1, err := f.reader.StoryHistory(ctx, f.game, 1)
	storetest.WantOK(t, "page 1", err)
	if p1.TotalPages != 2 || p1.FirstIndex != 1 || p1.LastIndex != 50 || len(p1.Entries) != 50 {
		t.Fatalf("page 1 meta = %+v", p1)
	}
	e30 := p1.Entries[29]
	if e30.ID != msg30 || e30.MemoryWrite == nil || len(e30.MemoryWrite.Entries) != 1 || len(e30.MemoryWrite.CardChanges) != 1 {
		t.Fatalf("msg 30 memory write = %+v", e30.MemoryWrite)
	}
	if e30.MemoryWrite.HistoryCut != nil {
		t.Fatalf("expected nil HistoryCut for pre-record Game, got %+v", e30.MemoryWrite.HistoryCut)
	}

	p2, err := f.reader.StoryHistory(ctx, f.game, 2)
	storetest.WantOK(t, "page 2", err)
	if p2.FirstIndex != 51 || p2.LastIndex != 55 || len(p2.Entries) != 5 {
		t.Fatalf("page 2 meta = %+v", p2)
	}
	e51 := p2.Entries[0]
	if e51.ID != msg51 || e51.StateHeader == nil ||
		e51.StateHeader.RoomID != "hall" || e51.StateHeader.RoomName != "Hall" ||
		len(e51.StateHeader.CharactersPresent) != 1 || e51.StateHeader.CharactersPresent[0].ID != "bob" {
		t.Fatalf("entry 51 cross-page header = %+v", e51.StateHeader)
	}

	storetest.WantOK(t, "append msg 56", f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Msg 56", State: story.SwipeState{CurrentRoomID: "hall"}}})
		return e
	}))
	p1After, err := f.reader.StoryHistory(ctx, f.game, 1)
	storetest.WantOK(t, "page 1 after append", err)
	var idsBefore, idsAfter []ident.MessageID
	for _, e := range p1.Entries {
		idsBefore = append(idsBefore, e.ID)
	}
	for _, e := range p1After.Entries {
		idsAfter = append(idsAfter, e.ID)
	}
	if !slices.Equal(idsBefore, idsAfter) {
		t.Fatalf("page 1 shifted after append: %v != %v", idsBefore, idsAfter)
	}
}

type toctouStore struct {
	ports.Store
	onWindow func()
}

func (s *toctouStore) StoryWindow(ctx context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	if s.onWindow != nil {
		fn := s.onWindow
		s.onWindow = nil
		fn()
	}
	return s.Store.StoryWindow(ctx, id, query)
}

func TestStoryHistoryHandlesConcurrentAppendAndDeleteBetweenOutlineAndWindow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHistoryFixture(t)

	storetest.WantOK(t, "seed 51 messages", f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		st := story.SwipeState{CurrentRoomID: "roof"}
		for i := 2; i <= 51; i++ {
			if _, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Msg %d", i), State: st},
			}); e != nil {
				return e
			}
		}
		return nil
	}))

	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		f.game: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}

	appendStore := &toctouStore{
		Store: f.store,
		onWindow: func() {
			_ = f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
				_, e := tx.SaveText(story.NewMessage{
					Kind:  story.MessageNarration,
					Swipe: story.NewSwipe{Text: "Concurrent 52", State: story.SwipeState{CurrentRoomID: "roof"}},
				})
				return e
			})
		},
	}
	hTrim, err := views.NewReader(appendStore, catalogue.NewWorlds(appendStore), eng).StoryHistory(ctx, f.game, 2)
	storetest.WantOK(t, "StoryHistory trim on append", err)
	if hTrim.TotalMessages != 51 || hTrim.FirstIndex != 51 || hTrim.LastIndex != 51 || len(hTrim.Entries) != 1 {
		t.Fatalf("trimmed page 2 = Total:%d First:%d Last:%d Entries:%d", hTrim.TotalMessages, hTrim.FirstIndex, hTrim.LastIndex, len(hTrim.Entries))
	}

	deleteStore := &toctouStore{
		Store: f.store,
		onWindow: func() {
			_ = f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
				if e := tx.DeleteLast(); e != nil {
					return e
				}
				return tx.DeleteLast()
			})
		},
	}
	hEmpty, err := views.NewReader(deleteStore, catalogue.NewWorlds(deleteStore), eng).StoryHistory(ctx, f.game, 2)
	storetest.WantOK(t, "StoryHistory empty page on delete", err)
	if hEmpty.FirstIndex != 0 || hEmpty.LastIndex != 0 || len(hEmpty.Entries) != 0 {
		t.Fatalf("deleted page 2 = First:%d Last:%d Entries:%d, want 0/0/0", hEmpty.FirstIndex, hEmpty.LastIndex, len(hEmpty.Entries))
	}
}

func TestStoryHistoryPaginationBoundariesAndCutTimeline(t *testing.T) {
	t.Parallel()

	t.Run("exact_page_size_50_and_3_page_navigation", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()
		f := newHistoryFixture(t)

		storetest.WantOK(t, "seed 49 messages (50 total)", f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
			st := story.SwipeState{CurrentRoomID: "roof"}
			for i := 2; i <= 50; i++ {
				if _, e := tx.SaveText(story.NewMessage{
					Kind:  story.MessageNarration,
					Swipe: story.NewSwipe{Text: fmt.Sprintf("Msg %d", i), State: st},
				}); e != nil {
					return e
				}
			}
			return nil
		}))

		h50, err := f.reader.StoryHistory(ctx, f.game, 1)
		storetest.WantOK(t, "StoryHistory 50", err)
		if h50.TotalMessages != 50 || h50.TotalPages != 1 || h50.HasPrevious || h50.HasNext || h50.PreviousPage != 1 || h50.NextPage != 1 {
			t.Fatalf("50-message pagination = %+v", h50)
		}

		storetest.WantOK(t, "seed 51 more messages (101 total)", f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
			st := story.SwipeState{CurrentRoomID: "roof"}
			for i := 51; i <= 101; i++ {
				if _, e := tx.SaveText(story.NewMessage{
					Kind:  story.MessageNarration,
					Swipe: story.NewSwipe{Text: fmt.Sprintf("Msg %d", i), State: st},
				}); e != nil {
					return e
				}
			}
			return nil
		}))

		p1, err := f.reader.StoryHistory(ctx, f.game, 1)
		storetest.WantOK(t, "page 1", err)
		if p1.TotalPages != 3 || p1.HasPrevious || !p1.HasNext || p1.PreviousPage != 1 || p1.NextPage != 2 {
			t.Fatalf("p1 = %+v", p1)
		}
		p2, err := f.reader.StoryHistory(ctx, f.game, 2)
		storetest.WantOK(t, "page 2", err)
		if !p2.HasPrevious || !p2.HasNext || p2.PreviousPage != 1 || p2.NextPage != 3 {
			t.Fatalf("p2 = %+v", p2)
		}
		p3, err := f.reader.StoryHistory(ctx, f.game, 3)
		storetest.WantOK(t, "page 3", err)
		if !p3.HasPrevious || p3.HasNext || p3.PreviousPage != 2 || p3.NextPage != 3 {
			t.Fatalf("p3 = %+v", p3)
		}
	})

	t.Run("room_region_fallbacks_and_event_headers", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()
		shipped := storetest.SampleShipped()
		shipped.Worlds[0].Map.Regions = append(shipped.Worlds[0].Map.Regions, world.Region{
			ID:    "nameless_reg",
			Name:  "",
			Rooms: []world.Room{{ID: "attic", Name: "Attic"}},
		})
		store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
		storetest.WantOK(t, "Open", err)
		id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
		storetest.WantOK(t, "Create", err)

		eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
			id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
		}}
		reader := views.NewReader(store, catalogue.NewWorlds(store), eng)

		regID := shipped.Worlds[0].Map.Regions[0].ID
		regName := shipped.Worlds[0].Map.Regions[0].Name
		storetest.WantOK(t, "seed messages", store.Update(ctx, id, func(tx ports.GameTx) error {
			_, e := tx.SaveText(
				story.NewMessage{
					Kind: story.MessageEventNarration,
					Swipe: story.NewSwipe{
						Text:        "Event with key only.",
						State:       story.SwipeState{CurrentRoomID: "roof"},
						EventRecord: &story.EventRecord{TriggerKey: "tr_only"},
					},
				},
				story.NewMessage{
					Kind: story.MessageEventNarration,
					Swipe: story.NewSwipe{
						Text:        "Event without name or key.",
						State:       story.SwipeState{CurrentRoomID: "attic"},
						EventRecord: &story.EventRecord{},
					},
				},
				story.NewMessage{
					Kind: story.MessageNarration,
					Swipe: story.NewSwipe{
						Text: "Added room with known region.",
						State: story.SwipeState{
							CurrentRoomID: "added_known",
							AddedRooms: map[ident.RoomID]story.AddedRoom{
								"added_known": {ID: "added_known", Name: "Balcony", RegionID: regID},
							},
						},
					},
				},
				story.NewMessage{
					Kind: story.MessageNarration,
					Swipe: story.NewSwipe{
						Text: "Added room with unknown region.",
						State: story.SwipeState{
							CurrentRoomID: "added_unknown",
							AddedRooms: map[ident.RoomID]story.AddedRoom{
								"added_unknown": {ID: "added_unknown", Name: "Crypt", RegionID: "orphan_reg"},
							},
						},
					},
				},
			)
			return e
		}))

		h, err := reader.StoryHistory(ctx, id, 1)
		storetest.WantOK(t, "StoryHistory", err)
		if len(h.Entries) != 5 {
			t.Fatalf("entries = %d, want 5", len(h.Entries))
		}
		if h.Entries[0].EventHeader != "" || h.Entries[1].EventHeader != "tr_only" || h.Entries[2].EventHeader != "Event" {
			t.Fatalf("event headers = %q, %q, %q", h.Entries[0].EventHeader, h.Entries[1].EventHeader, h.Entries[2].EventHeader)
		}
		if h.Entries[0].StateHeader.RegionName != regName ||
			h.Entries[2].StateHeader.RegionName != "nameless_reg" ||
			h.Entries[3].StateHeader.RegionName != regName ||
			h.Entries[4].StateHeader.RegionName != "orphan_reg" {
			t.Fatalf("region names = %q, %q, %q, %q",
				h.Entries[0].StateHeader.RegionName, h.Entries[2].StateHeader.RegionName,
				h.Entries[3].StateHeader.RegionName, h.Entries[4].StateHeader.RegionName)
		}
	})

	t.Run("merge_multiple_cuts_and_timeline_markers", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()
		shipped := storetest.SampleShipped()
		shipped.Worlds[0].Lorebook.Entries = append(shipped.Worlds[0].Lorebook.Entries, world.LoreEntry{
			Key:  "known_lore",
			Name: "Known Lore",
		})
		store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
		storetest.WantOK(t, "Open", err)
		id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
		storetest.WantOK(t, "Create", err)

		eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
			id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
		}}
		reader := views.NewReader(store, catalogue.NewWorlds(store), eng)

		msgs0, err := store.Story(ctx, id)
		storetest.WantOK(t, "Story", err)
		m1 := msgs0[0].ID

		storetest.WantOK(t, "seed cuts, memory, and card change", store.Update(ctx, id, func(tx ports.GameTx) error {
			st := story.SwipeState{CurrentRoomID: "roof"}
			ids, e := tx.SaveText(
				story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "M2", State: st}},
				story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "M3", State: st}},
				story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "M4", State: st}},
				story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "M5", State: st}},
				story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "M6", State: st}},
			)
			if e != nil {
				return e
			}
			m2, m3, m4, m5, m6 := ids[0], ids[1], ids[2], ids[3], ids[4]

			if _, e := tx.SaveHistoryCuts(m4, 0, []story.NewHistoryCutRecord{
				{
					FirstLeftMessageID:  m2,
					LastLeftMessageID:   m3,
					DroppedLoreIDs:      []ident.LoreKey{"known_lore", "missing_lore"},
					DroppedCharacterIDs: []ident.CharacterID{"ann", "missing_char"},
				},
				{FirstLeftMessageID: m1, LastLeftMessageID: m4},
			}); e != nil {
				return e
			}
			if _, e := tx.SaveHistoryCuts(m5, 0, []story.NewHistoryCutRecord{
				{FirstLeftMessageID: m2, LastLeftMessageID: m4},
				{FirstLeftMessageID: m3, LastLeftMessageID: m3},
			}); e != nil {
				return e
			}
			if _, e := tx.SaveMemoryEntries(m5, 0, []story.NewMemoryEntry{{
				FirstMessageID: m1, LastMessageID: m2, StoryTime: "Dusk", Place: "Roof", WhatHappened: "Started.",
			}}); e != nil {
				return e
			}
			if _, e := tx.SaveCardChanges(m5, 0, []story.NewCardChange{{
				SourceMessageID: m4, TargetKind: story.CardPersona, TargetName: "Amy", Field: story.FieldScenario, ReplacedText: "a", NewText: "b",
			}}); e != nil {
				return e
			}
			_, e = tx.SaveMemoryEntries(m6, 0, []story.NewMemoryEntry{{
				FirstMessageID: m3, LastMessageID: m4, StoryTime: "Night", Place: "Roof", WhatHappened: "Ended.",
			}})
			return e
		}))

		h, err := reader.StoryHistory(ctx, id, 1)
		storetest.WantOK(t, "StoryHistory", err)

		cut4 := h.Entries[3].MemoryWrite.HistoryCut
		if cut4 == nil || cut4.FirstLeftIndex != 1 || cut4.LastLeftIndex != 4 || cut4.LeftCount != 4 {
			t.Fatalf("cut4 = %+v, want [1..4] count 4", cut4)
		}
		if len(cut4.DroppedLore) != 2 || cut4.DroppedLore[0].Name != "Known Lore" || cut4.DroppedLore[1].Name != "missing_lore" {
			t.Fatalf("cut4 DroppedLore = %+v", cut4.DroppedLore)
		}
		if len(cut4.DroppedCharacters) != 2 || cut4.DroppedCharacters[0].Name != "Ann" || cut4.DroppedCharacters[1].Name != "missing_char" {
			t.Fatalf("cut4 DroppedCharacters = %+v", cut4.DroppedCharacters)
		}
		cut5 := h.Entries[4].MemoryWrite.HistoryCut
		if cut5 == nil || cut5.FirstLeftIndex != 2 || cut5.LastLeftIndex != 4 || cut5.LeftCount != 3 {
			t.Fatalf("cut5 (wider first) = %+v, want [2..4] count 3", cut5)
		}

		if len(h.Timeline.MemoryMarkers) != 3 {
			t.Fatalf("MemoryMarkers = %+v, want 3", h.Timeline.MemoryMarkers)
		}
		mk4 := h.Timeline.MemoryMarkers[0]
		if mk4.EntryCount != 0 || mk4.FirstIndex != 1 || mk4.LastIndex != 4 || mk4.HasCardChanges || !mk4.HasHistoryCut {
			t.Fatalf("mk4 = %+v", mk4)
		}
		mk5 := h.Timeline.MemoryMarkers[1]
		if mk5.EntryCount != 1 || mk5.FirstIndex != 1 || mk5.LastIndex != 2 || !mk5.HasCardChanges || !mk5.HasHistoryCut {
			t.Fatalf("mk5 = %+v", mk5)
		}
		mk6 := h.Timeline.MemoryMarkers[2]
		if mk6.EntryCount != 1 || mk6.FirstIndex != 3 || mk6.LastIndex != 4 || mk6.HasCardChanges || mk6.HasHistoryCut {
			t.Fatalf("mk6 = %+v", mk6)
		}
	})
}
