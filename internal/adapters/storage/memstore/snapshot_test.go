package memstore_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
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

func TestSnapshotAndOpenFromSnapshotRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	shipped := storetest.DefaultShipped()
	cache, err := memstore.PrepareShipped(shipped)
	storetest.WantOK(t, "PrepareShipped", err)

	clock := storetest.NewClock(storetest.BaseTime())
	var commits int
	orig, err := memstore.OpenSnapshotStore(memstore.Config{
		Options: ports.Options{
			Clock:    clock.Now,
			OnCommit: func() { commits++ },
		},
		Shipped: cache,
	})
	storetest.WantOK(t, "OpenSnapshotStore", err)

	img1 := storetest.MakeImage(world.ImagePNG, []byte("png-1"))
	img2 := storetest.MakeImage(world.ImageJPEG, []byte("jpg-2"))
	storetest.WantOK(t, "PutImage 1", orig.PutImage(ctx, img1))
	storetest.WantOK(t, "PutImage 2", orig.PutImage(ctx, img2))

	customWorld := storetest.ShippedWorldAlpha()
	customWorld.Key = "custom_world"
	customWorld.Name = "Custom World"
	customWorld.DefaultRoomImage = world.UploadedImagePrefix + img1.Hash
	storetest.WantOK(t, "CreateWorld", orig.CreateWorld(ctx, customWorld.WorldMeta))
	storetest.WantOK(t, "UpdateWorld", orig.UpdateWorld(ctx, customWorld.Key, func(w *world.World) error {
		w.Triggers = customWorld.Triggers
		return nil
	}))

	customChar := world.Character{
		WorldKey: customWorld.Key,
		ID:       "char_custom",
		CardSheet: world.CardSheet{
			Name:          "Custom Char",
			ProfileImage:  world.UploadedImagePrefix + img2.Hash,
			HeadshotImage: world.UploadedImagePrefix + img1.Hash,
		},
	}
	storetest.WantOK(t, "SaveCharacter", orig.SaveCharacter(ctx, customChar))

	customPersona := world.Persona{
		Key:       "custom_free",
		CardSheet: world.CardSheet{Name: "Custom Free", HeadshotImage: world.UploadedImagePrefix + img2.Hash},
	}
	storetest.WantOK(t, "SavePersona", orig.SavePersona(ctx, customPersona))

	customPreset := preset.Preset{
		ID:           "custom_sys",
		Name:         "Custom System",
		Type:         preset.System,
		Role:         "Narrator",
		Instructions: "Write clearly.",
		AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
	}
	storetest.WantOK(t, "SavePreset", orig.SavePreset(ctx, customPreset))

	cfg, err := orig.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	cfg.Connections = append(cfg.Connections, settings.Connection{
		ID: "visitor_conn", Name: "Visitor OpenRouter", Provider: settings.ProviderOpenRouter,
		Model: "gpt-4o-mini", APIKey: "sk-secret-visitor-key",
	})
	cfg.Slots.Narration = "visitor_conn"
	storetest.WantOK(t, "SaveSettings", orig.SaveSettings(ctx, cfg))
	storetest.WantOK(t, "SetModeDefault", orig.SetModeDefault(ctx, world.ModeNovel, customPreset.ID))

	storetest.WantOK(t, "DeleteWorld beta", orig.DeleteWorld(ctx, "beta"))

	clock.Advance(time.Minute)
	gs := storetest.SampleGameSettings()
	gs.Presets.System = customPreset.ID
	gid1, err := orig.CreateGame(ctx, story.NewGame{
		WorldKey:    customWorld.Key,
		PersonaKey:  customPersona.Key,
		Name:        "game_one",
		DisplayName: "Game One",
		Settings:    gs,
	})
	storetest.WantOK(t, "CreateGame 1", err)

	clock.Advance(time.Minute)
	gid2, err := orig.CreateGame(ctx, story.NewGame{
		WorldKey:    "alpha",
		PersonaKey:  "hero-alpha",
		Name:        "game_two",
		DisplayName: "Game Two",
		Settings:    storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame 2", err)
	storetest.WantOK(t, "SetActiveGame 1", orig.SetActiveGame(ctx, gid1))

	storetest.WantOK(t, "Update game 1", orig.Update(ctx, gid1, func(tx ports.GameTx) error {
		clock.Advance(time.Second)
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "look", State: storetest.SampleSwipeState("hall")}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "You see dust.", State: storetest.SampleSwipeState("hall")}},
		)
		if err != nil {
			return err
		}
		if err := tx.EditMessage(ids[1], "You see silver dust."); err != nil {
			return err
		}
		reqID, err := tx.AddChatRequest(ids[1], "Make it moody.")
		if err != nil {
			return err
		}
		draftID, err := tx.StoreDraft(ids[1], reqID, "Dim silver dust.", nil)
		if err != nil {
			return err
		}
		if _, err := tx.UseDraft(ids[1], draftID); err != nil {
			return err
		}
		if _, err := tx.SaveMemoryEntries(ids[1], 1, []story.NewMemoryEntry{{
			FirstMessageID: 1, LastMessageID: ids[1], StoryTime: "Evening", Place: "Hall",
			TookPart: []string{"Custom Free"}, Others: []string{"Custom Char"}, WhatHappened: "Entered.", Position: 0,
		}}); err != nil {
			return err
		}
		ccIDs, err := tx.SaveCardChanges(ids[1], 1, []story.NewCardChange{{
			Origin: story.OriginMemoryWriter, SourceMessageID: ids[1],
			TargetKind: story.CardCharacter, TargetID: customChar.ID, TargetName: customChar.Name,
			Field: story.FieldSecrets, ReplacedText: "", NewText: "Holds a key.",
		}})
		if err != nil {
			return err
		}
		if err := tx.SetCardChangeUndone(ccIDs[0], true); err != nil {
			return err
		}
		if _, err := tx.SaveHistoryCuts(ids[1], 1, []story.NewHistoryCutRecord{{
			FirstLeftMessageID: 1, LastLeftMessageID: ids[0],
			DroppedLoreIDs: []ident.LoreKey{"l1"}, DroppedCharacterIDs: []ident.CharacterID{customChar.ID},
		}}); err != nil {
			return err
		}
		if err := tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardCharacter, TargetID: customChar.ID,
			Field: story.FieldDescription, NewText: "Edited desc", WorldText: "World desc",
		}); err != nil {
			return err
		}
		return tx.SetDock(story.Dock{Offered: []string{"Inspect dust"}})
	}))

	_, err = orig.RecordCall(ctx, story.LLMMessage{
		GameID: &gid1, Role: failure.Narrator, Kind: story.CallNarration,
		ConnectionName: "Visitor OpenRouter", Provider: settings.ProviderOpenRouter, Model: "gpt-4o-mini",
		RawRequest: []byte(`{"secret":"prompt"}`), RawResponse: []byte(`{"reply":"hi"}`),
	})
	storetest.WantOK(t, "RecordCall", err)

	snap, ver := orig.Snapshot()
	if ver == 0 || ver != orig.DataVersion() {
		t.Fatalf("Snapshot version = %d, DataVersion = %d, want matching > 0", ver, orig.DataVersion())
	}
	snapCopy, _ := orig.Snapshot()
	snapCopy.Worlds[0].Name = "Mutated Caller"
	snapCopy.Images[img1.Hash].Data[0] ^= 0xff

	var restoreCommits int
	restored, err := memstore.OpenFromSnapshot(memstore.Config{
		Options: ports.Options{
			Clock:    clock.Now,
			OnCommit: func() { restoreCommits++ },
		},
		Shipped:                 cache,
		ForceStopStoringPrompts: true,
	}, snap)
	storetest.WantOK(t, "OpenFromSnapshot", err)
	if restoreCommits != 0 {
		t.Fatalf("OpenFromSnapshot fired OnCommit %d times, want 0", restoreCommits)
	}
	if restored.DataVersion() != 0 {
		t.Fatalf("OpenFromSnapshot DataVersion = %d, want 0", restored.DataVersion())
	}

	restoredCfg, err := restored.Settings(ctx)
	storetest.WantOK(t, "restored.Settings", err)
	if !restoredCfg.StopStoringPrompts {
		t.Fatal("expected ForceStopStoringPrompts to set StopStoringPrompts=true")
	}
	if c, ok := restoredCfg.Connection("visitor_conn"); !ok || c.APIKey != "sk-secret-visitor-key" {
		t.Fatalf("restored Connection APIKey lost: %+v, ok=%v", c, ok)
	}

	snap.Settings.StopStoringPrompts = true
	gotSnap, gotVer := restored.Snapshot()
	if gotVer != 0 {
		t.Fatalf("restored Snapshot version = %d, want 0", gotVer)
	}
	if !reflect.DeepEqual(gotSnap, snap) {
		t.Fatalf("restored snapshot mismatch:\ngot:  %+v\nwant: %+v", gotSnap, snap)
	}

	if _, err := restored.World(ctx, "beta"); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("deleted shipped world beta visible after restore: %v", err)
	}
	if err := restored.CreateWorld(ctx, world.WorldMeta{Key: "beta", Name: "Beta"}); !errors.Is(err, errtext.ErrKeyReserved) {
		t.Fatalf("expected ErrKeyReserved for tombstoned world beta, got %v", err)
	}

	if llmMsgs, err := restored.ListAllLLMMessages(ctx); err != nil || len(llmMsgs) != 0 {
		t.Fatalf("expected 0 LLM messages after restore, got %d, err=%v", len(llmMsgs), err)
	}

	gid3, err := restored.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "game_three", DisplayName: "Game Three",
		Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame 3 after restore", err)
	if gid3 <= gid2 {
		t.Fatalf("CreateGame 3 id = %d, want > %d", gid3, gid2)
	}
	if err := restored.Update(ctx, gid1, func(tx ports.GameTx) error {
		nextIDs, err := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "next", State: storetest.SampleSwipeState("hall")}})
		if err != nil {
			return err
		}
		if nextIDs[0] <= snap.Seqs.Msg {
			t.Fatalf("next message ID %d <= previous seq %d", nextIDs[0], snap.Seqs.Msg)
		}
		return nil
	}); err != nil {
		t.Fatalf("Update game 1 after restore: %v", err)
	}
	_ = commits
}

func TestOpenFromSnapshotValidatesAndEnforcesByteCap(t *testing.T) {
	t.Parallel()

	shipped := storetest.DefaultShipped()
	cache, err := memstore.PrepareShipped(shipped)
	storetest.WantOK(t, "PrepareShipped", err)

	base, err := memstore.OpenSnapshotStore(memstore.Config{Shipped: cache})
	storetest.WantOK(t, "OpenSnapshotStore", err)
	img := storetest.MakeImage(world.ImagePNG, []byte("portrait-payload-for-cap-test"))
	storetest.WantOK(t, "PutImage", base.PutImage(context.Background(), img))
	storetest.WantOK(t, "SavePersona", base.SavePersona(context.Background(), world.Persona{
		Key: "p_with_img", CardSheet: world.CardSheet{Name: "P", HeadshotImage: world.UploadedImagePrefix + img.Hash},
	}))
	gid, err := base.CreateGame(context.Background(), story.NewGame{
		WorldKey: "alpha", PersonaKey: "p_with_img", Name: "g1", DisplayName: "G1",
		Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)

	t.Run("over_max_bytes_returns_storage_limit", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		_, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache, MaxBytes: 128}, snap)
		if !errors.Is(err, ports.ErrStorageLimit) {
			t.Fatalf("got %v, want ErrStorageLimit", err)
		}
	})

	t.Run("missing_uploaded_image_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		delete(snap.Images, img.Hash)
		snap.ImageHashes = nil
		if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap); !errors.Is(err, ports.ErrUnknownImage) {
			t.Fatalf("got %v, want ErrUnknownImage", err)
		}
	})

	t.Run("missing_world_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		g := snap.Games[gid]
		g.Game.WorldKey = "no_such_world"
		snap.Games[gid] = g
		if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap); !errors.Is(err, errtext.ErrNotFound) {
			t.Fatalf("got %v, want ErrNotFound", err)
		}
	})

	t.Run("mismatched_persona_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		g := snap.Games[gid]
		g.Game.WorldKey = "beta"
		g.Game.PersonaKey = "hero-alpha"
		snap.Games[gid] = g
		if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap); !errors.Is(err, ports.ErrPersonaMismatch) {
			t.Fatalf("got %v, want ErrPersonaMismatch", err)
		}
	})

	t.Run("missing_active_id_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		snap.HasActive = true
		snap.ActiveID = 999
		if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("got %v, want ErrInvalidInput", err)
		}
	})

	t.Run("seqs_below_existing_id_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		snap.Seqs.Msg = 0
		if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("got %v, want ErrInvalidInput", err)
		}
	})

	t.Run("bad_mode_default_preset_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		b := snap.Settings.ModeDefaults[world.ModeNovel]
		b.System = "missing_preset"
		snap.Settings.ModeDefaults[world.ModeNovel] = b
		if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap); !errors.Is(err, errtext.ErrNotFound) {
			t.Fatalf("got %v, want ErrNotFound", err)
		}
	})

	t.Run("bad_game_preset_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		g := snap.Games[gid]
		g.Game.Settings.Presets.System = "missing_game_preset"
		snap.Games[gid] = g
		if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap); !errors.Is(err, errtext.ErrNotFound) {
			t.Fatalf("got %v, want ErrNotFound", err)
		}
	})
}

// [docs/specs/settings.md] SCENARIO: 72
func TestRestoredSnapshotFollowsInitialConnectionRule(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shipped := storetest.DefaultShipped()
	cache, err := memstore.PrepareShipped(shipped)
	storetest.WantOK(t, "PrepareShipped", err)

	t.Run("zero_connections_take_source", func(t *testing.T) {
		t.Parallel()
		snap := memstore.Snapshot{
			HasSettings: true,
			Settings: settings.Settings{
				TextCheck: settings.TextCheck{Mode: settings.TextCheckGrammar},
			},
		}
		st, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap)
		storetest.WantOK(t, "OpenFromSnapshot", err)
		defer func() { _ = st.Close() }()
		got, err := st.Settings(ctx)
		storetest.WantOK(t, "Settings", err)
		if len(got.Connections) != 2 || got.Connections[0].ID != "conn-main" || got.Connections[1].ID != "conn-aux" {
			t.Fatalf("Connections = %+v, want source Connections", got.Connections)
		}
		if got.Slots.Narration != "conn-main" || got.Slots.Quantifier != "conn-main" {
			t.Fatalf("Slots = %+v, want source slots", got.Slots)
		}
		if got.TextCheck.Mode != settings.TextCheckGrammar {
			t.Fatalf("TextCheck = %+v, want snapshot grammar mode", got.TextCheck)
		}
	})

	t.Run("existing_connections_unchanged", func(t *testing.T) {
		t.Parallel()
		snap := memstore.Snapshot{
			HasSettings: true,
			Settings: settings.Settings{
				Connections: []settings.Connection{{ID: "visitor", Name: "Visitor", Provider: settings.ProviderMock, Model: "m"}},
				Slots:       settings.ConnectionSlots{Narration: "visitor", Quantifier: "visitor"},
			},
		}
		st, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap)
		storetest.WantOK(t, "OpenFromSnapshot", err)
		defer func() { _ = st.Close() }()
		got, err := st.Settings(ctx)
		storetest.WantOK(t, "Settings", err)
		if len(got.Connections) != 1 || got.Connections[0].ID != "visitor" {
			t.Fatalf("Connections = %+v, want snapshot visitor", got.Connections)
		}
		if got.Slots.Narration != "visitor" || got.Slots.Quantifier != "visitor" {
			t.Fatalf("Slots = %+v, want snapshot visitor slots", got.Slots)
		}
	})

	t.Run("missing_slot_rejected", func(t *testing.T) {
		t.Parallel()
		snap := memstore.Snapshot{
			HasSettings: true,
			Settings: settings.Settings{
				Slots: settings.ConnectionSlots{Narration: "ghost"},
			},
		}
		_, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap)
		if err == nil || !strings.Contains(err.Error(), `narration connection "ghost"`) {
			t.Fatalf("OpenFromSnapshot error = %v, want narration connection ghost", err)
		}
	})
}
