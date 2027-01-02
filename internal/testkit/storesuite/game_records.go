package storesuite

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func recordsOfAGameGroup() group {
	return group{
		Name: "records_of_a_game",
		Scenarios: []scenario{
			{Name: "all_records_in_order_and_equal_in_both_stores", Run: testGameRecords},
			{Name: "game_file_records_and_atomic_import", Run: testGameFileRecordsAndImport},
		},
	}
}

func testGameRecords(t *testing.T, design storetest.Design) {
	var first *ports.GameRecords
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, backend storetest.Backend) {
		rec := fullGame(t, env)
		if len(rec.Characters) != 2 || rec.Characters[0].ID != "aria" || rec.Characters[1].ID != "bram" {
			t.Errorf("Characters = %+v, want aria, bram", rec.Characters)
		}
		if len(rec.Presets) != 4 || rec.Presets[0].ID != "sys-default" || rec.Presets[1].ID != "custom-q" || rec.Presets[2].ID != "obj-default" {
			t.Errorf("Presets = %+v, want the shipped, the custom, and no empty slot", rec.Presets)
		}
		if len(rec.Story) != 2 || len(rec.Story[1].Swipes) != 3 {
			t.Fatalf("Story = %+v, want the opening and a Message with 3 Swipes", rec.Story)
		}
		if n := len(rec.MemoryEntries); n != 3 || rec.MemoryEntries[0].OwningSwipeIndex != 0 ||
			rec.MemoryEntries[1].Position != 0 || rec.MemoryEntries[2].Position != 2 {
			t.Errorf("MemoryEntries = %+v, want those of every Swipe, by Swipe and Position", rec.MemoryEntries)
		}
		if len(rec.CardChanges) != 1 || rec.CardChanges[0].OwningMessageID == nil || !rec.CardChanges[0].Undone {
			t.Errorf("CardChanges = %+v, want 1 undone swipe card change", rec.CardChanges)
		}
		if len(rec.HistoryCuts) != 1 || rec.HistoryCuts[0].OwningSwipeIndex != 1 {
			t.Errorf("HistoryCuts = %+v, want 1 swipe 1 history cut", rec.HistoryCuts)
		}
		if len(rec.PlayerChanges) != 1 || rec.PlayerChanges[0].NewText != "player-cc" {
			t.Errorf("PlayerChanges = %+v, want 1 player change", rec.PlayerChanges)
		}
		if len(rec.LLMMessages) != 2 || rec.LLMMessages[0].ID >= rec.LLMMessages[1].ID {
			t.Errorf("LLMMessages = %+v, want 2 by ID", rec.LLMMessages)
		}
		assertRecordsAreCopies(t, env, rec)
		if first == nil {
			first = &rec
		} else if !reflect.DeepEqual(*first, rec) {
			t.Errorf("the two stores differ:\n%+v\n%+v", *first, rec)
		}
	})
}

func assertRecordsAreCopies(t *testing.T, env *storetest.Env, want ports.GameRecords) {
	t.Helper()
	read := func() ports.GameRecords {
		rec, err := env.Store.GameRecords(t.Context(), want.Game.ID)
		storetest.WantOK(t, "GameRecords", err)
		return rec
	}
	changed := read()
	changed.Game.Failure.Line = "changed"
	changed.World.Scenarios[0].Name = "changed"
	changed.Persona.Inventory = append(changed.Persona.Inventory[:0], "changed")
	changed.Characters[0].Name = "changed"
	changed.Settings.Connections[0].Name = "changed"
	changed.Presets[0].AllowedModes[0] = "changed"
	changed.Story[1].Swipes[0].EventRecord.Name = "changed"
	changed.Story[1].Swipes[0].State.CharactersPresent[0] = "changed"
	changed.MemoryEntries[2].TookPart[0] = "changed"
	*changed.CardChanges[0].OwningMessageID = 999
	changed.HistoryCuts[0].DroppedLoreIDs[0] = "changed"
	changed.PlayerChanges[0].NewText = "changed"
	changed.LLMMessages[0].RawRequest[0] = 'x'
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("a change of the records that were read changed the store:\n%+v\n%+v", got, want)
	}
}

func fullGame(t *testing.T, env *storetest.Env) ports.GameRecords {
	t.Helper()
	ctx := context.Background()
	temp := 0.5
	storetest.WantOK(t, "SavePreset custom-q", env.Store.SavePreset(ctx, preset.Preset{
		ID: "custom-q", Name: "Custom Q", Type: preset.Quantifier,
		AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
		Parameters:   preset.GenerationParameters{Temperature: &temp, Custom: map[string]any{"top_k": float64(20)}},
	}))
	gs := storetest.SampleGameSettings()
	gs.Presets.Quantifier = "custom-q"
	gs.Presets.Impersonate = ""
	gid, err := env.Store.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-full", DisplayName: "Full Game", Settings: gs,
	})
	storetest.WantOK(t, "CreateGame", err)

	env.Clock.Advance(time.Minute)
	storetest.WantOK(t, "populate story", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
		st := storetest.SampleSwipeState("yard")
		st.EventRecord = &story.EventRecord{TriggerKey: "held-ev", Repeat: true, Name: "State Ev", Direction: "Hold."}
		st.HeldByRepeatingTriggers = []world.LoadedEntryKey{world.LoreEntryKey("bell_lore"), world.CharacterEntryKey("aria")}
		ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
			Text:         "message-a",
			LLMMessageID: storetest.Int64Ptr(1),
			EventRecord:  &story.EventRecord{TriggerKey: "swipe-ev", Repeat: true, Name: "Swipe Ev", Direction: "Ring."},
			State:        st,
		}})
		if e != nil {
			return e
		}
		if e = tx.EditMessage(ids[0], "message-a-edited"); e != nil {
			return e
		}
		if _, e = tx.AddSwipe(ids[0], story.NewSwipe{Text: "message-b"}); e != nil {
			return e
		}
		ccIDs, e := tx.SaveCardChanges(ids[0], 1, []story.NewCardChange{
			{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "sw-cc"},
		})
		if e != nil {
			return e
		}
		if e = tx.SetCardChangeUndone(ccIDs[0], true); e != nil {
			return e
		}
		if _, e = tx.AddSwipe(ids[0], story.NewSwipe{Text: "message-c"}); e != nil {
			return e
		}
		if _, e = tx.SaveMemoryEntries(ids[0], 1, []story.NewMemoryEntry{
			{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "later", TookPart: []string{"Aria"}, Position: 2},
			{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "earlier", Position: 0},
		}); e != nil {
			return e
		}
		if _, e = tx.SaveMemoryEntries(ids[0], 0, []story.NewMemoryEntry{
			{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "saved last, first Swipe", Position: 1},
		}); e != nil {
			return e
		}
		if _, e = tx.SaveHistoryCuts(ids[0], 1, []story.NewHistoryCutRecord{
			{FirstLeftMessageID: ids[0], LastLeftMessageID: ids[0], DroppedLoreIDs: []ident.LoreKey{"bell_lore"}, DroppedCharacterIDs: []ident.CharacterID{"aria"}},
		}); e != nil {
			return e
		}
		if e = tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "player-cc",
		}); e != nil {
			return e
		}
		return tx.SetFailure(&failure.Failure{Line: "warn", Raw: "details"})
	}))
	env.Clock.Advance(time.Second)
	for _, text := range []string{"first call", "second call"} {
		_, err = env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: storetest.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration,
			RawRequest: []byte("{}"), RawResponse: []byte("not-json{!"), ParsedText: text,
		})
		storetest.WantOK(t, "RecordCall", err)
	}
	rec, err := env.Store.GameRecords(ctx, gid)
	storetest.WantOK(t, "GameRecords", err)
	return rec
}

func testGameFileRecordsAndImport(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	var firstRead *ports.GameFileRecords
	var firstImported *ports.GameFileRecords

	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, backend storetest.Backend) {
		worldImg := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\nworld-room"))
		charImg := storetest.MakeImage(world.ImageJPEG, []byte("\xff\xd8\xff\xe0char-aria"))
		worldPersImg := storetest.MakeImage(world.ImageWebP, []byte("RIFF\x00\x00\x00\x00WEBProwan"))
		freeImg := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\nfree-hero"))
		orphanImg := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\norphan-unused"))
		for _, img := range []world.Image{worldImg, charImg, worldPersImg, freeImg, orphanImg} {
			storetest.WantOK(t, "PutImage", storetest.PutImage(ctx, env.Store, img))
		}
		storetest.WantOK(t, "UpdateWorld image", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.DefaultRoomImage = world.UploadedImagePrefix + worldImg.Hash
			return nil
		})))
		aria, err := env.Store.Character(ctx, "alpha", "aria")
		storetest.WantOK(t, "Character aria", err)
		aria.HeadshotImage = world.UploadedImagePrefix + charImg.Hash
		storetest.WantOK(t, "SaveCharacter aria image", storetest.SaveCharacter(ctx, env.Store, aria))
		rowan, err := env.Store.Persona(ctx, "hero-alpha")
		storetest.WantOK(t, "Persona hero-alpha", err)
		rowan.ProfileImage = world.UploadedImagePrefix + worldPersImg.Hash
		storetest.WantOK(t, "SavePersona hero-alpha image", storetest.SavePersona(ctx, env.Store, rowan))

		freeImgRef := world.UploadedImagePrefix + freeImg.Hash
		storetest.WantOK(t, "SavePersona free-hero", storetest.SavePersona(ctx, env.Store, world.Persona{
			Key: "free-hero",
			CardSheet: world.CardSheet{
				Name:            "Free Rowan",
				Description:     "Wandering courier.",
				Personality:     "Sharp-eyed.",
				Scenario:        "Arriving at dawn.",
				Secrets:         "Carries a forged seal.",
				ExampleDialogue: "Let's move.",
				Inventory:       []string{"satchel"},
				Relationships:   []world.Relationship{{With: "aria", Static: "Old acquaintance"}},
				ProfileImage:    freeImgRef,
				HeadshotImage:   freeImgRef,
				Colour:          "#8ee6a8",
			},
		}))

		temp := 0.5
		storetest.WantOK(t, "SavePreset custom-q", env.Store.SavePreset(ctx, preset.Preset{
			ID: "custom-q", Name: "Custom Q", Type: preset.Quantifier,
			AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
			Parameters:   preset.GenerationParameters{Temperature: &temp, Custom: map[string]any{"top_k": float64(20)}},
		}))
		gs := storetest.SampleGameSettings()
		gs.Presets.Quantifier = "custom-q"
		gs.AllowRoomChange = true
		gs.AuthorsNote = "Keep sentences crisp."
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "free-hero", Name: "g-file-src", DisplayName: "Source Game", Settings: gs,
		})
		storetest.WantOK(t, "CreateGame", err)

		story0, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		openMsgID := story0[0].ID

		var msg1ID ident.MessageID
		storetest.WantOK(t, "populate story and chats", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			st := storetest.SampleSwipeState("yard")
			st.AddedRooms["alley"] = story.AddedRoom{ID: "alley", Name: "Side Alley", Description: "Narrow brick alley.", RegionID: "outer", Joins: "yard", Direction: "east"}
			st.PlayerChosenRoom = true
			st.EventRecord = &story.EventRecord{TriggerKey: "trig-bell", Repeat: true, Name: "Bell", Direction: "Ring twice."}
			st.HeldByRepeatingTriggers = []world.LoadedEntryKey{world.LoreEntryKey("bell-lore"), world.CharacterEntryKey("aria")}
			st.LoadedEntries.Characters["aria"] = openMsgID
			st.LoadedEntries.Lore["bell_lore"] = openMsgID
			st.Objectives["obj-1"] = story.ObjectiveState{Status: story.ObjectiveDone, Narrations: 1, StartedAt: new(ident.MessageID(0)), EndedAt: new(openMsgID), Quote: "The bell rang twice."}
			st.Objectives["obj-2"] = story.ObjectiveState{Status: story.ObjectiveCurrent, Narrations: 1, StartedAt: new(openMsgID)}
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
				Text:                 "message-a",
				StartPremise:         "Start at the yard gate.",
				Authored:             true,
				LLMMessageID:         storetest.Int64Ptr(1),
				EventRecord:          &story.EventRecord{TriggerKey: "trig-bell", Repeat: true, Name: "Bell", Direction: "Ring twice."},
				GuideDirection:       "Keep tension taut.",
				ImpersonateDirection: "Speak quietly.",
				State:                st,
			}})
			if e != nil {
				return e
			}
			msg1ID = ids[0]
			req0, e := tx.AddChatRequest(msg1ID, "rewrite swipe 0")
			if e != nil {
				return e
			}
			if _, e = tx.StoreDraft(msg1ID, req0, "draft 0 on swipe 0", storetest.Int64Ptr(1)); e != nil {
				return e
			}
			draft1ID, e := tx.StoreDraft(msg1ID, req0, "draft 1 on swipe 0", storetest.Int64Ptr(2))
			if e != nil {
				return e
			}
			if _, e = tx.UseDraft(msg1ID, draft1ID); e != nil {
				return e
			}
			if _, e = tx.AddSwipe(msg1ID, story.NewSwipe{
				Text:                 "message-b",
				StartPremise:         "Second swipe premise.",
				Authored:             true,
				LLMMessageID:         storetest.Int64Ptr(3),
				EventRecord:          &story.EventRecord{TriggerKey: "trig-bell", Repeat: true, Name: "Bell", Direction: "Ring again."},
				GuideDirection:       "Hold steady.",
				ImpersonateDirection: "Stay calm.",
				State:                st,
			}); e != nil {
				return e
			}
			if e = tx.EditMessage(msg1ID, "message-b-edited"); e != nil {
				return e
			}
			req1, e := tx.AddChatRequest(msg1ID, "rewrite swipe 2")
			if e != nil {
				return e
			}
			if _, e = tx.StoreDraft(msg1ID, req1, "draft 0 on swipe 2", storetest.Int64Ptr(4)); e != nil {
				return e
			}
			if _, e = tx.StoreDraft(msg1ID, req1, "draft 1 on swipe 2", storetest.Int64Ptr(5)); e != nil {
				return e
			}
			if _, e = tx.SaveMemoryEntries(msg1ID, 2, []story.NewMemoryEntry{
				{FirstMessageID: msg1ID, LastMessageID: msg1ID, StoryTime: "Dusk", Place: "Outer Ward", TookPart: []string{"Aria"}, Others: []string{"Bram"}, WhatHappened: "sw2 mem", Position: 1},
			}); e != nil {
				return e
			}
			ccIDs, e := tx.SaveCardChanges(msg1ID, 2, []story.NewCardChange{
				{Origin: story.OriginMemoryWriter, SourceMessageID: msg1ID, TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria", Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "bram", PartnerName: "Bram", ReplacedText: "Old role", NewText: "sw2-cc"},
			})
			if e != nil {
				return e
			}
			if e = tx.SetCardChangeUndone(ccIDs[0], true); e != nil {
				return e
			}
			if _, e = tx.SaveHistoryCuts(msg1ID, 2, []story.NewHistoryCutRecord{
				{FirstLeftMessageID: openMsgID, LastLeftMessageID: msg1ID, DroppedLoreIDs: []ident.LoreKey{"bell_lore"}, DroppedCharacterIDs: []ident.CharacterID{"aria"}},
			}); e != nil {
				return e
			}
			if e = tx.SavePlayerChanges(
				story.NewPlayerChange{
					TargetKind: story.CardCharacter, TargetID: "aria",
					Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "bram",
					NewText: "player-cc", WorldText: "Old relationship",
				},
				story.NewPlayerChange{
					TargetKind: story.CardPersona, Field: story.FieldSecrets,
					UseWorld: true, WorldText: "Carries a forged seal.",
				},
			); e != nil {
				return e
			}
			if e = tx.SetFailure(&failure.Failure{Line: "game warn", Raw: "game raw"}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"look around"}, Failure: &failure.Failure{Line: "dock warn", Raw: "dock raw"}})
		}))

		srcRec, err := env.Store.GameFileRecords(ctx, gid)
		storetest.WantOK(t, "GameFileRecords", err)
		assertGameFileRecordsComplete(t, srcRec)
		wantImages := map[string]world.Image{
			worldImg.Hash:     worldImg,
			charImg.Hash:      charImg,
			worldPersImg.Hash: worldPersImg,
			freeImg.Hash:      freeImg,
		}
		if !reflect.DeepEqual(srcRec.Images, wantImages) {
			t.Fatalf("GameFileRecords.Images = %+v, want %+v", srcRec.Images, wantImages)
		}
		if _, hasOrphan := srcRec.Images[orphanImg.Hash]; hasOrphan {
			t.Fatalf("GameFileRecords.Images unexpectedly included unreferenced image %s", orphanImg.Hash)
		}
		origByte := srcRec.Images[freeImg.Hash].Data[0]
		srcRec.Images[freeImg.Hash].Data[0] ^= 0xff
		storedImg, err := env.Store.Image(ctx, freeImg.Hash)
		storetest.WantOK(t, "Image after mutating GameFileRecords copy", err)
		if !reflect.DeepEqual(storedImg, freeImg) {
			t.Fatalf("mutating GameFileRecords.Images mutated stored image")
		}
		srcRec.Images[freeImg.Hash].Data[0] = origByte
		if len(srcRec.RewriteChats) != 2 {
			t.Fatalf("RewriteChats = %d, want 2 (across active and inactive swipes)", len(srcRec.RewriteChats))
		}
		if firstRead == nil {
			firstRead = &srcRec
		} else if !reflect.DeepEqual(*firstRead, srcRec) {
			t.Fatalf("GameFileRecords parity mismatch:\n%+v\n%+v", *firstRead, srcRec)
		}

		env.Commits.Reset()
		_, colErr := env.Store.ImportGame(ctx, ports.GameImport{
			ReuseWorld: false,
			World: ports.WorldImport{
				World:      srcRec.World,
				Characters: srcRec.Characters,
				Personas:   srcRec.WorldPersonas,
			},
			Game: story.Game{
				WorldKey:    srcRec.Game.WorldKey,
				PersonaKey:  srcRec.Game.PersonaKey,
				Name:        "g-file-copy-fail",
				DisplayName: "Copy Fail",
				Settings:    srcRec.Game.Settings,
			},
			Messages: []ports.ImportedMessage{{
				SourceID: srcRec.Story[0].ID,
				Kind:     srcRec.Story[0].Kind,
				Swipes:   []ports.ImportedSwipe{{Swipe: story.NewSwipe{Text: "x", State: srcRec.Story[0].Swipes[0].State}}},
			}},
		})
		var ice *ports.ImportCollisionError
		if !errors.As(colErr, &ice) || ice.Record != failure.RecordWorld {
			t.Fatalf("collision err = %v, want ImportCollisionError(world)", colErr)
		}
		storetest.AssertCommits(t, "failed ImportGame", env.Commits, 0)

		// Create a prior game in freshEnv so imported GameID and MessageIDs differ from srcRec's.
		freshShipped := ports.Shipped{
			Presets:         storetest.DefaultShipped().Presets,
			DefaultSettings: storetest.DefaultShipped().DefaultSettings,
		}
		freshShipped.Worlds = append(freshShipped.Worlds, storetest.ShippedWorldBeta())
		freshShipped.Personas = append(freshShipped.Personas, world.Persona{Key: "traveler-free", CardSheet: world.CardSheet{Name: "Morgan"}})
		freshEnv := storetest.OpenEnv(ctx, t, design, backend, freshShipped)
		_, err = freshEnv.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "prior-game", DisplayName: "Prior", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame prior", err)

		impMessages := make([]ports.ImportedMessage, len(srcRec.Story))
		chatByKey := map[[2]int]ports.SwipeRewriteChat{}
		for _, ch := range srcRec.RewriteChats {
			for i, m := range srcRec.Story {
				if m.ID == ch.MessageID {
					chatByKey[[2]int{i, ch.SwipeIndex}] = ch
				}
			}
		}
		for i, m := range srcRec.Story {
			swipes := make([]ports.ImportedSwipe, len(m.Swipes))
			for j, sw := range m.Swipes {
				var mems []story.NewMemoryEntry
				for _, me := range srcRec.MemoryEntries {
					if me.OwningMessageID == m.ID && me.OwningSwipeIndex == j {
						mems = append(mems, story.NewMemoryEntry{
							FirstMessageID: me.FirstMessageID, LastMessageID: me.LastMessageID,
							StoryTime: me.StoryTime, Place: me.Place, TookPart: me.TookPart, Others: me.Others,
							WhatHappened: me.WhatHappened, Position: me.Position,
						})
					}
				}
				var ccs []ports.ImportedCardChange
				for _, cc := range srcRec.CardChanges {
					if cc.OwningMessageID != nil && *cc.OwningMessageID == m.ID && cc.OwningSwipeIndex != nil && *cc.OwningSwipeIndex == j {
						ccs = append(ccs, ports.ImportedCardChange{
							Undone:    cc.Undone,
							CreatedAt: cc.CreatedAt,
							Change: story.NewCardChange{
								Origin: cc.Origin, SourceMessageID: cc.SourceMessageID,
								TargetKind: cc.TargetKind, TargetID: cc.TargetID, TargetName: cc.TargetName,
								Field: cc.Field, PartnerKind: cc.PartnerKind, PartnerID: cc.PartnerID, PartnerName: cc.PartnerName,
								ReplacedText: cc.ReplacedText, NewText: cc.NewText,
							},
						})
					}
				}
				var cuts []ports.ImportedHistoryCut
				for _, hc := range srcRec.HistoryCuts {
					if hc.OwningMessageID == m.ID && hc.OwningSwipeIndex == j {
						cuts = append(cuts, ports.ImportedHistoryCut{
							CreatedAt: hc.CreatedAt,
							Cut: story.NewHistoryCutRecord{
								FirstLeftMessageID:  hc.FirstLeftMessageID,
								LastLeftMessageID:   hc.LastLeftMessageID,
								DroppedLoreIDs:      hc.DroppedLoreIDs,
								DroppedCharacterIDs: hc.DroppedCharacterIDs,
							},
						})
					}
				}
				swipes[j] = ports.ImportedSwipe{
					Swipe: story.NewSwipe{
						Text: sw.Text, StartPremise: sw.StartPremise, Authored: sw.Authored,
						EventRecord: sw.EventRecord, GuideDirection: sw.GuideDirection,
						ImpersonateDirection: sw.ImpersonateDirection, State: sw.State,
					},
					Edited:        sw.Edited,
					RewriteChat:   chatByKey[[2]int{i, j}].Requests,
					MemoryEntries: mems,
					CardChanges:   ccs,
					HistoryCuts:   cuts,
				}
			}
			impMessages[i] = ports.ImportedMessage{
				SourceID: m.ID, Kind: m.Kind, Timestamp: m.Timestamp,
				ActiveSwipeIndex: m.ActiveSwipeIndex, Swipes: swipes,
			}
		}
		impPlayerChanges := append([]story.PlayerChange(nil), srcRec.PlayerChanges...)
		var impPresets []preset.Preset
		for _, pr := range srcRec.Presets {
			if pr.ID == "custom-q" {
				pr.IsDefault = false
				impPresets = append(impPresets, pr)
			}
		}

		wImp := srcRec.World.Clone()
		for i := range wImp.Map.Regions {
			if wImp.Map.Regions[i].TravelDirections == nil {
				wImp.Map.Regions[i].TravelDirections = map[ident.RegionID]string{}
			}
			for j := range wImp.Map.Regions[i].Rooms {
				if wImp.Map.Regions[i].Rooms[j].Exits == nil {
					wImp.Map.Regions[i].Rooms[j].Exits = map[string]ident.RoomID{}
				}
			}
		}

		freshEnv.Commits.Reset()
		newGID, err := freshEnv.Store.ImportGame(ctx, ports.GameImport{
			ReuseWorld: false,
			World: ports.WorldImport{
				World:      wImp,
				Characters: srcRec.Characters,
				Personas:   srcRec.WorldPersonas,
				Images:     []world.Image{freeImg, worldImg, charImg, worldPersImg},
			},
			FreePersona:   srcRec.FreePersona,
			Presets:       impPresets,
			Game:          srcRec.Game,
			Dock:          srcRec.Dock,
			Messages:      impMessages,
			PlayerChanges: impPlayerChanges,
		})
		storetest.WantOK(t, "ImportGame fresh", err)
		storetest.AssertCommits(t, "ImportGame fresh", freshEnv.Commits, 1)

		initialID, ok, err := freshEnv.Store.InitialGame(ctx)
		storetest.WantOK(t, "InitialGame after ImportGame", err)
		if !ok || initialID != newGID {
			t.Fatalf("InitialGame = (%d, %v), want (%d, true)", initialID, ok, newGID)
		}

		dstRec, err := freshEnv.Store.GameFileRecords(ctx, newGID)
		storetest.WantOK(t, "GameFileRecords imported", err)
		assertGameFileRecordsParity(t, srcRec, dstRec)
		if len(dstRec.RewriteChats) != 2 || len(dstRec.MemoryEntries) != 1 || len(dstRec.CardChanges) != 1 || len(dstRec.HistoryCuts) != 1 || len(dstRec.PlayerChanges) != 2 {
			t.Fatalf("imported counts: chats=%d mems=%d cards=%d cuts=%d players=%d", len(dstRec.RewriteChats), len(dstRec.MemoryEntries), len(dstRec.CardChanges), len(dstRec.HistoryCuts), len(dstRec.PlayerChanges))
		}
		if dstRec.HistoryCuts[0].FirstLeftMessageID != dstRec.Story[0].ID || dstRec.HistoryCuts[0].LastLeftMessageID != dstRec.Story[1].ID {
			t.Fatalf("HistoryCut remapping = (%d, %d), want (%d, %d)", dstRec.HistoryCuts[0].FirstLeftMessageID, dstRec.HistoryCuts[0].LastLeftMessageID, dstRec.Story[0].ID, dstRec.Story[1].ID)
		}
		if dstRec.MemoryEntries[0].FirstMessageID != dstRec.Story[1].ID {
			t.Fatalf("MemoryEntry FirstMessageID = %d, want %d", dstRec.MemoryEntries[0].FirstMessageID, dstRec.Story[1].ID)
		}
		if dstRec.Story[1].Swipes[0].State.LoadedEntries.Characters["aria"] != dstRec.Story[0].ID {
			t.Fatalf("LoadedEntries remapping = %d, want %d", dstRec.Story[1].Swipes[0].State.LoadedEntries.Characters["aria"], dstRec.Story[0].ID)
		}
		if *dstRec.Story[1].Swipes[0].State.Objectives["obj-2"].StartedAt != dstRec.Story[0].ID {
			t.Fatalf("Objective StartedAt remapping = %d, want %d", *dstRec.Story[1].Swipes[0].State.Objectives["obj-2"].StartedAt, dstRec.Story[0].ID)
		}
		if firstImported == nil {
			firstImported = &dstRec
		} else if !reflect.DeepEqual(*firstImported, dstRec) {
			switch {
			case !reflect.DeepEqual(firstImported.Game, dstRec.Game):
				t.Fatalf("imported Game mismatch:\n%#v\n%#v", firstImported.Game, dstRec.Game)
			case !reflect.DeepEqual(firstImported.World, dstRec.World):
				t.Fatalf("imported World mismatch:\n%#v\n%#v", firstImported.World, dstRec.World)
			case !reflect.DeepEqual(firstImported.Characters, dstRec.Characters):
				t.Fatalf("imported Characters mismatch:\n%#v\n%#v", firstImported.Characters, dstRec.Characters)
			case !reflect.DeepEqual(firstImported.WorldPersonas, dstRec.WorldPersonas):
				t.Fatalf("imported WorldPersonas mismatch:\n%#v\n%#v", firstImported.WorldPersonas, dstRec.WorldPersonas)
			case !reflect.DeepEqual(firstImported.FreePersona, dstRec.FreePersona):
				t.Fatalf("imported FreePersona mismatch:\n%#v\n%#v", firstImported.FreePersona, dstRec.FreePersona)
			case !reflect.DeepEqual(firstImported.Presets, dstRec.Presets):
				t.Fatalf("imported Presets mismatch:\n%#v\n%#v", firstImported.Presets, dstRec.Presets)
			case !reflect.DeepEqual(firstImported.Dock, dstRec.Dock):
				t.Fatalf("imported Dock mismatch:\n%#v\n%#v", firstImported.Dock, dstRec.Dock)
			case !reflect.DeepEqual(firstImported.Story, dstRec.Story):
				t.Fatalf("imported Story mismatch:\n%#v\n%#v", firstImported.Story, dstRec.Story)
			case !reflect.DeepEqual(firstImported.RewriteChats, dstRec.RewriteChats):
				t.Fatalf("imported RewriteChats mismatch:\n%#v\n%#v", firstImported.RewriteChats, dstRec.RewriteChats)
			case !reflect.DeepEqual(firstImported.MemoryEntries, dstRec.MemoryEntries):
				t.Fatalf("imported MemoryEntries mismatch:\n%#v\n%#v", firstImported.MemoryEntries, dstRec.MemoryEntries)
			case !reflect.DeepEqual(firstImported.CardChanges, dstRec.CardChanges):
				t.Fatalf("imported CardChanges mismatch:\n%#v\n%#v", firstImported.CardChanges, dstRec.CardChanges)
			case !reflect.DeepEqual(firstImported.HistoryCuts, dstRec.HistoryCuts):
				t.Fatalf("imported HistoryCuts mismatch:\n%#v\n%#v", firstImported.HistoryCuts, dstRec.HistoryCuts)
			case !reflect.DeepEqual(firstImported.PlayerChanges, dstRec.PlayerChanges):
				t.Fatalf("imported PlayerChanges mismatch:\n%#v\n%#v", firstImported.PlayerChanges, dstRec.PlayerChanges)
			default:
				t.Fatalf("imported GameFileRecords parity mismatch:\n%#v\n%#v", *firstImported, dstRec)
			}
		}

		freshEnv.Commits.Reset()
		_, imgErr := freshEnv.Store.ImportGame(ctx, ports.GameImport{
			ReuseWorld: true,
			FreePersona: &world.Persona{
				Key:       "free_bad_img",
				CardSheet: world.CardSheet{Name: "Bad", ProfileImage: "/images/" + "0000000000000000000000000000000000000000000000000000000000000000"},
			},
			Game: story.Game{
				WorldKey: srcRec.World.Key, PersonaKey: "free_bad_img", Name: "g-bad-img", DisplayName: "Bad Img", Settings: srcRec.Game.Settings,
			},
			Messages: impMessages,
		})
		if !errors.Is(imgErr, ports.ErrUnknownImage) {
			t.Fatalf("missing image err = %v, want ErrUnknownImage", imgErr)
		}
		storetest.AssertCommits(t, "failed ImportGame bad image", freshEnv.Commits, 0)
	})
}

func assertGameFileRecordsComplete(t *testing.T, rec ports.GameFileRecords) {
	t.Helper()
	nonZero := map[string]bool{}
	var walk func(prefix string, v reflect.Value)
	walk = func(prefix string, v reflect.Value) {
		for v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return
			}
			nonZero[prefix] = true
			v = v.Elem()
		}
		if v.Kind() == reflect.Struct {
			nonZero[prefix] = true
			typ := v.Type()
			for i := 0; i < v.NumField(); i++ {
				sf := typ.Field(i)
				if !sf.IsExported() {
					continue
				}
				if sf.Anonymous {
					walk(prefix, v.Field(i))
					continue
				}
				walk(prefix+"."+sf.Name, v.Field(i))
			}
			return
		}
		if v.Kind() == reflect.Slice {
			if v.Len() > 0 {
				nonZero[prefix] = true
			}
			for i := 0; i < v.Len(); i++ {
				walk(prefix+"[]", v.Index(i))
			}
			return
		}
		if v.Kind() == reflect.Map {
			if v.Len() > 0 {
				nonZero[prefix] = true
			}
			for _, k := range v.MapKeys() {
				walk(prefix+"[key]", k)
				walk(prefix+"[val]", v.MapIndex(k))
			}
			return
		}
		if !v.IsZero() {
			nonZero[prefix] = true
		}
	}

	var checkType func(prefix string, typ reflect.Type)
	checkType = func(prefix string, typ reflect.Type) {
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ.Kind() == reflect.Struct {
			if typ == reflect.TypeOf(time.Time{}) {
				if !nonZero[prefix] {
					t.Errorf("%s is zero across GameFileRecords fixture", prefix)
				}
				return
			}
			for i := 0; i < typ.NumField(); i++ {
				sf := typ.Field(i)
				if !sf.IsExported() {
					continue
				}
				if sf.Anonymous {
					checkType(prefix, sf.Type)
					continue
				}
				fieldPath := prefix + "." + sf.Name
				if fieldPath == "FreePersona.WorldKey" || fieldPath == "FreePersona.Relationships[].WithPersona" {
					continue
				}
				if !nonZero[fieldPath] {
					t.Errorf("%s is zero across GameFileRecords fixture", fieldPath)
				}
				checkType(fieldPath, sf.Type)
			}
			return
		}
		if typ.Kind() == reflect.Slice {
			if !nonZero[prefix] {
				t.Errorf("%s is empty across GameFileRecords fixture", prefix)
			}
			checkType(prefix+"[]", typ.Elem())
			return
		}
		if typ.Kind() == reflect.Map {
			if !nonZero[prefix] {
				t.Errorf("%s is empty across GameFileRecords fixture", prefix)
			}
			checkType(prefix+"[key]", typ.Key())
			checkType(prefix+"[val]", typ.Elem())
		}
	}

	walk("Game", reflect.ValueOf(rec.Game))
	checkType("Game", reflect.TypeOf(rec.Game))
	if rec.FreePersona == nil {
		t.Fatal("FreePersona is nil across GameFileRecords fixture")
	}
	walk("FreePersona", reflect.ValueOf(*rec.FreePersona))
	checkType("FreePersona", reflect.TypeOf(*rec.FreePersona))
	walk("Images", reflect.ValueOf(rec.Images))
	checkType("Images", reflect.TypeOf(rec.Images))
	walk("Dock", reflect.ValueOf(rec.Dock))
	checkType("Dock", reflect.TypeOf(rec.Dock))
	walk("Story", reflect.ValueOf(rec.Story))
	checkType("Story", reflect.TypeOf(rec.Story))
	walk("RewriteChats", reflect.ValueOf(rec.RewriteChats))
	checkType("RewriteChats", reflect.TypeOf(rec.RewriteChats))
	walk("MemoryEntries", reflect.ValueOf(rec.MemoryEntries))
	checkType("MemoryEntries", reflect.TypeOf(rec.MemoryEntries))
	walk("CardChanges", reflect.ValueOf(rec.CardChanges))
	checkType("CardChanges", reflect.TypeOf(rec.CardChanges))
	walk("HistoryCuts", reflect.ValueOf(rec.HistoryCuts))
	checkType("HistoryCuts", reflect.TypeOf(rec.HistoryCuts))
	walk("PlayerChanges", reflect.ValueOf(rec.PlayerChanges))
	checkType("PlayerChanges", reflect.TypeOf(rec.PlayerChanges))
}

func assertGameFileRecordsParity(t *testing.T, src, dst ports.GameFileRecords) {
	t.Helper()
	norm := func(r ports.GameFileRecords) ports.GameFileRecords {
		idMap := make(map[ident.MessageID]ident.MessageID, len(r.Story))
		for i, m := range r.Story {
			idMap[m.ID] = ident.MessageID(i + 1)
		}
		r.Game.ID = 0
		r.World = r.World.Clone()
		for i := range r.World.Map.Regions {
			if r.World.Map.Regions[i].TravelDirections == nil {
				r.World.Map.Regions[i].TravelDirections = map[ident.RegionID]string{}
			}
			for j := range r.World.Map.Regions[i].Rooms {
				if r.World.Map.Regions[i].Rooms[j].Exits == nil {
					r.World.Map.Regions[i].Rooms[j].Exits = map[string]ident.RoomID{}
				}
			}
		}
		presetsOut := make([]preset.Preset, len(r.Presets))
		for i, pr := range r.Presets {
			cp := pr.Clone()
			cp.IsDefault = false
			presetsOut[i] = cp
		}
		r.Presets = presetsOut
		storyOut := make([]story.Message, len(r.Story))
		for i, m := range r.Story {
			cp := m
			cp.ID = idMap[m.ID]
			cp.GameID = 0
			swipes := make([]story.Swipe, len(m.Swipes))
			for j, sw := range m.Swipes {
				cpSw := sw
				cpSw.LLMMessageID = nil
				cpSw.EventRecord = story.CloneEventRecord(sw.EventRecord)
				cpSw.State = story.RemapSwipeState(sw.State, idMap)
				swipes[j] = cpSw
			}
			cp.Swipes = swipes
			storyOut[i] = cp
		}
		r.Story = storyOut
		chatsOut := make([]ports.SwipeRewriteChat, len(r.RewriteChats))
		for i, ch := range r.RewriteChats {
			cp := ch
			cp.MessageID = idMap[ch.MessageID]
			reqs := make([]story.RewriteRequest, len(ch.Requests))
			for j, rq := range ch.Requests {
				cpRq := rq
				cpRq.ID = 0
				drafts := make([]story.Draft, len(rq.Drafts))
				for k, d := range rq.Drafts {
					cpD := d
					cpD.ID = 0
					cpD.LLMMessageID = nil
					drafts[k] = cpD
				}
				cpRq.Drafts = drafts
				reqs[j] = cpRq
			}
			cp.Requests = reqs
			chatsOut[i] = cp
		}
		r.RewriteChats = chatsOut
		memOut := make([]story.MemoryEntry, len(r.MemoryEntries))
		for i, me := range r.MemoryEntries {
			cp := me
			cp.ID = 0
			cp.OwningMessageID = idMap[me.OwningMessageID]
			if nid, ok := idMap[me.FirstMessageID]; ok {
				cp.FirstMessageID = nid
			}
			if nid, ok := idMap[me.LastMessageID]; ok {
				cp.LastMessageID = nid
			}
			memOut[i] = cp
		}
		r.MemoryEntries = memOut
		ccOut := make([]story.CardChange, len(r.CardChanges))
		for i, cc := range r.CardChanges {
			cp := cc
			cp.ID = 0
			cp.GameID = 0
			if cc.OwningMessageID != nil {
				nid := idMap[*cc.OwningMessageID]
				cp.OwningMessageID = &nid
			}
			if nid, ok := idMap[cc.SourceMessageID]; ok {
				cp.SourceMessageID = nid
			}
			ccOut[i] = cp
		}
		r.CardChanges = ccOut
		cutsOut := make([]story.HistoryCutRecord, len(r.HistoryCuts))
		for i, hc := range r.HistoryCuts {
			cp := hc
			cp.ID = 0
			cp.GameID = 0
			cp.OwningMessageID = idMap[hc.OwningMessageID]
			if nid, ok := idMap[hc.FirstLeftMessageID]; ok {
				cp.FirstLeftMessageID = nid
			}
			if nid, ok := idMap[hc.LastLeftMessageID]; ok {
				cp.LastLeftMessageID = nid
			}
			cutsOut[i] = cp
		}
		r.HistoryCuts = cutsOut
		pcOut := make([]story.PlayerChange, len(r.PlayerChanges))
		for i, pc := range r.PlayerChanges {
			cp := pc
			cp.ID = 0
			cp.GameID = 0
			pcOut[i] = cp
		}
		r.PlayerChanges = pcOut
		return r
	}
	ns := norm(src)
	nd := norm(dst)
	if !reflect.DeepEqual(ns, nd) {
		t.Fatalf("GameFileRecords parity mismatch after import:\nsrc: %#v\ndst: %#v", ns, nd)
	}
}
