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
	storetest.WantOK(t, "PutImage 1", storetest.PutImage(ctx, orig, img1))
	storetest.WantOK(t, "PutImage 2", storetest.PutImage(ctx, orig, img2))

	customWorld := storetest.ShippedWorldAlpha()
	customWorld.Key = "custom_world"
	customWorld.Name = "Custom World"
	customWorld.DefaultRoomImage = world.UploadedImagePrefix + img1.Hash
	storetest.WantOK(t, "CreateWorld", storetest.CreateWorld(ctx, orig, customWorld.WorldMeta))
	storetest.WantOK(t, "UpdateWorld", orig.UpdateWorld(ctx, customWorld.Key, storetest.OnWorld(func(w *world.World) error {
		w.Triggers = customWorld.Triggers
		return nil
	})))

	customChar := world.Character{
		WorldKey: customWorld.Key,
		ID:       "char_custom",
		CardSheet: world.CardSheet{
			Name:          "Custom Char",
			ProfileImage:  world.UploadedImagePrefix + img2.Hash,
			HeadshotImage: world.UploadedImagePrefix + img1.Hash,
		},
	}
	storetest.WantOK(t, "SaveCharacter", storetest.SaveCharacter(ctx, orig, customChar))

	customPersona := world.Persona{
		Key:       "custom_free",
		CardSheet: world.CardSheet{Name: "Custom Free", HeadshotImage: world.UploadedImagePrefix + img2.Hash},
	}
	storetest.WantOK(t, "SavePersona", storetest.SavePersona(ctx, orig, customPersona))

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
	storetest.WantOK(t, "SetInitialGame 1", orig.SetInitialGame(ctx, gid1))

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
	if err := storetest.CreateWorld(ctx, restored, world.WorldMeta{Key: "beta", Name: "Beta"}); !errors.Is(err, errtext.ErrKeyReserved) {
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
	storetest.WantOK(t, "PutImage", storetest.PutImage(context.Background(), base, img))
	storetest.WantOK(t, "SavePersona", storetest.SavePersona(context.Background(), base, world.Persona{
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

	t.Run("missing_uploaded_image_is_restored", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		delete(snap.Images, img.Hash)
		snap.ImageHashes = nil
		restored, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap)
		storetest.WantOK(t, "OpenFromSnapshot", err)
		p, err := restored.Persona(context.Background(), "p_with_img")
		storetest.WantOK(t, "Persona", err)
		if p.HeadshotImage != world.UploadedImagePrefix+img.Hash {
			t.Fatalf("restored headshot = %q", p.HeadshotImage)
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

	t.Run("missing_initial_game_id_rejected", func(t *testing.T) {
		t.Parallel()
		snap, _ := base.Snapshot()
		snap.HasInitial = true
		snap.InitialGameID = 999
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

	t.Run("invalid_options_shipped_rejected", func(t *testing.T) {
		t.Parallel()
		badShipped := storetest.DefaultShipped()
		badShipped.DefaultSettings = settings.Settings{
			Slots: settings.ConnectionSlots{Narration: "missing"},
		}
		_, err := memstore.OpenFromSnapshot(memstore.Config{
			Options: ports.Options{Shipped: badShipped},
		}, memstore.Snapshot{})
		if err == nil {
			t.Fatal("expected error for invalid cfg.Options.Shipped")
		}
	})

	t.Run("validation_table", func(t *testing.T) {
		t.Parallel()

		richBase, err := memstore.OpenSnapshotStore(memstore.Config{Shipped: cache})
		storetest.WantOK(t, "OpenSnapshotStore richBase", err)
		richGame, err := richBase.CreateGame(context.Background(), story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "rich_g", DisplayName: "Rich G",
			Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame richBase", err)
		var narrID ident.MessageID
		storetest.WantOK(t, "Update richBase", richBase.Update(context.Background(), richGame, func(tx ports.GameTx) error {
			ids, err := tx.SaveText(
				story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "hi", State: storetest.SampleSwipeState("hall")}},
				story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "hello", State: storetest.SampleSwipeState("hall")}},
			)
			if err != nil {
				return err
			}
			narrID = ids[1]
			reqID, err := tx.AddChatRequest(narrID, "tone")
			if err != nil {
				return err
			}
			if _, err := tx.StoreDraft(narrID, reqID, "draft", nil); err != nil {
				return err
			}
			if _, err := tx.SaveMemoryEntries(narrID, 0, []story.NewMemoryEntry{{
				FirstMessageID: 1, LastMessageID: narrID, StoryTime: "Day", Place: "Hall", WhatHappened: "Met.",
			}}); err != nil {
				return err
			}
			if _, err := tx.SaveCardChanges(narrID, 0, []story.NewCardChange{{
				Origin: story.OriginMemoryWriter, SourceMessageID: narrID,
				TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
				Field: story.FieldSecrets, NewText: "Secret.",
			}}); err != nil {
				return err
			}
			if _, err := tx.SaveHistoryCuts(narrID, 0, []story.NewHistoryCutRecord{{
				FirstLeftMessageID: 1, LastLeftMessageID: ids[0],
			}}); err != nil {
				return err
			}
			return tx.SavePlayerChanges(story.NewPlayerChange{
				TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldDescription, NewText: "Edited", WorldText: "Orig",
			})
		}))

		validImg := storetest.MakeImage(world.ImagePNG, []byte("valid-img"))
		one := 1

		mutateGame := func(s *memstore.Snapshot, fn func(*memstore.GameSnapshot)) {
			g := s.Games[richGame]
			fn(&g)
			s.Games[richGame] = g
		}
		mutateChat := func(s *memstore.Snapshot, fn func(*story.RewriteChat)) {
			mutateGame(s, func(g *memstore.GameSnapshot) {
				k := memstore.RewriteChatKey{MessageID: narrID, SwipeIndex: 0}
				ch := g.Chats[k]
				fn(&ch)
				g.Chats[k] = ch
			})
		}

		type validationCase struct {
			name    string
			mutate  func(s *memstore.Snapshot)
			wantSub string
		}
		runGroup := func(group string, cases []validationCase) {
			t.Run(group, func(t *testing.T) {
				t.Parallel()
				for _, tc := range cases {
					t.Run(tc.name, func(t *testing.T) {
						t.Parallel()
						snap, _ := richBase.Snapshot()
						tc.mutate(&snap)
						_, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, snap)
						if err == nil {
							t.Fatalf("%s: expected error, got nil", tc.name)
						}
						if tc.wantSub == "" || !strings.Contains(err.Error(), tc.wantSub) {
							t.Fatalf("%s: error %q missing %q", tc.name, err.Error(), tc.wantSub)
						}
					})
				}
			})
		}

		runGroup("catalog_images_tombstones", []validationCase{
			{
				name: "image_empty_hash_key",
				mutate: func(s *memstore.Snapshot) {
					s.Images[""] = validImg
					s.ImageHashes = append(s.ImageHashes, "")
				},
				wantSub: "snapshot image hash mismatch",
			},
			{
				name: "image_hash_key_mismatch",
				mutate: func(s *memstore.Snapshot) {
					s.Images["wrong-key"] = validImg
					s.ImageHashes = append(s.ImageHashes, "wrong-key")
				},
				wantSub: "snapshot image hash mismatch",
			},
			{
				name: "tombstone_world_with_scope",
				mutate: func(s *memstore.Snapshot) {
					s.Tombstones = append(s.Tombstones, memstore.Tombstone{Kind: "world", Scope: "extra", ID: "alpha"})
				},
				wantSub: "invalid world tombstone",
			},
			{
				name: "tombstone_world_empty_id",
				mutate: func(s *memstore.Snapshot) {
					s.Tombstones = append(s.Tombstones, memstore.Tombstone{Kind: "world", Scope: "", ID: ""})
				},
				wantSub: "invalid world tombstone",
			},
			{
				name: "tombstone_character_empty_id",
				mutate: func(s *memstore.Snapshot) {
					s.Tombstones = append(s.Tombstones, memstore.Tombstone{Kind: "character", Scope: "alpha", ID: ""})
				},
				wantSub: "invalid character tombstone",
			},
			{
				name: "tombstone_character_empty_scope",
				mutate: func(s *memstore.Snapshot) {
					s.Tombstones = append(s.Tombstones, memstore.Tombstone{Kind: "character", Scope: "", ID: "aria"})
				},
				wantSub: "invalid character tombstone",
			},
			{
				name: "tombstone_persona_with_scope",
				mutate: func(s *memstore.Snapshot) {
					s.Tombstones = append(s.Tombstones, memstore.Tombstone{Kind: "persona", Scope: "alpha", ID: "traveler-free"})
				},
				wantSub: "invalid persona tombstone",
			},
			{
				name: "tombstone_persona_empty_id",
				mutate: func(s *memstore.Snapshot) {
					s.Tombstones = append(s.Tombstones, memstore.Tombstone{Kind: "persona", Scope: "", ID: ""})
				},
				wantSub: "invalid persona tombstone",
			},
			{
				name: "tombstone_persona_not_shipped",
				mutate: func(s *memstore.Snapshot) {
					s.Tombstones = append(s.Tombstones, memstore.Tombstone{Kind: "persona", Scope: "", ID: "custom_p"})
				},
				wantSub: "is not shipped",
			},
			{
				name: "char_empty_id",
				mutate: func(s *memstore.Snapshot) {
					s.Characters = append(s.Characters, world.Character{WorldKey: "alpha", ID: "", CardSheet: world.CardSheet{Name: "X"}})
				},
				wantSub: "needs a world key",
			},
			{
				name: "char_empty_world",
				mutate: func(s *memstore.Snapshot) {
					s.Characters = append(s.Characters, world.Character{WorldKey: "", ID: "c1", CardSheet: world.CardSheet{Name: "X"}})
				},
				wantSub: "needs a world key",
			},
			{
				name: "persona_missing_world",
				mutate: func(s *memstore.Snapshot) {
					s.Personas = append(s.Personas, world.Persona{Key: "p_bad_world", WorldKey: "missing_w", CardSheet: world.CardSheet{Name: "X"}})
				},
				wantSub: "missing_w",
			},
			{
				name: "preset_is_default_true",
				mutate: func(s *memstore.Snapshot) {
					s.Presets = append(s.Presets, preset.Preset{
						ID: "custom_def", Name: "Custom Def", Type: preset.System, Instructions: "x",
						AllowedModes: []world.NarratorMode{world.ModeNovel}, IsDefault: true,
					})
				},
				wantSub: "conflicts with default preset",
			},
			{
				name: "preset_conflicts_shipped_id",
				mutate: func(s *memstore.Snapshot) {
					s.Presets = append(s.Presets, preset.Preset{
						ID: "sys-default", Name: "Hijack", Type: preset.System, Instructions: "x",
						AllowedModes: []world.NarratorMode{world.ModeNovel}, IsDefault: false,
					})
				},
				wantSub: "conflicts with default preset",
			},
		})

		runGroup("seqs", []validationCase{
			{
				name:    "negative_seq_game",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Game = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "negative_seq_msg",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Msg = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "negative_seq_req",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Req = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "negative_seq_draft",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Draft = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "negative_seq_mem",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Mem = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "negative_seq_card",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Card = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "negative_seq_history_cut",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.HistoryCut = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "negative_seq_player_card",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.PlayerCard = -1 },
				wantSub: "non-negative",
			},
			{
				name:    "seq_game_below_max",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Game = richGame - 1 },
				wantSub: "below existing record IDs",
			},
			{
				name:    "seq_req_below_max",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Req = 0 },
				wantSub: "below existing record IDs",
			},
			{
				name:    "seq_draft_below_max",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Draft = 0 },
				wantSub: "below existing record IDs",
			},
			{
				name:    "seq_mem_below_max",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Mem = 0 },
				wantSub: "below existing record IDs",
			},
			{
				name:    "seq_card_below_max",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.Card = 0 },
				wantSub: "below existing record IDs",
			},
			{
				name:    "seq_history_cut_below_max",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.HistoryCut = 0 },
				wantSub: "below existing record IDs",
			},
			{
				name:    "seq_player_card_below_max",
				mutate:  func(s *memstore.Snapshot) { s.Seqs.PlayerCard = 0 },
				wantSub: "below existing record IDs",
			},
		})

		runGroup("games_messages_chats", []validationCase{
			{
				name: "inactive_with_nonzero_initial_game_id",
				mutate: func(s *memstore.Snapshot) {
					s.HasInitial = false
					s.InitialGameID = richGame
				},
				wantSub: "must be zero when has_active is false",
			},
			{
				name: "game_id_zero_matching_key",
				mutate: func(s *memstore.Snapshot) {
					g := s.Games[richGame]
					delete(s.Games, richGame)
					g.Game.ID = 0
					s.Games[0] = g
					s.HasInitial = false
					s.InitialGameID = 0
				},
				wantSub: "game id mismatch key=0 game.id=0",
			},
			{
				name: "game_id_mismatch",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Game.ID = richGame + 1 })
				},
				wantSub: "game id mismatch",
			},
			{
				name: "game_empty_name",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Game.Name = "   " })
				},
				wantSub: "needs non-empty name and display name",
			},
			{
				name: "game_empty_display_name",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Game.DisplayName = "   " })
				},
				wantSub: "needs non-empty name and display name",
			},
			{
				name: "message_duplicate_id_same_game_out_of_order",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Messages[1].ID = g.Messages[0].ID })
				},
				wantSub: "out of order",
			},
			{
				name: "message_empty_swipes",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Messages[0].Swipes = nil })
				},
				wantSub: "invalid swipes or active_swipe_index",
			},
			{
				name: "message_negative_active_swipe_index",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Messages[0].ActiveSwipeIndex = -1 })
				},
				wantSub: "invalid swipes or active_swipe_index",
			},
			{
				name: "message_active_swipe_index_at_len",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Messages[0].ActiveSwipeIndex = len(g.Messages[0].Swipes) })
				},
				wantSub: "invalid swipes or active_swipe_index",
			},
			{
				name: "chat_request_id_zero",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) { ch.Requests[0].ID = 0 })
				},
				wantSub: "invalid or duplicate request id",
			},
			{
				name: "chat_request_duplicate_id",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) {
						ch.Requests = append(ch.Requests, ch.Requests[0])
						ch.Requests[1].Drafts = nil
						ch.Requests[1].ShownDraft = -1
					})
				},
				wantSub: "invalid or duplicate request id",
			},
			{
				name: "chat_request_empty_drafts_shown_zero",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) {
						ch.Requests[0].Drafts = nil
						ch.Requests[0].ShownDraft = 0
					})
				},
				wantSub: "empty drafts with shown_draft 0",
			},
			{
				name: "chat_request_empty_drafts_shown_one",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) {
						ch.Requests[0].Drafts = nil
						ch.Requests[0].ShownDraft = 1
					})
				},
				wantSub: "empty drafts with shown_draft 1",
			},
			{
				name: "chat_request_nonempty_drafts_shown_neg",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) { ch.Requests[0].ShownDraft = -1 })
				},
				wantSub: "out-of-range shown_draft",
			},
			{
				name: "chat_request_nonempty_drafts_shown_at_len",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) { ch.Requests[0].ShownDraft = len(ch.Requests[0].Drafts) })
				},
				wantSub: "out-of-range shown_draft",
			},
			{
				name: "chat_draft_id_zero",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) { ch.Requests[0].Drafts[0].ID = 0 })
				},
				wantSub: "invalid or duplicate draft id",
			},
			{
				name: "chat_draft_duplicate_id",
				mutate: func(s *memstore.Snapshot) {
					mutateChat(s, func(ch *story.RewriteChat) {
						ch.Requests[0].Drafts = append(ch.Requests[0].Drafts, ch.Requests[0].Drafts[0])
					})
				},
				wantSub: "invalid or duplicate draft id",
			},
		})

		runGroup("records", []validationCase{
			{
				name: "memory_id_zero",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Memories[0].ID = 0 })
				},
				wantSub: "invalid or duplicate memory entry id",
			},
			{
				name: "memory_duplicate_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Memories = append(g.Memories, g.Memories[0]) })
				},
				wantSub: "invalid or duplicate memory entry id",
			},
			{
				name: "card_id_zero",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Cards[0].ID = 0 })
				},
				wantSub: "invalid or duplicate card change id",
			},
			{
				name: "card_duplicate_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Cards = append(g.Cards, g.Cards[0]) })
				},
				wantSub: "invalid or duplicate card change id",
			},
			{
				name: "card_wrong_game_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.Cards[0].GameID = richGame + 1 })
				},
				wantSub: "has invalid ownership",
			},
			{
				name: "card_nil_owning_message_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) {
						g.Cards[0].OwningMessageID = nil
						g.Cards[0].OwningSwipeIndex = &one
					})
				},
				wantSub: "has invalid ownership",
			},
			{
				name: "card_nil_owning_swipe_index",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) {
						g.Cards[0].OwningMessageID = &narrID
						g.Cards[0].OwningSwipeIndex = nil
					})
				},
				wantSub: "has invalid ownership",
			},
			{
				name: "history_cut_id_zero",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.HistoryCuts[0].ID = 0 })
				},
				wantSub: "invalid or duplicate history cut id",
			},
			{
				name: "history_cut_duplicate_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.HistoryCuts = append(g.HistoryCuts, g.HistoryCuts[0]) })
				},
				wantSub: "invalid or duplicate history cut id",
			},
			{
				name: "history_cut_wrong_game_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.HistoryCuts[0].GameID = richGame + 1 })
				},
				wantSub: "has invalid ownership",
			},
			{
				name: "history_cut_missing_swipe",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.HistoryCuts[0].OwningSwipeIndex = 99 })
				},
				wantSub: "has invalid ownership",
			},
			{
				name: "player_change_id_zero",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.PlayerChanges[0].ID = 0 })
				},
				wantSub: "invalid or duplicate player change id",
			},
			{
				name: "player_change_duplicate_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) {
						dup := g.PlayerChanges[0]
						dup.Field = story.FieldPersonality
						g.PlayerChanges = append(g.PlayerChanges, dup)
					})
				},
				wantSub: "invalid or duplicate player change id",
			},
			{
				name: "player_change_wrong_game_id",
				mutate: func(s *memstore.Snapshot) {
					mutateGame(s, func(g *memstore.GameSnapshot) { g.PlayerChanges[0].GameID = richGame + 1 })
				},
				wantSub: "has game_id",
			},
		})
	})

	t.Run("multi_item_byte_accounting_enforces_cap", func(t *testing.T) {
		t.Parallel()
		big := strings.Repeat("x", 2000)

		checkCap := func(name string, build func(st *memstore.Store)) {
			t.Helper()
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				st, err := memstore.OpenSnapshotStore(memstore.Config{Shipped: cache})
				storetest.WantOK(t, "OpenSnapshotStore", err)
				build(st)
				snap, _ := st.Snapshot()
				if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache, MaxBytes: 3500}, snap); !errors.Is(err, ports.ErrStorageLimit) {
					t.Fatalf("%s: got %v, want ErrStorageLimit", name, err)
				}
			})
		}

		checkCap("images", func(st *memstore.Store) {
			ctx := context.Background()
			i1 := storetest.MakeImage(world.ImagePNG, []byte(strings.Repeat("a", 2000)))
			i2 := storetest.MakeImage(world.ImagePNG, []byte(strings.Repeat("b", 2000)))
			storetest.WantOK(t, "PutImage 1", storetest.PutImage(ctx, st, i1))
			storetest.WantOK(t, "PutImage 2", storetest.PutImage(ctx, st, i2))
			storetest.WantOK(t, "SavePersona 1", st.SavePersona(ctx, world.Persona{Key: "p1", CardSheet: world.CardSheet{Name: "P1", HeadshotImage: world.UploadedImagePrefix + i1.Hash}}))
			storetest.WantOK(t, "SavePersona 2", st.SavePersona(ctx, world.Persona{Key: "p2", CardSheet: world.CardSheet{Name: "P2", HeadshotImage: world.UploadedImagePrefix + i2.Hash}}))
		})

		checkCap("worlds", func(st *memstore.Store) {
			ctx := context.Background()
			w1 := storetest.ShippedWorldAlpha().WorldMeta
			w1.Key, w1.Name, w1.Description = "w1", "W1", big
			w2 := storetest.ShippedWorldAlpha().WorldMeta
			w2.Key, w2.Name, w2.Description = "w2", "W2", big
			storetest.WantOK(t, "CreateWorld 1", storetest.CreateWorld(ctx, st, w1))
			storetest.WantOK(t, "CreateWorld 2", storetest.CreateWorld(ctx, st, w2))
		})

		checkCap("characters", func(st *memstore.Store) {
			ctx := context.Background()
			storetest.WantOK(t, "SaveCharacter 1", storetest.SaveCharacter(ctx, st, world.Character{WorldKey: "alpha", ID: "c1", CardSheet: world.CardSheet{Name: "C1", Description: big}}))
			storetest.WantOK(t, "SaveCharacter 2", storetest.SaveCharacter(ctx, st, world.Character{WorldKey: "alpha", ID: "c2", CardSheet: world.CardSheet{Name: "C2", Description: big}}))
		})

		checkCap("personas", func(st *memstore.Store) {
			ctx := context.Background()
			storetest.WantOK(t, "SavePersona 1", st.SavePersona(ctx, world.Persona{Key: "p1", CardSheet: world.CardSheet{Name: "P1", Description: big}}))
			storetest.WantOK(t, "SavePersona 2", st.SavePersona(ctx, world.Persona{Key: "p2", CardSheet: world.CardSheet{Name: "P2", Description: big}}))
		})

		checkCap("presets", func(st *memstore.Store) {
			ctx := context.Background()
			storetest.WantOK(t, "SavePreset 1", st.SavePreset(ctx, preset.Preset{ID: "pr1", Name: "PR1", Type: preset.System, Instructions: big, AllowedModes: []world.NarratorMode{world.ModeNovel}}))
			storetest.WantOK(t, "SavePreset 2", st.SavePreset(ctx, preset.Preset{ID: "pr2", Name: "PR2", Type: preset.System, Instructions: big, AllowedModes: []world.NarratorMode{world.ModeNovel}}))
		})

		checkCap("games", func(st *memstore.Store) {
			ctx := context.Background()
			for _, name := range []string{"g1", "g2"} {
				g, err := st.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: name, DisplayName: name, Settings: storetest.SampleGameSettings()})
				storetest.WantOK(t, "CreateGame "+name, err)
				storetest.WantOK(t, "Update "+name, st.Update(ctx, g, func(tx ports.GameTx) error {
					_, err := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: big, State: storetest.SampleSwipeState("hall")}})
					return err
				}))
			}
		})
	})
}

func TestSnapshotEmptyOrderingIsolationAndClock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cache, err := memstore.PrepareShipped(storetest.DefaultShipped())
	storetest.WantOK(t, "PrepareShipped", err)

	empty, err := memstore.OpenSnapshotStore(memstore.Config{Shipped: cache})
	storetest.WantOK(t, "OpenSnapshotStore empty", err)
	emptySnap, emptyVer := empty.Snapshot()
	if emptyVer != 0 || emptySnap.HasInitial || emptySnap.InitialGameID != 0 {
		t.Fatalf("unexpected empty snapshot header: ver=%d hasInitial=%v initial=%d", emptyVer, emptySnap.HasInitial, emptySnap.InitialGameID)
	}
	if emptySnap.Worlds != nil || emptySnap.Characters != nil || emptySnap.Personas != nil ||
		emptySnap.Presets != nil || emptySnap.Tombstones != nil || emptySnap.ImageHashes != nil {
		t.Fatalf("expected nil slices in empty snapshot, got %+v", emptySnap)
	}
	if _, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: cache}, emptySnap); err != nil {
		t.Fatalf("OpenFromSnapshot(empty) failed: %v", err)
	}

	clock := storetest.NewClock(storetest.BaseTime())
	orig, err := memstore.OpenSnapshotStore(memstore.Config{
		Options: ports.Options{Clock: clock.Now},
		Shipped: cache,
	})
	storetest.WantOK(t, "OpenSnapshotStore orig", err)

	for _, wk := range []ident.WorldKey{"w_b", "w_a"} {
		w := storetest.ShippedWorldAlpha()
		w.Key = wk
		w.Name = "World " + string(wk)
		storetest.WantOK(t, "CreateWorld", storetest.CreateWorld(ctx, orig, w.WorldMeta))
	}
	for _, ch := range []struct {
		wk ident.WorldKey
		id ident.CharacterID
	}{
		{"w_b", "c_a"},
		{"w_a", "c_b"},
		{"w_a", "c_a"},
	} {
		storetest.WantOK(t, "SaveCharacter", storetest.SaveCharacter(ctx, orig, world.Character{
			WorldKey: ch.wk, ID: ch.id, CardSheet: world.CardSheet{Name: string(ch.id)},
		}))
	}
	storetest.WantOK(t, "SavePersona world", storetest.SavePersona(ctx, orig, world.Persona{
		Key: "p_b", WorldKey: "w_a", CardSheet: world.CardSheet{Name: "PB"},
	}))
	storetest.WantOK(t, "SavePersona free", storetest.SavePersona(ctx, orig, world.Persona{
		Key: "p_a", CardSheet: world.CardSheet{Name: "PA"},
	}))
	for _, pid := range []ident.PresetID{"pr_b", "pr_a"} {
		storetest.WantOK(t, "SavePreset", orig.SavePreset(ctx, preset.Preset{
			ID: pid, Name: string(pid), Type: preset.System, Instructions: "x",
			AllowedModes: []world.NarratorMode{world.ModeNovel},
		}))
	}
	storetest.WantOK(t, "DeleteCharacter beta/aria", storetest.DeleteCharacter(ctx, orig, "beta", "aria"))
	storetest.WantOK(t, "DeleteCharacter alpha/bram", storetest.DeleteCharacter(ctx, orig, "alpha", "bram"))
	storetest.WantOK(t, "DeleteCharacter alpha/aria", storetest.DeleteCharacter(ctx, orig, "alpha", "aria"))
	storetest.WantOK(t, "DeletePersona traveler-free", storetest.DeletePersona(ctx, orig, "traveler-free"))
	storetest.WantOK(t, "DeleteWorld beta", orig.DeleteWorld(ctx, "beta"))

	gid, err := orig.CreateGame(ctx, story.NewGame{
		WorldKey: "w_a", PersonaKey: "p_b", Name: "plain_g", DisplayName: "Plain G",
		Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)
	storetest.WantOK(t, "Update plain_g", orig.Update(ctx, gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "open", State: storetest.SampleSwipeState("hall")}})
		if err != nil {
			return err
		}
		_, err = tx.AddChatRequest(ids[0], "empty request")
		return err
	}))

	snap, _ := orig.Snapshot()
	if snap.Worlds[0].Key != "w_a" || snap.Worlds[1].Key != "w_b" {
		t.Fatalf("Worlds unsorted: %+v", snap.Worlds)
	}
	if snap.Characters[0].WorldKey != "w_a" || snap.Characters[0].ID != "c_a" ||
		snap.Characters[1].ID != "c_b" || snap.Characters[2].WorldKey != "w_b" {
		t.Fatalf("Characters unsorted: %+v", snap.Characters)
	}
	if snap.Personas[0].Key != "p_a" || snap.Personas[1].Key != "p_b" {
		t.Fatalf("Personas unsorted: %+v", snap.Personas)
	}
	if snap.Presets[0].ID != "pr_a" || snap.Presets[1].ID != "pr_b" {
		t.Fatalf("Presets unsorted: %+v", snap.Presets)
	}
	wantTombs := []memstore.Tombstone{
		{Kind: "character", Scope: "alpha", ID: "aria"},
		{Kind: "character", Scope: "alpha", ID: "bram"},
		{Kind: "character", Scope: "beta", ID: "aria"},
		{Kind: "persona", Scope: "", ID: "traveler-free"},
		{Kind: "world", Scope: "", ID: "beta"},
	}
	if !reflect.DeepEqual(snap.Tombstones, wantTombs) {
		t.Fatalf("Tombstones = %+v, want %+v", snap.Tombstones, wantTombs)
	}
	gs := snap.Games[gid]
	if gs.Memories != nil || gs.Cards != nil || gs.HistoryCuts != nil || gs.PlayerChanges != nil {
		t.Fatalf("expected nil empty game slices, got mem=%v card=%v cut=%v pc=%v",
			gs.Memories, gs.Cards, gs.HistoryCuts, gs.PlayerChanges)
	}

	clock.Advance(2 * time.Hour)
	restored, err := memstore.OpenFromSnapshot(memstore.Config{
		Options: ports.Options{Clock: clock.Now},
		Shipped: cache,
	}, snap)
	storetest.WantOK(t, "OpenFromSnapshot", err)
	newGID, err := restored.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "clock_g", DisplayName: "Clock G",
		Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame after restore", err)
	newGame, err := restored.Game(ctx, newGID)
	storetest.WantOK(t, "Game after restore", err)
	if !newGame.CreatedAt.Equal(clock.Now()) {
		t.Fatalf("CreatedAt = %v, want fixed clock %v", newGame.CreatedAt, clock.Now())
	}
}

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

}
