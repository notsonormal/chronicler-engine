package datafiles_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestGameFileRoundTripsEveryField(t *testing.T) {
	t.Parallel()

	afterVal := 2
	everyVal := 3
	tempVal := 0.7
	topPVal := 0.9
	optCount := 4
	startedID := ident.MessageID(1)
	endedID := ident.MessageID(2)
	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 123456789, time.UTC)
	updatedAt := time.Date(2026, 12, 1, 11, 0, 0, 987654321, time.UTC)

	inWorld := world.World{
		WorldMeta: world.WorldMeta{
			Key:              "field_world",
			Name:             "Field World",
			Description:      "World description",
			StoryFrame:       "Story frame text",
			WritingStyle:     "Writing style text",
			SystemPreset:     "custom_sys_export",
			DefaultRoomImage: "data/images/field_world/default.png",
			Scenarios: []world.Scenario{{
				ID:             "s1",
				Name:           "Opening Scene",
				Description:    "Scenario description",
				StartingRoomID: "room_1",
				Text:           "Opening text",
				StartPremise:   "Start premise text",
				Characters:     []ident.CharacterID{"char_a"},
				FiredTriggers:  []ident.TriggerKey{"trig_1"},
				Objectives:     []ident.ObjectiveKey{"obj_1"},
			}},
			DefaultScenarioID: "s1",
			NarratorMode:      world.ModeInteractiveFiction,
			Perspective:       world.PerspectiveSecond,
			Tense:             world.TensePresent,
			OptionsAlwaysOn:   true,
			Map: world.Map{
				ID:   "overworld",
				Name: "Overworld",
				Regions: []world.Region{{
					ID:               "reg_1",
					Name:             "Region 1",
					Hidden:           true,
					TravelRoom:       "room_1",
					TravelDirections: map[ident.RegionID]string{"reg_2": "east"},
					Rooms: []world.Room{{
						ID:                    "room_1",
						Name:                  "Room 1",
						Description:           "Room description",
						Exits:                 map[string]ident.RoomID{"north": "room_2"},
						NavigationDescription: "Through the arch",
						Items:                 []string{"lantern"},
						ImagePath:             "data/images/field_world/room.png",
						RegionID:              "reg_1",
						Hidden:                true,
					}},
				}},
			},
		},
		Triggers: []world.Trigger{{
			Key:         "trig_1",
			CharacterID: "char_a",
			Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 2},
			Narration:   &world.TriggerNarration{Name: "Bell", Direction: "Ring the bell."},
			Repeat:      true,
			RoomID:      "room_1",
			RegionID:    "reg_1",
			Loads: world.TriggerLoads{
				Characters: []ident.CharacterID{"char_a"},
				Lore:       []ident.LoreKey{"lore_1"},
			},
			Objective: "obj_1",
			After:     &afterVal,
			Name:      "Bell reminder",
			Nudge:     "Mention the bell.",
			Every:     &everyVal,
		}},
		Lorebook: world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{{
				CharacterID: "char_a",
				Mode:        world.LoadKeyed,
				Keys:        []string{"warden"},
			}},
			Entries: []world.LoreEntry{{
				Key:  "lore_1",
				Name: "Bell Lore",
				Text: "Bronze bell.",
				Mode: world.LoadAlwaysOn,
				Keys: []string{"bell"},
			}},
		},
		Objectives: []world.Objective{{
			Key:       "obj_1",
			Name:      "The key",
			Direction: "Find the key.",
			DoneWhen:  "The Persona found the key.",
			DoneBy:    "trig_1",
			Place:     "reg_1",
			Shows:     []ident.RoomID{"room_1"},
			Needs:     []ident.ObjectiveKey{"obj_0"},
			Material:  []ident.LoreKey{"lore_1"},
		}},
	}
	inChar := world.Character{
		WorldKey: "field_world",
		ID:       "char_a",
		CardSheet: world.CardSheet{
			Name:            "Char A",
			Description:     "Char desc",
			Personality:     "Char pers",
			Scenario:        "Char scen",
			Secrets:         "Char sec",
			ExampleDialogue: "Hello!",
			Inventory:       []string{"key"},
			Relationships:   []world.Relationship{{With: "char_b", Static: "Rival"}, {WithPersona: true, Static: "Trusts traveler"}},
			ProfileImage:    "data/images/field_world/char_p.png",
			HeadshotImage:   "data/images/field_world/char_h.png",
			Colour:          "#ff9ecb",
		},
	}
	inWorldPersona := world.Persona{
		Key:      "pers_a",
		WorldKey: "field_world",
		CardSheet: world.CardSheet{
			Name:            "Persona A",
			Description:     "Pers desc",
			Personality:     "Pers pers",
			Scenario:        "Pers scen",
			Secrets:         "Pers sec",
			ExampleDialogue: "Hi!",
			Inventory:       []string{"map"},
			Relationships:   []world.Relationship{{With: "char_a", Static: "Ally"}},
			ProfileImage:    "data/images/field_world/pers_p.png",
			HeadshotImage:   "data/images/field_world/pers_h.png",
			Colour:          "#7fd9ff",
		},
	}
	inFreePersona := world.Persona{
		Key:      "free_hero",
		WorldKey: "",
		CardSheet: world.CardSheet{
			Name:            "Free Hero",
			Description:     "Free desc",
			Personality:     "Free pers",
			Scenario:        "Free scen",
			Secrets:         "Free sec",
			ExampleDialogue: "Hey!",
			Inventory:       []string{"coin"},
			Relationships:   []world.Relationship{{With: "char_a", Static: "Friend"}},
			ProfileImage:    "data/images/field_world/free_p.png",
			HeadshotImage:   "data/images/field_world/free_h.png",
			Colour:          "#8ee6a8",
		},
	}
	inPreset := preset.Preset{
		ID:             "preset_custom_sys",
		Name:           "Custom System",
		Type:           preset.System,
		Role:           "System role",
		Instructions:   "System instructions",
		WritingStyle:   "System style",
		OutputFormat:   "System output",
		AllowedModes:   []world.NarratorMode{world.ModeInteractiveFiction, world.ModeNovel},
		IsDefault:      true,
		Parameters:     preset.GenerationParameters{Temperature: &tempVal, TopP: &topPVal, Custom: map[string]any{"top_k": float64(20)}},
		OptionCount:    &optCount,
		ResponseLength: preset.LengthModerate,
		SpeakerMarkup:  true,
	}

	inState := story.SwipeState{
		CurrentRoomID: "added_1",
		AddedRooms: map[ident.RoomID]story.AddedRoom{
			"added_1": {
				ID:          "added_1",
				Name:        "Side Alley",
				Description: "Narrow alley",
				RegionID:    "reg_1",
				Joins:       "room_1",
				Direction:   "east",
			},
		},
		PlayerChosenRoom:  true,
		CharactersPresent: []ident.CharacterID{"char_a"},
		Encounters: map[ident.CharacterID]story.Encounter{
			"char_a": {TimesMet: 3},
		},
		FiredTriggers: []ident.TriggerKey{"trig_1"},
		EventRecord: &story.EventRecord{
			TriggerKey: "trig_1",
			Repeat:     true,
			Name:       "Bell",
			Direction:  "Ring.",
		},
		LoadedEntries: story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{"char_a": 1},
			Lore:       map[ident.LoreKey]ident.MessageID{"lore_1": 2},
		},
		HeldByRepeatingTriggers: []world.LoadedEntryKey{world.LoreEntryKey("lore_1")},
		Objectives: story.ObjectiveProgress{
			"obj_1": {
				Status:     story.ObjectiveDone,
				Narrations: 2,
				StartedAt:  &startedID,
				EndedAt:    &endedID,
				Quote:      "Found the key.",
			},
		},
		NarrationCount:  5,
		NudgeFirstShown: map[ident.TriggerKey]int{"trig_1": 2},
	}

	inMsgSwipe := func(text string) ports.ImportedSwipe {
		return ports.ImportedSwipe{
			Swipe: story.NewSwipe{
				Text:                 text,
				StartPremise:         "Start premise.",
				Authored:             true,
				EventRecord:          &story.EventRecord{TriggerKey: "trig_1", Repeat: true, Name: "Bell", Direction: "Ring."},
				GuideDirection:       "Guide text",
				ImpersonateDirection: "Imp text",
				State:                inState,
			},
			Edited: true,
			RewriteChat: []story.RewriteRequest{{
				ID:         9,
				Text:       "Make it darker.",
				ShownDraft: 1,
				Drafts: []story.Draft{
					{ID: 10, Text: "Draft zero.", Used: true, CreatedAt: createdAt},
					{ID: 11, Text: "Darker opening.", Used: true, CreatedAt: createdAt},
				},
			}},
			MemoryEntries: []story.NewMemoryEntry{{
				FirstMessageID: 1,
				LastMessageID:  2,
				StoryTime:      "Dawn",
				Place:          "Region 1",
				TookPart:       []string{"Char A"},
				Others:         []string{"Free Hero"},
				WhatHappened:   "Arrived at dawn.",
				Position:       1,
			}},
			CardChanges: []ports.ImportedCardChange{{
				Undone:    true,
				CreatedAt: createdAt,
				Change: story.NewCardChange{
					Origin:          story.OriginMemoryWriter,
					SourceMessageID: 1,
					TargetKind:      story.CardCharacter,
					TargetID:        "char_a",
					TargetName:      "Char A",
					Field:           story.FieldRelationship,
					PartnerKind:     story.CardCharacter,
					PartnerID:       "char_b",
					PartnerName:     "Char B",
					ReplacedText:    "Old rel",
					NewText:         "New rel",
				},
			}},
			HistoryCuts: []ports.ImportedHistoryCut{{
				CreatedAt: createdAt,
				Cut: story.NewHistoryCutRecord{
					FirstLeftMessageID:  1,
					LastLeftMessageID:   2,
					DroppedLoreIDs:      []ident.LoreKey{"lore_1"},
					DroppedCharacterIDs: []ident.CharacterID{"char_a"},
				},
			}},
		}
	}

	inGameFile := games.GameFile{
		FormatVersion: games.GameFileFormatVersion,
		World: catalogue.WorldFile{
			FormatVersion: catalogue.WorldFileFormatVersion,
			World:         inWorld,
			Characters:    []world.Character{inChar},
			Personas:      []world.Persona{inWorldPersona},
			Images: map[string][]byte{
				"images/field_world/default.png": minimalValidPNG,
				"images/field_world/room.png":    minimalValidPNG,
				"images/field_world/char_p.png":  minimalValidPNG,
				"images/field_world/char_h.png":  minimalValidPNG,
				"images/field_world/pers_p.png":  minimalValidPNG,
				"images/field_world/pers_h.png":  minimalValidPNG,
				"images/field_world/free_p.png":  minimalValidPNG,
				"images/field_world/free_h.png":  minimalValidPNG,
			},
		},
		FreePersona: &inFreePersona,
		Presets:     []preset.Preset{inPreset},
		Game: story.Game{
			ID:          7,
			WorldKey:    "field_world",
			PersonaKey:  "free_hero",
			Name:        "field_world_20261201",
			DisplayName: "Field Game",
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
			Failure:     &failure.Failure{Line: "Warning line", Raw: "Raw details"},
			Settings: story.GameSettings{
				NarratorMode:    world.ModeInteractiveFiction,
				Perspective:     world.PerspectiveSecond,
				Tense:           world.TensePresent,
				Presets:         settings.ModePresetBundle{System: "preset_custom_sys", Quantifier: "q", ObjectiveCheck: "oc", Impersonate: "i", Options: "o"},
				OptionsAlwaysOn: true,
				AllowRoomChange: true,
				Nudges:          story.NudgesOff,
				Events:          story.EventsManual,
				AuthorsNote:     "Keep tension high.",
			},
		},
		Dock: story.Dock{
			Offered: []string{"Look closely"},
			Failure: &failure.Failure{Line: "Options fail", Raw: "Options raw"},
		},
		Messages: []ports.ImportedMessage{
			{
				SourceID:         1,
				Kind:             story.MessageOpeningNarration,
				Timestamp:        createdAt,
				ActiveSwipeIndex: 1,
				Swipes:           []ports.ImportedSwipe{inMsgSwipe("Opening swipe 0."), inMsgSwipe("Opening narration.")},
			},
			{
				SourceID:         2,
				Kind:             story.MessageNarration,
				Timestamp:        updatedAt,
				ActiveSwipeIndex: 1,
				Swipes:           []ports.ImportedSwipe{inMsgSwipe("Second swipe 0."), inMsgSwipe("Second message.")},
			},
		},
		PlayerChanges: []story.PlayerChange{
			{
				ID:          5,
				GameID:      7,
				TargetKind:  story.CardCharacter,
				TargetID:    "char_a",
				Field:       story.FieldRelationship,
				PartnerKind: story.CardCharacter,
				PartnerID:   "char_b",
				NewText:     "Updated rel",
				WorldText:   "Old rel",
				CreatedAt:   updatedAt,
			},
			{
				ID:         6,
				GameID:     7,
				TargetKind: story.CardPersona,
				Field:      story.FieldSecrets,
				UseWorld:   true,
				WorldText:  "Free sec",
				CreatedAt:  updatedAt,
			},
		},
	}

	ignore := map[string]bool{
		"GameFile.World.World.Characters":                                                true,
		"GameFile.World.Characters[].Relationships[].With":                               true,
		"GameFile.World.Characters[].Relationships[].WithPersona":                        true,
		"GameFile.World.Personas[].Relationships[].WithPersona":                          true,
		"GameFile.FreePersona.Relationships[].WithPersona":                               true,
		"GameFile.World.Images[val][]":                                                   true,
		"GameFile.FreePersona.WorldKey":                                                  true,
		"GameFile.Game.ID":                                                               true,
		"GameFile.PlayerChanges":                                                         true,
		"GameFile.Messages[].Swipes[].Swipe.LLMMessageID":                                true,
		"GameFile.Messages[].Swipes[].Swipe.State.HeldByRepeatingTriggers[].CharacterID": true,
		"GameFile.Messages[].Swipes[].RewriteChat[].ID":                                  true,
		"GameFile.Messages[].Swipes[].RewriteChat[].Drafts[].ID":                         true,
		"GameFile.Messages[].Swipes[].RewriteChat[].Drafts[].LLMMessageID":               true,
	}
	assertAllFieldsNonZero(t, "GameFile", reflect.ValueOf(inGameFile), ignore)
	assertCollectionFieldsNonZero(t, "CharRelationships", reflect.ValueOf(inChar.Relationships))
	assertCollectionFieldsNonZero(t, "PlayerChanges", reflect.ValueOf(inGameFile.PlayerChanges))

	codec := datafiles.GameFileCodec{}
	zipBytes, err := codec.EncodeGameFile(inGameFile)
	if err != nil {
		t.Fatalf("EncodeGameFile: %v", err)
	}

	decoded, err := codec.DecodeGameFile(zipBytes)
	if err != nil {
		t.Fatalf("DecodeGameFile: %v", err)
	}

	want := inGameFile
	want.Game.ID = 0
	want.PlayerChanges = append([]story.PlayerChange(nil), inGameFile.PlayerChanges...)
	for i := range want.PlayerChanges {
		want.PlayerChanges[i].ID = 0
		want.PlayerChanges[i].GameID = 0
	}
	for mi := range want.Messages {
		for si := range want.Messages[mi].Swipes {
			for ri := range want.Messages[mi].Swipes[si].RewriteChat {
				want.Messages[mi].Swipes[si].RewriteChat[ri].ID = 0
				for di := range want.Messages[mi].Swipes[si].RewriteChat[ri].Drafts {
					want.Messages[mi].Swipes[si].RewriteChat[ri].Drafts[di].ID = 0
				}
			}
		}
	}

	if !reflect.DeepEqual(decoded, want) {
		t.Fatalf("DecodeGameFile mismatch:\n got: %#v\nwant: %#v", decoded, want)
	}
}

func TestDecodeGameFileRejectsHostileAndInvalidInputs(t *testing.T) {
	t.Parallel()
	gameCodec := datafiles.GameFileCodec{}
	worldCodec := datafiles.WorldFileCodec{}

	worldZip, err := worldCodec.EncodeWorldFile(catalogue.WorldFile{
		FormatVersion: catalogue.WorldFileFormatVersion,
		World: world.World{
			WorldMeta: world.WorldMeta{
				Key:          "w1",
				Name:         "W1",
				NarratorMode: world.ModeNovel,
				Perspective:  world.PerspectiveThird,
				Tense:        world.TensePast,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	makeZip := func(entries map[string][]byte) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, data := range entries {
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(data); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	makeSymlinkZip := func() []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, data := range map[string]string{
			"format.json":         `{"format_version":1,"format_kind":"game"}`,
			"worlds/a/world.json": `{"id":"a","name":"A","description":"D"}`,
			"game.json":           `{"world_key":"a","persona_key":"p","name":"g","display_name":"G","settings":{"narrator_mode":"novel","perspective":"third","tense":"past","presets":{}},"dock":{"offered":[]},"messages":[],"player_changes":[]}`,
		} {
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(data)); err != nil {
				t.Fatal(err)
			}
		}
		fh := &zip.FileHeader{Name: "images/link.png"}
		fh.SetMode(fs.ModeSymlink | 0o777)
		w, err := zw.CreateHeader(fh)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("/etc/passwd")); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	validFormat := []byte(`{"format_version":1,"format_kind":"game"}`)
	validWorld := []byte(`{"id":"a","name":"A","description":"D"}`)
	validGame := []byte(`{"world_key":"a","persona_key":"p","name":"g","display_name":"G","settings":{"narrator_mode":"novel","perspective":"third","tense":"past","presets":{}},"dock":{"offered":[]},"messages":[],"player_changes":[]}`)

	cases := []struct {
		name string
		raw  []byte
		want string
	}{
		{"non-zip", []byte("not a zip"), "not a valid zip"},
		{"damaged zip", append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0xff}, 40)...), "not a valid zip"},
		{"empty zip", makeZip(nil), "empty"},
		{"world file rejected", worldZip, "not a Game file"},
		{"missing format.json", makeZip(map[string][]byte{"worlds/a/world.json": validWorld, "game.json": validGame}), "missing format.json"},
		{"newer format version", makeZip(map[string][]byte{
			"format.json":         []byte(`{"format_version":99,"format_kind":"game"}`),
			"worlds/a/world.json": validWorld,
			"game.json":           validGame,
		}), "format version 99"},
		{"missing game.json", makeZip(map[string][]byte{
			"format.json":         validFormat,
			"worlds/a/world.json": validWorld,
		}), "missing game.json"},
		{"symlink entry", makeSymlinkZip(), "unsafe link entry"},
		{"path traversal", makeZip(map[string][]byte{
			"format.json":         validFormat,
			"worlds/a/world.json": validWorld,
			"game.json":           validGame,
			"../evil.txt":         []byte("x"),
		}), "unsafe path"},
		{"settings.json forbidden", makeZip(map[string][]byte{
			"format.json":         validFormat,
			"worlds/a/world.json": validWorld,
			"game.json":           validGame,
			"settings.json":       []byte(`{}`),
		}), "settings"},
		{"llm_messages.json forbidden", makeZip(map[string][]byte{
			"format.json":         validFormat,
			"worlds/a/world.json": validWorld,
			"game.json":           validGame,
			"llm_messages.json":   []byte(`[]`),
		}), "LLM messages"},
		{"multiple free personas forbidden", makeZip(map[string][]byte{
			"format.json":         validFormat,
			"worlds/a/world.json": validWorld,
			"game.json":           validGame,
			"personas/p1.json":    []byte(`{"name":"P1"}`),
			"personas/p2.json":    []byte(`{"name":"P2"}`),
		}), "at most one Free Persona"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := gameCodec.DecodeGameFile(tc.raw); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("DecodeGameFile(%s) = %v, want error containing %q", tc.name, err, tc.want)
			}
		})
	}

	many := map[string][]byte{
		"format.json":         validFormat,
		"worlds/a/world.json": validWorld,
		"game.json":           validGame,
	}
	for i := 0; i < games.MaxGameZipEntries+1; i++ {
		many[filepath.ToSlash(filepath.Join("images", "i"+fmtNum(i)+".png"))] = minimalValidPNG
	}
	if _, err := gameCodec.DecodeGameFile(makeZip(many)); err == nil || !strings.Contains(err.Error(), "too many files") {
		t.Fatalf("too-many-entries err = %v", err)
	}

	var bomb bytes.Buffer
	zwBomb := zip.NewWriter(&bomb)
	for i := range 15 {
		addZipEntryWithListedSize(t, zwBomb, "images/b"+fmtNum(i)+".png", nil, 9*1024*1024)
	}
	if err := zwBomb.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := gameCodec.DecodeGameFile(bomb.Bytes()); err == nil || !strings.Contains(err.Error(), "unpacked Game file exceeds") {
		t.Fatalf("zip-bomb err = %v", err)
	}

	var liar bytes.Buffer
	zwLiar := zip.NewWriter(&liar)
	addZipEntryWithListedSize(t, zwLiar, "format.json", validFormat, 1)
	if err := zwLiar.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := gameCodec.DecodeGameFile(liar.Bytes()); err == nil || !strings.Contains(err.Error(), "the zip is damaged") {
		t.Fatalf("entry larger than its listed size: err = %v", err)
	}

	var validGameBuf bytes.Buffer
	zw := zip.NewWriter(&validGameBuf)
	for name, content := range map[string][]byte{
		"format.json":         validFormat,
		"worlds/a/world.json": validWorld,
		"game.json":           validGame,
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write(content)
	}
	_ = zw.Close()
	if _, err := worldCodec.DecodeWorldFile(validGameBuf.Bytes()); err == nil || !strings.Contains(err.Error(), "not a World file") {
		t.Fatalf("WorldFileCodec.DecodeWorldFile(gameFile) = %v, want not a World file", err)
	}
	_ = json.Valid
}

func TestServiceGameExportImportRoundTripsEveryStoredRecordField(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	shipped := storetest.DefaultShipped()
	freeImg := storetest.MakeImage(world.ImagePNG, minimalValidPNG)
	freeImgRef := world.UploadedImagePrefix + freeImg.Hash
	shipped.Worlds[0].DefaultRoomImage = freeImgRef
	for i := range shipped.Worlds[0].Triggers {
		if shipped.Worlds[0].Triggers[i].After != nil && shipped.Worlds[0].Triggers[i].Objective == "" {
			shipped.Worlds[0].Triggers[i].Objective = "obj-1"
		}
	}
	for i := range shipped.Characters {
		if shipped.Characters[i].WorldKey == "alpha" && shipped.Characters[i].ProfileImage != "" {
			shipped.Characters[i].ProfileImage = freeImgRef
		}
	}
	for i := range shipped.Personas {
		if shipped.Personas[i].Key == "hero-alpha" {
			shipped.Personas[i].Key = "hero_alpha"
		}
	}
	srcClock := storetest.NewClock(storetest.BaseTime())
	srcStore, err := memstore.Open(ports.Options{Shipped: shipped, Clock: srcClock.Now})
	storetest.WantOK(t, "Open src memstore", err)
	storetest.WantOK(t, "PutImage free", storetest.PutImage(ctx, srcStore, freeImg))
	storetest.WantOK(t, "SavePersona", srcStore.SavePersona(ctx, world.Persona{
		Key: "free_full",
		CardSheet: world.CardSheet{
			Name: "Free Hero", Description: "Desc", Personality: "Pers", Scenario: "Scen",
			Secrets: "Sec", ExampleDialogue: "Hi", Inventory: []string{"key"},
			Relationships: []world.Relationship{{With: "aria", Static: "Ally"}},
			ProfileImage:  freeImgRef, HeadshotImage: freeImgRef, Colour: "#c9a7ff",
		},
	}))

	gs := storetest.SampleGameSettings()
	gs.AllowRoomChange = true
	gs.Nudges = story.NudgesOff
	gs.Events = story.EventsManual
	gs.AuthorsNote = "Keep every field intact."
	gid, err := srcStore.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "free_full", Name: "full_roundtrip_game", DisplayName: "Full Roundtrip", Settings: gs,
	})
	storetest.WantOK(t, "CreateGame", err)

	story0, err := srcStore.Story(ctx, gid)
	storetest.WantOK(t, "Story", err)
	openID := story0[0].ID

	storetest.WantOK(t, "Update rich game", srcStore.Update(ctx, gid, func(tx ports.GameTx) error {
		st := storetest.SampleSwipeState("yard")
		st.AddedRooms["cell"] = story.AddedRoom{ID: "cell", Name: "Cell", Description: "Stone cell.", RegionID: "outer", Joins: "yard", Direction: "down"}
		st.PlayerChosenRoom = true
		st.EventRecord = &story.EventRecord{TriggerKey: "trig-bell", Repeat: true, Name: "Bell", Direction: "Ring."}
		st.HeldByRepeatingTriggers = []world.LoadedEntryKey{world.LoreEntryKey("bell-lore"), world.CharacterEntryKey("aria")}
		st.LoadedEntries.Characters["aria"] = openID
		st.LoadedEntries.Lore["bell-lore"] = openID
		st.Objectives["obj-1"] = story.ObjectiveState{Status: story.ObjectiveDone, Narrations: 1, StartedAt: new(ident.MessageID(0)), EndedAt: new(openID), Quote: "Done."}
		st.Objectives["obj-2"] = story.ObjectiveState{Status: story.ObjectiveCurrent, Narrations: 1, StartedAt: new(openID)}

		ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
			Text: "Sw 0.", StartPremise: "Prem 0.", Authored: true,
			LLMMessageID:         storetest.Int64Ptr(1),
			EventRecord:          &story.EventRecord{TriggerKey: "trig-bell", Repeat: true, Name: "Bell", Direction: "Ring."},
			GuideDirection:       "Guide 0",
			ImpersonateDirection: "Imp 0",
			State:                st,
		}})
		if e != nil {
			return e
		}
		mid := ids[0]
		rq0, e := tx.AddChatRequest(mid, "req 0")
		if e != nil {
			return e
		}
		if _, e = tx.StoreDraft(mid, rq0, "draft 0", storetest.Int64Ptr(1)); e != nil {
			return e
		}
		d1, e := tx.StoreDraft(mid, rq0, "draft 1", storetest.Int64Ptr(2))
		if e != nil {
			return e
		}
		if _, e = tx.UseDraft(mid, d1); e != nil {
			return e
		}
		if _, e = tx.AddSwipe(mid, story.NewSwipe{
			Text: "Sw 2.", StartPremise: "Prem 2.", Authored: true,
			LLMMessageID:         storetest.Int64Ptr(3),
			EventRecord:          &story.EventRecord{TriggerKey: "trig-bell", Repeat: true, Name: "Bell", Direction: "Ring."},
			GuideDirection:       "Guide 2",
			ImpersonateDirection: "Imp 2",
			State:                st,
		}); e != nil {
			return e
		}
		if e = tx.EditMessage(mid, "Sw 2 edited."); e != nil {
			return e
		}
		rq2, e := tx.AddChatRequest(mid, "req 2")
		if e != nil {
			return e
		}
		if _, e = tx.StoreDraft(mid, rq2, "draft 2a", storetest.Int64Ptr(4)); e != nil {
			return e
		}
		if _, e = tx.StoreDraft(mid, rq2, "draft 2b", storetest.Int64Ptr(5)); e != nil {
			return e
		}
		if _, e = tx.SaveMemoryEntries(mid, 2, []story.NewMemoryEntry{{
			FirstMessageID: mid, LastMessageID: mid, StoryTime: "Noon", Place: "Keep",
			TookPart: []string{"Aria"}, Others: []string{"Free Hero"}, WhatHappened: "Spoke at noon.", Position: 1,
		}}); e != nil {
			return e
		}
		ccIDs, e := tx.SaveCardChanges(mid, 2, []story.NewCardChange{{
			Origin: story.OriginMemoryWriter, SourceMessageID: mid, TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
			Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "bram", PartnerName: "Bram",
			ReplacedText: "Old", NewText: "New",
		}})
		if e != nil {
			return e
		}
		if e = tx.SetCardChangeUndone(ccIDs[0], true); e != nil {
			return e
		}
		if _, e = tx.SaveHistoryCuts(mid, 2, []story.NewHistoryCutRecord{{
			FirstLeftMessageID:  openID,
			LastLeftMessageID:   mid,
			DroppedLoreIDs:      []ident.LoreKey{"bell-lore"},
			DroppedCharacterIDs: []ident.CharacterID{"aria"},
		}}); e != nil {
			return e
		}
		if e = tx.SavePlayerChanges(
			story.NewPlayerChange{
				TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "bram",
				NewText: "New rel", WorldText: "Old rel",
			},
			story.NewPlayerChange{
				TargetKind: story.CardPersona, Field: story.FieldSecrets,
				UseWorld: true, WorldText: "Sec",
			},
		); e != nil {
			return e
		}
		if e = tx.SetFailure(&failure.Failure{Line: "Game fail", Raw: "Raw game fail"}); e != nil {
			return e
		}
		return tx.SetDock(story.Dock{Offered: []string{"Do X"}, Failure: &failure.Failure{Line: "Dock fail", Raw: "Raw dock fail"}})
	}))

	srcRec, err := srcStore.GameFileRecords(ctx, gid)
	storetest.WantOK(t, "GameFileRecords src", err)

	assertAllFieldsNonZero(t, "Game", reflect.ValueOf(srcRec.Game), nil)
	assertAllFieldsNonZero(t, "FreePersona", reflect.ValueOf(srcRec.FreePersona), map[string]bool{
		"FreePersona.WorldKey":                    true,
		"FreePersona.Relationships[].WithPersona": true,
	})
	assertAllFieldsNonZero(t, "Dock", reflect.ValueOf(srcRec.Dock), nil)
	assertAllFieldsNonZero(t, "MemoryEntries", reflect.ValueOf(srcRec.MemoryEntries), nil)
	assertAllFieldsNonZero(t, "CardChanges", reflect.ValueOf(srcRec.CardChanges), nil)
	assertAllFieldsNonZero(t, "HistoryCuts", reflect.ValueOf(srcRec.HistoryCuts), nil)
	assertCollectionFieldsNonZero(t, "PlayerChanges", reflect.ValueOf(srcRec.PlayerChanges))
	assertCollectionFieldsNonZero(t, "Story", reflect.ValueOf(srcRec.Story))
	assertCollectionFieldsNonZero(t, "RewriteChats", reflect.ValueOf(srcRec.RewriteChats))

	codec := datafiles.GameFileCodec{}
	srcSvc := games.New(srcStore, srcClock, nil, nil).WithGameFiles(codec, nil)
	exp, err := srcSvc.Export(ctx, gid)
	storetest.WantOK(t, "Export", err)

	dstShipped := ports.Shipped{
		Worlds:          []world.World{storetest.ShippedWorldBeta()},
		Presets:         storetest.DefaultShipped().Presets,
		DefaultSettings: storetest.DefaultShipped().DefaultSettings,
	}
	dstClock := storetest.NewClock(storetest.BaseTime())
	dstStore, err := memstore.Open(ports.Options{Shipped: dstShipped, Clock: dstClock.Now})
	storetest.WantOK(t, "Open dst memstore", err)
	dstSvc := games.New(dstStore, dstClock, nil, nil).WithGameFiles(codec, nil)
	newGID, err := dstSvc.Import(ctx, exp.Data)
	storetest.WantOK(t, "Import", err)

	dstRec, err := dstStore.GameFileRecords(ctx, newGID)
	storetest.WantOK(t, "GameFileRecords dst", err)

	normMsgIDs := func(r ports.GameFileRecords) ports.GameFileRecords {
		idMap := make(map[ident.MessageID]ident.MessageID, len(r.Story))
		for i, m := range r.Story {
			idMap[m.ID] = ident.MessageID(i + 1)
		}
		r.Game.ID = 0
		for i := range r.Presets {
			r.Presets[i].IsDefault = false
		}
		for i := range r.Story {
			r.Story[i].ID = idMap[r.Story[i].ID]
			r.Story[i].GameID = 0
			for j := range r.Story[i].Swipes {
				r.Story[i].Swipes[j].LLMMessageID = nil
				r.Story[i].Swipes[j].State = story.RemapSwipeState(r.Story[i].Swipes[j].State, idMap)
			}
		}
		for i := range r.RewriteChats {
			r.RewriteChats[i].MessageID = idMap[r.RewriteChats[i].MessageID]
			for j := range r.RewriteChats[i].Requests {
				r.RewriteChats[i].Requests[j].ID = 0
				for k := range r.RewriteChats[i].Requests[j].Drafts {
					r.RewriteChats[i].Requests[j].Drafts[k].ID = 0
					r.RewriteChats[i].Requests[j].Drafts[k].LLMMessageID = nil
				}
			}
		}
		for i := range r.MemoryEntries {
			r.MemoryEntries[i].ID = 0
			r.MemoryEntries[i].OwningMessageID = idMap[r.MemoryEntries[i].OwningMessageID]
			r.MemoryEntries[i].FirstMessageID = idMap[r.MemoryEntries[i].FirstMessageID]
			r.MemoryEntries[i].LastMessageID = idMap[r.MemoryEntries[i].LastMessageID]
		}
		for i := range r.CardChanges {
			r.CardChanges[i].ID = 0
			r.CardChanges[i].GameID = 0
			if r.CardChanges[i].OwningMessageID != nil {
				nid := idMap[*r.CardChanges[i].OwningMessageID]
				r.CardChanges[i].OwningMessageID = &nid
			}
			if nid, ok := idMap[r.CardChanges[i].SourceMessageID]; ok {
				r.CardChanges[i].SourceMessageID = nid
			}
		}
		for i := range r.HistoryCuts {
			r.HistoryCuts[i].ID = 0
			r.HistoryCuts[i].GameID = 0
			r.HistoryCuts[i].OwningMessageID = idMap[r.HistoryCuts[i].OwningMessageID]
			r.HistoryCuts[i].FirstLeftMessageID = idMap[r.HistoryCuts[i].FirstLeftMessageID]
			r.HistoryCuts[i].LastLeftMessageID = idMap[r.HistoryCuts[i].LastLeftMessageID]
		}
		for i := range r.PlayerChanges {
			r.PlayerChanges[i].ID = 0
			r.PlayerChanges[i].GameID = 0
		}
		return r
	}
	ns := normMsgIDs(srcRec)
	nd := normMsgIDs(dstRec)
	if !reflect.DeepEqual(ns, nd) {
		t.Fatalf("Service Export->Import GameFileRecords mismatch:\nsrc: %#v\ndst: %#v", ns, nd)
	}
}

func assertCollectionFieldsNonZero(t *testing.T, root string, val reflect.Value) {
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
	walk(root, val)

	var checkType func(prefix string, typ reflect.Type)
	checkType = func(prefix string, typ reflect.Type) {
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ.Kind() == reflect.Struct {
			if typ == reflect.TypeOf(time.Time{}) {
				if !nonZero[prefix] {
					t.Errorf("%s is zero across fixture", prefix)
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
				if !nonZero[fieldPath] {
					t.Errorf("%s is zero across fixture", fieldPath)
				}
				checkType(fieldPath, sf.Type)
			}
			return
		}
		if typ.Kind() == reflect.Slice {
			if !nonZero[prefix] {
				t.Errorf("%s is empty across fixture", prefix)
			}
			checkType(prefix+"[]", typ.Elem())
			return
		}
		if typ.Kind() == reflect.Map {
			if !nonZero[prefix] {
				t.Errorf("%s is empty across fixture", prefix)
			}
			checkType(prefix+"[key]", typ.Key())
			checkType(prefix+"[val]", typ.Elem())
		}
	}
	checkType(root, val.Type())
}

func TestGameFileRefusesConnectionsJSON(t *testing.T) {
	t.Parallel()
	raw := testZipBytes(t, map[string][]byte{
		"format.json":         []byte(`{"format_version":1,"format_kind":"game"}`),
		"worlds/a/world.json": []byte(`{"id":"a","name":"A","description":"D"}`),
		"game.json":           []byte(`{"world_key":"a","persona_key":"p","name":"g","display_name":"G","settings":{"narrator_mode":"novel","perspective":"third","tense":"past","presets":{}},"dock":{"offered":[]},"messages":[],"player_changes":[]}`),
		"connections.json":    []byte(`{}`),
	})
	const want = "invalid input: a Game file cannot include settings, connections, prompt presets folder, or LLM messages"
	if _, err := (datafiles.GameFileCodec{}).DecodeGameFile(raw); err == nil || err.Error() != want {
		t.Fatalf("DecodeGameFile with connections.json = %v, want %q", err, want)
	}
}

func TestLegacyGameFileWithoutNudgesAndEventsDecodesAsNormal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shipped := storetest.SampleShipped()
	shipped.Worlds[0].DefaultRoomImage = ""
	for ri := range shipped.Worlds[0].Map.Regions {
		for rmi := range shipped.Worlds[0].Map.Regions[ri].Rooms {
			shipped.Worlds[0].Map.Regions[ri].Rooms[rmi].ImagePath = ""
		}
	}
	for i := range shipped.Characters {
		shipped.Characters[i].ProfileImage = ""
		shipped.Characters[i].HeadshotImage = ""
	}
	for i := range shipped.Personas {
		shipped.Personas[i].ProfileImage = ""
		shipped.Personas[i].HeadshotImage = ""
	}
	clk := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clk.Now})
	storetest.WantOK(t, "Open memstore", err)
	bundle, ok := shipped.DefaultSettings.PresetsOf(shipped.Worlds[0].NarratorMode)
	if !ok {
		t.Fatal("missing mode defaults for SampleShipped")
	}
	gs := story.SettingsOf(shipped.Worlds[0], bundle)
	gs.Nudges = story.NudgesOff
	gs.Events = story.EventsManual
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "tower", PersonaKey: "amy", Name: "legacy_file_src", DisplayName: "Legacy", Settings: gs,
	})
	storetest.WantOK(t, "CreateGame", err)

	codec := datafiles.GameFileCodec{}
	svc := games.New(st, clk, nil, nil).WithGameFiles(codec, nil)
	exp, err := svc.Export(ctx, gid)
	storetest.WantOK(t, "Export", err)

	zr, err := zip.NewReader(bytes.NewReader(exp.Data), int64(len(exp.Data)))
	storetest.WantOK(t, "zip.NewReader", err)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range zr.File {
		rc, err := f.Open()
		storetest.WantOK(t, "open zip entry", err)
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		storetest.WantOK(t, "read zip entry", err)
		if f.Name == "game.json" {
			var doc map[string]any
			storetest.WantOK(t, "unmarshal game.json", json.Unmarshal(data, &doc))
			sMap, ok := doc["settings"].(map[string]any)
			if !ok {
				t.Fatalf("settings = %T, want map[string]any", doc["settings"])
			}
			delete(sMap, "nudges")
			delete(sMap, "events")
			data, err = json.Marshal(doc)
			storetest.WantOK(t, "marshal legacy game.json", err)
		}
		w, err := zw.Create(f.Name)
		storetest.WantOK(t, "create zip entry", err)
		_, err = w.Write(data)
		storetest.WantOK(t, "write zip entry", err)
	}
	storetest.WantOK(t, "close zip writer", zw.Close())

	decoded, err := codec.DecodeGameFile(buf.Bytes())
	storetest.WantOK(t, "DecodeGameFile legacy", err)
	if decoded.Game.Settings.Nudges != story.NudgesNormal || decoded.Game.Settings.Events != story.EventsNormal {
		t.Fatalf("legacy decoded settings = (%q, %q), want (normal, normal)", decoded.Game.Settings.Nudges, decoded.Game.Settings.Events)
	}

	dstStore, err := memstore.Open(ports.Options{Shipped: ports.Shipped{
		Presets:         storetest.SampleShipped().Presets,
		DefaultSettings: storetest.SampleShipped().DefaultSettings,
	}, Clock: clk.Now})
	storetest.WantOK(t, "Open dst memstore", err)
	dstSvc := games.New(dstStore, clk, nil, nil).WithGameFiles(codec, nil)
	impID, err := dstSvc.Import(ctx, buf.Bytes())
	storetest.WantOK(t, "Import legacy game file", err)
	impGame, err := dstStore.Game(ctx, impID)
	storetest.WantOK(t, "Game after legacy import", err)
	if impGame.Settings.Nudges != story.NudgesNormal || impGame.Settings.Events != story.EventsNormal {
		t.Fatalf("imported legacy settings = (%q, %q), want (normal, normal)", impGame.Settings.Nudges, impGame.Settings.Events)
	}
}
