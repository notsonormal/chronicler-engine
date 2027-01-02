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
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func gamesGroup() group {
	return group{
		Name: "games",
		Scenarios: []scenario{
			{Name: "initial_game_unset_and_missing", Run: testInitialGame},
			{Name: "create_game_scenarios_and_validation", Run: testCreateGame},
			{Name: "game_settings_round_trip_create_update_reset", Run: testGameSettingsRoundTrip},
			{Name: "new_game_starts_with_named_entries_loaded", Run: testNewGameLoadsNamedEntries},
			{Name: "list_saved_games_paging_and_order", Run: testListSavedGames},
			{Name: "reset_game_atomicity_and_moves_llm", Run: testResetGame},
			{Name: "delete_game_rules_and_cascade", Run: testDeleteGame},
		},
	}
}

func testInitialGame(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		id, ok, err := env.Store.InitialGame(ctx)
		storetest.WantOK(t, "InitialGame unset", err)
		if ok || id != 0 {
			t.Fatalf("InitialGame = (%d, %v), want (0, false)", id, ok)
		}
		storetest.WantErr(t, "SetInitialGame missing", env.Store.SetInitialGame(ctx, 42), errtext.ErrNotFound)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "One", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		id, ok, err = env.Store.InitialGame(ctx)
		storetest.WantOK(t, "InitialGame set", err)
		if !ok || id != gid {
			t.Fatalf("InitialGame = (%d, %v), want (%d, true)", id, ok, gid)
		}
	})
}

func testCreateGame(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		gs := storetest.SampleGameSettings()
		gs.AllowRoomChange = true
		gs.Nudges = story.NudgesOff
		gs.Events = story.EventsManual
		storetest.WantErr(t, "blank Name", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "  ", DisplayName: "Ok", Settings: gs,
		})), errtext.ErrInvalidInput)
		storetest.WantErr(t, "blank DisplayName", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "ok", DisplayName: "\t", Settings: gs,
		})), errtext.ErrInvalidInput)
		storetest.WantReadErr(t, "missing World", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "missing", PersonaKey: "hero-alpha", Name: "ok", DisplayName: "Ok", Settings: gs,
		})), failure.RecordWorld, errtext.ErrNotFound)
		storetest.WantReadErr(t, "missing Persona", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "missing", Name: "ok", DisplayName: "Ok", Settings: gs,
		})), failure.RecordPersona, errtext.ErrNotFound)

		storetest.WantErr(t, "persona mismatch", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "hero-alpha", Name: "bad-p", DisplayName: "Bad", Settings: gs,
		})), ports.ErrPersonaMismatch)

		storetest.WantOK(t, "SavePersona spaced", storetest.SavePersona(ctx, env.Store, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "  Rowan  "},
		}))
		est := time.FixedZone("EST", -5*3600)
		wantNow := time.Date(2026, 4, 1, 10, 20, 30, 987654321, est)
		env.Clock.Set(wantNow)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-alpha", DisplayName: "  My Alpha  ", Settings: gs,
		})
		storetest.WantOK(t, "CreateGame alpha", err)
		storetest.WantErr(t, "duplicate Name", mustGameErr(env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-alpha", DisplayName: "Other", Settings: gs,
		})), errtext.ErrDuplicateName)

		g, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game", err)
		if g.DisplayName != "My Alpha" || !g.Settings.AllowRoomChange || g.Settings.Nudges != story.NudgesOff || g.Settings.Events != story.EventsManual || !g.CreatedAt.Equal(wantNow) || g.CreatedAt.Location() != time.UTC ||
			!g.UpdatedAt.Equal(wantNow) || g.UpdatedAt.Location() != time.UTC || g.Failure != nil {
			t.Fatalf("Game = %+v, want DisplayName='My Alpha', AllowRoomChange=true, Nudges=off, Events=manual, UTC %v", g, wantNow.UTC())
		}

		msgs, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		if len(msgs) != 1 || msgs[0].Kind != story.MessageOpeningNarration || msgs[0].ActiveSwipeIndex != 1 || len(msgs[0].Swipes) != 2 {
			t.Fatalf("opening story = %+v", msgs)
		}
		if !msgs[0].Timestamp.Equal(wantNow) || msgs[0].Timestamp.Location() != time.UTC {
			t.Fatalf("opening Timestamp = %v (%s), want UTC %v", msgs[0].Timestamp, msgs[0].Timestamp.Location(), wantNow.UTC())
		}
		s0 := msgs[0].Swipes[0]
		if s0.Index != 0 || s0.Text != "Rowan pauses at the iron gate." || s0.State.CurrentRoomID != "start" ||
			len(s0.State.CharactersPresent) != 2 || s0.State.CharactersPresent[0] != "bram" || s0.State.CharactersPresent[1] != "aria" ||
			s0.State.Encounters["bram"] != (story.Encounter{TimesMet: 1}) ||
			len(s0.State.FiredTriggers) != 0 ||
			!reflect.DeepEqual(s0.State.Objectives, story.ObjectiveProgress{"obj-1": startedObjective(), "obj-2": {Status: story.ObjectiveWaiting}}) {
			t.Fatalf("gate swipe = %+v", s0)
		}
		s1 := msgs[0].Swipes[1]
		// trig-bell is listed as fired too, but it still has obj-2 to end.
		if s1.Index != 1 || s1.Text != "Rowan steps onto wet cobbles as bells ring for Rowan." || s1.State.CurrentRoomID != "yard" ||
			len(s1.State.CharactersPresent) != 1 || s1.State.CharactersPresent[0] != "aria" ||
			len(s1.State.FiredTriggers) != 1 || s1.State.FiredTriggers[0] != "trig-nudge" ||
			!reflect.DeepEqual(s1.State.Objectives, story.ObjectiveProgress{"obj-1": {Status: story.ObjectiveDone}, "obj-2": startedObjective()}) ||
			s1.EventRecord != nil {
			t.Fatalf("courtyard swipe = %+v", s1)
		}

		betaID, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-beta", DisplayName: "Beta", Settings: gs,
		})
		storetest.WantOK(t, "CreateGame beta", err)
		bStory, err := env.Store.Story(ctx, betaID)
		storetest.WantOK(t, "Story beta", err)
		if len(bStory) != 1 || len(bStory[0].Swipes) != 1 || bStory[0].Swipes[0].Text != "" ||
			bStory[0].Swipes[0].State.CurrentRoomID != "start" || len(bStory[0].Swipes[0].State.Objectives) != 0 {
			t.Fatalf("beta opening = %+v", bStory)
		}
	})
}

func startedObjective() story.ObjectiveState {
	return story.ObjectiveState{Status: story.ObjectiveCurrent, StartedAt: new(ident.MessageID)}
}

func testNewGameLoadsNamedEntries(t *testing.T, design storetest.Design) {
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
	shipped := storetest.DefaultShipped()
	for i := range shipped.Worlds {
		shipped.Worlds[i].Lorebook, shipped.Worlds[i].Objectives = lorebook, objectives
	}
	forEachBackendWith(t, design, shipped, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		storetest.WantOK(t, "SavePersona", storetest.SavePersona(ctx, env.Store, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan"},
		}))
		alpha, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World", err)
		alpha.Scenarios, alpha.DefaultScenarioID = nil, ""
		for _, start := range starts {
			alpha.Scenarios = append(alpha.Scenarios, start.scenario)
		}
		storetest.WantOK(t, "UpdateWorld", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.WorldMeta = alpha.WorldMeta
			return nil
		})))

		created, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "new", DisplayName: "New", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		msgs, err := env.Store.Story(ctx, created)
		storetest.WantOK(t, "Story of the new Game", err)
		reset, err := env.Store.ResetGame(ctx, created, "again")
		storetest.WantOK(t, "ResetGame", err)
		again, err := env.Store.Story(ctx, reset)
		storetest.WantOK(t, "Story of the reset Game", err)
		for i, start := range starts {
			check(t, "new Game, "+string(start.scenario.ID), msgs[0].Swipes[i].State, start.want)
			check(t, "reset Game, "+string(start.scenario.ID), again[0].Swipes[i].State, start.want)
		}

		beta, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "beta", DisplayName: "Beta", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame beta", err)
		msgs, err = env.Store.Story(ctx, beta)
		storetest.WantOK(t, "Story beta", err)
		check(t, "no Scenario", msgs[0].Swipes[0].State, loaded{
			lore:    []ident.LoreKey{"bell-lore", "vault-lore"},
			current: []ident.ObjectiveKey{"first", "quiet", "vault"},
		})
	})
}

func testListSavedGames(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		empty, err := env.Store.ListSavedGames(ctx, nil, 5, 0)
		storetest.WantOK(t, "ListSavedGames empty", err)
		if empty.Total != 0 || empty.Page != 1 || empty.PageSize != story.SavedGamesPageSize || empty.Items == nil || len(empty.Items) != 0 {
			t.Fatalf("empty page = %#v", empty)
		}

		gs := storetest.SampleGameSettings()
		t1 := env.Clock.Now()
		g1, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g1", DisplayName: "G1", Settings: gs})
		storetest.WantOK(t, "g1", err)
		env.Clock.Set(t1.Add(time.Minute))
		g2, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g2", DisplayName: "G2", Settings: gs})
		storetest.WantOK(t, "g2", err)
		g3, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g3", DisplayName: "G3", Settings: gs})
		storetest.WantOK(t, "g3", err)
		env.Clock.Set(t1.Add(2 * time.Minute))
		g4, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g4", DisplayName: "G4", Settings: gs})
		storetest.WantOK(t, "g4", err)

		page1, err := env.Store.ListSavedGames(ctx, &g4, 0, 2)
		storetest.WantOK(t, "page1", err)
		if page1.Total != 3 || page1.Page != 1 || page1.PageSize != 2 || len(page1.Items) != 2 ||
			page1.Items[0].ID != g3 || page1.Items[1].ID != g2 {
			t.Fatalf("page1 = %+v (want [%d,%d])", page1, g3, g2)
		}
		pageLast, err := env.Store.ListSavedGames(ctx, &g4, 99, 2)
		storetest.WantOK(t, "pageLast", err)
		if pageLast.Page != 2 || len(pageLast.Items) != 1 || pageLast.Items[0].ID != g1 {
			t.Fatalf("pageLast = %+v (want [%d])", pageLast, g1)
		}
		allPage, err := env.Store.ListSavedGames(ctx, nil, 1, 10)
		storetest.WantOK(t, "allPage", err)
		if allPage.Total != 4 || len(allPage.Items) != 4 || allPage.Items[0].ID != g4 {
			t.Fatalf("allPage = %+v (want first %d)", allPage, g4)
		}
		env.Clock.Set(t1.Add(5 * time.Minute))
		storetest.WantOK(t, "bump g1", env.Store.Update(ctx, g1, func(tx ports.GameTx) error {
			_, e := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "hi"}})
			return e
		}))
		after, err := env.Store.ListSavedGames(ctx, &g4, 1, 2)
		storetest.WantOK(t, "after bump", err)
		if after.Items[0].ID != g1 {
			t.Fatalf("after bump first ID = %d, want %d", after.Items[0].ID, g1)
		}
	})
}

func testResetGame(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		gs := storetest.SampleGameSettings()
		gs.AllowRoomChange = true
		gs.Nudges = story.NudgesOff
		gs.Events = story.EventsManual
		oldID, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "old-name", DisplayName: "Keep Me", Settings: gs,
		})
		storetest.WantOK(t, "CreateGame old", err)
		otherID, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "taken-name", DisplayName: "Other", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame other", err)
		_ = otherID

		storetest.WantOK(t, "populate old", env.Store.Update(ctx, oldID, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "message 1"}})
			if e != nil {
				return e
			}
			reqID, e := tx.AddChatRequest(ids[0], "fix")
			if e != nil {
				return e
			}
			if _, e = tx.StoreDraft(ids[0], reqID, "draft", nil); e != nil {
				return e
			}
			if _, e = tx.SaveMemoryEntries(ids[0], 0, []story.NewMemoryEntry{{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "m"}}); e != nil {
				return e
			}
			if _, e = tx.SaveCardChanges(ids[0], 0, []story.NewCardChange{{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "x"}}); e != nil {
				return e
			}
			if e = tx.SavePlayerChanges(story.NewPlayerChange{
				TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldDescription,
				NewText: "player role", WorldText: "Archivist of the keep",
			}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"go"}})
		}))
		llmID, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: storetest.GameIDPtr(oldID), Role: failure.Narrator, Kind: story.CallNarration, ParsedText: "hello",
		})
		storetest.WantOK(t, "RecordCall", err)

		storetest.WantErr(t, "whitespace newName", mustGameErr(env.Store.ResetGame(ctx, oldID, "  ")), errtext.ErrInvalidInput)
		storetest.WantReadErr(t, "missing game", mustGameErr(env.Store.ResetGame(ctx, 999, "fresh")), failure.RecordGame, errtext.ErrNotFound)
		storetest.WantErr(t, "same name", mustGameErr(env.Store.ResetGame(ctx, oldID, "old-name")), errtext.ErrDuplicateName)
		storetest.WantErr(t, "other game name", mustGameErr(env.Store.ResetGame(ctx, oldID, "taken-name")), errtext.ErrDuplicateName)

		env.Clock.Advance(time.Minute)
		newID, err := env.Store.ResetGame(ctx, oldID, "new-name")
		storetest.WantOK(t, "ResetGame", err)
		if newID == oldID {
			t.Fatalf("ResetGame returned same ID %d", newID)
		}
		_, err = env.Store.Game(ctx, oldID)
		storetest.WantReadErr(t, "old game deleted", err, failure.RecordGame, errtext.ErrNotFound)

		ng, err := env.Store.Game(ctx, newID)
		storetest.WantOK(t, "new game", err)
		if ng.Name != "new-name" || ng.DisplayName != "Keep Me" || !ng.Settings.AllowRoomChange || ng.Settings.Presets.System != "sys-default" {
			t.Fatalf("new game = %+v", ng)
		}
		initial, ok, err := env.Store.InitialGame(ctx)
		storetest.WantOK(t, "InitialGame after reset of another Game", err)
		if !ok || initial != otherID {
			t.Fatalf("initial after reset of another Game = (%d,%v), want (%d,true)", initial, ok, otherID)
		}
		resetInitialID, err := env.Store.ResetGame(ctx, otherID, "initial-reset")
		storetest.WantOK(t, "ResetGame initial", err)
		initial, ok, err = env.Store.InitialGame(ctx)
		storetest.WantOK(t, "InitialGame after reset of Initial Game", err)
		if !ok || initial != resetInitialID {
			t.Fatalf("initial after reset of Initial Game = (%d,%v), want (%d,true)", initial, ok, resetInitialID)
		}
		story, err := env.Store.Story(ctx, newID)
		storetest.WantOK(t, "Story new", err)
		if len(story) != 1 {
			t.Fatalf("expected fresh opening only, got %d messages", len(story))
		}
		dock, err := env.Store.Dock(ctx, newID)
		storetest.WantOK(t, "Dock new", err)
		if len(dock.Offered) != 0 || dock.Failure != nil {
			t.Fatalf("dock not empty: %+v", dock)
		}
		chats, err := env.Store.RewriteChats(ctx, newID)
		storetest.WantOK(t, "RewriteChats new", err)
		if len(chats) != 0 {
			t.Fatalf("expected empty rewrite chats: %+v", chats)
		}
		mems, err := env.Store.MemoryEntries(ctx, newID)
		storetest.WantOK(t, "MemoryEntries new", err)
		if len(mems) != 0 {
			t.Fatalf("expected empty memory: %+v", mems)
		}
		ccs, err := env.Store.CardChanges(ctx, newID)
		storetest.WantOK(t, "CardChanges new", err)
		if len(ccs) != 0 {
			t.Fatalf("expected empty card changes: %+v", ccs)
		}
		pcs, err := env.Store.PlayerChanges(ctx, newID)
		storetest.WantOK(t, "PlayerChanges new", err)
		if len(pcs) != 1 || pcs[0].NewText != "player role" || pcs[0].GameID != newID {
			t.Fatalf("expected copied player changes on reset: %+v", pcs)
		}
		msgs, err := env.Store.ListLLMMessages(ctx, storetest.GameIDPtr(newID), 10)
		storetest.WantOK(t, "ListLLMMessages new", err)
		if len(msgs) != 1 || msgs[0].ID != llmID || msgs[0].GameID == nil || *msgs[0].GameID != newID {
			t.Fatalf("LLM message not moved to new game: %+v", msgs)
		}
	})
}

func testDeleteGame(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		env.Commits.Reset()
		storetest.WantOK(t, "DeleteGame missing", env.Store.DeleteGame(ctx, 777))
		storetest.AssertCommits(t, "DeleteGame missing", env.Commits, 0)

		gs := storetest.SampleGameSettings()
		g1, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g1", DisplayName: "G1", Settings: gs})
		storetest.WantOK(t, "g1", err)

		g2, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g2", DisplayName: "G2", Settings: gs})
		storetest.WantOK(t, "g2", err)
		_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(g1), Role: failure.Narrator, Kind: story.CallNarration})
		storetest.WantOK(t, "RecordCall", err)
		env.Commits.Reset()
		storetest.WantOK(t, "DeleteGame g1", env.Store.DeleteGame(ctx, g1))
		storetest.AssertCommits(t, "DeleteGame g1", env.Commits, 1)

		storetest.WantOK(t, "DeleteGame initial g2", env.Store.DeleteGame(ctx, g2))
		if _, ok, err := env.Store.InitialGame(ctx); err != nil || ok {
			t.Fatalf("InitialGame after deleting Initial Game = (%v, %v)", ok, err)
		}
		g3, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g3", DisplayName: "G3", Settings: gs})
		storetest.WantOK(t, "g3", err)
		g2 = g3
		g1Check, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g1b", DisplayName: "G1b", Settings: gs})
		storetest.WantOK(t, "g1b", err)
		_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(g1Check), Role: failure.Narrator, Kind: story.CallNarration})
		storetest.WantOK(t, "RecordCall g1b", err)
		storetest.WantOK(t, "DeleteGame g1b", env.Store.DeleteGame(ctx, g1Check))
		g1 = g1Check

		_, err = env.Store.Game(ctx, g1)
		storetest.WantReadErr(t, "g1 gone", err, failure.RecordGame, errtext.ErrNotFound)
		msgs, err := env.Store.ListAllLLMMessages(ctx)
		storetest.WantOK(t, "ListAllLLMMessages", err)
		if len(msgs) != 0 {
			t.Fatalf("LLM messages for deleted game remain: %+v", msgs)
		}
		ids, err := env.Store.ListAllGameIDs(ctx)
		storetest.WantOK(t, "ListAllGameIDs", err)
		if len(ids) != 1 || ids[0] != g2 {
			t.Fatalf("ListAllGameIDs = %v, want [%d]", ids, g2)
		}
		left, err := env.Store.Game(ctx, g2)
		storetest.WantOK(t, "g2", err)
		counts, err := env.Store.GamesPerWorld(ctx)
		storetest.WantOK(t, "GamesPerWorld", err)
		if len(counts) != 1 || counts[left.WorldKey] != 1 {
			t.Fatalf("GamesPerWorld = %v, want 1 in %q", counts, left.WorldKey)
		}
	})
}

func mustGameErr(_ ident.GameID, err error) error { return err }

func testGameSettingsRoundTrip(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		bothModes := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
		customPresets := []preset.Preset{
			{ID: "gs-sys-1", Name: "GS Sys 1", Type: preset.System, Instructions: "Sys.", AllowedModes: bothModes},
			{ID: "gs-quant-1", Name: "GS Quant 1", Type: preset.Quantifier, Instructions: "Quant.", AllowedModes: bothModes},
			{ID: "gs-obj-1", Name: "GS Obj 1", Type: preset.ObjectiveCheck, Instructions: "Obj.", AllowedModes: bothModes},
			{ID: "gs-imp-1", Name: "GS Imp 1", Type: preset.Impersonate, Instructions: "Imp.", AllowedModes: bothModes},
			{ID: "gs-opt-1", Name: "GS Opt 1", Type: preset.Options, Instructions: "Opt.", AllowedModes: bothModes},
		}
		for _, p := range customPresets {
			storetest.WantOK(t, "SavePreset "+string(p.ID), env.Store.SavePreset(ctx, p))
		}

		createSettings := story.GameSettings{
			NarratorMode: world.ModeInteractiveFiction,
			Perspective:  world.PerspectiveSecond,
			Tense:        world.TensePresent,
			Presets: settings.ModePresetBundle{
				System:         "gs-sys-1",
				Quantifier:     "gs-quant-1",
				ObjectiveCheck: "gs-obj-1",
				Impersonate:    "gs-imp-1",
				Options:        "gs-opt-1",
			},
			OptionsAlwaysOn: true,
			AllowRoomChange: true,
			Nudges:          story.NudgesOff,
			Events:          story.EventsManual,
			AuthorsNote:     "Create note.",
		}
		updateSettings := story.GameSettings{
			NarratorMode:    world.ModeNovel,
			Perspective:     world.PerspectiveThird,
			Tense:           world.TensePast,
			Presets:         storetest.DefaultPresetBundle(),
			OptionsAlwaysOn: false,
			AllowRoomChange: false,
			Nudges:          story.NudgesInstant,
			Events:          story.EventsInstant,
			AuthorsNote:     "Update note.",
		}

		requireAllFieldsNonZero(t, "createSettings", reflect.ValueOf(createSettings))
		requireAllFieldsDiffer(t, "GameSettings", reflect.ValueOf(createSettings), reflect.ValueOf(updateSettings))

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey:    "alpha",
			PersonaKey:  "hero-alpha",
			Name:        "gs-roundtrip",
			DisplayName: "Round Trip",
			Settings:    createSettings,
		})
		storetest.WantOK(t, "CreateGame", err)

		gotCreated, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after CreateGame", err)
		if !reflect.DeepEqual(gotCreated.Settings, createSettings) {
			t.Fatalf("CreateGame settings mismatch:\ngot:  %+v\nwant: %+v", gotCreated.Settings, createSettings)
		}

		resetID, err := env.Store.ResetGame(ctx, gid, "gs-roundtrip-reset")
		storetest.WantOK(t, "ResetGame", err)
		gotReset, err := env.Store.Game(ctx, resetID)
		storetest.WantOK(t, "Game after ResetGame", err)
		if !reflect.DeepEqual(gotReset.Settings, createSettings) {
			t.Fatalf("ResetGame settings mismatch:\ngot:  %+v\nwant: %+v", gotReset.Settings, createSettings)
		}

		storetest.WantOK(t, "UpdateGameSettings all changed", env.Store.Update(ctx, resetID, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("Round Trip Updated", updateSettings)
		}))
		gotUpdated, err := env.Store.Game(ctx, resetID)
		storetest.WantOK(t, "Game after UpdateGameSettings", err)
		if !reflect.DeepEqual(gotUpdated.Settings, updateSettings) {
			t.Fatalf("UpdateGameSettings mismatch:\ngot:  %+v\nwant: %+v", gotUpdated.Settings, updateSettings)
		}

		asymmetric := updateSettings
		asymmetric.OptionsAlwaysOn = true
		asymmetric.AllowRoomChange = false
		storetest.WantOK(t, "UpdateGameSettings asymmetric bools", env.Store.Update(ctx, resetID, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("Round Trip Asymmetric", asymmetric)
		}))
		gotAsymmetric, err := env.Store.Game(ctx, resetID)
		storetest.WantOK(t, "Game after asymmetric UpdateGameSettings", err)
		if !reflect.DeepEqual(gotAsymmetric.Settings, asymmetric) {
			t.Fatalf("asymmetric UpdateGameSettings mismatch:\ngot:  %+v\nwant: %+v", gotAsymmetric.Settings, asymmetric)
		}
	})
}

func requireAllFieldsNonZero(t *testing.T, prefix string, v reflect.Value) {
	t.Helper()
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			t.Errorf("%s is nil", prefix)
			return
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Struct {
		typ := v.Type()
		for i := 0; i < v.NumField(); i++ {
			sf := typ.Field(i)
			if !sf.IsExported() {
				continue
			}
			fieldPath := prefix + "." + sf.Name
			if sf.Anonymous {
				fieldPath = prefix
			}
			requireAllFieldsNonZero(t, fieldPath, v.Field(i))
		}
		return
	}
	if v.IsZero() {
		t.Errorf("%s is zero", prefix)
	}
}

func requireAllFieldsDiffer(t *testing.T, prefix string, a, b reflect.Value) {
	t.Helper()
	if a.Kind() == reflect.Struct {
		typ := a.Type()
		for i := 0; i < a.NumField(); i++ {
			sf := typ.Field(i)
			if !sf.IsExported() {
				continue
			}
			fieldPath := prefix + "." + sf.Name
			if sf.Anonymous {
				fieldPath = prefix
			}
			requireAllFieldsDiffer(t, fieldPath, a.Field(i), b.Field(i))
		}
		return
	}
	if reflect.DeepEqual(a.Interface(), b.Interface()) {
		t.Errorf("%s did not change between create and update fixtures (%v)", prefix, a.Interface())
	}
}
