package datafiles_test

import (
	"bytes"
	"encoding/binary"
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
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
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
			SystemPreset:     "system_default",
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
			Colour:          "#ff9ecb",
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
			Colour:          "#7fd9ff",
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
		SpeakerMarkup:  true,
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
		HasInitial:    true,
		InitialGameID: 7,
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
		"BrowserStorageState.Presets[].SpeakerMarkup":                  true,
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
	rawCopy := bytes.Clone(encoded)
	decoded, err := datafiles.DecodeBrowserStorageImage(img.Hash, rawCopy)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageImage: %v", err)
	}
	rawCopy[len(rawCopy)-1] ^= 0xff
	if !reflect.DeepEqual(decoded, img) {
		t.Fatalf("image round-trip mismatch or raw input aliasing: got %+v, want %+v", decoded, img)
	}

	if _, err := datafiles.EncodeBrowserStorageImage(world.Image{}); err == nil || !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "image data is empty") {
		t.Fatalf("invalid image encode err = %v, want ErrInvalidInput containing %q", err, "image data is empty")
	}

	headerLen := len(datafiles.BrowserStorageImageMagic) + 2

	tampered := bytes.Clone(encoded)
	tampered[len(tampered)-1] ^= 0xff

	badMagic := bytes.Clone(encoded)
	badMagic[0] = 'X'

	zeroMime := bytes.Clone(encoded)
	binary.BigEndian.PutUint16(zeroMime[len(datafiles.BrowserStorageImageMagic):headerLen], 0)

	overMime := bytes.Clone(encoded)
	binary.BigEndian.PutUint16(overMime[len(datafiles.BrowserStorageImageMagic):headerLen], uint16(len(encoded)+5))

	cases := []struct {
		name string
		hash string
		raw  []byte
		want string
	}{
		{"tampered_payload", img.Hash, tampered, "hash mismatch"},
		{"bad_magic", img.Hash, badMagic, "invalid browser storage image header"},
		{"wrong_hash", strings.Repeat("0", 64), encoded, "hash mismatch"},
		{"invalid_expected_hash", "not-a-hash", encoded, "invalid expected image hash"},
		{"truncated_header", img.Hash, encoded[:headerLen], "invalid browser storage image header"},
		{"zero_mime_len", img.Hash, zeroMime, "invalid browser storage image mime length"},
		{"mime_len_past_end", img.Hash, overMime, "invalid browser storage image mime length"},
		{"empty_payload", img.Hash, packBrowserImage(world.ImagePNG, nil), "invalid browser storage image mime length"},
		{"mismatched_mime", img.Hash, packBrowserImage(world.ImageJPEG, testimages.PNG("mismatched")), "does not match mime type"},
		{"non_image_payload", img.Hash, packBrowserImage(world.ImagePNG, []byte("not-an-image")), "must be a PNG, JPEG or WebP file"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := datafiles.DecodeBrowserStorageImage(tc.hash, tc.raw)
			assertInvalidSave(t, err, tc.want)
		})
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

	mutateJSONField := func(raw []byte, key string, val any) []byte {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		m[key] = val
		out, err := json.Marshal(m)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
		return out
	}

	stateCases := []struct {
		name string
		raw  []byte
		want string
	}{
		{"syntax_error", []byte("{"), "invalid browser storage state JSON"},
		{"schema_version_0", mutateJSONField(validState.Data, "schema_version", 0), "unsupported browser storage schema version 0"},
		{"schema_version_neg1", mutateJSONField(validState.Data, "schema_version", -1), "unsupported browser storage schema version -1"},
		{"schema_version_future", mutateJSONField(validState.Data, "schema_version", datafiles.BrowserStorageSchemaVersion+1), "unsupported browser storage schema version"},
		{"unknown_field", mutateJSONField(validState.Data, "unknown_extra_field", true), "unknown field"},
		{"trailing_tokens", append(bytes.Clone(validState.Data), []byte(" {}")...), "invalid browser storage state JSON"},
	}
	for _, tc := range stateCases {
		t.Run("state_"+tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := datafiles.DecodeBrowserStorageState(tc.raw, 0)
			assertInvalidSave(t, err, tc.want)
		})
	}

	validGame, err := datafiles.EncodeBrowserStorageGame(minimalBrowserStorageGame())
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame: %v", err)
	}

	badChatGame := minimalBrowserStorageGame()
	badChatGame.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
		{MessageID: 1, SwipeIndex: 9}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: 1, Text: "x", ShownDraft: -1}}},
	}
	badChatEnc, err := datafiles.EncodeBrowserStorageGame(badChatGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame badChat: %v", err)
	}

	dupChatRaw := mutateJSONField(validGame.Data, "chats", []map[string]any{
		{"message_id": 1, "swipe_index": 0, "requests": []any{}},
		{"message_id": 1, "swipe_index": 0, "requests": []any{}},
	})

	gameCases := []struct {
		name string
		raw  []byte
		want string
	}{
		{"syntax_error", []byte("{"), "invalid browser storage game JSON"},
		{"schema_version_0", mutateJSONField(validGame.Data, "schema_version", 0), "unsupported browser storage schema version 0"},
		{"schema_version_neg1", mutateJSONField(validGame.Data, "schema_version", -1), "unsupported browser storage schema version -1"},
		{"schema_version_future", mutateJSONField(validGame.Data, "schema_version", datafiles.BrowserStorageSchemaVersion+1), "unsupported browser storage schema version"},
		{"unknown_field", mutateJSONField(validGame.Data, "unknown_extra_field", true), "unknown field"},
		{"trailing_tokens", append(bytes.Clone(validGame.Data), []byte(" {}")...), "invalid browser storage game JSON"},
		{"broken_swipe_ref", badChatEnc.Data, "references missing swipe"},
		{"duplicate_chat_key", dupChatRaw, "duplicate rewrite chat"},
	}
	for _, tc := range gameCases {
		t.Run("game_"+tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := datafiles.DecodeBrowserStorageGame(tc.raw)
			assertInvalidSave(t, err, tc.want)
		})
	}
}

func TestBrowserStorageDecodeNilMemorySlicesAndImportValidation(t *testing.T) {
	t.Parallel()

	gameWithEmptyMem := minimalBrowserStorageGame()
	gameWithEmptyMem.Memories = []story.MemoryEntry{{
		ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
		FirstMessageID: 1, LastMessageID: 1,
		StoryTime: "Noon", Place: "Hall", WhatHappened: "Arrived.", Position: 0,
	}}
	encEmptyMem, err := datafiles.EncodeBrowserStorageGame(gameWithEmptyMem)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame: %v", err)
	}
	decMemGame, err := datafiles.DecodeBrowserStorageGame(encEmptyMem.Data)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame: %v", err)
	}
	if decMemGame.Memories[0].TookPart != nil || decMemGame.Memories[0].Others != nil {
		t.Fatalf("expected nil TookPart and Others when empty, got %#v / %#v",
			decMemGame.Memories[0].TookPart, decMemGame.Memories[0].Others)
	}

	stateCases := []struct {
		name  string
		state datafiles.BrowserStorageState
		want  string
	}{
		{"bad_world_key", datafiles.BrowserStorageState{
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "../bad", Name: "Bad"}}},
		}, "invalid or duplicate world key"},
		{"empty_world_name", datafiles.BrowserStorageState{
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "ok_world", Name: "   "}}},
		}, "name cannot be empty"},
		{"bad_world_mode", datafiles.BrowserStorageState{
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "ok_world", Name: "OK", NarratorMode: "bogus"}}},
		}, "Unknown narrator mode"},
		{"bad_trigger", datafiles.BrowserStorageState{
			Worlds: []world.World{{
				WorldMeta: world.WorldMeta{Key: "ok_world", Name: "OK"},
				Triggers:  []world.Trigger{{Key: "t1", Nudge: "nudge", Narration: &world.TriggerNarration{Name: "N", Direction: "D"}}},
			}},
		}, "trigger"},
		{"bad_char_key", datafiles.BrowserStorageState{
			Characters: []world.Character{{WorldKey: "ok_world", ID: "Bad-Key", CardSheet: world.CardSheet{Name: "Alice"}}},
		}, "Character"},
		{"empty_char_name", datafiles.BrowserStorageState{
			Characters: []world.Character{{WorldKey: "ok_world", ID: "alice", CardSheet: world.CardSheet{Name: "  "}}},
		}, "character"},
		{"bad_persona_key", datafiles.BrowserStorageState{
			Personas: []world.Persona{{Key: "Bad-Key", CardSheet: world.CardSheet{Name: "Hero"}}},
		}, "Persona"},
		{"empty_persona_name", datafiles.BrowserStorageState{
			Personas: []world.Persona{{Key: "hero", CardSheet: world.CardSheet{Name: ""}}},
		}, "persona"},
	}

	for _, tc := range stateCases {
		t.Run("state_"+tc.name, func(t *testing.T) {
			t.Parallel()
			enc, err := datafiles.EncodeBrowserStorageState(tc.state)
			if err != nil {
				t.Fatalf("EncodeBrowserStorageState: %v", err)
			}
			_, err = datafiles.DecodeBrowserStorageState(enc.Data, 0)
			assertInvalidSave(t, err, tc.want)
		})
	}

	ownMsg := ident.MessageID(1)
	ownSwipe := 0
	missingMsg := ident.MessageID(99)
	gameCases := []struct {
		name   string
		mutate func(*datafiles.BrowserStorageGame)
		want   string
	}{
		{"bad_narrator_mode", func(g *datafiles.BrowserStorageGame) { g.Game.Settings.NarratorMode = "bogus" }, "narrator mode"},
		{"bad_perspective", func(g *datafiles.BrowserStorageGame) { g.Game.Settings.Perspective = "bogus" }, "perspective"},
		{"bad_tense", func(g *datafiles.BrowserStorageGame) { g.Game.Settings.Tense = "bogus" }, "tense"},
		{"bad_nudges", func(g *datafiles.BrowserStorageGame) { g.Game.Settings.Nudges = "bogus" }, "nudges"},
		{"bad_events", func(g *datafiles.BrowserStorageGame) { g.Game.Settings.Events = "bogus" }, "events"},
		{"dangling_loaded_char", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].Swipes[0].State.LoadedEntries.Characters["aria"] = 99
		}, "unknown message"},
		{"dangling_objective", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].Swipes[0].State.Objectives["obj-1"] = story.ObjectiveState{
				Status:    story.ObjectiveCurrent,
				StartedAt: &missingMsg,
			}
		}, "unknown"},
		{"dangling_memory", func(g *datafiles.BrowserStorageGame) {
			g.Memories = []story.MemoryEntry{{
				ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
				FirstMessageID: 99, LastMessageID: 1,
				StoryTime: "Noon", Place: "Hall", WhatHappened: "Met.", Position: 0,
			}}
		}, "unknown first_message_id"},
		{"dangling_card", func(g *datafiles.BrowserStorageGame) {
			g.Cards = []story.CardChange{{
				ID: 1, GameID: 1, OwningMessageID: &ownMsg, OwningSwipeIndex: &ownSwipe,
				Origin: story.OriginMemoryWriter, SourceMessageID: 99,
				TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
				Field: story.FieldSecrets, NewText: "Secret", CreatedAt: storetest.BaseTime(),
			}}
		}, "unknown source_message_id"},
		{"dangling_history_cut", func(g *datafiles.BrowserStorageGame) {
			g.HistoryCuts = []story.HistoryCutRecord{{
				ID: 1, GameID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
				FirstLeftMessageID: 99, LastLeftMessageID: 99, CreatedAt: storetest.BaseTime(),
			}}
		}, "unknown first_left_message_id"},
	}

	for _, tc := range gameCases {
		t.Run("game_"+tc.name, func(t *testing.T) {
			t.Parallel()
			g := minimalBrowserStorageGame()
			tc.mutate(&g)
			enc, err := datafiles.EncodeBrowserStorageGame(g)
			if err != nil {
				t.Fatalf("EncodeBrowserStorageGame: %v", err)
			}
			_, err = datafiles.DecodeBrowserStorageGame(enc.Data)
			assertInvalidSave(t, err, tc.want)
		})
	}

	legacyEnc, err := datafiles.EncodeBrowserStorageGame(minimalBrowserStorageGame())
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

func TestBrowserStorageMinimalEmptyRoundTripAndNormalization(t *testing.T) {
	t.Parallel()

	var emptyState datafiles.BrowserStorageState
	encEmptyState, err := datafiles.EncodeBrowserStorageState(emptyState)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState empty: %v", err)
	}
	decEmptyState, err := datafiles.DecodeBrowserStorageState(encEmptyState.Data, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState empty: %v", err)
	}
	if !reflect.DeepEqual(decEmptyState, emptyState) {
		t.Fatalf("empty state mismatch:\ngot:  %#v\nwant: %#v", decEmptyState, emptyState)
	}

	optState := datafiles.BrowserStorageState{
		Worlds: []world.World{{
			WorldMeta: world.WorldMeta{Key: "plain_world", Name: "Plain World"},
		}},
		Personas: []world.Persona{{
			Key:       "free_hero",
			CardSheet: world.CardSheet{Name: "Free Hero"},
		}},
		Tombstones: []datafiles.BrowserStorageTombstone{
			{Kind: "world", ID: "old_world"},
			{Kind: "persona", ID: "old_pers"},
		},
	}
	encOptState, err := datafiles.EncodeBrowserStorageState(optState)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState optional: %v", err)
	}
	decOptState, err := datafiles.DecodeBrowserStorageState(encOptState.Data, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState optional: %v", err)
	}
	if len(decOptState.Worlds) != 1 || decOptState.Worlds[0].Perspective != "" || decOptState.Worlds[0].Tense != "" {
		t.Fatalf("optional world fields not preserved: %#v", decOptState.Worlds)
	}
	if len(decOptState.Personas) != 1 || decOptState.Personas[0].WorldKey != "" {
		t.Fatalf("free persona WorldKey = %q, want empty", decOptState.Personas[0].WorldKey)
	}
	if len(decOptState.Tombstones) != 2 {
		t.Fatalf("tombstones = %#v, want 2", decOptState.Tombstones)
	}

	rawEmptyArrays := []byte(`{"schema_version":1,"has_active":false,"seqs":{},"has_settings":false,"worlds":[],"characters":[],"personas":[],"presets":[],"tombstones":[]}`)
	decNormState, err := datafiles.DecodeBrowserStorageState(rawEmptyArrays, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState empty arrays: %v", err)
	}
	if decNormState.Worlds != nil || decNormState.Characters != nil || decNormState.Personas != nil ||
		decNormState.Presets != nil || decNormState.Tombstones != nil {
		t.Fatalf("expected nil slices for empty JSON arrays, got %#v", decNormState)
	}

	ts := storetest.BaseTime()
	minimalGame := minimalBrowserStorageGame()
	minimalGame.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
		{MessageID: 1, SwipeIndex: 0}: {
			MessageID: 1,
			Requests: []story.RewriteRequest{
				{ID: 1, Text: "Empty drafts", ShownDraft: -1, Drafts: []story.Draft{}},
				{
					ID: 2, Text: "First shown", ShownDraft: 0,
					Drafts: []story.Draft{{ID: 1, Text: "Draft 0", CreatedAt: ts}},
				},
			},
		},
	}
	encMinGame, err := datafiles.EncodeBrowserStorageGame(minimalGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame minimal: %v", err)
	}
	decMinGame, err := datafiles.DecodeBrowserStorageGame(encMinGame.Data)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame minimal: %v", err)
	}
	if !reflect.DeepEqual(decMinGame, minimalGame) {
		t.Fatalf("minimal game mismatch:\ngot:  %#v\nwant: %#v", decMinGame, minimalGame)
	}

	memGame := minimalGame
	memGame.Memories = []story.MemoryEntry{{
		ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
		StoryTime: "Dawn", Place: "Hall", WhatHappened: "Met.", Position: 0,
	}}
	encMemGame, err := datafiles.EncodeBrowserStorageGame(memGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame mem: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(encMemGame.Data, &doc); err != nil {
		t.Fatalf("Unmarshal mem game: %v", err)
	}
	mems, ok := doc["memories"].([]any)
	if !ok || len(mems) == 0 {
		t.Fatalf("memories = %T, want non-empty []any", doc["memories"])
	}
	m0, ok := mems[0].(map[string]any)
	if !ok {
		t.Fatalf("memories[0] = %T, want map[string]any", mems[0])
	}
	m0["took_part"] = []any{}
	m0["others"] = []any{}
	normMemRaw, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("Marshal mem game: %v", err)
	}
	decMemGame, err := datafiles.DecodeBrowserStorageGame(normMemRaw)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame mem: %v", err)
	}
	if decMemGame.Memories[0].TookPart != nil || decMemGame.Memories[0].Others != nil {
		t.Fatalf("expected nil TookPart/Others for empty arrays, got %#v / %#v",
			decMemGame.Memories[0].TookPart, decMemGame.Memories[0].Others)
	}
}

func TestBrowserStorageCanonicalOrderingAcrossInputPermutations(t *testing.T) {
	t.Parallel()

	img := storetest.MakeImage(world.ImagePNG, testimages.PNG("canonical"))
	sortedState := datafiles.BrowserStorageState{
		Worlds: []world.World{
			{WorldMeta: world.WorldMeta{Key: "world_a", Name: "World A"}},
			{WorldMeta: world.WorldMeta{Key: "world_b", Name: "World B"}},
		},
		Characters: []world.Character{
			{WorldKey: "world_a", ID: "char_a", CardSheet: world.CardSheet{Name: "Char A"}},
			{WorldKey: "world_a", ID: "char_b", CardSheet: world.CardSheet{Name: "Char B"}},
			{WorldKey: "world_b", ID: "char_a", CardSheet: world.CardSheet{Name: "Char C"}},
		},
		Personas: []world.Persona{
			{Key: "pers_a", CardSheet: world.CardSheet{Name: "Persona A"}},
			{Key: "pers_b", CardSheet: world.CardSheet{Name: "Persona B"}},
		},
		Presets: []preset.Preset{
			{ID: "preset_a", Name: "Preset A", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}, ResponseLength: preset.LengthModerate},
			{ID: "preset_b", Name: "Preset B", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}, ResponseLength: preset.LengthModerate},
		},
		Tombstones: []datafiles.BrowserStorageTombstone{
			{Kind: "character", Scope: "world_a", ID: "c1"},
			{Kind: "character", Scope: "world_a", ID: "c2"},
			{Kind: "character", Scope: "world_b", ID: "c1"},
			{Kind: "persona", ID: "p1"},
			{Kind: "world", ID: "w1"},
		},
		ImageHashes: []string{img.Hash},
	}
	unsortedState := datafiles.BrowserStorageState{
		Worlds:      []world.World{sortedState.Worlds[1], sortedState.Worlds[0]},
		Characters:  []world.Character{sortedState.Characters[2], sortedState.Characters[1], sortedState.Characters[0]},
		Personas:    []world.Persona{sortedState.Personas[1], sortedState.Personas[0]},
		Presets:     []preset.Preset{sortedState.Presets[1], sortedState.Presets[0]},
		Tombstones:  []datafiles.BrowserStorageTombstone{sortedState.Tombstones[4], sortedState.Tombstones[3], sortedState.Tombstones[2], sortedState.Tombstones[1], sortedState.Tombstones[0]},
		ImageHashes: []string{img.Hash},
	}

	encSortedState, err := datafiles.EncodeBrowserStorageState(sortedState)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState sorted: %v", err)
	}
	encUnsortedState, err := datafiles.EncodeBrowserStorageState(unsortedState)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState unsorted: %v", err)
	}
	if encSortedState.Hash != encUnsortedState.Hash || !bytes.Equal(encSortedState.Data, encUnsortedState.Data) {
		t.Fatalf("state canonical encoding depends on input order")
	}
	decSortedState, err := datafiles.DecodeBrowserStorageState(encSortedState.Data, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState sorted: %v", err)
	}
	decState, err := datafiles.DecodeBrowserStorageState(encUnsortedState.Data, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState unsorted: %v", err)
	}
	if !reflect.DeepEqual(decState, decSortedState) {
		t.Fatalf("decoded canonical state mismatch:\ngot:  %#v\nwant: %#v", decState, decSortedState)
	}
	if decState.Worlds[0].Key != "world_a" || decState.Worlds[1].Key != "world_b" ||
		decState.Characters[0].ID != "char_a" || decState.Characters[1].ID != "char_b" || decState.Characters[2].WorldKey != "world_b" ||
		decState.Personas[0].Key != "pers_a" || decState.Personas[1].Key != "pers_b" ||
		decState.Presets[0].ID != "preset_a" || decState.Presets[1].ID != "preset_b" ||
		decState.Tombstones[0].Kind != "character" || decState.Tombstones[0].ID != "c1" ||
		decState.Tombstones[3].Kind != "persona" || decState.Tombstones[4].Kind != "world" {
		t.Fatalf("decoded state not in canonical order: %#v", decState)
	}

	ts := storetest.BaseTime()
	ownMsg1 := ident.MessageID(1)
	ownSwipe0 := 0
	sortedGame := datafiles.BrowserStorageGame{
		Game: story.Game{
			ID: 1, WorldKey: "world_a", PersonaKey: "pers_a", Name: "g1", DisplayName: "G1",
			CreatedAt: ts, UpdatedAt: ts, Settings: storetest.SampleGameSettings(),
		},
		Messages: []story.Message{
			{
				ID: 1, GameID: 1, Kind: story.MessageOpeningNarration, Timestamp: ts, ActiveSwipeIndex: 0,
				Swipes: []story.Swipe{
					{Index: 0, Text: "M1S0", State: story.SwipeState{CurrentRoomID: "hall"}},
					{Index: 1, Text: "M1S1", State: story.SwipeState{CurrentRoomID: "hall"}},
				},
			},
			{
				ID: 2, GameID: 1, Kind: story.MessageTypedInput, Timestamp: ts, ActiveSwipeIndex: 0,
				Swipes: []story.Swipe{{Index: 0, Text: "M2S0", State: story.SwipeState{CurrentRoomID: "hall"}}},
			},
		},
		Chats: map[datafiles.BrowserStorageChatKey]story.RewriteChat{
			{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: 1, Text: "R1", ShownDraft: -1}}},
			{MessageID: 1, SwipeIndex: 1}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: 2, Text: "R2", ShownDraft: -1}}},
			{MessageID: 2, SwipeIndex: 0}: {MessageID: 2, Requests: []story.RewriteRequest{{ID: 3, Text: "R3", ShownDraft: -1}}},
		},
		Memories: []story.MemoryEntry{
			{ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: 1, StoryTime: "T1", Place: "Hall", WhatHappened: "E1", Position: 0},
			{ID: 2, OwningMessageID: 2, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: 2, StoryTime: "T2", Place: "Hall", WhatHappened: "E2", Position: 1},
		},
		Cards: []story.CardChange{
			{ID: 1, GameID: 1, OwningMessageID: &ownMsg1, OwningSwipeIndex: &ownSwipe0, Origin: story.OriginMemoryWriter, SourceMessageID: 1, TargetKind: story.CardCharacter, TargetID: "char_a", TargetName: "Char A", Field: story.FieldSecrets, NewText: "S1", CreatedAt: ts},
			{ID: 2, GameID: 1, OwningMessageID: &ownMsg1, OwningSwipeIndex: &ownSwipe0, Origin: story.OriginMemoryWriter, SourceMessageID: 1, TargetKind: story.CardCharacter, TargetID: "char_a", TargetName: "Char A", Field: story.FieldSecrets, NewText: "S2", CreatedAt: ts},
		},
		HistoryCuts: []story.HistoryCutRecord{
			{ID: 1, GameID: 1, OwningMessageID: 1, OwningSwipeIndex: 0, FirstLeftMessageID: 1, LastLeftMessageID: 1, CreatedAt: ts},
			{ID: 2, GameID: 1, OwningMessageID: 2, OwningSwipeIndex: 0, FirstLeftMessageID: 1, LastLeftMessageID: 2, CreatedAt: ts},
		},
		PlayerChanges: []story.PlayerChange{
			{ID: 1, GameID: 1, TargetKind: story.CardCharacter, TargetID: "char_a", Field: story.FieldSecrets, NewText: "P1", CreatedAt: ts},
			{ID: 2, GameID: 1, TargetKind: story.CardCharacter, TargetID: "char_a", Field: story.FieldSecrets, NewText: "P2", CreatedAt: ts},
		},
	}
	unsortedGame := sortedGame
	unsortedGame.Memories = []story.MemoryEntry{sortedGame.Memories[1], sortedGame.Memories[0]}
	unsortedGame.Cards = []story.CardChange{sortedGame.Cards[1], sortedGame.Cards[0]}
	unsortedGame.HistoryCuts = []story.HistoryCutRecord{sortedGame.HistoryCuts[1], sortedGame.HistoryCuts[0]}
	unsortedGame.PlayerChanges = []story.PlayerChange{sortedGame.PlayerChanges[1], sortedGame.PlayerChanges[0]}

	encSortedGame, err := datafiles.EncodeBrowserStorageGame(sortedGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame sorted: %v", err)
	}
	encUnsortedGame, err := datafiles.EncodeBrowserStorageGame(unsortedGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame unsorted: %v", err)
	}
	if encSortedGame.Hash != encUnsortedGame.Hash || !bytes.Equal(encSortedGame.Data, encUnsortedGame.Data) {
		t.Fatalf("game canonical encoding depends on input order")
	}
	decSortedGame, err := datafiles.DecodeBrowserStorageGame(encSortedGame.Data)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame sorted: %v", err)
	}
	decGame, err := datafiles.DecodeBrowserStorageGame(encUnsortedGame.Data)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageGame unsorted: %v", err)
	}
	if !reflect.DeepEqual(decGame, decSortedGame) {
		t.Fatalf("decoded canonical game mismatch:\ngot:  %#v\nwant: %#v", decGame, decSortedGame)
	}
	if decGame.Memories[0].ID != 1 || decGame.Memories[1].ID != 2 ||
		decGame.Cards[0].ID != 1 || decGame.Cards[1].ID != 2 ||
		decGame.HistoryCuts[0].ID != 1 || decGame.HistoryCuts[1].ID != 2 ||
		decGame.PlayerChanges[0].ID != 1 || decGame.PlayerChanges[1].ID != 2 {
		t.Fatalf("decoded game slices not in canonical ID order")
	}

	var encodedDoc struct {
		Chats []struct {
			MessageID  ident.MessageID `json:"message_id"`
			SwipeIndex int             `json:"swipe_index"`
		} `json:"chats"`
	}
	if err := json.Unmarshal(encUnsortedGame.Data, &encodedDoc); err != nil {
		t.Fatalf("Unmarshal encodedDoc: %v", err)
	}
	wantChats := []datafiles.BrowserStorageChatKey{
		{MessageID: 1, SwipeIndex: 0},
		{MessageID: 1, SwipeIndex: 1},
		{MessageID: 2, SwipeIndex: 0},
	}
	if len(encodedDoc.Chats) != len(wantChats) {
		t.Fatalf("encoded chats len = %d, want %d", len(encodedDoc.Chats), len(wantChats))
	}
	for i, w := range wantChats {
		if encodedDoc.Chats[i].MessageID != w.MessageID || encodedDoc.Chats[i].SwipeIndex != w.SwipeIndex {
			t.Fatalf("encoded chats[%d] = (%d,%d), want (%d,%d)", i,
				encodedDoc.Chats[i].MessageID, encodedDoc.Chats[i].SwipeIndex, w.MessageID, w.SwipeIndex)
		}
	}
}

func TestBrowserStorageStateValidationRejectsMalformedInputs(t *testing.T) {
	t.Parallel()

	validImg := storetest.MakeImage(world.ImagePNG, testimages.PNG("state-validation"))
	validConn := settings.Connection{
		ID: "c1", Name: "Conn", Provider: settings.ProviderOpenRouter,
		Model: "openai/gpt-4o-mini", APIKey: "sk-test",
		MaxContextTokens: 8192, MaxHistoryTokens: 4096, MaxOutputTokens: 512, CallTimeoutSecs: 30,
	}
	validSettings := settings.Settings{
		Connections: []settings.Connection{validConn},
		Slots: settings.ConnectionSlots{
			Narration: "c1", Quantifier: "c1", ObjectiveCheck: "c1", Impersonate: "c1", Options: "c1",
		},
		TextCheck: settings.TextCheck{Mode: settings.TextCheckDisabled},
		ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel: {System: "s", Quantifier: "q", ObjectiveCheck: "o", Impersonate: "i", Options: "op"},
		},
	}

	validPreset := func(id ident.PresetID) preset.Preset {
		return preset.Preset{
			ID: id, Name: "Custom", Type: preset.System,
			AllowedModes: []world.NarratorMode{world.ModeNovel}, ResponseLength: preset.LengthModerate,
		}
	}

	stateCases := []struct {
		name  string
		state datafiles.BrowserStorageState
		want  string
	}{
		{"active_true_zero_id", datafiles.BrowserStorageState{HasInitial: true, InitialGameID: 0}, "active game id must be positive"},
		{"active_true_neg_id", datafiles.BrowserStorageState{HasInitial: true, InitialGameID: -1}, "active game id must be positive"},
		{"active_false_nonzero", datafiles.BrowserStorageState{HasInitial: false, InitialGameID: 2}, "active game id must be zero"},
		{"neg_seq_game", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{Game: -1}}, "seqs must be non-negative"},
		{"neg_seq_msg", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{Msg: -1}}, "seqs must be non-negative"},
		{"neg_seq_req", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{Req: -1}}, "seqs must be non-negative"},
		{"neg_seq_draft", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{Draft: -1}}, "seqs must be non-negative"},
		{"neg_seq_mem", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{Mem: -1}}, "seqs must be non-negative"},
		{"neg_seq_card", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{Card: -1}}, "seqs must be non-negative"},
		{"neg_seq_history_cut", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{HistoryCut: -1}}, "seqs must be non-negative"},
		{"neg_seq_player_card", datafiles.BrowserStorageState{Seqs: datafiles.BrowserStorageSeqs{PlayerCard: -1}}, "seqs must be non-negative"},
		{"invalid_settings", datafiles.BrowserStorageState{
			HasSettings: true,
			Settings: settings.Settings{
				Connections: []settings.Connection{validConn},
				Slots:       settings.ConnectionSlots{Narration: "missing"},
				TextCheck:   settings.TextCheck{Mode: settings.TextCheckDisabled},
			},
		}, "invalid settings:"},
		{"duplicate_world", datafiles.BrowserStorageState{
			Worlds: []world.World{
				{WorldMeta: world.WorldMeta{Key: "w1", Name: "W1"}},
				{WorldMeta: world.WorldMeta{Key: "w1", Name: "W1 dup"}},
			},
		}, "invalid or duplicate world key"},
		{"bad_world_perspective", datafiles.BrowserStorageState{
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "w1", Name: "W1", Perspective: "bogus"}}},
		}, "Unknown narrative perspective"},
		{"bad_world_tense", datafiles.BrowserStorageState{
			Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "w1", Name: "W1", Tense: "bogus"}}},
		}, "Unknown narrative tense"},
		{"bad_char_world_key", datafiles.BrowserStorageState{
			Characters: []world.Character{{WorldKey: "../bad", ID: "aria", CardSheet: world.CardSheet{Name: "Aria"}}},
		}, "invalid or duplicate character"},
		{"bad_char_colour", datafiles.BrowserStorageState{
			Characters: []world.Character{{WorldKey: "w1", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", Colour: "red"}}},
		}, "hex"},
		{"duplicate_char", datafiles.BrowserStorageState{
			Characters: []world.Character{
				{WorldKey: "w1", ID: "aria", CardSheet: world.CardSheet{Name: "Aria"}},
				{WorldKey: "w1", ID: "aria", CardSheet: world.CardSheet{Name: "Aria"}},
			},
		}, "invalid or duplicate character"},
		{"duplicate_persona", datafiles.BrowserStorageState{
			Personas: []world.Persona{
				{Key: "hero", CardSheet: world.CardSheet{Name: "Hero"}},
				{Key: "hero", CardSheet: world.CardSheet{Name: "Hero"}},
			},
		}, "duplicate persona key"},
		{"bad_persona_world_key", datafiles.BrowserStorageState{
			Personas: []world.Persona{{Key: "hero", WorldKey: "../bad", CardSheet: world.CardSheet{Name: "Hero"}}},
		}, "has invalid world key"},
		{"bad_persona_colour", datafiles.BrowserStorageState{
			Personas: []world.Persona{{Key: "hero", CardSheet: world.CardSheet{Name: "Hero", Colour: "#fff"}}},
		}, "hex"},
		{"preset_empty_id", datafiles.BrowserStorageState{
			Presets: []preset.Preset{validPreset("")},
		}, "invalid or duplicate custom preset"},
		{"preset_duplicate_id", datafiles.BrowserStorageState{
			Presets: []preset.Preset{validPreset("p1"), validPreset("p1")},
		}, "invalid or duplicate custom preset"},
		{"preset_is_default", datafiles.BrowserStorageState{
			Presets: []preset.Preset{{
				ID: "p1", Name: "Default", Type: preset.System, IsDefault: true,
				AllowedModes: []world.NarratorMode{world.ModeNovel}, ResponseLength: preset.LengthModerate,
			}},
		}, "invalid or duplicate custom preset"},
		{"preset_invalid_fields", datafiles.BrowserStorageState{
			Presets: []preset.Preset{{
				ID: "p1", Name: "Bad Type", Type: "bogus",
				AllowedModes: []world.NarratorMode{world.ModeNovel},
			}},
		}, "invalid preset"},
		{"tombstone_world_with_scope", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{{Kind: "world", Scope: "w1", ID: "w1"}},
		}, "invalid tombstone"},
		{"tombstone_world_empty_id", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{{Kind: "world", ID: ""}},
		}, "invalid tombstone"},
		{"tombstone_persona_with_scope", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{{Kind: "persona", Scope: "w1", ID: "p1"}},
		}, "invalid tombstone"},
		{"tombstone_persona_empty_id", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{{Kind: "persona", ID: ""}},
		}, "invalid tombstone"},
		{"tombstone_char_empty_scope", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{{Kind: "character", Scope: "", ID: "c1"}},
		}, "invalid tombstone"},
		{"tombstone_char_empty_id", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{{Kind: "character", Scope: "w1", ID: ""}},
		}, "invalid tombstone"},
		{"tombstone_unknown_kind", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{{Kind: "unknown", ID: "x"}},
		}, "invalid tombstone kind"},
		{"tombstone_duplicate", datafiles.BrowserStorageState{
			Tombstones: []datafiles.BrowserStorageTombstone{
				{Kind: "world", ID: "w1"},
				{Kind: "world", ID: "w1"},
			},
		}, "duplicate tombstone"},
		{"image_hash_invalid", datafiles.BrowserStorageState{
			ImageHashes: []string{"not-a-sha256"},
		}, "invalid or duplicate image hash"},
		{"image_hash_duplicate", datafiles.BrowserStorageState{
			ImageHashes: []string{validImg.Hash, validImg.Hash},
		}, "invalid or duplicate image hash"},
	}

	for _, tc := range stateCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			enc, err := datafiles.EncodeBrowserStorageState(tc.state)
			if err != nil {
				t.Fatalf("EncodeBrowserStorageState: %v", err)
			}
			_, err = datafiles.DecodeBrowserStorageState(enc.Data, 0)
			assertInvalidSave(t, err, tc.want)
		})
	}

	hasSettingsMissingObj := []byte(`{"schema_version":1,"has_active":false,"seqs":{},"has_settings":true}`)
	_, err := datafiles.DecodeBrowserStorageState(hasSettingsMissingObj, 0)
	assertInvalidSave(t, err, "missing settings when has_settings is true")

	withSettings, err := datafiles.EncodeBrowserStorageState(datafiles.BrowserStorageState{
		HasSettings: true,
		Settings:    validSettings,
	})
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState validSettings: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(withSettings.Data, &doc); err != nil {
		t.Fatalf("Unmarshal withSettings: %v", err)
	}
	doc["has_settings"] = false
	mismatchRaw, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("Marshal mismatch: %v", err)
	}
	_, err = datafiles.DecodeBrowserStorageState(mismatchRaw, 0)
	assertInvalidSave(t, err, "settings present when has_settings is false")
}

func TestBrowserStorageGameValidationRejectsMalformedInputs(t *testing.T) {
	t.Parallel()

	ts := storetest.BaseTime()
	ownMsg := ident.MessageID(1)
	ownSwipe := 0

	cases := []struct {
		name   string
		mutate func(*datafiles.BrowserStorageGame)
		want   string
	}{
		{"zero_game_id", func(g *datafiles.BrowserStorageGame) { g.Game.ID = 0 }, "game id must be positive"},
		{"neg_game_id", func(g *datafiles.BrowserStorageGame) { g.Game.ID = -1 }, "game id must be positive"},
		{"empty_world_key", func(g *datafiles.BrowserStorageGame) { g.Game.WorldKey = "" }, "game requires world_key"},
		{"empty_pers_key", func(g *datafiles.BrowserStorageGame) { g.Game.PersonaKey = "" }, "game requires world_key"},
		{"blank_name", func(g *datafiles.BrowserStorageGame) { g.Game.Name = "  " }, "game requires world_key"},
		{"blank_disp_name", func(g *datafiles.BrowserStorageGame) { g.Game.DisplayName = "  " }, "game requires world_key"},
		{"no_messages", func(g *datafiles.BrowserStorageGame) { g.Messages = nil }, "has no messages"},
		{"zero_msg_id", func(g *datafiles.BrowserStorageGame) { g.Messages[0].ID = 0 }, "message id 0 is out of order"},
		{"neg_msg_id", func(g *datafiles.BrowserStorageGame) { g.Messages[0].ID = -1 }, "message id -1 is out of order"},
		{"dup_msg_id", func(g *datafiles.BrowserStorageGame) {
			m2 := g.Messages[0]
			g.Messages = append(g.Messages, m2)
		}, "message id 1 is out of order"},
		{"out_of_order_msg_id", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].ID = 2
			m2 := g.Messages[0]
			m2.ID = 1
			g.Messages = append(g.Messages, m2)
		}, "message id 1 is out of order"},
		{"bad_msg_kind", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].Kind = "bogus"
		}, "invalid message kind"},
		{"empty_swipes", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].Swipes = nil
		}, "has invalid swipes or active_swipe_index"},
		{"neg_active_swipe", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].ActiveSwipeIndex = -1
		}, "has invalid swipes or active_swipe_index"},
		{"oob_active_swipe", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].ActiveSwipeIndex = 1
		}, "has invalid swipes or active_swipe_index"},
		{"bad_swipe_index", func(g *datafiles.BrowserStorageGame) {
			g.Messages[0].Swipes[0].Index = 1
		}, "has index 1"},
		{"zero_req_id", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: 0, Text: "x", ShownDraft: -1}}},
			}
		}, "invalid or duplicate request id"},
		{"neg_req_id", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: -1, Text: "x", ShownDraft: -1}}},
			}
		}, "invalid or duplicate request id"},
		{"dup_req_id", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{
					{ID: 1, Text: "x", ShownDraft: -1},
					{ID: 1, Text: "y", ShownDraft: -1},
				}},
			}
		}, "invalid or duplicate request id"},
		{"empty_drafts_shown_zero", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: 1, Text: "x", ShownDraft: 0}}},
			}
		}, "has empty drafts with shown_draft"},
		{"empty_drafts_shown_neg2", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{ID: 1, Text: "x", ShownDraft: -2}}},
			}
		}, "has empty drafts with shown_draft"},
		{"drafts_shown_neg1", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{
					ID: 1, Text: "x", ShownDraft: -1,
					Drafts: []story.Draft{{ID: 1, Text: "d", CreatedAt: ts}},
				}}},
			}
		}, "has out-of-range shown_draft"},
		{"drafts_shown_oob", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{
					ID: 1, Text: "x", ShownDraft: 1,
					Drafts: []story.Draft{{ID: 1, Text: "d", CreatedAt: ts}},
				}}},
			}
		}, "has out-of-range shown_draft"},
		{"zero_draft_id", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{
					ID: 1, Text: "x", ShownDraft: 0,
					Drafts: []story.Draft{{ID: 0, Text: "d", CreatedAt: ts}},
				}}},
			}
		}, "invalid or duplicate draft id"},
		{"neg_draft_id", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{
					ID: 1, Text: "x", ShownDraft: 0,
					Drafts: []story.Draft{{ID: -1, Text: "d", CreatedAt: ts}},
				}}},
			}
		}, "invalid or duplicate draft id"},
		{"dup_draft_id", func(g *datafiles.BrowserStorageGame) {
			g.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
				{MessageID: 1, SwipeIndex: 0}: {MessageID: 1, Requests: []story.RewriteRequest{{
					ID: 1, Text: "x", ShownDraft: 0,
					Drafts: []story.Draft{
						{ID: 1, Text: "d1", CreatedAt: ts},
						{ID: 1, Text: "d2", CreatedAt: ts},
					},
				}}},
			}
		}, "invalid or duplicate draft id"},
		{"zero_mem_id", func(g *datafiles.BrowserStorageGame) {
			g.Memories = []story.MemoryEntry{{ID: 0, OwningMessageID: 1, OwningSwipeIndex: 0}}
		}, "invalid or duplicate memory entry id"},
		{"neg_mem_id", func(g *datafiles.BrowserStorageGame) {
			g.Memories = []story.MemoryEntry{{ID: -1, OwningMessageID: 1, OwningSwipeIndex: 0}}
		}, "invalid or duplicate memory entry id"},
		{"dup_mem_id", func(g *datafiles.BrowserStorageGame) {
			g.Memories = []story.MemoryEntry{
				{ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0},
				{ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0},
			}
		}, "invalid or duplicate memory entry id"},
		{"mem_missing_swipe", func(g *datafiles.BrowserStorageGame) {
			g.Memories = []story.MemoryEntry{{ID: 1, OwningMessageID: 1, OwningSwipeIndex: 9}}
		}, "references missing swipe"},
		{"mem_unknown_last_msg", func(g *datafiles.BrowserStorageGame) {
			g.Memories = []story.MemoryEntry{{ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: 99}}
		}, "unknown last_message_id"},
		{"zero_card_id", func(g *datafiles.BrowserStorageGame) {
			g.Cards = []story.CardChange{{
				ID: 0, OwningMessageID: &ownMsg, OwningSwipeIndex: &ownSwipe,
				Origin: story.OriginMemoryWriter, TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "S", CreatedAt: ts,
			}}
		}, "invalid or duplicate card change id"},
		{"neg_card_id", func(g *datafiles.BrowserStorageGame) {
			g.Cards = []story.CardChange{{
				ID: -1, OwningMessageID: &ownMsg, OwningSwipeIndex: &ownSwipe,
				Origin: story.OriginMemoryWriter, TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "S", CreatedAt: ts,
			}}
		}, "invalid or duplicate card change id"},
		{"dup_card_id", func(g *datafiles.BrowserStorageGame) {
			c := story.CardChange{
				ID: 1, OwningMessageID: &ownMsg, OwningSwipeIndex: &ownSwipe,
				Origin: story.OriginMemoryWriter, TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "S", CreatedAt: ts,
			}
			g.Cards = []story.CardChange{c, c}
		}, "invalid or duplicate card change id"},
		{"card_missing_swipe", func(g *datafiles.BrowserStorageGame) {
			badSwipe := 9
			g.Cards = []story.CardChange{{
				ID: 1, OwningMessageID: &ownMsg, OwningSwipeIndex: &badSwipe,
				Origin: story.OriginMemoryWriter, TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "S", CreatedAt: ts,
			}}
		}, "references missing swipe"},
		{"card_validate_failure", func(g *datafiles.BrowserStorageGame) {
			g.Cards = []story.CardChange{{
				ID: 1, OwningMessageID: &ownMsg, OwningSwipeIndex: &ownSwipe,
				Origin: "bogus", TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "S", CreatedAt: ts,
			}}
		}, "invalid card change origin"},
		{"zero_cut_id", func(g *datafiles.BrowserStorageGame) {
			g.HistoryCuts = []story.HistoryCutRecord{{
				ID: 0, OwningMessageID: 1, OwningSwipeIndex: 0,
				FirstLeftMessageID: 1, LastLeftMessageID: 1, CreatedAt: ts,
			}}
		}, "invalid or duplicate history cut id"},
		{"neg_cut_id", func(g *datafiles.BrowserStorageGame) {
			g.HistoryCuts = []story.HistoryCutRecord{{
				ID: -1, OwningMessageID: 1, OwningSwipeIndex: 0,
				FirstLeftMessageID: 1, LastLeftMessageID: 1, CreatedAt: ts,
			}}
		}, "invalid or duplicate history cut id"},
		{"dup_cut_id", func(g *datafiles.BrowserStorageGame) {
			hc := story.HistoryCutRecord{
				ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
				FirstLeftMessageID: 1, LastLeftMessageID: 1, CreatedAt: ts,
			}
			g.HistoryCuts = []story.HistoryCutRecord{hc, hc}
		}, "invalid or duplicate history cut id"},
		{"cut_missing_swipe", func(g *datafiles.BrowserStorageGame) {
			g.HistoryCuts = []story.HistoryCutRecord{{
				ID: 1, OwningMessageID: 1, OwningSwipeIndex: 9,
				FirstLeftMessageID: 1, LastLeftMessageID: 1, CreatedAt: ts,
			}}
		}, "references missing swipe"},
		{"cut_unknown_last_msg", func(g *datafiles.BrowserStorageGame) {
			g.HistoryCuts = []story.HistoryCutRecord{{
				ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
				FirstLeftMessageID: 1, LastLeftMessageID: 99, CreatedAt: ts,
			}}
		}, "unknown last_left_message_id"},
		{"cut_validate_failure_last_before_first", func(g *datafiles.BrowserStorageGame) {
			m2 := g.Messages[0]
			m2.ID = 2
			g.Messages = append(g.Messages, m2)
			g.HistoryCuts = []story.HistoryCutRecord{{
				ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
				FirstLeftMessageID: 2, LastLeftMessageID: 1, CreatedAt: ts,
			}}
		}, "precedes first_left_message_id"},
		{"zero_player_change_id", func(g *datafiles.BrowserStorageGame) {
			g.PlayerChanges = []story.PlayerChange{{
				ID: 0, TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "P", CreatedAt: ts,
			}}
		}, "invalid or duplicate player change id"},
		{"neg_player_change_id", func(g *datafiles.BrowserStorageGame) {
			g.PlayerChanges = []story.PlayerChange{{
				ID: -1, TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "P", CreatedAt: ts,
			}}
		}, "invalid or duplicate player change id"},
		{"dup_player_change_id", func(g *datafiles.BrowserStorageGame) {
			pc := story.PlayerChange{
				ID: 1, TargetKind: story.CardCharacter, TargetID: "aria",
				Field: story.FieldSecrets, NewText: "P", CreatedAt: ts,
			}
			g.PlayerChanges = []story.PlayerChange{pc, pc}
		}, "invalid or duplicate player change id"},
		{"invalid_player_change", func(g *datafiles.BrowserStorageGame) {
			g.PlayerChanges = []story.PlayerChange{{
				ID: 1, TargetKind: story.CardCharacter, TargetID: "",
				Field: story.FieldSecrets, NewText: "P", CreatedAt: ts,
			}}
		}, "requires a target id"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := minimalBrowserStorageGame()
			tc.mutate(&g)
			enc, err := datafiles.EncodeBrowserStorageGame(g)
			if err != nil {
				t.Fatalf("EncodeBrowserStorageGame: %v", err)
			}
			_, err = datafiles.DecodeBrowserStorageGame(enc.Data)
			assertInvalidSave(t, err, tc.want)
		})
	}

	fullGame := minimalBrowserStorageGame()
	fullGame.Chats = map[datafiles.BrowserStorageChatKey]story.RewriteChat{
		{MessageID: 1, SwipeIndex: 0}: {
			MessageID: 1,
			Requests: []story.RewriteRequest{{
				ID: 1, Text: "x", ShownDraft: 0,
				Drafts: []story.Draft{{ID: 1, Text: "d", CreatedAt: ts}},
			}},
		},
	}
	fullGame.HistoryCuts = []story.HistoryCutRecord{{
		ID: 1, OwningMessageID: 1, OwningSwipeIndex: 0,
		FirstLeftMessageID: 1, LastLeftMessageID: 1, CreatedAt: ts,
	}}
	fullEnc, err := datafiles.EncodeBrowserStorageGame(fullGame)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageGame full: %v", err)
	}

	setBadTimestamp := func(mutate func(map[string]any)) []byte {
		var doc map[string]any
		if err := json.Unmarshal(fullEnc.Data, &doc); err != nil {
			t.Fatalf("Unmarshal full: %v", err)
		}
		mutate(doc)
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("Marshal full: %v", err)
		}
		return raw
	}

	firstJSONObject := func(parent map[string]any, key string) map[string]any {
		arr, ok := parent[key].([]any)
		if !ok || len(arr) == 0 {
			t.Fatalf("%s = %T, want non-empty []any", key, parent[key])
		}
		obj, ok := arr[0].(map[string]any)
		if !ok {
			t.Fatalf("%s[0] = %T, want map[string]any", key, arr[0])
		}
		return obj
	}

	tsCases := []struct {
		name string
		raw  []byte
		want string
	}{
		{"bad_created_at", setBadTimestamp(func(d map[string]any) { d["created_at"] = "not-a-time" }), "created_at"},
		{"bad_updated_at", setBadTimestamp(func(d map[string]any) { d["updated_at"] = "not-a-time" }), "updated_at"},
		{"bad_message_timestamp", setBadTimestamp(func(d map[string]any) {
			firstJSONObject(d, "messages")["timestamp"] = "not-a-time"
		}), "message.timestamp"},
		{"bad_draft_created_at", setBadTimestamp(func(d map[string]any) {
			req := firstJSONObject(firstJSONObject(d, "chats"), "requests")
			firstJSONObject(req, "drafts")["created_at"] = "not-a-time"
		}), "draft.created_at"},
		{"bad_history_cut_created_at", setBadTimestamp(func(d map[string]any) {
			firstJSONObject(d, "history_cuts")["created_at"] = "not-a-time"
		}), "history_cut.created_at"},
	}

	for _, tc := range tsCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := datafiles.DecodeBrowserStorageGame(tc.raw)
			assertInvalidSave(t, err, tc.want)
		})
	}
}

func minimalBrowserStorageGame() datafiles.BrowserStorageGame {
	ts := storetest.BaseTime()
	gs := storetest.SampleGameSettings()
	gs.Nudges = story.NudgesNormal
	gs.Events = story.EventsNormal
	return datafiles.BrowserStorageGame{
		Game: story.Game{
			ID: 1, WorldKey: "alpha", PersonaKey: "pers_a", Name: "g1", DisplayName: "G1",
			CreatedAt: ts, UpdatedAt: ts, Settings: gs,
		},
		Messages: []story.Message{{
			ID: 1, GameID: 1, Kind: story.MessageOpeningNarration, Timestamp: ts,
			ActiveSwipeIndex: 0,
			Swipes: []story.Swipe{{
				Index: 0,
				Text:  "Open",
				State: story.SwipeState{
					CurrentRoomID:     "hall",
					AddedRooms:        map[ident.RoomID]story.AddedRoom{},
					CharactersPresent: []ident.CharacterID{},
					Encounters:        map[ident.CharacterID]story.Encounter{},
					FiredTriggers:     []ident.TriggerKey{},
					LoadedEntries: story.LoadedEntries{
						Characters: map[ident.CharacterID]ident.MessageID{},
						Lore:       map[ident.LoreKey]ident.MessageID{},
					},
					Objectives:      story.ObjectiveProgress{},
					NudgeFirstShown: map[ident.TriggerKey]int{},
				},
			}},
		}},
	}
}

func packBrowserImage(mimeType string, data []byte) []byte {
	out := make([]byte, 0, len(datafiles.BrowserStorageImageMagic)+2+len(mimeType)+len(data))
	out = append(out, datafiles.BrowserStorageImageMagic...)
	out = binary.BigEndian.AppendUint16(out, uint16(len(mimeType)))
	out = append(out, mimeType...)
	out = append(out, data...)
	return out
}

func assertInvalidSave(t *testing.T, err error, want string) {
	t.Helper()
	if !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %q, want substring %q", err.Error(), want)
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
