package storesuite

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// gamesGroup returns scenarios covering S20 through S25 (except raw-SQL dangling pointer check,
// which lives in storesuite).
func gamesGroup() group {
	return group{
		Name: "games",
		Scenarios: []scenario{
			{Name: "active_game_unset_and_missing", Covers: "S21", Run: testActiveGame},
			{Name: "create_game_scenarios_and_validation", Covers: "S20,S23", Run: testCreateGame},
			{Name: "new_game_starts_with_named_entries_loaded", Covers: "S23,S24", Run: testNewGameLoadsNamedEntries},
			{Name: "list_saved_games_paging_and_order", Covers: "S22", Run: testListSavedGames},
			{Name: "reset_game_atomicity_and_moves_llm", Covers: "S24", Run: testResetGame},
			{Name: "delete_game_rules_and_cascade", Covers: "S25", Run: testDeleteGame},
		},
	}
}

func testActiveGame(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		id, ok, err := env.Store.ActiveGame(ctx)
		memstore.WantOK(t, "ActiveGame unset", err)
		if ok || id != 0 {
			t.Fatalf("ActiveGame = (%d, %v), want (0, false)", id, ok)
		}
		memstore.WantErr(t, "SetActiveGame missing", env.Store.SetActiveGame(ctx, 42), errtext.ErrNotFound)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "One", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)
		id, ok, err = env.Store.ActiveGame(ctx)
		memstore.WantOK(t, "ActiveGame set", err)
		if !ok || id != gid {
			t.Fatalf("ActiveGame = (%d, %v), want (%d, true)", id, ok, gid)
		}
	})
}

func testCreateGame(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		gs := memstore.SampleGameSettings()
		memstore.WantErr(t, "blank Name", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "  ", DisplayName: "Ok", Settings: gs,
		})), errtext.ErrInvalidInput)
		memstore.WantErr(t, "blank DisplayName", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "ok", DisplayName: "\t", Settings: gs,
		})), errtext.ErrInvalidInput)
		memstore.WantReadErr(t, "missing World", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "missing", PersonaKey: "hero-alpha", Name: "ok", DisplayName: "Ok", Settings: gs,
		})), failure.RecordWorld, errtext.ErrNotFound)
		memstore.WantReadErr(t, "missing Persona", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "missing", Name: "ok", DisplayName: "Ok", Settings: gs,
		})), failure.RecordPersona, errtext.ErrNotFound)

		// World Persona hero-alpha cannot play in beta.
		memstore.WantErr(t, "persona mismatch", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "hero-alpha", Name: "bad-p", DisplayName: "Bad", Settings: gs,
		})), ports.ErrPersonaMismatch)

		// Persona name with surrounding whitespace tests {{user}} trimming.
		memstore.WantOK(t, "SavePersona spaced", env.Store.SavePersona(ctx, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "  Rowan  "},
		}))
		// Check non-UTC clock normalization with nanoseconds.
		est := time.FixedZone("EST", -5*3600)
		wantNow := time.Date(2026, 4, 1, 10, 20, 30, 987654321, est)
		env.Clock.Set(wantNow)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-alpha", DisplayName: "  My Alpha  ", Settings: gs,
		})
		memstore.WantOK(t, "CreateGame alpha", err)
		memstore.WantErr(t, "duplicate Name", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-alpha", DisplayName: "Other", Settings: gs,
		})), errtext.ErrDuplicateName)

		g, err := env.Store.Game(ctx, gid)
		memstore.WantOK(t, "Game", err)
		if g.DisplayName != "My Alpha" || !g.CreatedAt.Equal(wantNow) || g.CreatedAt.Location() != time.UTC ||
			!g.UpdatedAt.Equal(wantNow) || g.UpdatedAt.Location() != time.UTC || g.Failure != nil {
			t.Fatalf("Game = %+v, want DisplayName='My Alpha', UTC %v", g, wantNow.UTC())
		}

		msgs, err := env.Store.Story(ctx, gid)
		memstore.WantOK(t, "Story", err)
		if len(msgs) != 1 || msgs[0].Kind != story.MessageOpeningNarration || msgs[0].ActiveSwipeIndex != 1 || len(msgs[0].Swipes) != 2 {
			t.Fatalf("opening story = %+v", msgs)
		}
		if !msgs[0].Timestamp.Equal(wantNow) || msgs[0].Timestamp.Location() != time.UTC {
			t.Fatalf("opening Timestamp = %v (%s), want UTC %v", msgs[0].Timestamp, msgs[0].Timestamp.Location(), wantNow.UTC())
		}
		// Swipe 0: gate (empty StartingRoomID -> "start", filtered/deduped order [bram, aria], unknown Trigger skipped,
		// the Objective that needs nothing current and the one that needs it waiting).
		s0 := msgs[0].Swipes[0]
		if s0.Index != 0 || s0.Text != "Rowan pauses at the iron gate." || s0.State.CurrentRoomID != "start" ||
			len(s0.State.CharactersPresent) != 2 || s0.State.CharactersPresent[0] != "bram" || s0.State.CharactersPresent[1] != "aria" ||
			s0.State.Encounters["bram"] != (story.Encounter{TimesMet: 1, CurrentlyMeeting: true}) ||
			len(s0.State.FiredTriggers) != 0 ||
			!reflect.DeepEqual(s0.State.Objectives, story.ObjectiveProgress{"obj-1": startedObjective(), "obj-2": {Status: story.ObjectiveWaiting}}) {
			t.Fatalf("gate swipe = %+v", s0)
		}
		// Swipe 1: courtyard (DefaultScenarioID, {{user}} replaced twice, Objective obj-2 current and what it needs done).
		s1 := msgs[0].Swipes[1]
		if s1.Index != 1 || s1.Text != "Rowan steps onto wet cobbles as bells ring for Rowan." || s1.State.CurrentRoomID != "yard" ||
			len(s1.State.CharactersPresent) != 1 || s1.State.CharactersPresent[0] != "aria" ||
			len(s1.State.FiredTriggers) != 1 || s1.State.FiredTriggers[0] != "trig-bell" ||
			!reflect.DeepEqual(s1.State.Objectives, story.ObjectiveProgress{"obj-1": {Status: story.ObjectiveDone}, "obj-2": startedObjective()}) ||
			s1.EventRecord != nil {
			t.Fatalf("courtyard swipe = %+v", s1)
		}

		// World with no Scenarios falls back to one empty Swipe at room "start".
		betaID, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-beta", DisplayName: "Beta", Settings: gs,
		})
		memstore.WantOK(t, "CreateGame beta", err)
		bStory, err := env.Store.Story(ctx, betaID)
		memstore.WantOK(t, "Story beta", err)
		if len(bStory) != 1 || len(bStory[0].Swipes) != 1 || bStory[0].Swipes[0].Text != "" ||
			bStory[0].Swipes[0].State.CurrentRoomID != "start" || len(bStory[0].Swipes[0].State.Objectives) != 0 {
			t.Fatalf("beta opening = %+v", bStory)
		}
	})
}

// startedObjective is the state of an Objective that is current from the start of the Game.
func startedObjective() story.ObjectiveState {
	return story.ObjectiveState{Status: story.ObjectiveCurrent, StartedAt: new(ident.MessageID)}
}

// A new Game and a reset Game start with the keyed entries loaded at Message 0 that the start
// names: a Character who is present, the opening text, and the directions of the starting Objectives.
func testNewGameLoadsNamedEntries(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	type loaded struct {
		characters []ident.CharacterID
		lore       []ident.LoreKey
		current    []ident.ObjectiveKey
	}
	starts := []struct {
		scenario world.Scenario
		want     loaded
	}{
		{world.Scenario{ID: "nothing", Text: "Rain falls.", Objectives: []ident.ObjectiveKey{"quiet"}}, loaded{current: []ident.ObjectiveKey{"quiet"}}},
		{
			world.Scenario{ID: "present", Text: "Rain falls.", Objectives: []ident.ObjectiveKey{"quiet"}, Characters: []ident.CharacterID{"bram", "aria", "ghost"}},
			loaded{characters: []ident.CharacterID{"bram"}, current: []ident.ObjectiveKey{"quiet"}},
		},
		{
			world.Scenario{ID: "text", Text: "{{user}} sees Bram by the BELL.", Objectives: []ident.ObjectiveKey{"quiet"}},
			loaded{characters: []ident.CharacterID{"bram"}, lore: []ident.LoreKey{"bell-lore", "hero-lore"}, current: []ident.ObjectiveKey{"quiet"}},
		},
		{
			world.Scenario{ID: "direction", Text: "Rain falls.", Objectives: []ident.ObjectiveKey{"vault"}},
			loaded{characters: []ident.CharacterID{"bram"}, lore: []ident.LoreKey{"vault-lore"}, current: []ident.ObjectiveKey{"vault"}},
		},
		{
			world.Scenario{ID: "unknown_objective", Text: "Rain falls.", Objectives: []ident.ObjectiveKey{"gone"}},
			loaded{
				characters: []ident.CharacterID{"bram"}, lore: []ident.LoreKey{"bell-lore", "vault-lore"},
				current: []ident.ObjectiveKey{"first", "quiet", "vault"},
			},
		},
		{
			world.Scenario{ID: "two", Text: "Rain falls.", Objectives: []ident.ObjectiveKey{"vault", "first"}},
			loaded{
				characters: []ident.CharacterID{"bram"}, lore: []ident.LoreKey{"bell-lore", "vault-lore"},
				current: []ident.ObjectiveKey{"first", "vault"},
			},
		},
	}
	lorebook := world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{
			{CharacterID: "aria", Mode: world.LoadAlwaysOn},
			{CharacterID: "bram", Mode: world.LoadKeyed, Keys: []string{"Bram"}},
		},
		Entries: []world.LoreEntry{
			{Key: "always-lore", Name: "Rain", Text: "It rains.", Mode: world.LoadAlwaysOn, Keys: []string{"rain"}},
			{Key: "bell-lore", Name: "The Keep Bell", Text: "Rung at sundown.", Mode: world.LoadKeyed, Keys: []string{"bell"}},
			{Key: "hero-lore", Name: "The Hero", Text: "Born at sea.", Mode: world.LoadKeyed, Keys: []string{"Rowan"}},
			{Key: "vault-lore", Name: "The Vault", Text: "Sealed.", Mode: world.LoadKeyed, Keys: []string{"vault"}},
		},
	}
	objectives := []world.Objective{
		{Key: "first", Direction: "Ring the bell.", DoneWhen: "It rang."},
		{Key: "quiet", Direction: "Wait.", DoneWhen: "Time passed."},
		{Key: "vault", Direction: "Ask Bram for the vault.", DoneWhen: "He answered."},
	}
	check := func(t *testing.T, name string, got story.SwipeState, want loaded) {
		t.Helper()
		wantEntries := story.LoadedEntries{}
		for _, id := range want.characters {
			wantEntries.RecordIfAbsent(world.CharacterEntryKey(id), 0)
		}
		for _, key := range want.lore {
			wantEntries.RecordIfAbsent(world.LoreEntryKey(key), 0)
		}
		if !maps.Equal(got.LoadedEntries.Characters, wantEntries.Characters) || !maps.Equal(got.LoadedEntries.Lore, wantEntries.Lore) {
			t.Errorf("%s: loaded entries = %+v, want %+v", name, got.LoadedEntries, wantEntries)
		}
		var current []ident.ObjectiveKey
		for _, o := range got.Objectives.Current(objectives) {
			current = append(current, o.Key)
		}
		if !slices.Equal(current, want.current) {
			t.Errorf("%s: current Objectives = %v, want %v", name, current, want.current)
		}
	}
	shipped := memstore.DefaultShipped()
	for i := range shipped.Worlds {
		shipped.Worlds[i].Lorebook, shipped.Worlds[i].Objectives = lorebook, objectives
	}
	forEachBackendWith(t, design, shipped, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		memstore.WantOK(t, "SavePersona", env.Store.SavePersona(ctx, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan"},
		}))
		alpha, err := env.Store.World(ctx, "alpha")
		memstore.WantOK(t, "World", err)
		alpha.Scenarios, alpha.DefaultScenarioID = nil, ""
		for _, start := range starts {
			alpha.Scenarios = append(alpha.Scenarios, start.scenario)
		}
		memstore.WantOK(t, "SaveWorld", env.Store.SaveWorld(ctx, alpha.WorldMeta))

		created, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "new", DisplayName: "New", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)
		msgs, err := env.Store.Story(ctx, created)
		memstore.WantOK(t, "Story of the new Game", err)
		reset, err := env.Store.ResetGame(ctx, created, "again")
		memstore.WantOK(t, "ResetGame", err)
		again, err := env.Store.Story(ctx, reset)
		memstore.WantOK(t, "Story of the reset Game", err)
		for i, start := range starts {
			check(t, "new Game, "+string(start.scenario.ID), msgs[0].Swipes[i].State, start.want)
			check(t, "reset Game, "+string(start.scenario.ID), again[0].Swipes[i].State, start.want)
		}

		// A World without a Scenario starts with each Objective that needs nothing.
		beta, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "beta", DisplayName: "Beta", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame beta", err)
		msgs, err = env.Store.Story(ctx, beta)
		memstore.WantOK(t, "Story beta", err)
		// The World "beta" has no Character "bram".
		check(t, "no Scenario", msgs[0].Swipes[0].State, loaded{
			lore:    []ident.LoreKey{"bell-lore", "vault-lore"},
			current: []ident.ObjectiveKey{"first", "quiet", "vault"},
		})
	})
}

func testListSavedGames(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		// Empty result returns Page 1 with non-nil Items.
		empty, err := env.Store.ListSavedGames(ctx, nil, 5, 0)
		memstore.WantOK(t, "ListSavedGames empty", err)
		if empty.Total != 0 || empty.Page != 1 || empty.PageSize != story.SavedGamesPageSize || empty.Items == nil || len(empty.Items) != 0 {
			t.Fatalf("empty page = %#v", empty)
		}

		gs := memstore.SampleGameSettings()
		t1 := env.Clock.Now()
		g1, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g1", DisplayName: "G1", Settings: gs})
		memstore.WantOK(t, "g1", err)
		// Same UpdatedAt for g2 and g3 checks ID descending tie-break.
		env.Clock.Set(t1.Add(time.Minute))
		g2, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g2", DisplayName: "G2", Settings: gs})
		memstore.WantOK(t, "g2", err)
		g3, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g3", DisplayName: "G3", Settings: gs})
		memstore.WantOK(t, "g3", err)
		env.Clock.Set(t1.Add(2 * time.Minute))
		g4, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g4", DisplayName: "G4", Settings: gs})
		memstore.WantOK(t, "g4", err)

		// Excluding g4 leaves order [g3, g2, g1].
		page1, err := env.Store.ListSavedGames(ctx, &g4, 0, 2)
		memstore.WantOK(t, "page1", err)
		if page1.Total != 3 || page1.Page != 1 || page1.PageSize != 2 || len(page1.Items) != 2 ||
			page1.Items[0].ID != g3 || page1.Items[1].ID != g2 {
			t.Fatalf("page1 = %+v (want [%d,%d])", page1, g3, g2)
		}
		// Past-end page clamps to last page.
		pageLast, err := env.Store.ListSavedGames(ctx, &g4, 99, 2)
		memstore.WantOK(t, "pageLast", err)
		if pageLast.Page != 2 || len(pageLast.Items) != 1 || pageLast.Items[0].ID != g1 {
			t.Fatalf("pageLast = %+v (want [%d])", pageLast, g1)
		}
		// nil exclude lists all 4 games starting with g4.
		allPage, err := env.Store.ListSavedGames(ctx, nil, 1, 10)
		memstore.WantOK(t, "allPage", err)
		if allPage.Total != 4 || len(allPage.Items) != 4 || allPage.Items[0].ID != g4 {
			t.Fatalf("allPage = %+v (want first %d)", allPage, g4)
		}
		// Story mutation bumps g1 UpdatedAt so g1 moves to front of page 1.
		env.Clock.Set(t1.Add(5 * time.Minute))
		memstore.WantOK(t, "bump g1", env.Store.Update(ctx, g1, func(tx ports.GameTx) error {
			_, e := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "hi"}})
			return e
		}))
		after, err := env.Store.ListSavedGames(ctx, &g4, 1, 2)
		memstore.WantOK(t, "after bump", err)
		if after.Items[0].ID != g1 {
			t.Fatalf("after bump first ID = %d, want %d", after.Items[0].ID, g1)
		}
	})
}

func testResetGame(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		gs := memstore.SampleGameSettings()
		// CreateGame now enforces preset existence; legacy deleted-preset Reset is tested in sqlite_test.go.
		oldID, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "old-name", DisplayName: "Keep Me", Settings: gs,
		})
		memstore.WantOK(t, "CreateGame old", err)
		otherID, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "taken-name", DisplayName: "Other", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame other", err)
		_ = otherID

		// Populate story, rewrite chat, memory, card change and LLM message on oldID.
		memstore.WantOK(t, "populate old", env.Store.Update(ctx, oldID, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "turn 1"}})
			if e != nil {
				return e
			}
			reqID, e := tx.AddChatRequest(ids[0], "fix")
			if e != nil {
				return e
			}
			if _, e = tx.StoreDraft(ids[0], reqID, "draft"); e != nil {
				return e
			}
			if _, e = tx.SaveMemoryEntries(ids[0], 0, []story.NewMemoryEntry{{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "m"}}); e != nil {
				return e
			}
			if _, e = tx.SaveManualCardChange(story.NewCardChange{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "x"}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"go"}})
		}))
		llmID, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: memstore.GameIDPtr(oldID), Role: failure.Narrator, Kind: story.CallNarration, ParsedText: "hello",
		})
		memstore.WantOK(t, "RecordCall", err)

		// Validation errors.
		memstore.WantErr(t, "whitespace newName", mustGameErr(env.Store.ResetGame(ctx, oldID, "  ")), errtext.ErrInvalidInput)
		memstore.WantReadErr(t, "missing game", mustGameErr(env.Store.ResetGame(ctx, 999, "fresh")), failure.RecordGame, errtext.ErrNotFound)
		memstore.WantErr(t, "same name", mustGameErr(env.Store.ResetGame(ctx, oldID, "old-name")), errtext.ErrDuplicateName)
		memstore.WantErr(t, "other game name", mustGameErr(env.Store.ResetGame(ctx, oldID, "taken-name")), errtext.ErrDuplicateName)

		env.Clock.Advance(time.Minute)
		newID, err := env.Store.ResetGame(ctx, oldID, "new-name")
		memstore.WantOK(t, "ResetGame", err)
		if newID == oldID {
			t.Fatalf("ResetGame returned same ID %d", newID)
		}
		_, err = env.Store.Game(ctx, oldID)
		memstore.WantReadErr(t, "old game deleted", err, failure.RecordGame, errtext.ErrNotFound)

		ng, err := env.Store.Game(ctx, newID)
		memstore.WantOK(t, "new game", err)
		if ng.Name != "new-name" || ng.DisplayName != "Keep Me" || ng.Settings.Presets.System != "sys-default" {
			t.Fatalf("new game = %+v", ng)
		}
		active, ok, err := env.Store.ActiveGame(ctx)
		memstore.WantOK(t, "ActiveGame after non-active reset", err)
		if !ok || active != otherID {
			t.Fatalf("active after non-active reset = (%d,%v), want (%d,true)", active, ok, otherID)
		}
		// Resetting the active Game updates ActiveGame to the reset copy.
		resetActiveID, err := env.Store.ResetGame(ctx, otherID, "active-reset")
		memstore.WantOK(t, "ResetGame active", err)
		active, ok, err = env.Store.ActiveGame(ctx)
		memstore.WantOK(t, "ActiveGame after active reset", err)
		if !ok || active != resetActiveID {
			t.Fatalf("active after active reset = (%d,%v), want (%d,true)", active, ok, resetActiveID)
		}
		story, err := env.Store.Story(ctx, newID)
		memstore.WantOK(t, "Story new", err)
		if len(story) != 1 {
			t.Fatalf("expected fresh opening only, got %d messages", len(story))
		}
		dock, err := env.Store.Dock(ctx, newID)
		memstore.WantOK(t, "Dock new", err)
		if len(dock.Offered) != 0 || dock.Failure != nil {
			t.Fatalf("dock not empty: %+v", dock)
		}
		chats, err := env.Store.RewriteChats(ctx, newID)
		memstore.WantOK(t, "RewriteChats new", err)
		if len(chats) != 0 {
			t.Fatalf("expected empty rewrite chats: %+v", chats)
		}
		mems, err := env.Store.MemoryEntries(ctx, newID)
		memstore.WantOK(t, "MemoryEntries new", err)
		if len(mems) != 0 {
			t.Fatalf("expected empty memory: %+v", mems)
		}
		ccs, err := env.Store.CardChanges(ctx, newID)
		memstore.WantOK(t, "CardChanges new", err)
		if len(ccs) != 0 {
			t.Fatalf("expected empty card changes: %+v", ccs)
		}
		msgs, err := env.Store.ListLLMMessages(ctx, memstore.GameIDPtr(newID), 10)
		memstore.WantOK(t, "ListLLMMessages new", err)
		if len(msgs) != 1 || msgs[0].ID != llmID || msgs[0].GameID == nil || *msgs[0].GameID != newID {
			t.Fatalf("LLM message not moved to new game: %+v", msgs)
		}
	})
}

func testDeleteGame(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		env.Commits.Reset()
		memstore.WantOK(t, "DeleteGame missing", env.Store.DeleteGame(ctx, 777))
		memstore.AssertCommits(t, "DeleteGame missing", env.Commits, 0)

		gs := memstore.SampleGameSettings()
		g1, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g1", DisplayName: "G1", Settings: gs})
		memstore.WantOK(t, "g1", err)

		g2, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g2", DisplayName: "G2", Settings: gs})
		memstore.WantOK(t, "g2", err)
		_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(g1), Role: failure.Narrator, Kind: story.CallNarration})
		memstore.WantOK(t, "RecordCall", err)
		env.Commits.Reset()
		memstore.WantOK(t, "DeleteGame g1", env.Store.DeleteGame(ctx, g1))
		memstore.AssertCommits(t, "DeleteGame g1", env.Commits, 1)

		// Deleting the Game that held active_game clears active_game and leaves g2 intact.
		memstore.WantOK(t, "DeleteGame active g2", env.Store.DeleteGame(ctx, g2))
		if _, ok, err := env.Store.ActiveGame(ctx); err != nil || ok {
			t.Fatalf("ActiveGame after deleting active = (%v, %v)", ok, err)
		}
		g3, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g3", DisplayName: "G3", Settings: gs})
		memstore.WantOK(t, "g3", err)
		g2 = g3
		// Restore single g1 delete verification expectation on g2=g3:
		g1Check, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g1b", DisplayName: "G1b", Settings: gs})
		memstore.WantOK(t, "g1b", err)
		_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(g1Check), Role: failure.Narrator, Kind: story.CallNarration})
		memstore.WantOK(t, "RecordCall g1b", err)
		memstore.WantOK(t, "DeleteGame g1b", env.Store.DeleteGame(ctx, g1Check))
		g1 = g1Check

		_, err = env.Store.Game(ctx, g1)
		memstore.WantReadErr(t, "g1 gone", err, failure.RecordGame, errtext.ErrNotFound)
		msgs, err := env.Store.ListAllLLMMessages(ctx)
		memstore.WantOK(t, "ListAllLLMMessages", err)
		if len(msgs) != 0 {
			t.Fatalf("LLM messages for deleted game remain: %+v", msgs)
		}
		ids, err := env.Store.ListAllGameIDs(ctx)
		memstore.WantOK(t, "ListAllGameIDs", err)
		if len(ids) != 1 || ids[0] != g2 {
			t.Fatalf("ListAllGameIDs = %v, want [%d]", ids, g2)
		}
	})
}

func mustGameErr(_ ident.GameID, err error) error { return err }
