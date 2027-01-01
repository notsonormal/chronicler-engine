package datafiles_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestBrowserStorageStateAndGameRoundTripEveryField(t *testing.T) {
	t.Parallel()

	afterVal := 2
	everyVal := 3
	tempVal := 0.7
	topPVal := 0.9
	optCount := 4
	startedID := ident.MessageID(12)
	endedID := ident.MessageID(12)
	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 123456789, time.UTC)
	updatedAt := time.Date(2026, 12, 1, 11, 0, 0, 987654321, time.UTC)

	img := storetest.MakeImage(world.ImagePNG, minimalValidPNG)
	imgRef := world.UploadedImagePrefix + img.Hash

	inWorld := world.World{
		WorldMeta: world.WorldMeta{
			Key:              "field_world",
			Name:             "Field World",
			Description:      "World description",
			StoryFrame:       "Story frame text",
			WritingStyle:     "Writing style text",
			DefaultRoomImage: imgRef,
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
						ImagePath:             imgRef,
						RegionID:              "reg_1",
						Hidden:                true,
					}},
				}},
			},
		},
		Triggers: []world.Trigger{
			{
				Key:         "trig_1",
				Name:        "Bell",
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
			},
			{
				Key:         "trig_2",
				CharacterID: "char_a",
				Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 3},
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
			},
		},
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
			Relationships:   []world.Relationship{{With: "char_b", Static: "Rival"}},
			ProfileImage:    imgRef,
			HeadshotImage:   imgRef,
		},
	}
	inPersona := world.Persona{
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
			ProfileImage:    imgRef,
			HeadshotImage:   imgRef,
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
		IsDefault:      false,
		Parameters:     preset.GenerationParameters{Temperature: &tempVal, TopP: &topPVal, Custom: map[string]any{"top_k": float64(20)}},
		ResponseLength: preset.LengthModerate,
	}
	inOptionsPreset := preset.Preset{
		ID:           "preset_custom_opt",
		Name:         "Custom Options",
		Type:         preset.Options,
		Role:         "Options role",
		Instructions: "Options instructions",
		WritingStyle: "Options style",
		OutputFormat: "Options output",
		AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction, world.ModeNovel},
		IsDefault:    false,
		Parameters:   preset.GenerationParameters{Temperature: &tempVal, TopP: &topPVal, Custom: map[string]any{"top_k": float64(20)}},
		OptionCount:  &optCount,
	}
	inSettings := settings.Settings{
		Connections: []settings.Connection{{
			ID:                "conn_1",
			Name:              "Visitor Key Conn",
			Provider:          settings.ProviderOpenRouter,
			Model:             "openai/gpt-4o-mini",
			APIKey:            "sk-visitor-secret-123",
			BaseURL:           "https://openrouter.example.com/v1",
			SingleUserMessage: true,
			MaxContextTokens:  32768,
			MaxHistoryTokens:  16384,
			MaxOutputTokens:   2048,
			CallTimeoutSecs:   90,
			ReasoningEffort:   settings.EffortLow,
			ProviderOrder:     []string{"deepinfra"},
			PinProviderOrder:  true,
			StructuredAnswers: true,
		}},
		Slots: settings.ConnectionSlots{
			Narration:      "conn_1",
			Quantifier:     "conn_1",
			ObjectiveCheck: "conn_1",
			Impersonate:    "conn_1",
			Options:        "conn_1",
		},
		TextCheck: settings.TextCheck{
			Mode:         settings.TextCheckSpell,
			IgnoredWords: []string{"eldritch"},
		},
		Agents: []settings.Agent{{Name: "quantifier", AgentType: "quantifier", Enabled: true}},
		ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel: {
				System: "preset_custom_sys", Quantifier: "q1", ObjectiveCheck: "o1", Impersonate: "i1", Options: "op1",
			},
		},
		StopStoringPrompts: true,
	}
	inState := datafiles.BrowserStorageState{
		HasActive: true,
		ActiveID:  7,
		Seqs: datafiles.BrowserStorageSeqs{
			Game: 7, Msg: 12, Req: 3, Draft: 4, Mem: 5, Card: 6, HistoryCut: 8, PlayerCard: 9,
		},
		HasSettings: true,
		Settings:    inSettings,
		Worlds:      []world.World{inWorld},
		Characters:  []world.Character{inChar},
		Personas:    []world.Persona{inPersona},
		Presets:     []preset.Preset{inOptionsPreset, inPreset},
		Tombstones:  []datafiles.BrowserStorageTombstone{{Kind: "character", Scope: "alpha", ID: "aria"}},
		ImageHashes: []string{img.Hash},
	}
	back := world.Diff(
		world.NewContents(world.World{}, nil, nil),
		world.NewContents(inWorld, []world.Character{inChar}, []world.Persona{inPersona}),
	)
	at := time.Date(2026, 3, 4, 5, 6, 7, 8, time.UTC)
	inState.Histories = map[ident.WorldKey]world.History{inWorld.Key: {
		Newest: 2, EditedAt: at, LastStep: 2,
		Older: []world.Version{{Number: 1, At: at, Back: back}},
		Undo:  []world.Step{{ID: 1, At: at, Back: back}},
		Redo:  []world.Step{{ID: 2, At: at, Back: back}},
	}}

	assertAllFieldsNonZero(t, "BrowserStorageState", reflect.ValueOf(inState), map[string]bool{
		"BrowserStorageState.Histories":                                true,
		"BrowserStorageState.Worlds[].Characters":                      true,
		"BrowserStorageState.Worlds[].Triggers[].After":                true,
		"BrowserStorageState.Worlds[].Triggers[].Nudge":                true,
		"BrowserStorageState.Worlds[].Triggers[].Every":                true,
		"BrowserStorageState.Worlds[].Triggers[].Narration":            true,
		"BrowserStorageState.Presets[].IsDefault":                      true,
		"BrowserStorageState.Presets[].OptionCount":                    true,
		"BrowserStorageState.Presets[].ResponseLength":                 true,
		"BrowserStorageState.Characters[].Relationships[].WithPersona": true,
		"BrowserStorageState.Personas[].Relationships[].WithPersona":   true,
	})

	encState1, err := datafiles.EncodeBrowserStorageState(inState)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState: %v", err)
	}
	encState2, err := datafiles.EncodeBrowserStorageState(inState)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState 2: %v", err)
	}
	if !bytes.Equal(encState1.Data, encState2.Data) || encState1.Hash != encState2.Hash {
		t.Fatal("EncodeBrowserStorageState is not deterministic")
	}
	decState, err := datafiles.DecodeBrowserStorageState(encState1.Data, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState: %v", err)
	}
	if !reflect.DeepEqual(decState, inState) {
		t.Fatalf("BrowserStorageState round-trip mismatch:\ngot:  %#v\nwant: %#v", decState, inState)
	}

	swipeState := story.SwipeState{
		CurrentRoomID: "added_1",
		AddedRooms: map[ident.RoomID]story.AddedRoom{
			"added_1": {ID: "added_1", Name: "Alley", Description: "Dark", RegionID: "reg_1", Joins: "room_1", Direction: "east"},
		},
		PlayerChosenRoom:  true,
		CharactersPresent: []ident.CharacterID{"char_a"},
		Encounters:        map[ident.CharacterID]story.Encounter{"char_a": {TimesMet: 2}},
		FiredTriggers:     []ident.TriggerKey{"trig_1"},
		EventRecord:       &story.EventRecord{TriggerKey: "trig_1", Repeat: true, Name: "Bell", Direction: "Ring."},
		LoadedEntries: story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{"char_a": 12},
			Lore:       map[ident.LoreKey]ident.MessageID{"lore_1": 12},
		},
		HeldByRepeatingTriggers: []world.LoadedEntryKey{world.LoreEntryKey("lore_1"), world.CharacterEntryKey("char_a")},
		Objectives: story.ObjectiveProgress{
			"obj_1": {Status: story.ObjectiveDone, Narrations: 2, StartedAt: &startedID, EndedAt: &endedID, Quote: "Found it."},
		},
		NarrationCount:  4,
		NudgeFirstShown: map[ident.TriggerKey]int{"trig_1": 2},
	}
	ownMsg := ident.MessageID(12)
	ownSwipe := 1
	inGame := datafiles.BrowserStorageGame{
		Game: story.Game{
			ID:          7,
			WorldKey:    "field_world",
			PersonaKey:  "pers_a",
			Name:        "game_seven",
			DisplayName: "Game Seven",
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
			Failure:     &failure.Failure{Line: "Game err", Raw: "Raw game err"},
			Settings: story.GameSettings{
				NarratorMode:    world.ModeInteractiveFiction,
				Perspective:     world.PerspectiveSecond,
				Tense:           world.TensePresent,
				Presets:         inSettings.ModeDefaults[world.ModeNovel],
				OptionsAlwaysOn: true,
				AllowRoomChange: true,
				Nudges:          story.NudgesInstant,
				Events:          story.EventsManual,
				AuthorsNote:     "Keep it crisp.",
			},
		},
		Dock: story.Dock{Offered: []string{"Look around"}, Failure: &failure.Failure{Line: "Dock err", Raw: "Raw dock err"}},
		Messages: []story.Message{{
			ID:               ownMsg,
			GameID:           7,
			Kind:             story.MessageNarration,
			Timestamp:        createdAt,
			ActiveSwipeIndex: 1,
			Swipes: []story.Swipe{
				{
					Index: 0, Text: "First", StartPremise: "Prem 0", Authored: true, Edited: true,
					EventRecord:    &story.EventRecord{TriggerKey: "trig_1", Repeat: true, Name: "Bell", Direction: "Ring."},
					GuideDirection: "Guide 0", ImpersonateDirection: "Imp 0", State: swipeState,
				},
				{
					Index: 1, Text: "Second", StartPremise: "Prem 1", Authored: true, Edited: true,
					EventRecord:    &story.EventRecord{TriggerKey: "trig_1", Repeat: true, Name: "Bell", Direction: "Ring."},
					GuideDirection: "Guide 1", ImpersonateDirection: "Imp 1", State: swipeState,
				},
			},
		}},
		Chats: map[datafiles.BrowserStorageChatKey]story.RewriteChat{
			{MessageID: ownMsg, SwipeIndex: ownSwipe}: {
				MessageID: ownMsg,
				Requests: []story.RewriteRequest{{
					ID: 3, Text: "Shorter", ShownDraft: 1,
					Drafts: []story.Draft{
						{ID: 4, Text: "Short draft.", Used: true, CreatedAt: updatedAt},
						{ID: 10, Text: "Shorter draft.", Used: true, CreatedAt: updatedAt},
					},
				}},
			},
		},
		Memories: []story.MemoryEntry{{
			ID: 5, OwningMessageID: ownMsg, OwningSwipeIndex: ownSwipe,
			FirstMessageID: ownMsg, LastMessageID: ownMsg,
			StoryTime: "Noon", Place: "Hall", TookPart: []string{"Persona A"}, Others: []string{"Char A"},
			WhatHappened: "Met.", Position: 1,
		}},
		Cards: []story.CardChange{{
			ID: 6, GameID: 7, OwningMessageID: &ownMsg, OwningSwipeIndex: &ownSwipe,
			Origin: story.OriginMemoryWriter, SourceMessageID: ownMsg,
			TargetKind: story.CardCharacter, TargetID: "char_a", TargetName: "Char A",
			Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "char_b", PartnerName: "Char B",
			ReplacedText: "Stranger", NewText: "Friend", Undone: true, CreatedAt: updatedAt,
		}},
		HistoryCuts: []story.HistoryCutRecord{{
			ID: 8, GameID: 7, OwningMessageID: ownMsg, OwningSwipeIndex: ownSwipe,
			FirstLeftMessageID: ownMsg, LastLeftMessageID: ownMsg,
			DroppedLoreIDs: []ident.LoreKey{"lore_1"}, DroppedCharacterIDs: []ident.CharacterID{"char_a"},
			CreatedAt: updatedAt,
		}},
		PlayerChanges: []story.PlayerChange{{
			ID: 9, GameID: 7, TargetKind: story.CardCharacter, TargetID: "char_a",
			Field: story.FieldRelationship, PartnerKind: story.CardPersona,
			UseWorld: true, WorldText: "World rel", CreatedAt: updatedAt,
		}},
	}

	assertAllFieldsNonZero(t, "BrowserStorageGame", reflect.ValueOf(inGame), map[string]bool{
		"BrowserStorageGame.Messages[].Swipes[].Index":                                       true,
		"BrowserStorageGame.Messages[].Swipes[].LLMMessageID":                                true,
		"BrowserStorageGame.Messages[].Swipes[].State.HeldByRepeatingTriggers[].CharacterID": true,
		"BrowserStorageGame.Messages[].Swipes[].State.HeldByRepeatingTriggers[].LoreKey":     true,
		"BrowserStorageGame.Chats[val].Requests[].Drafts[].LLMMessageID":                     true,
		"BrowserStorageGame.PlayerChanges[].PartnerID":                                       true,
		"BrowserStorageGame.PlayerChanges[].NewText":                                         true,
	})

	encGame1, err := datafiles.EncodeBrowserStorageGame(inGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame: %v", err)
	}
	encGame2, err := datafiles.EncodeBrowserStorageGame(inGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame 2: %v", err)
	}
	if !bytes.Equal(encGame1.Data, encGame2.Data) || encGame1.Hash != encGame2.Hash {
		t.Fatal("EncodeBrowserStorageGame is not deterministic")
	}
	decGame, err := datafiles.DecodeBrowserStorageGame(encGame1.Data)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame: %v", err)
	}
	if !reflect.DeepEqual(decGame, inGame) {
		t.Fatalf("BrowserStorageGame round-trip mismatch:\ngot:  %#v\nwant: %#v", decGame, inGame)
	}
}

func TestBrowserStorageImageCodecAndValidation(t *testing.T) {
	t.Parallel()

	img := storetest.MakeImage(world.ImagePNG, minimalValidPNG)
	encoded, err := datafiles.EncodeBrowserStorageImage(img)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageImage: %v", err)
	}
	if !bytes.HasPrefix(encoded, []byte(datafiles.BrowserStorageImageMagic)) {
		t.Fatalf("missing image magic header")
	}
	decoded, err := datafiles.DecodeBrowserStorageImage(img.Hash, encoded)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageImage: %v", err)
	}
	if !reflect.DeepEqual(decoded, img) {
		t.Fatalf("image round-trip mismatch: got %+v, want %+v", decoded, img)
	}

	tampered := bytes.Clone(encoded)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := datafiles.DecodeBrowserStorageImage(img.Hash, tampered); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("tampered image err = %v, want ErrInvalidInput", err)
	}

	badMagic := bytes.Clone(encoded)
	badMagic[0] = 'X'
	if _, err := datafiles.DecodeBrowserStorageImage(img.Hash, badMagic); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("bad magic err = %v, want ErrInvalidInput", err)
	}

	if _, err := datafiles.DecodeBrowserStorageImage(strings.Repeat("0", 64), encoded); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("wrong hash err = %v, want ErrInvalidInput", err)
	}
}

func TestBrowserStorageRejectsUnsupportedVersionsUnknownFieldsAndBrokenRefs(t *testing.T) {
	t.Parallel()

	validState, err := datafiles.EncodeBrowserStorageState(datafiles.BrowserStorageState{
		Seqs: datafiles.BrowserStorageSeqs{Game: 1, Msg: 1},
	})
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState: %v", err)
	}

	for _, badVer := range []int{0, -1, datafiles.BrowserStorageSchemaVersion + 1} {
		var m map[string]any
		_ = json.Unmarshal(validState.Data, &m)
		m["schema_version"] = badVer
		raw, _ := json.Marshal(m)
		if _, err := datafiles.DecodeBrowserStorageState(raw, 0); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("state schema_version=%d: got %v, want ErrInvalidInput", badVer, err)
		}
	}

	var withExtra map[string]any
	_ = json.Unmarshal(validState.Data, &withExtra)
	withExtra["unknown_extra_field"] = true
	extraRaw, _ := json.Marshal(withExtra)
	if _, err := datafiles.DecodeBrowserStorageState(extraRaw, 0); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("unknown field state: got %v, want ErrInvalidInput", err)
	}

	validGame, err := datafiles.EncodeBrowserStorageGame(datafiles.BrowserStorageGame{
		Game: story.Game{
			ID: 1, WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1",
			CreatedAt: storetest.BaseTime(), UpdatedAt: storetest.BaseTime(),
			Settings: storetest.SampleGameSettings(),
		},
		Messages: []story.Message{{
			ID: 1, GameID: 1, Kind: story.MessageOpeningNarration, Timestamp: storetest.BaseTime(),
			ActiveSwipeIndex: 0,
			Swipes:           []story.Swipe{{Index: 0, Text: "Open", State: storetest.SampleSwipeState("hall")}},
		}},
	})
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame: %v", err)
	}

	var futureGame map[string]any
	_ = json.Unmarshal(validGame.Data, &futureGame)
	futureGame["schema_version"] = datafiles.BrowserStorageSchemaVersion + 1
	futureGameRaw, _ := json.Marshal(futureGame)
	if _, err := datafiles.DecodeBrowserStorageGame(futureGameRaw); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("future game schema: got %v, want ErrInvalidInput", err)
	}

	badChatGame := datafiles.BrowserStorageGame{
		Game: story.Game{
			ID: 1, WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1",
			CreatedAt: storetest.BaseTime(), UpdatedAt: storetest.BaseTime(),
			Settings: storetest.SampleGameSettings(),
		},
		Messages: []story.Message{{
			ID: 1, GameID: 1, Kind: story.MessageOpeningNarration, Timestamp: storetest.BaseTime(),
			ActiveSwipeIndex: 0,
			Swipes:           []story.Swipe{{Index: 0, Text: "Open", State: storetest.SampleSwipeState("hall")}},
		}},
		Chats: map[datafiles.BrowserStorageChatKey]story.RewriteChat{
			{MessageID: 1, SwipeIndex: 9}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: 1, Text: "x", ShownDraft: -1}}},
		},
	}
	badChatEnc, err := datafiles.EncodeBrowserStorageGame(badChatGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame badChat: %v", err)
	}
	if _, err := datafiles.DecodeBrowserStorageGame(badChatEnc.Data); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("broken swipe ref: got %v, want ErrInvalidInput", err)
	}
}

func TestBrowserStorageDecodeNilMemorySlicesAndImportValidation(t *testing.T) {
	t.Parallel()

	gameWithEmptyMem, err := datafiles.EncodeBrowserStorageGame(datafiles.BrowserStorageGame{
		Game: story.Game{
			ID: 1, WorldKey: "alpha", PersonaKey: "pers_a", Name: "g1", DisplayName: "G1",
			CreatedAt: storetest.BaseTime(), UpdatedAt: storetest.BaseTime(),
			Settings: storetest.SampleGameSettings(),
		},
		Messages: []story.Message{{
			ID: 1, GameID: 1, Kind: story.MessageOpeningNarration, Timestamp: storetest.BaseTime(),
			ActiveSwipeIndex: 0,
			Swipes:           []story.Swipe{{Index: 0, Text: "Open", State: story.SwipeState{CurrentRoomID: "hall"}}},
		}},
		Memories: []story.MemoryEntry{{
			ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
			FirstMessageID: 1, LastMessageID: 1,
			StoryTime: "Noon", Place: "Hall", WhatHappened: "Arrived.", Position: 0,
		}},
	})
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame: %v", err)
	}
	decMemGame, err := datafiles.DecodeBrowserStorageGame(gameWithEmptyMem.Data)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame: %v", err)
	}
	if decMemGame.Memories[0].TookPart != nil || decMemGame.Memories[0].Others != nil {
		t.Fatalf("expected nil TookPart and Others when empty, got %#v / %#v",
			decMemGame.Memories[0].TookPart, decMemGame.Memories[0].Others)
	}

	for name, st := range map[string]datafiles.BrowserStorageState{
		"bad_world_key": {
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "../bad", Name: "Bad"}}},
		},
		"empty_world_name": {
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "ok_world", Name: "   "}}},
		},
		"bad_world_mode": {
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "ok_world", Name: "OK", NarratorMode: "bogus"}}},
		},
		"bad_trigger": {
			Worlds: []world.World{{
				WorldMeta: world.WorldMeta{Key: "ok_world", Name: "OK"},
				Triggers:  []world.Trigger{{Key: "t1", Nudge: "nudge", Narration: &world.TriggerNarration{Name: "N", Direction: "D"}}},
			}},
		},
		"bad_char_key": {
			Characters: []world.Character{{WorldKey: "ok_world", ID: "Bad-Key", CardSheet: world.CardSheet{Name: "Alice"}}},
		},
		"empty_char_name": {
			Characters: []world.Character{{WorldKey: "ok_world", ID: "alice", CardSheet: world.CardSheet{Name: "  "}}},
		},
		"bad_persona_key": {
			Personas: []world.Persona{{Key: "Bad-Key", CardSheet: world.CardSheet{Name: "Hero"}}},
		},
		"empty_persona_name": {
			Personas: []world.Persona{{Key: "hero", CardSheet: world.CardSheet{Name: ""}}},
		},
	} {
		enc, err := datafiles.EncodeBrowserStorageState(st)
		if err != nil {
			t.Fatalf("%s EncodeBrowserStorageState: %v", name, err)
		}
		if _, err := datafiles.DecodeBrowserStorageState(enc.Data, 0); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("%s: got %v, want ErrInvalidInput", name, err)
		}
	}

	baseGame := func() datafiles.BrowserStorageGame {
		return datafiles.BrowserStorageGame{
			Game: story.Game{
				ID: 1, WorldKey: "alpha", PersonaKey: "pers_a", Name: "g1", DisplayName: "G1",
				CreatedAt: storetest.BaseTime(), UpdatedAt: storetest.BaseTime(),
				Settings: storetest.SampleGameSettings(),
			},
			Messages: []story.Message{{
				ID: 1, GameID: 1, Kind: story.MessageOpeningNarration, Timestamp: storetest.BaseTime(),
				ActiveSwipeIndex: 0,
				Swipes: []story.Swipe{{
					Index: 0,
					Text:  "Open",
					State: story.SwipeState{
						CurrentRoomID: "hall",
						LoadedEntries: story.LoadedEntries{
							Characters: map[ident.CharacterID]ident.MessageID{},
							Lore:       map[ident.LoreKey]ident.MessageID{},
						},
						Objectives: story.ObjectiveProgress{},
					},
				}},
			}},
		}
	}

	badMode := baseGame()
	badMode.Game.Settings.NarratorMode = "bogus"

	badPersp := baseGame()
	badPersp.Game.Settings.Perspective = "bogus"

	badTense := baseGame()
	badTense.Game.Settings.Tense = "bogus"

	badNudges := baseGame()
	badNudges.Game.Settings.Nudges = "bogus"

	badEvents := baseGame()
	badEvents.Game.Settings.Events = "bogus"

	danglingLoadedChar := baseGame()
	danglingLoadedChar.Messages[0].Swipes[0].State.LoadedEntries.Characters["aria"] = 99

	danglingObj := baseGame()
	missingMsg := ident.MessageID(99)
	danglingObj.Messages[0].Swipes[0].State.Objectives["obj-1"] = story.ObjectiveState{
		Status:    story.ObjectiveCurrent,
		StartedAt: &missingMsg,
	}

	danglingMem := baseGame()
	danglingMem.Memories = []story.MemoryEntry{{
		ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
		FirstMessageID: 99, LastMessageID: 1,
		StoryTime: "Noon", Place: "Hall", WhatHappened: "Met.", Position: 0,
	}}

	danglingCard := baseGame()
	ownMsg := ident.MessageID(1)
	ownSwipe := 0
	danglingCard.Cards = []story.CardChange{{
		ID: 1, GameID: 1, OwningMessageID: &ownMsg, OwningSwipeIndex: &ownSwipe,
		Origin: story.OriginMemoryWriter, SourceMessageID: 99,
		TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
		Field: story.FieldSecrets, NewText: "Secret", CreatedAt: storetest.BaseTime(),
	}}

	danglingCut := baseGame()
	danglingCut.HistoryCuts = []story.HistoryCutRecord{{
		ID: 1, GameID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
		FirstLeftMessageID: 99, LastLeftMessageID: 99, CreatedAt: storetest.BaseTime(),
	}}

	for name, g := range map[string]datafiles.BrowserStorageGame{
		"bad_narrator_mode":    badMode,
		"bad_perspective":      badPersp,
		"bad_tense":            badTense,
		"bad_nudges":           badNudges,
		"bad_events":           badEvents,
		"dangling_loaded_char": danglingLoadedChar,
		"dangling_objective":   danglingObj,
		"dangling_memory":      danglingMem,
		"dangling_card":        danglingCard,
		"dangling_history_cut": danglingCut,
	} {
		enc, err := datafiles.EncodeBrowserStorageGame(g)
		if err != nil {
			t.Fatalf("%s EncodeBrowserStorageGame: %v", name, err)
		}
		if _, err := datafiles.DecodeBrowserStorageGame(enc.Data); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("%s: got %v, want ErrInvalidInput", name, err)
		}
	}

	legacyEnc, err := datafiles.EncodeBrowserStorageGame(baseGame())
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame legacy: %v", err)
	}
	var legacyDoc map[string]any
	if err := json.Unmarshal(legacyEnc.Data, &legacyDoc); err != nil {
		t.Fatalf("Unmarshal legacy: %v", err)
	}
	legacySettings, ok := legacyDoc["settings"].(map[string]any)
	if !ok {
		t.Fatalf("settings = %T, want map[string]any", legacyDoc["settings"])
	}
	delete(legacySettings, "nudges")
	delete(legacySettings, "events")
	legacyRaw, err := json.Marshal(legacyDoc)
	if err != nil {
		t.Fatalf("Marshal legacy: %v", err)
	}
	decodedLegacy, err := datafiles.DecodeBrowserStorageGame(legacyRaw)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame legacy: %v", err)
	}
	if decodedLegacy.Game.Settings.Nudges != story.NudgesNormal || decodedLegacy.Game.Settings.Events != story.EventsNormal {
		t.Fatalf("legacy settings = %+v, want normal/normal", decodedLegacy.Game.Settings)
	}
}

func TestABrowserSaveWithoutAHistoryOpens(t *testing.T) {
	t.Parallel()
	state, err := datafiles.DecodeBrowserStorageState([]byte(`{"schema_version":1,"has_active":false}`), 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState: %v", err)
	}
	if len(state.Histories) != 0 {
		t.Fatalf("histories = %v", state.Histories)
	}
}
