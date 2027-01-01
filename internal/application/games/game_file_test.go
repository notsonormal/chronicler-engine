package games_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

type staticReaderStub struct {
	data map[string][]byte
	err  error
}

func (r staticReaderStub) ReadStaticImage(storedPath string) ([]byte, bool, error) {
	if r.err != nil {
		return nil, false, r.err
	}
	b, ok := r.data[storedPath]
	return b, ok, nil
}

type gameFileStoreStub struct {
	ports.Store
	onGameFileRecords func(ports.GameFileRecords) ports.GameFileRecords
	onImportGame      func(ports.GameImport) (ident.GameID, error, bool)
	presetsErr        error
}

func (s *gameFileStoreStub) GameFileRecords(ctx context.Context, id ident.GameID) (ports.GameFileRecords, error) {
	rec, err := s.Store.GameFileRecords(ctx, id)
	if err != nil {
		return rec, err
	}
	if s.onGameFileRecords != nil {
		rec = s.onGameFileRecords(rec)
	}
	return rec, nil
}

func (s *gameFileStoreStub) ImportGame(ctx context.Context, imp ports.GameImport) (ident.GameID, error) {
	if s.onImportGame != nil {
		if id, err, handled := s.onImportGame(imp); handled {
			return id, err
		}
	}
	return s.Store.ImportGame(ctx, imp)
}

func (s *gameFileStoreStub) Presets(ctx context.Context) ([]preset.Preset, error) {
	if s.presetsErr != nil {
		return nil, s.presetsErr
	}
	return s.Store.Presets(ctx)
}

func newGameFileService(t *testing.T, imgErr error) (*games.Service, ports.Store) {
	t.Helper()
	store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: fixedClock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	reader := staticReaderStub{
		data: map[string][]byte{
			"data/images/ann.png":   testimages.PNG("ann"),
			"data/images/tower.png": testimages.PNG("tower"),
			"data/images/hall.png":  testimages.PNG("hall"),
		},
		err: imgErr,
	}
	svc := games.New(store, fixedClock{}, nil, nil).WithGameFiles(datafiles.GameFileCodec{}, reader)
	return svc, store
}

func makeSampleGameFile(ctx context.Context, t *testing.T, modify func(*games.GameFile)) []byte {
	t.Helper()
	svc, _ := newGameFileService(t, nil)
	gid, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.Export(ctx, gid)
	if err != nil {
		t.Fatal(err)
	}
	codec := datafiles.GameFileCodec{}
	gf, err := codec.DecodeGameFile(res.Data)
	if err != nil {
		t.Fatal(err)
	}
	if modify != nil {
		modify(&gf)
	}
	raw, err := codec.EncodeGameFile(gf)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestGameFileExportImportRoundTripAndCardPersonaRemap(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srcSvc, srcStore := newGameFileService(t, nil)

	imgChar := storetest.MakeImage(world.ImagePNG, testimages.PNG("char-upload"))
	imgFree := storetest.MakeImage(world.ImagePNG, testimages.PNG("free-upload"))
	storetest.WantOK(t, "PutImage char", storetest.PutImage(ctx, srcStore, imgChar))
	storetest.WantOK(t, "PutImage free", storetest.PutImage(ctx, srcStore, imgFree))

	ann, err := srcStore.Character(ctx, "tower", "ann")
	storetest.WantOK(t, "Character ann", err)
	ann.ProfileImage = world.UploadedImagePrefix + imgChar.Hash
	storetest.WantOK(t, "SaveCharacter ann", storetest.SaveCharacter(ctx, srcStore, ann))

	freePer := world.Persona{
		Key: "traveler",
		CardSheet: world.CardSheet{
			Name:          "Traveler",
			Description:   "Wanderer",
			HeadshotImage: world.UploadedImagePrefix + imgFree.Hash,
		},
	}
	storetest.WantOK(t, "SavePersona free", srcStore.SavePersona(ctx, freePer))

	customPreset := preset.Preset{
		ID: "custom_sys", Name: "Custom Sys", Type: preset.System,
		Role: "Narrator", Instructions: "Vivid.", AllowedModes: []world.NarratorMode{world.ModeNovel},
	}
	storetest.WantOK(t, "SavePreset", srcStore.SavePreset(ctx, customPreset))

	gid, err := srcSvc.Create(ctx, games.CreateRequest{
		WorldKey: "tower", PersonaKey: freePer.Key, DisplayName: "Rich Journey",
	})
	storetest.WantOK(t, "Create", err)

	storetest.WantOK(t, "Update", srcStore.Update(ctx, gid, func(tx ports.GameTx) error {
		st := story.SwipeState{CurrentRoomID: "roof", CharactersPresent: []ident.CharacterID{"ann"}}
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{
				Text: "search", StartPremise: "premise", Authored: true, State: st,
			}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
				Text: "found key", GuideDirection: "tense", ImpersonateDirection: "bold", State: st,
			}},
		)
		if err != nil {
			return err
		}
		if err := tx.EditMessage(ids[1], "found brass key"); err != nil {
			return err
		}
		reqID, err := tx.AddChatRequest(ids[1], "darker")
		if err != nil {
			return err
		}
		if _, err := tx.StoreDraft(ids[1], reqID, "found rusted key", nil); err != nil {
			return err
		}
		if _, err := tx.SaveMemoryEntries(ids[1], 0, []story.NewMemoryEntry{{
			FirstMessageID: 1, LastMessageID: ids[1], StoryTime: "Noon", Place: "Roof",
			TookPart: []string{"Traveler"}, Others: []string{"Ann"}, WhatHappened: "Found key.",
		}}); err != nil {
			return err
		}
		if _, err := tx.SaveCardChanges(ids[1], 0, []story.NewCardChange{
			{
				Origin: story.OriginMemoryWriter, SourceMessageID: ids[1],
				TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "Carries key.",
			},
			{
				Origin: story.OriginMemoryWriter, SourceMessageID: ids[1],
				TargetKind: story.CardCharacter, TargetID: "ann", TargetName: "Ann",
				Field: story.FieldRelationship, PartnerKind: story.CardPersona, PartnerName: "Traveler",
				NewText: "Trusts traveler.",
			},
		}); err != nil {
			return err
		}
		if _, err := tx.SaveHistoryCuts(ids[1], 0, []story.NewHistoryCutRecord{{
			FirstLeftMessageID: 1, LastLeftMessageID: ids[0],
			DroppedCharacterIDs: []ident.CharacterID{"bob"},
		}}); err != nil {
			return err
		}
		if err := tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardCharacter, TargetID: "ann", Field: story.FieldDescription,
			NewText: "Alert guard.", WorldText: "A guard.",
		}); err != nil {
			return err
		}
		return tx.SetDock(story.Dock{Offered: []string{"Unlock door"}})
	}))

	oneMsg := ident.MessageID(2)
	exportSvc := games.New(&gameFileStoreStub{
		Store: srcStore,
		onGameFileRecords: func(rec ports.GameFileRecords) ports.GameFileRecords {
			rec.CardChanges = append(rec.CardChanges, story.CardChange{
				ID: 999, GameID: gid, OwningMessageID: &oneMsg, OwningSwipeIndex: nil,
				Origin: story.OriginMemoryWriter, TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "ignored",
			})
			return rec
		},
	}, fixedClock{}, nil, nil).WithGameFiles(datafiles.GameFileCodec{}, staticReaderStub{
		data: map[string][]byte{
			"data/images/ann.png":   testimages.PNG("ann"),
			"data/images/tower.png": testimages.PNG("tower"),
			"data/images/hall.png":  testimages.PNG("hall"),
		},
	})

	exported, err := exportSvc.Export(ctx, gid)
	storetest.WantOK(t, "Export", err)
	if exported.Filename != "rich_journey.zip" {
		t.Fatalf("Filename = %q, want rich_journey.zip", exported.Filename)
	}

	codec := datafiles.GameFileCodec{}
	gf, err := codec.DecodeGameFile(exported.Data)
	storetest.WantOK(t, "DecodeGameFile", err)
	gf.Presets = append(gf.Presets, customPreset)
	gf.Game.Settings.Presets.System = customPreset.ID
	for i := range gf.Messages {
		for j := range gf.Messages[i].Swipes {
			for k := range gf.Messages[i].Swipes[j].CardChanges {
				cc := &gf.Messages[i].Swipes[j].CardChanges[k].Change
				if cc.TargetKind == story.CardPersona {
					cc.TargetID = "legacy-persona-id"
				}
				if cc.PartnerKind == story.CardPersona {
					cc.PartnerID = "legacy-partner-id"
				}
			}
		}
	}
	raw, err := codec.EncodeGameFile(gf)
	storetest.WantOK(t, "EncodeGameFile", err)

	dstSvc, dstStore := newGameFileService(t, nil)
	importedID, err := dstSvc.Import(ctx, raw)
	storetest.WantOK(t, "Import", err)

	rec, err := dstStore.GameFileRecords(ctx, importedID)
	storetest.WantOK(t, "GameFileRecords", err)
	if rec.Game.DisplayName != "Rich Journey" || rec.Game.Settings.Presets.System != customPreset.ID {
		t.Fatalf("imported Game mismatch: %+v", rec.Game)
	}
	if rec.FreePersona == nil || rec.FreePersona.Name != "Traveler" {
		t.Fatalf("imported FreePersona = %+v", rec.FreePersona)
	}
	if len(rec.Story) != 3 || len(rec.MemoryEntries) != 1 || len(rec.HistoryCuts) != 1 || len(rec.PlayerChanges) != 1 {
		t.Fatalf("imported records count mismatch: story=%d mem=%d cut=%d pc=%d",
			len(rec.Story), len(rec.MemoryEntries), len(rec.HistoryCuts), len(rec.PlayerChanges))
	}
	if len(rec.CardChanges) != 2 {
		t.Fatalf("CardChanges len = %d, want 2", len(rec.CardChanges))
	}
	for _, cc := range rec.CardChanges {
		if cc.TargetKind == story.CardPersona && cc.TargetID != "" {
			t.Fatalf("CardPersona TargetID was not cleared: %q", cc.TargetID)
		}
		if cc.PartnerKind == story.CardPersona && cc.PartnerID != "" {
			t.Fatalf("CardPersona PartnerID was not cleared: %q", cc.PartnerID)
		}
	}
	if len(rec.Dock.Offered) != 1 || rec.Dock.Offered[0] != "Unlock door" {
		t.Fatalf("Dock = %+v", rec.Dock)
	}
}

func TestGameImportRejectsOversizeAtBoundary(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, _ := newGameFileService(t, nil)

	buf := make([]byte, games.MaxGameFileBytes+1)
	_, err := svc.Import(ctx, buf[:games.MaxGameFileBytes])
	if errors.Is(err, games.ErrGameFileTooLarge) {
		t.Fatalf("exact MaxGameFileBytes should not fail with ErrGameFileTooLarge, got %v", err)
	}

	_, err = svc.Import(ctx, buf)
	if !errors.Is(err, games.ErrGameFileTooLarge) {
		t.Fatalf("MaxGameFileBytes+1 got %v, want ErrGameFileTooLarge", err)
	}
	if !strings.Contains(err.Error(), "100 MB") {
		t.Fatalf("oversize error %q missing MB limit", err.Error())
	}
}

func TestGameImportConflictResolution(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("world_not_reused_when_character_or_persona_differs", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name   string
			mutate func(*games.GameFile)
		}{
			{
				name: "char_differs",
				mutate: func(gf *games.GameFile) {
					gf.World.Characters[0].Description = "Changed guard description."
				},
			},
			{
				name: "world_persona_differs",
				mutate: func(gf *games.GameFile) {
					gf.World.Personas[0].Description = "Changed persona description."
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				svc, store := newGameFileService(t, nil)
				raw := makeSampleGameFile(ctx, t, tc.mutate)
				gid, err := svc.Import(ctx, raw)
				storetest.WantOK(t, "Import", err)
				g, err := store.Game(ctx, gid)
				storetest.WantOK(t, "Game", err)
				if g.WorldKey == "tower" {
					t.Fatalf("%s: reused world tower instead of copying", tc.name)
				}
			})
		}
	})

	t.Run("world_name_conflict_is_renamed_on_copy", func(t *testing.T) {
		t.Parallel()
		svc, store := newGameFileService(t, nil)
		raw := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.World.World.Description = "Different description so world is copied."
		})
		gid, err := svc.Import(ctx, raw)
		storetest.WantOK(t, "Import", err)
		g, err := store.Game(ctx, gid)
		storetest.WantOK(t, "Game", err)
		w, err := store.World(ctx, g.WorldKey)
		storetest.WantOK(t, "World", err)
		if g.WorldKey == "tower" {
			t.Fatal("expected copied world key")
		}
		if strings.EqualFold(strings.TrimSpace(w.Name), "the tower") {
			t.Fatalf("expected conflicting world name to be renamed, got %q", w.Name)
		}
	})

	t.Run("reuse_world_with_new_free_persona_filters_images", func(t *testing.T) {
		t.Parallel()
		for _, withUpload := range []bool{true, false} {
			name := "without_upload"
			if withUpload {
				name = "with_upload"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				svc, store := newGameFileService(t, nil)
				img := storetest.MakeImage(world.ImagePNG, testimages.PNG("persona-avatar"))
				raw := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
					headshot := ""
					if withUpload {
						imgPath := "images/tower/" + img.Hash + ".png"
						gf.World.Images[imgPath] = img.Data
						headshot = imgPath
					}
					gf.FreePersona = &world.Persona{
						Key: "new_free",
						CardSheet: world.CardSheet{
							Name:          "New Free",
							HeadshotImage: headshot,
						},
					}
					gf.Game.PersonaKey = "new_free"
				})
				gid, err := svc.Import(ctx, raw)
				storetest.WantOK(t, "Import", err)
				g, err := store.Game(ctx, gid)
				storetest.WantOK(t, "Game", err)
				if g.WorldKey != "tower" {
					t.Fatalf("expected world tower to be reused, got %q", g.WorldKey)
				}
				p, err := store.Persona(ctx, g.PersonaKey)
				storetest.WantOK(t, "Persona", err)
				if withUpload && p.HeadshotImage != world.UploadedImagePrefix+img.Hash {
					t.Fatalf("HeadshotImage = %q, want uploaded %q", p.HeadshotImage, img.Hash)
				}
			})
		}
	})

	t.Run("reuse_world_with_static_image_inserts_no_uploaded_images", func(t *testing.T) {
		t.Parallel()
		svc, store := newGameFileService(t, nil)
		before, err := store.ListImageHashes(ctx)
		if err != nil || len(before) != 0 {
			t.Fatalf("before ListImageHashes = (%v, %v), want empty", before, err)
		}
		raw := makeSampleGameFile(ctx, t, nil)
		gid, err := svc.Import(ctx, raw)
		storetest.WantOK(t, "Import", err)
		g, err := store.Game(ctx, gid)
		storetest.WantOK(t, "Game", err)
		if g.WorldKey != "tower" {
			t.Fatalf("expected world tower to be reused, got %q", g.WorldKey)
		}
		after, err := store.ListImageHashes(ctx)
		if err != nil || len(after) != 0 {
			t.Fatalf("reusing World inserted orphaned images: %v (err=%v)", after, err)
		}
	})

	t.Run("free_persona_conflicts_with_world_persona_or_name_or_batch", func(t *testing.T) {
		t.Parallel()
		svc, store := newGameFileService(t, nil)

		cellarPer := world.Persona{
			Key: "cellar_p", WorldKey: "cellar",
			CardSheet: world.CardSheet{Name: "Cellar Hero", Description: "Exact match"},
		}
		storetest.WantOK(t, "SavePersona cellar_p", storetest.SavePersona(ctx, store, cellarPer))
		rawWorldCollision := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.FreePersona = &world.Persona{
				Key:       "cellar_p",
				CardSheet: cellarPer.CardSheet,
			}
			gf.Game.PersonaKey = "cellar_p"
		})
		gid1, err := svc.Import(ctx, rawWorldCollision)
		storetest.WantOK(t, "Import world-persona key collision", err)
		g1, err := store.Game(ctx, gid1)
		storetest.WantOK(t, "Game 1", err)
		if g1.PersonaKey == "cellar_p" {
			t.Fatal("expected free persona not to reuse world-scoped persona cellar_p")
		}
		p1, err := store.Persona(ctx, g1.PersonaKey)
		storetest.WantOK(t, "Persona 1", err)
		if p1.Name == "Cellar Hero" {
			t.Fatalf("expected copied free persona name to change from Cellar Hero, got %q", p1.Name)
		}

		rawNameCollision := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.FreePersona = &world.Persona{
				Key:       "brand_new_free",
				CardSheet: world.CardSheet{Name: "  ZED  "},
			}
			gf.Game.PersonaKey = "brand_new_free"
		})
		gid2, err := svc.Import(ctx, rawNameCollision)
		storetest.WantOK(t, "Import free-persona name collision", err)
		g2, err := store.Game(ctx, gid2)
		storetest.WantOK(t, "Game 2", err)
		p2, err := store.Persona(ctx, g2.PersonaKey)
		storetest.WantOK(t, "Persona 2", err)
		if strings.EqualFold(strings.TrimSpace(p2.Name), "zed") {
			t.Fatalf("expected free persona name collision to rename, got %q", p2.Name)
		}

		rawBatch := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.World.World.Description = "Tower Changed"
			gf.FreePersona = &world.Persona{
				Key:       "amy_2",
				CardSheet: world.CardSheet{Name: "Unique Free"},
			}
			gf.Game.PersonaKey = "amy_2"
		})
		gid3, err := svc.Import(ctx, rawBatch)
		storetest.WantOK(t, "Import batch", err)
		g3, err := store.Game(ctx, gid3)
		storetest.WantOK(t, "Game 3", err)
		if g3.PersonaKey != "amy_2_2" {
			t.Fatalf("PersonaKey = %q, want amy_2_2", g3.PersonaKey)
		}
	})

	t.Run("preset_id_collisions_and_same_batch_rename", func(t *testing.T) {
		t.Parallel()
		svc, store := newGameFileService(t, nil)
		storetest.WantOK(t, "SavePreset p", store.SavePreset(ctx, preset.Preset{
			ID: "p", Name: "Existing P", Type: preset.System, Instructions: "orig",
			AllowedModes: []world.NarratorMode{world.ModeNovel},
		}))
		storetest.WantOK(t, "SavePreset q", store.SavePreset(ctx, preset.Preset{
			ID: "q", Name: "Existing Q", Type: preset.System, Instructions: "orig q",
			AllowedModes: []world.NarratorMode{world.ModeNovel},
		}))
		storetest.WantOK(t, "SavePreset q_2", store.SavePreset(ctx, preset.Preset{
			ID: "q_2", Name: "Existing Q2", Type: preset.System, Instructions: "orig q2",
			AllowedModes: []world.NarratorMode{world.ModeNovel},
		}))

		raw := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.Presets = []preset.Preset{
				{ID: "p", Name: "Import P", Type: preset.System, Instructions: "new p", AllowedModes: []world.NarratorMode{world.ModeNovel}},
				{ID: "p_2", Name: "Import P2", Type: preset.System, Instructions: "new p2", AllowedModes: []world.NarratorMode{world.ModeNovel}},
				{ID: "q", Name: "Import Q", Type: preset.System, Instructions: "new q", AllowedModes: []world.NarratorMode{world.ModeNovel}},
			}
			gf.Game.Settings.Presets.System = "p_2"
		})
		gid, err := svc.Import(ctx, raw)
		storetest.WantOK(t, "Import presets", err)
		g, err := store.Game(ctx, gid)
		storetest.WantOK(t, "Game", err)
		if g.Settings.Presets.System != "p_2_2" {
			t.Fatalf("System preset = %q, want p_2_2", g.Settings.Presets.System)
		}
		if _, err := store.Preset(ctx, "p_2"); err != nil {
			t.Fatalf("expected p_2 to exist: %v", err)
		}
		if _, err := store.Preset(ctx, "q_3"); err != nil {
			t.Fatalf("expected q_3 to exist: %v", err)
		}
	})

	t.Run("game_name_suffix_increments_past_2", func(t *testing.T) {
		t.Parallel()
		svc, store := newGameFileService(t, nil)
		raw := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.Game.Name = "imported_game"
		})
		g1, err := svc.Import(ctx, raw)
		storetest.WantOK(t, "Import 1", err)
		g2, err := svc.Import(ctx, raw)
		storetest.WantOK(t, "Import 2", err)
		g3, err := svc.Import(ctx, raw)
		storetest.WantOK(t, "Import 3", err)
		got1, _ := store.Game(ctx, g1)
		got2, _ := store.Game(ctx, g2)
		got3, _ := store.Game(ctx, g3)
		if got1.Name != "imported_game" || got2.Name != "imported_game_2" || got3.Name != "imported_game_3" {
			t.Fatalf("names = (%q, %q, %q)", got1.Name, got2.Name, got3.Name)
		}
	})
}

func TestGameImportErrorAndRetryPaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("static_image_read_error_during_world_and_persona_compare", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("disk read failed")

		svcWorldErr, _ := newGameFileService(t, wantErr)
		raw := makeSampleGameFile(ctx, t, nil)
		if _, err := svcWorldErr.Import(ctx, raw); !errors.Is(err, wantErr) {
			t.Fatalf("world compare error = %v, want %v", err, wantErr)
		}

		svcPerErr, storePerErr := newGameFileService(t, wantErr)
		storetest.WantOK(t, "SavePersona static", storePerErr.SavePersona(ctx, world.Persona{
			Key: "static_free",
			CardSheet: world.CardSheet{
				Name:          "Static Free",
				HeadshotImage: "data/images/ann.png",
			},
		}))
		rawPer := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.World.World.Key = "new_world_for_per_err"
			gf.Game.WorldKey = "new_world_for_per_err"
			for i := range gf.World.Characters {
				gf.World.Characters[i].WorldKey = "new_world_for_per_err"
			}
			for i := range gf.World.Personas {
				gf.World.Personas[i].WorldKey = "new_world_for_per_err"
			}
			gf.FreePersona = &world.Persona{
				Key:       "static_free",
				CardSheet: world.CardSheet{Name: "Static Free"},
			}
			gf.Game.PersonaKey = "static_free"
		})
		if _, err := svcPerErr.Import(ctx, rawPer); !errors.Is(err, wantErr) {
			t.Fatalf("persona compare error = %v, want %v", err, wantErr)
		}
	})

	t.Run("retries_when_reused_world_vanishes_before_commit", func(t *testing.T) {
		t.Parallel()
		_, baseStore := newGameFileService(t, nil)
		customW, err := baseStore.World(ctx, "tower")
		storetest.WantOK(t, "World tower", err)
		customW.Key = "ephemeral_w"
		customW.Name = "Ephemeral W"
		storetest.WantOK(t, "CreateWorld", storetest.CreateWorld(ctx, baseStore, customW.WorldMeta))

		var calls int
		stub := &gameFileStoreStub{
			Store: baseStore,
			onImportGame: func(imp ports.GameImport) (ident.GameID, error, bool) {
				calls++
				if calls == 1 {
					if !imp.ReuseWorld {
						return 0, errors.New("expected first attempt ReuseWorld=true"), true
					}
					if err := baseStore.DeleteWorld(ctx, "ephemeral_w"); err != nil {
						return 0, err, true
					}
					return 0, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}, true
				}
				if imp.ReuseWorld {
					return 0, errors.New("expected retry ReuseWorld=false"), true
				}
				return 0, nil, false
			},
		}
		svc := games.New(stub, fixedClock{}, nil, nil).WithGameFiles(datafiles.GameFileCodec{}, staticReaderStub{
			data: map[string][]byte{
				"data/images/ann.png":   testimages.PNG("ann"),
				"data/images/tower.png": testimages.PNG("tower"),
				"data/images/hall.png":  testimages.PNG("hall"),
			},
		})
		raw := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
			gf.World.World.Key = "ephemeral_w"
			gf.World.World.Name = "Ephemeral W"
			gf.World.Characters = nil
			gf.World.Personas = nil
			gf.FreePersona = &world.Persona{Key: "zed", CardSheet: world.CardSheet{Name: "Zed"}}
			gf.Game.WorldKey = "ephemeral_w"
			gf.Game.PersonaKey = "zed"
		})
		gid, err := svc.Import(ctx, raw)
		storetest.WantOK(t, "Import after vanish", err)
		if gid == 0 || calls != 2 {
			t.Fatalf("gid=%d calls=%d, want non-zero and 2 calls", gid, calls)
		}
	})

	t.Run("does_not_retry_non_world_not_found_or_non_reuse_not_found", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name       string
			worldKey   ident.WorldKey
			readRecord failure.Record
		}{
			{"reuse_world_persona_not_found", "tower", failure.RecordPersona},
			{"new_world_world_not_found", "fresh_world", failure.RecordWorld},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				_, baseStore := newGameFileService(t, nil)
				var calls int
				stub := &gameFileStoreStub{
					Store: baseStore,
					onImportGame: func(ports.GameImport) (ident.GameID, error, bool) {
						calls++
						return 0, &ports.ReadError{Record: tc.readRecord, Err: errtext.ErrNotFound}, true
					},
				}
				svc := games.New(stub, fixedClock{}, nil, nil).WithGameFiles(datafiles.GameFileCodec{}, staticReaderStub{
					data: map[string][]byte{
						"data/images/ann.png":   testimages.PNG("ann"),
						"data/images/tower.png": testimages.PNG("tower"),
						"data/images/hall.png":  testimages.PNG("hall"),
					},
				})
				raw := makeSampleGameFile(ctx, t, func(gf *games.GameFile) {
					if tc.worldKey != "tower" {
						gf.World.World.Key = tc.worldKey
						gf.World.World.Name = "Fresh"
						for i := range gf.World.Characters {
							gf.World.Characters[i].WorldKey = tc.worldKey
						}
						for i := range gf.World.Personas {
							gf.World.Personas[i].WorldKey = tc.worldKey
						}
						gf.Game.WorldKey = tc.worldKey
					}
				})
				if _, err := svc.Import(ctx, raw); !errors.Is(err, errtext.ErrNotFound) {
					t.Fatalf("%s: got %v, want ErrNotFound", tc.name, err)
				}
				if calls != 1 {
					t.Fatalf("%s: calls = %d, want 1", tc.name, calls)
				}
			})
		}
	})

	t.Run("preset_collision_refresh_error_propagates", func(t *testing.T) {
		t.Parallel()
		_, baseStore := newGameFileService(t, nil)
		refreshErr := errors.New("presets refresh failed")
		var stub *gameFileStoreStub
		stub = &gameFileStoreStub{
			Store: baseStore,
			onImportGame: func(ports.GameImport) (ident.GameID, error, bool) {
				stub.presetsErr = refreshErr
				return 0, &ports.ImportCollisionError{
					Record: failure.RecordPreset, Key: "p1", Err: errtext.ErrDuplicateName,
				}, true
			},
		}
		svc := games.New(stub, fixedClock{}, nil, nil).WithGameFiles(datafiles.GameFileCodec{}, staticReaderStub{
			data: map[string][]byte{
				"data/images/ann.png":   testimages.PNG("ann"),
				"data/images/tower.png": testimages.PNG("tower"),
				"data/images/hall.png":  testimages.PNG("hall"),
			},
		})
		raw := makeSampleGameFile(ctx, t, nil)
		if _, err := svc.Import(ctx, raw); !errors.Is(err, refreshErr) {
			t.Fatalf("got %v, want %v", err, refreshErr)
		}
	})
}
