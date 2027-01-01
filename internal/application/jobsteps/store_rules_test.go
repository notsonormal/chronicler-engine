package jobsteps_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type countingSettingsStore struct {
	ports.Store
	settingsReads int
}

func (s *countingSettingsStore) Settings(ctx context.Context) (settings.Settings, error) {
	s.settingsReads++
	return s.Store.Settings(ctx)
}

func TestRecorderAndRecordCallReadSettingsOncePerCallAndRedactFallbackErrors(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped := storetest.SampleShipped()
	shipped.DefaultSettings.StopStoringPrompts = true
	base, err := memstore.Open(ports.Options{Shipped: shipped, Clock: storetest.BaseTime})
	storetest.WantOK(t, "Open", err)
	counting := &countingSettingsStore{Store: base}
	gid, err := base.CreateGame(ctx, story.NewGame{
		WorldKey: "tower", PersonaKey: "amy", Name: "Tower_1", DisplayName: "Tower",
		Settings: story.GameSettings{
			NarratorMode: world.ModeNovel,
			Perspective:  world.PerspectiveSecond,
			Tense:        world.TensePast,
			Presets: settings.ModePresetBundle{
				System:         "system_default",
				Quantifier:     "quantifier_default",
				ObjectiveCheck: "objective_check_default",
				Impersonate:    "impersonate_default",
				Options:        "options_default",
			},
		},
	})
	storetest.WantOK(t, "CreateGame", err)

	m := mock.New().Queue("narration", mock.Reply{Text: "REPLY-SECRET"})
	steps := jobsteps.New(counting, func(settings.Connection) (ports.Model, error) { return m, nil }, storetest.NewClock(storetest.BaseTime()), nil, nil)

	gSettings, err := steps.Store().Settings(ctx, gid)
	storetest.WantOK(t, "Settings", err)
	res, err := steps.Model().Narrator(ctx, jobspec.Call{
		Game: gid, JobID: 1, Kind: jobspec.CallNarration,
		Action:   jobspec.Action{Kind: jobspec.Typed, Text: "PROMPT-SECRET"},
		Settings: gSettings,
	})
	storetest.WantOK(t, "Narrator", err)
	readsAfterNarrator := counting.settingsReads
	if readsAfterNarrator != 2 {
		t.Fatalf("settings reads after Narrator = %d, want 2 (prompt collection + calls.Record)", readsAfterNarrator)
	}

	_, err = steps.Store().RecordCall(ctx, jobspec.CallRecord{
		Game: gid, JobID: 1, Role: jobspec.RoleNarrator, Log: res.Log,
	})
	storetest.WantOK(t, "RecordCall prepared", err)
	if counting.settingsReads != 2 {
		t.Fatalf("settings reads after RecordCall = %d, want 2 (no double calls.Record)", counting.settingsReads)
	}

	_, err = steps.Store().RecordCall(ctx, jobspec.CallRecord{
		Game: gid, JobID: 2, Role: jobspec.RoleQuantifier,
		Connection: "Mock", Model: "mock-1",
		Error: "LLM Error: LLM API returned HTTP 400: bad PROMPT-SECRET",
	})
	storetest.WantOK(t, "RecordCall fallback", err)
	if counting.settingsReads != 3 {
		t.Fatalf("settings reads after fallback RecordCall = %d, want 3", counting.settingsReads)
	}

	all, err := base.ListAllLLMMessages(ctx)
	storetest.WantOK(t, "ListAllLLMMessages", err)
	if len(all) != 2 {
		t.Fatalf("len(all) = %d, want 2", len(all))
	}
	if all[0].ParsedText != "" || len(all[0].RawRequest) != 0 || len(all[0].RawResponse) != 0 {
		t.Fatalf("normal call was not redacted: %+v", all[0])
	}
	if all[1].Error != "LLM API returned HTTP 400" || strings.Contains(all[1].Error, "PROMPT-SECRET") {
		t.Fatalf("fallback error was not redacted: %q", all[1].Error)
	}
}

func alphaWorld(t *testing.T, env *bridgeEnv) world.World {
	t.Helper()
	w, err := env.store.World(t.Context(), "alpha")
	storetest.WantOK(t, "World", err)
	chars, err := env.store.Characters(t.Context(), "alpha")
	storetest.WantOK(t, "Characters", err)
	w.Characters = chars
	return w
}

func activeState(t *testing.T, env *bridgeEnv) story.SwipeState {
	t.Helper()
	msgs, err := env.store.Story(t.Context(), env.gid)
	storetest.WantOK(t, "Story", err)
	last := msgs[len(msgs)-1]
	return story.CloneSwipeState(last.Swipes[last.ActiveSwipeIndex].State)
}

func activeSwipeIndex(t *testing.T, env *bridgeEnv) int {
	t.Helper()
	msgs, err := env.store.Story(t.Context(), env.gid)
	storetest.WantOK(t, "Story", err)
	return msgs[len(msgs)-1].ActiveSwipeIndex
}

func newSteps(env *bridgeEnv, store ports.Store, clock ports.Clock, log *slog.Logger) *jobsteps.Steps {
	return jobsteps.New(store, func(settings.Connection) (ports.Model, error) { return env.mock, nil },
		clock, func(string) string { return "" }, log)
}

func appendMessage(t *testing.T, env *bridgeEnv, msg story.NewMessage) ident.MessageID {
	t.Helper()
	var id ident.MessageID
	if err := env.store.Update(t.Context(), env.gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(msg)
		if err != nil {
			return err
		}
		id = ids[0]
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return id
}

type faultStore struct {
	ports.Store
	failMethod string
	failAfter  int
	err        error
	badActive  bool
	emptyStory bool
	badSwipe   bool
	txChats    map[ident.MessageID]story.RewriteChat
}

func (s *faultStore) Game(ctx context.Context, id ident.GameID) (story.Game, error) {
	if err := s.take("Game"); err != nil {
		return story.Game{}, err
	}
	return s.Store.Game(ctx, id)
}

func (s *faultStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	if err := s.take("Story"); err != nil {
		return nil, err
	}
	if s.emptyStory {
		return nil, nil
	}
	msgs, err := s.Store.Story(ctx, id)
	if err == nil && s.badSwipe && len(msgs) > 0 {
		msgs[len(msgs)-1].ActiveSwipeIndex = len(msgs[len(msgs)-1].Swipes)
	}
	return msgs, err
}

func (s *faultStore) Dock(ctx context.Context, id ident.GameID) (story.Dock, error) {
	if err := s.take("Dock"); err != nil {
		return story.Dock{}, err
	}
	return s.Store.Dock(ctx, id)
}

func (s *faultStore) Settings(ctx context.Context) (settings.Settings, error) {
	if err := s.take("Settings"); err != nil {
		return settings.Settings{}, err
	}
	return s.Store.Settings(ctx)
}

func (s *faultStore) Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	if err := s.take("Persona"); err != nil {
		return world.Persona{}, err
	}
	return s.Store.Persona(ctx, key)
}

func (s *faultStore) Preset(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	if err := s.take("Preset"); err != nil {
		return preset.Preset{}, err
	}
	return s.Store.Preset(ctx, id)
}

func (s *faultStore) World(ctx context.Context, key ident.WorldKey) (world.World, error) {
	if err := s.take("World"); err != nil {
		return world.World{}, err
	}
	return s.Store.World(ctx, key)
}

func (s *faultStore) CardChanges(ctx context.Context, id ident.GameID) ([]story.CardChange, error) {
	if err := s.take("CardChanges"); err != nil {
		return nil, err
	}
	return s.Store.CardChanges(ctx, id)
}

func (s *faultStore) PlayerChanges(ctx context.Context, id ident.GameID) ([]story.PlayerChange, error) {
	if err := s.take("PlayerChanges"); err != nil {
		return nil, err
	}
	return s.Store.PlayerChanges(ctx, id)
}

func (s *faultStore) StoryWindow(ctx context.Context, id ident.GameID, q ports.StoryWindowQuery) (ports.StoryWindow, error) {
	if err := s.take("StoryWindow"); err != nil {
		return ports.StoryWindow{}, err
	}
	return s.Store.StoryWindow(ctx, id, q)
}

func (s *faultStore) take(method string) error {
	if s.failMethod != method {
		return nil
	}
	if s.failAfter > 0 {
		s.failAfter--
		return nil
	}
	return s.err
}

func (s *faultStore) Update(ctx context.Context, id ident.GameID, fn func(ports.GameTx) error) error {
	if err := s.take("Update"); err != nil {
		return err
	}
	return s.Store.Update(ctx, id, func(tx ports.GameTx) error {
		return fn(&faultTx{GameTx: tx, store: s})
	})
}

func (s *faultStore) ResetGame(ctx context.Context, id ident.GameID, newName string) (ident.GameID, error) {
	if err := s.take("ResetGame"); err != nil {
		return 0, err
	}
	return s.Store.ResetGame(ctx, id, newName)
}

func (s *faultStore) RecordCall(ctx context.Context, msg story.LLMMessage) (int64, error) {
	if err := s.take("RecordCall"); err != nil {
		return 0, err
	}
	return s.Store.RecordCall(ctx, msg)
}

func (s *faultStore) DeleteGame(ctx context.Context, id ident.GameID) error {
	if err := s.take("DeleteGame"); err != nil {
		return err
	}
	return s.Store.DeleteGame(ctx, id)
}

type faultTx struct {
	ports.GameTx
	store *faultStore
}

func (t *faultTx) Story() ([]story.Message, error) {
	if err := t.store.take("TxStory"); err != nil {
		return nil, err
	}
	msgs, err := t.GameTx.Story()
	if err != nil {
		return nil, err
	}
	if t.store.badActive && len(msgs) > 0 {
		msgs[len(msgs)-1].ActiveSwipeIndex = -1
	}
	return msgs, nil
}

func (t *faultTx) SetFailure(line *failure.Failure) error {
	if err := t.store.take("SetFailure"); err != nil {
		return err
	}
	return t.GameTx.SetFailure(line)
}

func (t *faultTx) SaveText(entries ...story.NewMessage) ([]ident.MessageID, error) {
	if err := t.store.take("SaveText"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveText(entries...)
}

func (t *faultTx) AddSwipe(msgID ident.MessageID, swipe story.NewSwipe) (int, error) {
	if err := t.store.take("AddSwipe"); err != nil {
		return 0, err
	}
	return t.GameTx.AddSwipe(msgID, swipe)
}

func (t *faultTx) AddEvent(msg story.NewMessage) (ident.MessageID, error) {
	if err := t.store.take("AddEvent"); err != nil {
		return 0, err
	}
	return t.GameTx.AddEvent(msg)
}

func (t *faultTx) SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error {
	if err := t.store.take("SaveSwipeState"); err != nil {
		return err
	}
	return t.GameTx.SaveSwipeState(msgID, state)
}

func (t *faultTx) SetDock(dock story.Dock) error {
	if err := t.store.take("SetDock"); err != nil {
		return err
	}
	return t.GameTx.SetDock(dock)
}

func (t *faultTx) AddChatRequest(msgID ident.MessageID, text string) (ident.RequestID, error) {
	if err := t.store.take("AddChatRequest"); err != nil {
		return 0, err
	}
	return t.GameTx.AddChatRequest(msgID, text)
}

func (t *faultTx) StoreDraft(msgID ident.MessageID, reqID ident.RequestID, text string, llmMessageID *int64) (ident.DraftID, error) {
	if err := t.store.take("StoreDraft"); err != nil {
		return 0, err
	}
	return t.GameTx.StoreDraft(msgID, reqID, text, llmMessageID)
}

func (t *faultTx) SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error) {
	if err := t.store.take("SaveMemoryEntries"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveMemoryEntries(msgID, swipeIndex, entries)
}

func (t *faultTx) SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error) {
	if err := t.store.take("SaveCardChanges"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveCardChanges(msgID, swipeIndex, changes)
}

func (t *faultTx) Game() (story.Game, error) {
	if err := t.store.take("TxGame"); err != nil {
		return story.Game{}, err
	}
	return t.GameTx.Game()
}

func (t *faultTx) Cards() ([]world.Character, world.Persona, error) {
	if err := t.store.take("TxCards"); err != nil {
		return nil, world.Persona{}, err
	}
	return t.GameTx.Cards()
}

func (t *faultTx) RewriteChats() (map[ident.MessageID]story.RewriteChat, error) {
	if t.store.txChats != nil {
		return t.store.txChats, nil
	}
	return t.GameTx.RewriteChats()
}

func (t *faultTx) HistoryCuts() ([]story.HistoryCutRecord, error) {
	if err := t.store.take("HistoryCuts"); err != nil {
		return nil, err
	}
	return t.GameTx.HistoryCuts()
}

func (t *faultTx) SaveHistoryCuts(msgID ident.MessageID, swipeIndex int, cuts []story.NewHistoryCutRecord) ([]ident.HistoryCutID, error) {
	if err := t.store.take("SaveHistoryCuts"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveHistoryCuts(msgID, swipeIndex, cuts)
}

func TestRecordCallFallbackRowCopiesFieldsAndRoleKind(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	at := time.Date(2026, 4, 5, 6, 7, 8, 0, time.UTC)
	cases := []struct {
		role jobspec.Role
		kind story.CallKind
	}{
		{jobspec.RoleQuantifier, story.CallQuantifier},
		{jobspec.RoleObjectiveCheck, story.CallObjectiveCheck},
		{jobspec.RoleOptions, story.CallOptions},
		{jobspec.RoleTrigger, story.CallEvent},
		{jobspec.RoleStoryMemory, story.CallStoryMemory},
		{jobspec.RoleNarrator, story.CallNarration},
	}
	for _, tc := range cases {
		_, err := env.jstore.RecordCall(ctx, jobspec.CallRecord{
			Game: env.gameID, JobID: 1, Role: tc.role,
			Connection: "Mock", Model: "mock-1", Error: "the call was refused", At: at,
		})
		storetest.WantOK(t, "RecordCall", err)
	}
	newest, err := env.store.NewestPerRole(ctx)
	storetest.WantOK(t, "NewestPerRole", err)
	for _, tc := range cases {
		got, ok := newest[failure.Role(tc.role)]
		if !ok {
			t.Fatalf("no row for role %s", tc.role)
		}
		if got.Kind != tc.kind || got.Role != failure.Role(tc.role) {
			t.Errorf("%s: kind=%q role=%q, want kind=%q role=%q", tc.role, got.Kind, got.Role, tc.kind, tc.role)
		}
		if got.ConnectionName != "Mock" || got.Provider != "Mock" || got.Model != "mock-1" {
			t.Errorf("%s: connection=%q provider=%q model=%q", tc.role, got.ConnectionName, got.Provider, got.Model)
		}
		if got.Error != "the call was refused" || !got.At.Equal(at) {
			t.Errorf("%s: error=%q at=%v, want refused at %v", tc.role, got.Error, got.At, at)
		}
		if got.GameID == nil || *got.GameID != env.gid {
			t.Errorf("%s: game id = %v, want %d", tc.role, got.GameID, env.gid)
		}
	}

	_, err = env.jstore.RecordCall(ctx, jobspec.CallRecord{
		Role: jobspec.RoleNarrator, Connection: "Mock", Model: "mock-1", Error: "no game", At: at,
	})
	storetest.WantOK(t, "RecordCall global", err)
	newest, err = env.store.NewestPerRole(ctx)
	storetest.WantOK(t, "NewestPerRole global", err)
	if got := newest[failure.Narrator]; got.GameID != nil || got.Error != "no game" {
		t.Fatalf("global row game id = %v error=%q, want nil and no game", got.GameID, got.Error)
	}
}

func TestResetUsesWorldNameAndReportsMissingGameAsNotFound(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w, err := env.store.World(ctx, "alpha")
	storetest.WantOK(t, "World", err)

	newID, err := env.jstore.Reset(ctx, env.gameID)
	storetest.WantOK(t, "Reset", err)
	g, err := env.store.Game(ctx, newID)
	storetest.WantOK(t, "Game after Reset", err)
	if !strings.HasPrefix(g.Name, w.Name+"_") {
		t.Fatalf("reset name = %q, want prefix %q", g.Name, w.Name+"_")
	}

	if _, err := env.jstore.Reset(ctx, jobspec.GameID(999999)); !errors.Is(err, jobspec.ErrNotFound) {
		t.Fatalf("Reset unknown Game err = %v, want ErrNotFound", err)
	}

	failing := newSteps(env, &faultStore{Store: env.store, failMethod: "ResetGame", err: errtext.ErrNotFound},
		storetest.NewClock(storetest.BaseTime()), nil)
	if _, err := failing.Store().Reset(ctx, newID); !errors.Is(err, jobspec.ErrNotFound) {
		t.Fatalf("Reset with missing ResetGame err = %v, want ErrNotFound", err)
	}
}

func TestSaveTextClearsStateUsesClockAndKeepsStagedPositions(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	st := activeState(t, env)
	st.EventRecord = &story.EventRecord{TriggerKey: "omen", Repeat: false, Name: "Omen", Direction: "A bell."}
	st.PlayerChosenRoom = true
	if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(env.msgID, st)
	}); err != nil {
		t.Fatal(err)
	}

	later := storetest.BaseTime().Add(2 * time.Hour)
	lateSteps := newSteps(env, env.store, storetest.NewClock(later), nil)
	staged := []jobspec.MemoryChunk{
		{Entries: []story.NewMemoryEntry{
			{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "one"},
			{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "two"},
		}},
		{Entries: []story.NewMemoryEntry{
			{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "three"},
		}},
	}
	err := lateSteps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveText(ctx, env.gameID, jobspec.WriteMeta{}, staged, nil,
			jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "Fresh scene."})
		return err
	})
	storetest.WantOK(t, "SaveText", err)

	msgs, err := env.store.Story(ctx, env.gid)
	storetest.WantOK(t, "Story", err)
	last := msgs[len(msgs)-1]
	got := last.Swipes[last.ActiveSwipeIndex]
	if !last.Timestamp.Equal(later) {
		t.Fatalf("saved Timestamp = %v, want clock %v", last.Timestamp, later)
	}
	if got.State.EventRecord != nil {
		t.Fatalf("saved State.EventRecord = %+v, want nil", got.State.EventRecord)
	}
	if got.State.PlayerChosenRoom {
		t.Fatal("saved State.PlayerChosenRoom = true, want false")
	}
	entries, err := env.store.MemoryEntries(ctx, env.gid)
	storetest.WantOK(t, "MemoryEntries", err)
	if len(entries) != 3 {
		t.Fatalf("memory entries = %+v, want 3", entries)
	}
	for i, e := range entries {
		if e.Position != i {
			t.Fatalf("entry %d Position = %d, want %d (entries %+v)", i, e.Position, i, entries)
		}
	}
}

func TestSaveTextAnchorsDirectionLoreAtThePreviousMessage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		kind story.MessageKind
		meta jobspec.WriteMeta
	}{
		{"guide", story.MessageNarration, jobspec.WriteMeta{Guide: "Faint bell rings in the tower."}},
		{"impersonate", story.MessageImpersonateInput, jobspec.WriteMeta{Impersonate: "Faint bell rings in the tower."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			env := newBridgeEnv(t, nil)
			w := alphaWorld(t, env)
			prev := appendMessage(t, env, story.NewMessage{
				Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(),
				Swipe: story.NewSwipe{Text: "Earlier scene.", State: activeState(t, env)},
			})
			err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
				_, err := tx.SaveText(ctx, env.gameID, tc.meta, nil, &w,
					jobspec.StoryEntry{Kind: tc.kind, Text: "A quiet corridor."})
				return err
			})
			storetest.WantOK(t, "SaveText direction", err)
			st := activeState(t, env)
			if got := st.LoadedEntries.Lore["bell-lore"]; got != prev {
				t.Fatalf("bell-lore anchor = %d, want previous message %d (opening %d)", got, prev, env.msgID)
			}
		})
	}
}

func TestSaveTextSavesClearedStateWhenTextLoadsLore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w := alphaWorld(t, env)
	st := activeState(t, env)
	st.EventRecord = &story.EventRecord{TriggerKey: "omen", Repeat: false, Name: "Omen", Direction: "A bell."}
	st.PlayerChosenRoom = true
	if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(env.msgID, st)
	}); err != nil {
		t.Fatal(err)
	}
	var newID ident.MessageID
	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		ids, err := tx.SaveText(ctx, env.gameID, jobspec.WriteMeta{}, nil, &w,
			jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "A faint bell rings."})
		if err == nil {
			newID = ids[0]
		}
		return err
	})
	storetest.WantOK(t, "SaveText lore", err)
	msgs, err := env.store.Story(ctx, env.gid)
	storetest.WantOK(t, "Story", err)
	last := msgs[len(msgs)-1]
	got := last.Swipes[last.ActiveSwipeIndex]
	if got.State.EventRecord != nil {
		t.Fatalf("saved State.EventRecord = %+v, want nil", got.State.EventRecord)
	}
	if got.State.PlayerChosenRoom {
		t.Fatal("saved State.PlayerChosenRoom = true, want false")
	}
	if anchor := got.State.LoadedEntries.Lore["bell-lore"]; anchor != newID {
		t.Fatalf("bell-lore anchor = %d, want new Message %d", anchor, newID)
	}
}

func TestSetRoomUsesTheLastMessagesState(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	st := activeState(t, env)
	st.FiredTriggers = []ident.TriggerKey{"kept-trigger"}
	st.CharactersPresent = []ident.CharacterID{"aria"}
	if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration, Timestamp: storetest.BaseTime(),
			Swipe: story.NewSwipe{Text: "Later scene.", State: st},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	err := env.jstore.SetRoom(ctx, env.gameID, rules.RoomChoice{ExistingRoomID: "hall"})
	storetest.WantOK(t, "SetRoom", err)
	got := activeState(t, env)
	if got.CurrentRoomID != "hall" {
		t.Fatalf("CurrentRoomID = %q, want hall", got.CurrentRoomID)
	}
	if len(got.FiredTriggers) != 1 || got.FiredTriggers[0] != "kept-trigger" {
		t.Fatalf("FiredTriggers = %v, want [kept-trigger]", got.FiredTriggers)
	}
	if len(got.CharactersPresent) != 1 || got.CharactersPresent[0] != "aria" {
		t.Fatalf("CharactersPresent = %v, want [aria]", got.CharactersPresent)
	}
}

func TestSaveQuantifierResultReportsMissingMessageAndBadSwipe(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w := alphaWorld(t, env)
	res := jobspec.QuantifierResult{State: &jobspec.QuantifierState{Result: rules.QuantifierResult{}, World: w, Persona: world.Persona{CardSheet: world.CardSheet{Name: "Rowan"}}}}
	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveQuantifierResult(ctx, env.gameID, jobspec.MessageID(999999), res, true, jobspec.CutFloor{NoCut: true})
		return err
	})
	var unread *jobspec.ReadError
	if !errors.As(err, &unread) || unread.Record != jobspec.RecordSavedState || !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("unknown Message err = %v, want ReadError of the saved state with ErrNotFound", err)
	}

	badActive := newSteps(env, &faultStore{Store: env.store, badActive: true},
		storetest.NewClock(storetest.BaseTime()), nil)
	err = badActive.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveQuantifierResult(ctx, env.gameID, env.msgID, res, true, jobspec.CutFloor{NoCut: true})
		return err
	})
	if !errors.As(err, &unread) || unread.Record != jobspec.RecordSavedState || !strings.Contains(err.Error(), "active swipe index out of range") {
		t.Fatalf("bad active swipe err = %v, want ReadError of the saved state naming the swipe", err)
	}

	missingSave := newSteps(env, &faultStore{Store: env.store, failMethod: "SaveSwipeState", err: errtext.ErrNotFound},
		storetest.NewClock(storetest.BaseTime()), nil)
	err = missingSave.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveQuantifierResult(ctx, env.gameID, env.msgID, res, true, jobspec.CutFloor{NoCut: true})
		return err
	})
	unread = nil
	if !errors.As(err, &unread) || unread.Record != jobspec.RecordSavedState || !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("missing SaveSwipeState err = %v, want ReadError of the saved state with ErrNotFound", err)
	}
}

func TestSaveQuantifierResultKeepsAnchorsAtTheCutFloor(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w := alphaWorld(t, env)
	w.Triggers = []world.Trigger{{
		Key: "reload-bell", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"bell-lore"}},
	}}
	base := activeState(t, env)
	var floorID, lastID ident.MessageID
	if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(story.NewMessage{
			Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(),
			Swipe: story.NewSwipe{Text: "I listen.", State: base},
		})
		if err != nil {
			return err
		}
		floorID = ids[0]
		st := story.CloneSwipeState(base)
		st.LoadedEntries.Lore["bell-lore"] = floorID
		ids, err = tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration, Timestamp: storetest.BaseTime(),
			Swipe: story.NewSwipe{Text: "A bell answers.", State: st},
		})
		if err != nil {
			return err
		}
		lastID = ids[0]
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	res := jobspec.QuantifierResult{
		State: &jobspec.QuantifierState{Result: rules.QuantifierResult{Present: []ident.CharacterID{}}, World: w, Persona: world.Persona{CardSheet: world.CardSheet{Name: "Rowan"}}},
	}
	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveQuantifierResult(ctx, env.gameID, lastID, res, true, jobspec.CutFloor{Message: floorID})
		return err
	})
	storetest.WantOK(t, "SaveQuantifierResult cut floor", err)
	stored := activeState(t, env)
	if got := stored.LoadedEntries.Lore["bell-lore"]; got != floorID {
		t.Fatalf("bell-lore anchor = %d, want kept at cut floor %d instead of %d", got, floorID, lastID)
	}
}

func TestUpdateDoesNotLogWarningsOfRolledBackSave(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w := alphaWorld(t, env)
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	steps := newSteps(env, env.store, storetest.NewClock(storetest.BaseTime()), logger)
	res := jobspec.QuantifierResult{
		State: &jobspec.QuantifierState{
			Result:  rules.QuantifierResult{Destination: "Somewhere", NewRoomRegion: rules.AddedRoomRegion{Named: "nowhere"}},
			World:   w,
			Persona: world.Persona{CardSheet: world.CardSheet{Name: "Rowan"}},
		},
	}
	err := steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		if _, err := tx.SaveQuantifierResult(ctx, env.gameID, env.msgID, res, true, jobspec.CutFloor{NoCut: true}); err != nil {
			return err
		}
		return errors.New("rollback after save")
	})
	if err == nil || !strings.Contains(err.Error(), "rollback after save") {
		t.Fatalf("Update err = %v, want rollback error", err)
	}
	if strings.Contains(buf.String(), "Region") {
		t.Fatalf("rolled-back save logged a warning: %s", buf.String())
	}
}

func TestAddSwipeClearsEventRecordAndMarksOneShotTriggerFired(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	base := activeState(t, env)
	record := &story.EventRecord{TriggerKey: "omen", Repeat: false, Name: "Omen", Direction: "A bell."}
	triggerState := story.CloneSwipeState(base)
	triggerState.EventRecord = story.CloneEventRecord(record)
	eventState := story.CloneSwipeState(base)
	eventState.EventRecord = nil
	var eventID ident.MessageID
	if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.BaseTime(), Swipe: story.NewSwipe{Text: "Trigger scene.", State: triggerState}},
			story.NewMessage{Kind: story.MessageEventNarration, Timestamp: storetest.BaseTime(), Swipe: story.NewSwipe{Text: "Old event.", EventRecord: story.CloneEventRecord(record), State: eventState}},
		)
		if err != nil {
			return err
		}
		eventID = ids[1]
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddSwipe(ctx, env.gameID, eventID, nil, nil, "Retried event.", nil, jobspec.CutFloor{NoCut: true})
	})
	storetest.WantOK(t, "AddSwipe event retry", err)
	msgs, err := env.store.Story(ctx, env.gid)
	storetest.WantOK(t, "Story", err)
	ev := msgs[len(msgs)-1]
	active := ev.Swipes[ev.ActiveSwipeIndex]
	if active.State.EventRecord != nil {
		t.Fatalf("retried event State.EventRecord = %+v, want nil", active.State.EventRecord)
	}
	if active.EventRecord == nil {
		t.Fatal("retried event lost its Swipe.EventRecord")
	}
	found := false
	for _, key := range active.State.FiredTriggers {
		if key == "omen" {
			found = true
		}
	}
	if !found {
		t.Fatalf("retried event FiredTriggers = %v, want omen", active.State.FiredTriggers)
	}
}

func TestAddSwipeAnchorsDirectionAndTextLore(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		kind  story.MessageKind
		guide string
		imp   string
	}{
		{"guide", story.MessageNarration, "A faint bell rings.", ""},
		{"impersonate", story.MessageImpersonateInput, "", "A faint bell rings."},
	} {
		t.Run("direction at previous message "+tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			env := newBridgeEnv(t, nil)
			w := alphaWorld(t, env)
			prevID := appendMessage(t, env, story.NewMessage{
				Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(),
				Swipe: story.NewSwipe{Text: "Earlier scene.", State: activeState(t, env)},
			})
			base := activeState(t, env)
			var guidedID ident.MessageID
			if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
				ids, err := tx.SaveText(story.NewMessage{
					Kind: tc.kind, Timestamp: storetest.BaseTime(),
					Swipe: story.NewSwipe{Text: "Guided scene.", GuideDirection: tc.guide, ImpersonateDirection: tc.imp, State: base},
				})
				if err != nil {
					return err
				}
				guidedID = ids[0]
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
				return tx.AddSwipe(ctx, env.gameID, guidedID, nil, &w, "Quiet retry.", nil, jobspec.CutFloor{NoCut: true})
			})
			storetest.WantOK(t, "AddSwipe direction retry", err)
			st := activeState(t, env)
			if got := st.LoadedEntries.Lore["bell-lore"]; got != prevID {
				t.Fatalf("bell-lore anchor = %d, want previous message %d (opening %d, guided %d)", got, prevID, env.msgID, guidedID)
			}
		})
	}
	t.Run("text at the retried message", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		w := alphaWorld(t, env)
		mid := appendMessage(t, env, story.NewMessage{
			Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(),
			Swipe: story.NewSwipe{Text: "Earlier scene.", State: activeState(t, env)},
		})
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.AddSwipe(ctx, env.gameID, mid, nil, &w, "A faint bell rings.", nil, jobspec.CutFloor{NoCut: true})
		})
		storetest.WantOK(t, "AddSwipe text lore", err)
		st := activeState(t, env)
		if got := st.LoadedEntries.Lore["bell-lore"]; got != mid {
			t.Fatalf("bell-lore anchor = %d, want retried message %d (opening %d)", got, mid, env.msgID)
		}
	})
}

func TestAddSwipeSavesStagedCardChanges(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	staged := []jobspec.MemoryChunk{{
		CardChanges: []story.NewCardChange{{
			Origin: story.OriginMemoryWriter, SourceMessageID: env.msgID,
			TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
			Field: story.FieldScenario, ReplacedText: "Archivist of the keep", NewText: "Sworn guard.",
		}},
	}}
	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddSwipe(ctx, env.gameID, env.msgID, staged, nil, "Retry with staged changes.", nil, jobspec.CutFloor{NoCut: true})
	})
	storetest.WantOK(t, "AddSwipe staged card changes", err)
	changes, err := env.store.CardChanges(ctx, env.gid)
	storetest.WantOK(t, "CardChanges", err)
	if len(changes) != 1 || changes[0].NewText != "Sworn guard." {
		t.Fatalf("CardChanges = %+v, want the staged change", changes)
	}
}

func TestAddEventClearsStateAndRecordsItsLore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w := alphaWorld(t, env)
	st := activeState(t, env)
	st.EventRecord = &story.EventRecord{TriggerKey: "omen", Repeat: false, Name: "Omen", Direction: "A bell."}
	st.PlayerChosenRoom = true
	if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(env.msgID, st)
	}); err != nil {
		t.Fatal(err)
	}
	later := storetest.BaseTime().Add(2 * time.Hour)
	lateSteps := newSteps(env, env.store, storetest.NewClock(later), nil)
	err := lateSteps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddEvent(ctx, env.gameID, &w, nil, "A faint bell rings.", nil, jobspec.CutFloor{NoCut: true})
	})
	storetest.WantOK(t, "AddEvent", err)
	msgs, err := env.store.Story(ctx, env.gid)
	storetest.WantOK(t, "Story", err)
	ev := msgs[len(msgs)-1]
	if ev.Kind != story.MessageEventNarration || ev.Swipes[ev.ActiveSwipeIndex].EventRecord == nil {
		t.Fatalf("added event = %+v", ev)
	}
	if !ev.Timestamp.Equal(later) {
		t.Fatalf("event Timestamp = %v, want clock %v", ev.Timestamp, later)
	}
	active := ev.Swipes[ev.ActiveSwipeIndex]
	if active.State.EventRecord != nil {
		t.Fatalf("event State.EventRecord = %+v, want nil", active.State.EventRecord)
	}
	if active.State.PlayerChosenRoom {
		t.Fatal("event State.PlayerChosenRoom = true, want false")
	}
	if got := active.State.LoadedEntries.Lore["bell-lore"]; got != ev.ID {
		t.Fatalf("event bell-lore anchor = %d, want event %d", got, ev.ID)
	}
}

func TestWriteErrorsComeBack(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("the store refused the write")
	entry := func(id ident.MessageID) story.NewMemoryEntry {
		return story.NewMemoryEntry{FirstMessageID: id, LastMessageID: id, WhatHappened: "memory"}
	}
	cardChange := func(source ident.MessageID) story.NewCardChange {
		return story.NewCardChange{
			Origin: story.OriginMemoryWriter, SourceMessageID: source,
			TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
			Field: story.FieldScenario, ReplacedText: "Archivist of the keep", NewText: "Sworn guard.",
		}
	}
	cases := []struct {
		name   string
		method string
		after  int
		run    func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error
	}{
		{
			name: "SaveText state", method: "SaveSwipeState",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				w := alphaWorld(t, env)
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					_, err := tx.SaveText(ctx, env.gameID, jobspec.WriteMeta{}, nil, &w,
						jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "A faint bell rings."})
					return err
				})
			},
		},
		{
			name: "SaveText staged entries", method: "SaveMemoryEntries",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				staged := []jobspec.MemoryChunk{{Entries: []story.NewMemoryEntry{entry(env.msgID)}}}
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					_, err := tx.SaveText(ctx, env.gameID, jobspec.WriteMeta{}, staged, nil,
						jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "Fresh scene."})
					return err
				})
			},
		},
		{
			name: "SaveText staged card changes", method: "SaveCardChanges",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				staged := []jobspec.MemoryChunk{{CardChanges: []story.NewCardChange{cardChange(env.msgID)}}}
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					_, err := tx.SaveText(ctx, env.gameID, jobspec.WriteMeta{}, staged, nil,
						jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "Fresh scene."})
					return err
				})
			},
		},
		{
			name: "AddSwipe save", method: "AddSwipe",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.AddSwipe(ctx, env.gameID, env.msgID, nil, nil, "Retry.", nil, jobspec.CutFloor{NoCut: true})
				})
			},
		},
		{
			name: "AddSwipe staged entries", method: "SaveMemoryEntries",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				staged := []jobspec.MemoryChunk{{Entries: []story.NewMemoryEntry{entry(env.msgID)}}}
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.AddSwipe(ctx, env.gameID, env.msgID, staged, nil, "Retry.", nil, jobspec.CutFloor{NoCut: true})
				})
			},
		},
		{
			name: "AddSwipe staged card changes", method: "SaveCardChanges",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				staged := []jobspec.MemoryChunk{{CardChanges: []story.NewCardChange{cardChange(env.msgID)}}}
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.AddSwipe(ctx, env.gameID, env.msgID, staged, nil, "Retry.", nil, jobspec.CutFloor{NoCut: true})
				})
			},
		},
		{
			name: "AddEvent state", method: "SaveSwipeState",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				w := alphaWorld(t, env)
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.AddEvent(ctx, env.gameID, &w, nil, "A faint bell rings.", nil, jobspec.CutFloor{NoCut: true})
				})
			},
		},
		{
			name: "SaveMemory entries", method: "SaveMemoryEntries",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				target := jobspec.MemoryTarget{Message: env.msgID, SwipeIndex: activeSwipeIndex(t, env)}
				chunk := jobspec.MemoryChunk{LandAt: &target, Entries: []story.NewMemoryEntry{entry(env.msgID)}}
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.SaveMemory(ctx, env.gameID, chunk)
				})
			},
		},
		{
			name: "SaveMemory card changes", method: "SaveCardChanges",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				target := jobspec.MemoryTarget{Message: env.msgID, SwipeIndex: activeSwipeIndex(t, env)}
				chunk := jobspec.MemoryChunk{
					LandAt:      &target,
					Entries:     []story.NewMemoryEntry{entry(env.msgID)},
					CardChanges: []story.NewCardChange{cardChange(env.msgID)},
				}
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.SaveMemory(ctx, env.gameID, chunk)
				})
			},
		},
		{
			name: "SetFailure", method: "SetFailure",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.SetFailure(ctx, env.gameID, nil)
				})
			},
		},
		{
			name: "SetDock", method: "SetDock",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.SetDock(ctx, env.gameID, jobspec.Dock{})
				})
			},
		},
		{
			name: "DraftUse read after write", method: "TxStory", after: 1,
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				msgID, draftID := seedLastWithDraft(t, env, story.NewMessage{
					Kind: story.MessageNarration, Timestamp: storetest.BaseTime(),
					Swipe: story.NewSwipe{Text: "Original.", State: activeState(t, env)},
				}, "Draft text.")
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.DraftUse(ctx, env.gameID, msgID, draftID, nil)
				})
			},
		},
		{
			name: "DraftUse state", method: "SaveSwipeState",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				msgID, draftID := seedLastWithDraft(t, env, story.NewMessage{
					Kind: story.MessageNarration, Timestamp: storetest.BaseTime(),
					Swipe: story.NewSwipe{Text: "Original.", State: activeState(t, env)},
				}, "Draft text.")
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.DraftUse(ctx, env.gameID, msgID, draftID, nil)
				})
			},
		},
		{
			name: "AddChatRequest", method: "AddChatRequest",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					return tx.AddChatRequest(ctx, env.gameID, env.msgID, "Shorter.")
				})
			},
		},
		{
			name: "StoreDraft", method: "StoreDraft",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
					_, err := tx.AddChatRequest(env.msgID, "Shorter.")
					return err
				}); err != nil {
					t.Fatal(err)
				}
				return steps.Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
					_, err := tx.StoreDraft(ctx, env.gameID, env.msgID, "Draft.", nil)
					return err
				})
			},
		},
		{
			name: "RecordCall", method: "RecordCall",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				_, err := steps.Store().RecordCall(ctx, jobspec.CallRecord{
					Game: env.gameID, JobID: 1, Role: jobspec.RoleNarrator,
					Connection: "Mock", Model: "mock-1", Error: "refused", At: storetest.BaseTime(),
				})
				return err
			},
		},
		{
			name: "Delete", method: "DeleteGame",
			run: func(t *testing.T, env *bridgeEnv, steps *jobsteps.Steps) error {
				ctx := t.Context()
				return steps.Store().Delete(ctx, env.gameID)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newBridgeEnv(t, nil)
			store := &faultStore{Store: env.store, failMethod: tc.method, failAfter: tc.after, err: sentinel}
			steps := newSteps(env, store, storetest.NewClock(storetest.BaseTime()), nil)
			if err := tc.run(t, env, steps); !errors.Is(err, sentinel) {
				t.Fatalf("error = %v, want %v", err, sentinel)
			}
		})
	}
}

func seedLastWithDraft(t *testing.T, env *bridgeEnv, msg story.NewMessage, draftText string) (ident.MessageID, ident.DraftID) {
	t.Helper()
	ctx := t.Context()
	var msgID ident.MessageID
	var draftID ident.DraftID
	if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(msg)
		if err != nil {
			return err
		}
		msgID = ids[0]
		reqID, err := tx.AddChatRequest(msgID, "Shorter.")
		if err != nil {
			return err
		}
		draftID, err = tx.StoreDraft(msgID, reqID, draftText, nil)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return msgID, draftID
}

func TestDraftUseClearsStateAndRecordsLoreAndTrigger(t *testing.T) {
	t.Parallel()
	t.Run("clears event record", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		prev := activeState(t, env)
		prev.EventRecord = &story.EventRecord{TriggerKey: "omen", Repeat: false, Name: "Omen", Direction: "A bell."}
		if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
			return tx.SaveSwipeState(env.msgID, prev)
		}); err != nil {
			t.Fatal(err)
		}
		base := activeState(t, env)
		base.EventRecord = nil
		msgID, draftID := seedLastWithDraft(t, env, story.NewMessage{
			Kind: story.MessageNarration, Timestamp: storetest.BaseTime(),
			Swipe: story.NewSwipe{Text: "Original.", State: base},
		}, "Draft text.")
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.DraftUse(ctx, env.gameID, msgID, draftID, nil)
		})
		storetest.WantOK(t, "DraftUse clear event", err)
		if st := activeState(t, env); st.EventRecord != nil {
			t.Fatalf("DraftUse State.EventRecord = %+v, want nil", st.EventRecord)
		}
	})
	for _, tc := range []struct {
		name  string
		kind  story.MessageKind
		guide string
		imp   string
	}{
		{"guide", story.MessageNarration, "A faint bell rings.", ""},
		{"impersonate", story.MessageImpersonateInput, "", "A faint bell rings."},
	} {
		t.Run("direction lore "+tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			env := newBridgeEnv(t, nil)
			w := alphaWorld(t, env)
			prevID := appendMessage(t, env, story.NewMessage{
				Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(),
				Swipe: story.NewSwipe{Text: "Earlier scene.", State: activeState(t, env)},
			})
			base := activeState(t, env)
			msgID, draftID := seedLastWithDraft(t, env, story.NewMessage{
				Kind: tc.kind, Timestamp: storetest.BaseTime(),
				Swipe: story.NewSwipe{Text: "Original.", GuideDirection: tc.guide, ImpersonateDirection: tc.imp, State: base},
			}, "Quiet draft.")
			err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
				return tx.DraftUse(ctx, env.gameID, msgID, draftID, &w)
			})
			storetest.WantOK(t, "DraftUse direction lore", err)
			st := activeState(t, env)
			if got := st.LoadedEntries.Lore["bell-lore"]; got != prevID {
				t.Fatalf("bell-lore anchor = %d, want previous message %d (opening %d, draft message %d)", got, prevID, env.msgID, msgID)
			}
		})
	}
	t.Run("marks event trigger fired", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		base := activeState(t, env)
		record := &story.EventRecord{TriggerKey: "omen", Repeat: false, Name: "Omen", Direction: "A bell."}
		msgID, draftID := seedLastWithDraft(t, env, story.NewMessage{
			Kind: story.MessageEventNarration, Timestamp: storetest.BaseTime(),
			Swipe: story.NewSwipe{Text: "Original.", EventRecord: record, State: base},
		}, "Draft event.")
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.DraftUse(ctx, env.gameID, msgID, draftID, nil)
		})
		storetest.WantOK(t, "DraftUse event trigger", err)
		st := activeState(t, env)
		found := false
		for _, key := range st.FiredTriggers {
			if key == "omen" {
				found = true
			}
		}
		if !found {
			t.Fatalf("DraftUse event FiredTriggers = %v, want omen", st.FiredTriggers)
		}
	})
	t.Run("text lore at message", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		w := alphaWorld(t, env)
		base := activeState(t, env)
		msgID, draftID := seedLastWithDraft(t, env, story.NewMessage{
			Kind: story.MessageNarration, Timestamp: storetest.BaseTime(),
			Swipe: story.NewSwipe{Text: "Original.", State: base},
		}, "A faint bell rings.")
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.DraftUse(ctx, env.gameID, msgID, draftID, &w)
		})
		storetest.WantOK(t, "DraftUse text lore", err)
		st := activeState(t, env)
		if got := st.LoadedEntries.Lore["bell-lore"]; got != msgID {
			t.Fatalf("bell-lore anchor = %d, want draft message %d", got, msgID)
		}
	})
	t.Run("opening narration preserves StartPremise across AddSwipe and DraftUse", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		w := alphaWorld(t, env)
		w.Lorebook.Entries = append(w.Lorebook.Entries, world.LoreEntry{
			Key: "bell-lore", Name: "Bell", Text: "Old bell.", Mode: world.LoadKeyed, Keys: []string{"bell"},
		})
		w.Scenarios = []world.Scenario{{
			ID: "s1", Name: "S1", StartingRoomID: "yard", Text: "Opening yard.",
			StartPremise: "The bell hangs above.",
		}}
		w.Key = "alpha-prem"
		storetest.WantOK(t, "CreateWorld", env.store.CreateWorld(ctx, w.WorldMeta))
		storetest.WantOK(t, "SavePersona", storetest.SavePersona(ctx, env.store, world.Persona{Key: "p-prem", WorldKey: "alpha-prem", CardSheet: world.CardSheet{Name: "Hero"}}))
		gid, err := env.store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha-prem", PersonaKey: "p-prem", Name: "g-prem", DisplayName: "Prem", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		msgs, err := env.store.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		openID := msgs[0].ID

		storetest.WantOK(t, "AddSwipe opening", env.jstore.Update(ctx, gid, func(tx jobspec.Tx) error {
			return tx.AddSwipe(ctx, gid, openID, nil, &w, "Retried opening.", nil, jobspec.CutFloor{NoCut: true})
		}))
		msgs, err = env.store.Story(ctx, gid)
		storetest.WantOK(t, "Story after AddSwipe", err)
		retried := msgs[0].Swipes[1]
		if retried.StartPremise != "The bell hangs above." || retried.State.LoadedEntries.Lore["bell-lore"] != 0 {
			t.Fatalf("retried opening = %+v", retried)
		}

		var draftID ident.DraftID
		storetest.WantOK(t, "seed opening draft", env.store.Update(ctx, gid, func(tx ports.GameTx) error {
			reqID, e := tx.AddChatRequest(openID, "Rewrite")
			if e != nil {
				return e
			}
			draftID, e = tx.StoreDraft(openID, reqID, "Drafted opening.", nil)
			return e
		}))
		storetest.WantOK(t, "DraftUse opening", env.jstore.Update(ctx, gid, func(tx jobspec.Tx) error {
			return tx.DraftUse(ctx, gid, openID, draftID, &w)
		}))
		msgs, err = env.store.Story(ctx, gid)
		storetest.WantOK(t, "Story after DraftUse", err)
		drafted := msgs[0].Swipes[2]
		if drafted.StartPremise != "The bell hangs above." || drafted.State.LoadedEntries.Lore["bell-lore"] != 0 {
			t.Fatalf("drafted opening = %+v", drafted)
		}
	})
	t.Run("refused draft changes nothing", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		base := activeState(t, env)
		base.CurrentRoomID = "hall"
		base.FiredTriggers = []ident.TriggerKey{"kept"}
		var msgID ident.MessageID
		if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
			ids, err := tx.SaveText(story.NewMessage{
				Kind: story.MessageNarration, Timestamp: storetest.BaseTime(),
				Swipe: story.NewSwipe{Text: "Lived scene.", State: base},
			})
			if err != nil {
				return err
			}
			msgID = ids[0]
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.DraftUse(ctx, env.gameID, msgID, ident.DraftID(999999), nil)
		})
		if err == nil {
			t.Fatal("DraftUse of an unknown Draft returned nil")
		}
		st := activeState(t, env)
		if st.CurrentRoomID != "hall" || len(st.FiredTriggers) != 1 || st.FiredTriggers[0] != "kept" {
			t.Fatalf("refused DraftUse changed state: %+v", st)
		}
	})
}

func TestShowDraftTargetsTheChosenDraftAndRefusesUnknownOrOld(t *testing.T) {
	t.Parallel()
	seed := func(t *testing.T) (*bridgeEnv, ident.DraftID, ident.DraftID) {
		t.Helper()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		var oldDraft, lastSecond ident.DraftID
		if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
			req1, err := tx.AddChatRequest(env.msgID, "First.")
			if err != nil {
				return err
			}
			oldDraft, err = tx.StoreDraft(env.msgID, req1, "Old draft.", nil)
			if err != nil {
				return err
			}
			req2, err := tx.AddChatRequest(env.msgID, "Second.")
			if err != nil {
				return err
			}
			if _, err = tx.StoreDraft(env.msgID, req2, "Last first.", nil); err != nil {
				return err
			}
			lastSecond, err = tx.StoreDraft(env.msgID, req2, "Last second.", nil)
			if err != nil {
				return err
			}
			return tx.ShowDraft(env.msgID, req2, 0)
		}); err != nil {
			t.Fatal(err)
		}
		return env, oldDraft, lastSecond
	}

	t.Run("second draft of last request", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env, _, second := seed(t)
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.ShowDraft(ctx, env.gameID, env.msgID, second)
		})
		storetest.WantOK(t, "ShowDraft second", err)
		chats, err := env.store.RewriteChats(ctx, env.gid)
		storetest.WantOK(t, "RewriteChats", err)
		if got := chats[env.msgID].Requests[1].ShownDraft; got != 1 {
			t.Fatalf("ShownDraft = %d, want 1", got)
		}
	})
	t.Run("unknown draft is refused", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
			req, err := tx.AddChatRequest(env.msgID, "Only.")
			if err != nil {
				return err
			}
			if _, err = tx.StoreDraft(env.msgID, req, "First.", nil); err != nil {
				return err
			}
			_, err = tx.StoreDraft(env.msgID, req, "Second.", nil)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.ShowDraft(ctx, env.gameID, env.msgID, ident.DraftID(999999))
		})
		if !errors.Is(err, errtext.ErrNotFound) {
			t.Fatalf("ShowDraft unknown err = %v, want ErrNotFound", err)
		}
		chats, err := env.store.RewriteChats(ctx, env.gid)
		storetest.WantOK(t, "RewriteChats", err)
		if got := chats[env.msgID].Requests[0].ShownDraft; got != 1 {
			t.Fatalf("ShownDraft after unknown = %d, want 1", got)
		}
	})
	t.Run("draft of earlier request is refused and changes nothing", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env, oldDraft, _ := seed(t)
		chats, err := env.store.RewriteChats(ctx, env.gid)
		storetest.WantOK(t, "RewriteChats", err)
		if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
			return tx.ShowDraft(env.msgID, chats[env.msgID].Requests[1].ID, 1)
		}); err != nil {
			t.Fatal(err)
		}
		err = env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.ShowDraft(ctx, env.gameID, env.msgID, oldDraft)
		})
		if err == nil {
			t.Fatal("ShowDraft of earlier request returned nil")
		}
		chats, err = env.store.RewriteChats(ctx, env.gid)
		storetest.WantOK(t, "RewriteChats after", err)
		if got := chats[env.msgID].Requests[1].ShownDraft; got != 1 {
			t.Fatalf("last request ShownDraft = %d, want unchanged 1", got)
		}
	})
}

func TestSaveMemoryAssignsConsecutivePositionsAndDropsOutOfRangeCardChanges(t *testing.T) {
	t.Parallel()
	t.Run("positions on one swipe", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		chunk := jobspec.MemoryChunk{
			LandAt: &jobspec.MemoryTarget{Message: env.msgID, SwipeIndex: activeSwipeIndex(t, env)},
			Entries: []story.NewMemoryEntry{
				{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "one"},
				{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "two"},
			},
		}
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.SaveMemory(ctx, env.gameID, chunk)
		})
		storetest.WantOK(t, "SaveMemory", err)
		entries, err := env.store.MemoryEntries(ctx, env.gid)
		storetest.WantOK(t, "MemoryEntries", err)
		if len(entries) != 2 || entries[0].Position != 0 || entries[1].Position != 1 {
			t.Fatalf("entries = %+v, want Positions 0 and 1", entries)
		}
	})
	t.Run("card change outside uncovered entries", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		env := newBridgeEnv(t, nil)
		base := activeState(t, env)
		openSwipe := activeSwipeIndex(t, env)
		var secondID ident.MessageID
		if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
			ids, err := tx.SaveText(story.NewMessage{
				Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(),
				Swipe: story.NewSwipe{Text: "Second message.", State: base},
			})
			if err != nil {
				return err
			}
			secondID = ids[0]
			_, err = tx.SaveMemoryEntries(env.msgID, openSwipe, []story.NewMemoryEntry{
				{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "already stored"},
			})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		chunk := jobspec.MemoryChunk{
			LandAt: &jobspec.MemoryTarget{Message: env.msgID, SwipeIndex: openSwipe},
			Entries: []story.NewMemoryEntry{
				{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "overlap"},
				{FirstMessageID: secondID, LastMessageID: secondID, WhatHappened: "new scene"},
			},
			CardChanges: []story.NewCardChange{{
				Origin: story.OriginMemoryWriter, SourceMessageID: env.msgID,
				TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
				Field: story.FieldScenario, ReplacedText: "Archivist of the keep", NewText: "Sworn guard.",
			}},
		}
		err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.SaveMemory(ctx, env.gameID, chunk)
		})
		storetest.WantOK(t, "SaveMemory changes", err)
		changes, err := env.store.CardChanges(ctx, env.gid)
		storetest.WantOK(t, "CardChanges", err)
		if len(changes) != 0 {
			t.Fatalf("CardChanges = %+v, want none because the source lies outside the uncovered entries", changes)
		}
	})
}

func TestStoreAdapterReadCheckActiveRoomAndStoryHasText(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)

	// StoryHasText ignores out-of-range ActiveSwipeIndex without panicking.
	has, err := newSteps(env, &faultStore{Store: env.store, badSwipe: true}, env.clock, nil).Store().StoryHasText(ctx, env.gameID)
	storetest.WantOK(t, "StoryHasText(badSwipe)", err)
	if has {
		t.Fatal("StoryHasText with out-of-range swipe = true, want false")
	}

	// Read covers RecordStory, RecordDock, RecordSettings, RecordPersona, RecordPreset (ok + err).
	for _, rec := range []jobspec.Record{
		jobspec.RecordStory, jobspec.RecordDock, jobspec.RecordSettings,
		jobspec.RecordPersona, jobspec.RecordPreset, jobspec.RecordStartState,
	} {
		storetest.WantOK(t, "Read("+string(rec)+")", env.jstore.Read(ctx, env.gameID, rec))
	}

	boom := errors.New("boom")
	checkReadErr := func(name, failMethod string, rec, want jobspec.Record) {
		t.Helper()
		st := newSteps(env, &faultStore{Store: env.store, failMethod: failMethod, err: boom}, env.clock, nil).Store()
		err := st.Read(ctx, env.gameID, rec)
		var re *jobspec.ReadError
		if !errors.As(err, &re) || re.Record != want {
			t.Fatalf("%s: err = %v, want ReadError(%s)", name, err, want)
		}
	}
	checkReadErr("RecordStory", "Story", jobspec.RecordStory, jobspec.RecordStory)
	checkReadErr("RecordDock", "Dock", jobspec.RecordDock, jobspec.RecordDock)
	checkReadErr("RecordSettings", "Settings", jobspec.RecordSettings, jobspec.RecordSettings)
	checkReadErr("RecordPersona(game)", "Game", jobspec.RecordPersona, jobspec.RecordGame)
	checkReadErr("RecordPersona(persona)", "Persona", jobspec.RecordPersona, jobspec.RecordPersona)
	checkReadErr("RecordPreset(game)", "Game", jobspec.RecordPreset, jobspec.RecordGame)
	checkReadErr("RecordPreset(preset)", "Preset", jobspec.RecordPreset, jobspec.Record("preset sys-default"))

	// CheckActiveRoom with nil worldSnap checks Game and LoadWorld errors.
	if err := newSteps(env, &faultStore{Store: env.store, failMethod: "Game", err: boom}, env.clock, nil).Store().CheckActiveRoom(ctx, env.gameID, nil); err == nil {
		t.Fatal("CheckActiveRoom(gameErr) = nil, want error")
	}
	if err := newSteps(env, &faultStore{Store: env.store, failMethod: "World", err: boom}, env.clock, nil).Store().CheckActiveRoom(ctx, env.gameID, nil); err == nil {
		t.Fatal("CheckActiveRoom(worldErr) = nil, want error")
	}
}

func TestTransactionReadsGameAndSettingsAndPropagatesErrors(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)

	storetest.WantOK(t, "Update ok", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		g, err := tx.Game(ctx, env.gameID)
		if err != nil || g.ID != env.gameID {
			t.Fatalf("tx.Game = (%+v, %v)", g, err)
		}
		s, err := tx.Settings(ctx, env.gameID)
		if err != nil || s.Name == "" {
			t.Fatalf("tx.Settings = (%+v, %v)", s, err)
		}
		return nil
	}))

	boom := errors.New("tx game failed")
	err := newSteps(env, &faultStore{Store: env.store, failMethod: "TxGame", err: boom}, env.clock, nil).Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		if _, err := tx.Game(ctx, env.gameID); err == nil {
			t.Fatal("tx.Game expected error")
		}
		if _, err := tx.Settings(ctx, env.gameID); err == nil {
			t.Fatal("tx.Settings expected error")
		}
		return nil
	})
	storetest.WantOK(t, "Update err check", err)
}

func TestSaveTextGuideInputAndBaseCount(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w := alphaWorld(t, env)
	w.Lorebook.Entries = append(w.Lorebook.Entries, world.LoreEntry{
		Key: "silver_ring", Name: "Silver Ring", Text: "A ring.", Mode: world.LoadKeyed, Keys: []string{"silver"},
	})

	// KindInput + KindNarration with meta.Guide/meta.Impersonate: KindInput does not scan Guide/Impersonate.
	var inputID ident.MessageID
	storetest.WantOK(t, "SaveText(input+narr)", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		ids, err := tx.SaveText(ctx, env.gameID, jobspec.WriteMeta{Guide: "silver", Impersonate: "silver"}, nil, &w,
			jobspec.StoryEntry{Kind: jobspec.KindInput, Text: "I look around."},
			jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "The room is quiet."},
		)
		if err == nil {
			inputID = ids[0]
		}
		return err
	}))
	msgs, err := env.store.Story(ctx, env.gid)
	storetest.WantOK(t, "Story", err)
	for _, m := range msgs {
		if m.ID == inputID && len(m.Swipes[0].State.LoadedEntries.Lore) != 0 {
			t.Fatalf("KindInput wrongly loaded Guide/Impersonate lore: %+v", m.Swipes[0].State.LoadedEntries.Lore)
		}
	}

	// When state already has loaded lore and SaveText matches no new lore, SaveSwipeState is not called.
	storetest.WantOK(t, "SaveText(no new lore)", newSteps(env, &faultStore{
		Store: env.store, failMethod: "SaveSwipeState", err: errors.New("unexpected SaveSwipeState"),
	}, env.clock, nil).Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveText(ctx, env.gameID, jobspec.WriteMeta{}, nil, &w,
			jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "Nothing matches here."},
		)
		return err
	}))
}

func TestStoreDraftNoRequestAndEmptyRequestsError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)

	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.StoreDraft(ctx, env.gameID, env.msgID, "draft", nil)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "no rewrite request") {
		t.Fatalf("StoreDraft(no request) err = %v, want no rewrite request", err)
	}

	err = newSteps(env, &faultStore{
		Store:   env.store,
		txChats: map[ident.MessageID]story.RewriteChat{env.msgID: {Requests: nil}},
	}, env.clock, nil).Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.StoreDraft(ctx, env.gameID, env.msgID, "draft", nil)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "no rewrite request") {
		t.Fatalf("StoreDraft(empty requests) err = %v, want no rewrite request", err)
	}
}

func TestSaveMemoryHistoryCutBoundariesAndEmptyGuards(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	base := activeState(t, env)
	var m2, m3, m4, m5 ident.MessageID
	storetest.WantOK(t, "seed messages", env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(), Swipe: story.NewSwipe{Text: "2", State: base}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.BaseTime(), Swipe: story.NewSwipe{Text: "3", State: base}},
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(), Swipe: story.NewSwipe{Text: "4", State: base}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.BaseTime(), Swipe: story.NewSwipe{Text: "5", State: base}},
		)
		if err != nil {
			return err
		}
		m2, m3, m4, m5 = ids[0], ids[1], ids[2], ids[3]
		return nil
	}))
	swipeIdx := activeSwipeIndex(t, env)
	target := &jobspec.MemoryTarget{Message: m5, SwipeIndex: swipeIdx}

	// Without CardChanges or HistoryCuts, neither SaveCardChanges nor HistoryCuts is invoked.
	for _, method := range []string{"SaveCardChanges", "HistoryCuts"} {
		storetest.WantOK(t, "SaveMemory("+method+" guard)", newSteps(env, &faultStore{
			Store: env.store, failMethod: method, err: errors.New("unexpected " + method),
		}, env.clock, nil).Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
			return tx.SaveMemory(ctx, env.gameID, jobspec.MemoryChunk{
				LandAt:  target,
				Entries: []story.NewMemoryEntry{{FirstMessageID: env.msgID, LastMessageID: env.msgID, WhatHappened: "e1"}},
			})
		}))
	}

	// Save initial cut [m2, m3].
	storetest.WantOK(t, "SaveMemory(cut [m2,m3])", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.SaveMemory(ctx, env.gameID, jobspec.MemoryChunk{
			LandAt:      target,
			Entries:     []story.NewMemoryEntry{{FirstMessageID: m2, LastMessageID: m3, WhatHappened: "e2"}},
			HistoryCuts: []story.NewHistoryCutRecord{{FirstLeftMessageID: m2, LastLeftMessageID: m3}},
		})
	}))

	// Touching cuts [m3, m4] and [env.msgID, m2] overlap [m2, m3] and are dropped without saving new cuts.
	storetest.WantOK(t, "SaveMemory(all overlap)", newSteps(env, &faultStore{
		Store: env.store, failMethod: "SaveHistoryCuts", err: errors.New("unexpected SaveHistoryCuts"),
	}, env.clock, nil).Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.SaveMemory(ctx, env.gameID, jobspec.MemoryChunk{
			LandAt:  target,
			Entries: []story.NewMemoryEntry{{FirstMessageID: m4, LastMessageID: m4, WhatHappened: "e3"}},
			HistoryCuts: []story.NewHistoryCutRecord{
				{FirstLeftMessageID: m3, LastLeftMessageID: m4},
				{FirstLeftMessageID: env.msgID, LastLeftMessageID: m2},
			},
		})
	}))
	cuts, err := env.store.HistoryCuts(ctx, env.gid)
	storetest.WantOK(t, "HistoryCuts after overlap", err)
	if len(cuts) != 1 || cuts[0].FirstLeftMessageID != m2 || cuts[0].LastLeftMessageID != m3 {
		t.Fatalf("HistoryCuts after overlap = %+v, want only [m2,m3]", cuts)
	}

	// Disjoint cut [m4, m5] is saved alongside [m2, m3].
	storetest.WantOK(t, "SaveMemory(disjoint [m4,m5])", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.SaveMemory(ctx, env.gameID, jobspec.MemoryChunk{
			LandAt:      target,
			Entries:     []story.NewMemoryEntry{{FirstMessageID: m5, LastMessageID: m5, WhatHappened: "e4"}},
			HistoryCuts: []story.NewHistoryCutRecord{{FirstLeftMessageID: m4, LastLeftMessageID: m5}},
		})
	}))
	cuts, err = env.store.HistoryCuts(ctx, env.gid)
	storetest.WantOK(t, "HistoryCuts", err)
	if len(cuts) != 2 || cuts[1].FirstLeftMessageID != m4 || cuts[1].LastLeftMessageID != m5 {
		t.Fatalf("HistoryCuts = %+v, want [m2,m3] and [m4,m5]", cuts)
	}
}
