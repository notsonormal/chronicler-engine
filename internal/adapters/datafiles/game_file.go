package datafiles

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"testing/fstest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type GameFileCodec struct{}

type gameFileDTO struct {
	WorldKey      ident.WorldKey        `json:"world_key"`
	PersonaKey    ident.PersonaKey      `json:"persona_key"`
	Name          string                `json:"name"`
	DisplayName   string                `json:"display_name"`
	CreatedAt     string                `json:"created_at"`
	UpdatedAt     string                `json:"updated_at"`
	Failure       *failure.Failure      `json:"failure,omitempty"`
	Settings      gameSettingsDTO       `json:"settings"`
	Dock          gameDockDTO           `json:"dock"`
	Messages      []gameMessageDTO      `json:"messages"`
	PlayerChanges []gamePlayerChangeDTO `json:"player_changes"`
}

type gameSettingsDTO struct {
	NarratorMode    world.NarratorMode        `json:"narrator_mode"`
	Perspective     world.Perspective         `json:"perspective"`
	Tense           world.Tense               `json:"tense"`
	Presets         settings.ModePresetBundle `json:"presets"`
	OptionsAlwaysOn bool                      `json:"options_always_on"`
	AllowRoomChange bool                      `json:"allow_room_change"`
	Nudges          story.NudgesMode          `json:"nudges"`
	Events          story.EventsMode          `json:"events"`
	AuthorsNote     string                    `json:"authors_note"`
}

type gameDockDTO struct {
	Offered []string         `json:"offered"`
	Failure *failure.Failure `json:"failure,omitempty"`
}

type gameMessageDTO struct {
	SourceID         ident.MessageID   `json:"source_id"`
	Kind             story.MessageKind `json:"kind"`
	Timestamp        string            `json:"timestamp"`
	ActiveSwipeIndex int               `json:"active_swipe_index"`
	Swipes           []gameSwipeDTO    `json:"swipes"`
}

type gameSwipeDTO struct {
	Index                int                     `json:"index"`
	Text                 string                  `json:"text"`
	StartPremise         string                  `json:"start_premise,omitempty"`
	Authored             bool                    `json:"authored,omitempty"`
	Edited               bool                    `json:"edited,omitempty"`
	EventRecord          *story.EventRecord      `json:"event_record,omitempty"`
	GuideDirection       string                  `json:"guide_direction,omitempty"`
	ImpersonateDirection string                  `json:"impersonate_direction,omitempty"`
	State                gameSwipeStateDTO       `json:"state"`
	RewriteChat          []gameRewriteRequestDTO `json:"rewrite_chat,omitempty"`
	MemoryEntries        []gameMemoryEntryDTO    `json:"memory_entries"`
	CardChanges          []gameCardChangeDTO     `json:"card_changes"`
	HistoryCuts          []gameHistoryCutDTO     `json:"history_cuts"`
}

type gameSwipeStateDTO struct {
	CurrentRoomID           ident.RoomID                          `json:"current_room_id"`
	AddedRooms              map[ident.RoomID]story.AddedRoom      `json:"added_rooms"`
	PlayerChosenRoom        bool                                  `json:"player_chosen_room,omitempty"`
	CharactersPresent       []ident.CharacterID                   `json:"characters_present"`
	Encounters              map[ident.CharacterID]story.Encounter `json:"encounters"`
	FiredTriggers           []ident.TriggerKey                    `json:"fired_triggers"`
	EventRecord             *story.EventRecord                    `json:"event_record,omitempty"`
	LoadedEntries           gameLoadedEntriesDTO                  `json:"loaded_entries"`
	HeldByRepeatingTriggers []world.LoadedEntryKey                `json:"held_by_repeating_triggers,omitempty"`
	Objectives              story.ObjectiveProgress               `json:"objectives"`
	NarrationCount          int                                   `json:"narration_count,omitempty"`
	NudgeFirstShown         map[ident.TriggerKey]int              `json:"nudge_first_shown,omitempty"`
}

type gameLoadedEntriesDTO struct {
	Characters map[ident.CharacterID]ident.MessageID `json:"characters"`
	Lore       map[ident.LoreKey]ident.MessageID     `json:"lore"`
}

type gameRewriteRequestDTO struct {
	Text       string         `json:"text"`
	ShownDraft int            `json:"shown_draft"`
	Drafts     []gameDraftDTO `json:"drafts"`
}

type gameDraftDTO struct {
	Text      string `json:"text"`
	Used      bool   `json:"used"`
	CreatedAt string `json:"created_at"`
}

type gameMemoryEntryDTO struct {
	FirstMessageID ident.MessageID `json:"first_message_id"`
	LastMessageID  ident.MessageID `json:"last_message_id"`
	StoryTime      string          `json:"story_time"`
	Place          string          `json:"place"`
	TookPart       []string        `json:"took_part"`
	Others         []string        `json:"others"`
	WhatHappened   string          `json:"what_happened"`
	Position       int             `json:"position"`
}

type gameCardChangeDTO struct {
	Origin          story.CardChangeOrigin `json:"origin"`
	SourceMessageID ident.MessageID        `json:"source_message_id"`
	TargetKind      story.CardTargetKind   `json:"target_kind"`
	TargetID        ident.CharacterID      `json:"target_id"`
	TargetName      string                 `json:"target_name"`
	Field           story.CardField        `json:"field"`
	PartnerKind     story.CardTargetKind   `json:"partner_kind,omitempty"`
	PartnerID       ident.CharacterID      `json:"partner_id,omitempty"`
	PartnerName     string                 `json:"partner_name,omitempty"`
	ReplacedText    string                 `json:"replaced_text"`
	NewText         string                 `json:"new_text"`
	Undone          bool                   `json:"undone,omitempty"`
	CreatedAt       string                 `json:"created_at"`
}

type gameHistoryCutDTO struct {
	FirstLeftMessageID  ident.MessageID     `json:"first_left_message_id"`
	LastLeftMessageID   ident.MessageID     `json:"last_left_message_id"`
	DroppedLoreIDs      []ident.LoreKey     `json:"dropped_lore_ids"`
	DroppedCharacterIDs []ident.CharacterID `json:"dropped_character_ids"`
	CreatedAt           string              `json:"created_at"`
}

type gamePlayerChangeDTO struct {
	TargetKind  story.CardTargetKind `json:"target_kind"`
	TargetID    ident.CharacterID    `json:"target_id"`
	Field       story.CardField      `json:"field"`
	PartnerKind story.CardTargetKind `json:"partner_kind,omitempty"`
	PartnerID   ident.CharacterID    `json:"partner_id,omitempty"`
	UseWorld    bool                 `json:"use_world,omitempty"`
	NewText     string               `json:"new_text"`
	WorldText   string               `json:"world_text"`
	CreatedAt   string               `json:"created_at"`
}

func (GameFileCodec) EncodeGameFile(gf games.GameFile) ([]byte, error) {
	version := gf.FormatVersion
	if version == 0 {
		version = games.GameFileFormatVersion
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	if err := writeZipJSON(zw, "format.json", formatFile{FormatVersion: version, FormatKind: "game"}); err != nil {
		return nil, err
	}
	if err := encodeWorldZipEntries(zw, gf.World); err != nil {
		return nil, err
	}

	if gf.FreePersona != nil {
		fp := gf.FreePersona.Clone()
		if !world.IsValidWorldFolderName(string(fp.Key)) {
			return nil, invalidWorldFile(fmt.Sprintf("invalid free persona key %q for export", fp.Key))
		}
		if fp.Inventory == nil {
			fp.Inventory = []string{}
		}
		if err := writeZipJSON(zw, path.Join("personas", string(fp.Key)+".json"), fp.CardSheet); err != nil {
			return nil, err
		}
	}

	presetsOut := make([]preset.Preset, len(gf.Presets))
	for i, p := range gf.Presets {
		cp := p.Clone()
		if cp.AllowedModes == nil {
			cp.AllowedModes = []world.NarratorMode{}
		}
		presetsOut[i] = cp
	}
	if err := writeZipJSON(zw, "presets.json", presetsOut); err != nil {
		return nil, err
	}

	if err := writeZipJSON(zw, "game.json", encodeGameFileDTO(gf)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeGameFileDTO(gf games.GameFile) gameFileDTO {
	msgs := make([]gameMessageDTO, len(gf.Messages))
	for i, m := range gf.Messages {
		swipes := make([]gameSwipeDTO, len(m.Swipes))
		for j, sw := range m.Swipes {
			reqs := make([]gameRewriteRequestDTO, 0, len(sw.RewriteChat))
			for _, r := range sw.RewriteChat {
				drafts := make([]gameDraftDTO, len(r.Drafts))
				for k, d := range r.Drafts {
					drafts[k] = gameDraftDTO{
						Text:      d.Text,
						Used:      d.Used,
						CreatedAt: formatGameTime(d.CreatedAt),
					}
				}
				reqs = append(reqs, gameRewriteRequestDTO{
					Text:       r.Text,
					ShownDraft: r.ShownDraft,
					Drafts:     drafts,
				})
			}
			mems := make([]gameMemoryEntryDTO, len(sw.MemoryEntries))
			for k, me := range sw.MemoryEntries {
				took := me.TookPart
				if took == nil {
					took = []string{}
				}
				others := me.Others
				if others == nil {
					others = []string{}
				}
				mems[k] = gameMemoryEntryDTO{
					FirstMessageID: me.FirstMessageID,
					LastMessageID:  me.LastMessageID,
					StoryTime:      me.StoryTime,
					Place:          me.Place,
					TookPart:       took,
					Others:         others,
					WhatHappened:   me.WhatHappened,
					Position:       me.Position,
				}
			}
			cards := make([]gameCardChangeDTO, len(sw.CardChanges))
			for k, cc := range sw.CardChanges {
				cards[k] = encodeGameCardChangeDTO(cc)
			}
			cuts := make([]gameHistoryCutDTO, len(sw.HistoryCuts))
			for k, hc := range sw.HistoryCuts {
				lore := hc.Cut.DroppedLoreIDs
				if lore == nil {
					lore = []ident.LoreKey{}
				}
				chars := hc.Cut.DroppedCharacterIDs
				if chars == nil {
					chars = []ident.CharacterID{}
				}
				cuts[k] = gameHistoryCutDTO{
					FirstLeftMessageID:  hc.Cut.FirstLeftMessageID,
					LastLeftMessageID:   hc.Cut.LastLeftMessageID,
					DroppedLoreIDs:      lore,
					DroppedCharacterIDs: chars,
					CreatedAt:           formatGameTime(hc.CreatedAt),
				}
			}
			swipes[j] = gameSwipeDTO{
				Index:                j,
				Text:                 sw.Swipe.Text,
				StartPremise:         sw.Swipe.StartPremise,
				Authored:             sw.Swipe.Authored,
				Edited:               sw.Edited,
				EventRecord:          story.CloneEventRecord(sw.Swipe.EventRecord),
				GuideDirection:       sw.Swipe.GuideDirection,
				ImpersonateDirection: sw.Swipe.ImpersonateDirection,
				State:                encodeGameSwipeStateDTO(sw.Swipe.State),
				RewriteChat:          reqs,
				MemoryEntries:        mems,
				CardChanges:          cards,
				HistoryCuts:          cuts,
			}
		}
		msgs[i] = gameMessageDTO{
			SourceID:         m.SourceID,
			Kind:             m.Kind,
			Timestamp:        formatGameTime(m.Timestamp),
			ActiveSwipeIndex: m.ActiveSwipeIndex,
			Swipes:           swipes,
		}
	}

	playerChanges := make([]gamePlayerChangeDTO, len(gf.PlayerChanges))
	for i, pc := range gf.PlayerChanges {
		playerChanges[i] = encodeGamePlayerChangeDTO(pc)
	}

	var failureCopy *failure.Failure
	if gf.Game.Failure != nil {
		cp := *gf.Game.Failure
		failureCopy = &cp
	}
	var dockFailure *failure.Failure
	if gf.Dock.Failure != nil {
		cp := *gf.Dock.Failure
		dockFailure = &cp
	}
	offered := gf.Dock.Offered
	if offered == nil {
		offered = []string{}
	}

	return gameFileDTO{
		WorldKey:    gf.Game.WorldKey,
		PersonaKey:  gf.Game.PersonaKey,
		Name:        gf.Game.Name,
		DisplayName: gf.Game.DisplayName,
		CreatedAt:   formatGameTime(gf.Game.CreatedAt),
		UpdatedAt:   formatGameTime(gf.Game.UpdatedAt),
		Failure:     failureCopy,
		Settings: gameSettingsDTO{
			NarratorMode:    gf.Game.Settings.NarratorMode,
			Perspective:     gf.Game.Settings.Perspective,
			Tense:           gf.Game.Settings.Tense,
			Presets:         gf.Game.Settings.Presets,
			OptionsAlwaysOn: gf.Game.Settings.OptionsAlwaysOn,
			AllowRoomChange: gf.Game.Settings.AllowRoomChange,
			Nudges:          gf.Game.Settings.Nudges.OrDefault(),
			Events:          gf.Game.Settings.Events.OrDefault(),
			AuthorsNote:     gf.Game.Settings.AuthorsNote,
		},
		Dock: gameDockDTO{
			Offered: offered,
			Failure: dockFailure,
		},
		Messages:      msgs,
		PlayerChanges: playerChanges,
	}
}

func encodeGameSwipeStateDTO(s story.SwipeState) gameSwipeStateDTO {
	cloned := story.CloneSwipeState(s)
	if cloned.CharactersPresent == nil {
		cloned.CharactersPresent = []ident.CharacterID{}
	}
	if cloned.FiredTriggers == nil {
		cloned.FiredTriggers = []ident.TriggerKey{}
	}
	return gameSwipeStateDTO{
		CurrentRoomID:     cloned.CurrentRoomID,
		AddedRooms:        cloned.AddedRooms,
		PlayerChosenRoom:  cloned.PlayerChosenRoom,
		CharactersPresent: cloned.CharactersPresent,
		Encounters:        cloned.Encounters,
		FiredTriggers:     cloned.FiredTriggers,
		EventRecord:       cloned.EventRecord,
		LoadedEntries: gameLoadedEntriesDTO{
			Characters: cloned.LoadedEntries.Characters,
			Lore:       cloned.LoadedEntries.Lore,
		},
		HeldByRepeatingTriggers: cloned.HeldByRepeatingTriggers,
		Objectives:              cloned.Objectives,
		NarrationCount:          cloned.NarrationCount,
		NudgeFirstShown:         cloned.NudgeFirstShown,
	}
}

func encodeGameCardChangeDTO(cc ports.ImportedCardChange) gameCardChangeDTO {
	return gameCardChangeDTO{
		Origin:          cc.Change.Origin,
		SourceMessageID: cc.Change.SourceMessageID,
		TargetKind:      cc.Change.TargetKind,
		TargetID:        cc.Change.TargetID,
		TargetName:      cc.Change.TargetName,
		Field:           cc.Change.Field,
		PartnerKind:     cc.Change.PartnerKind,
		PartnerID:       cc.Change.PartnerID,
		PartnerName:     cc.Change.PartnerName,
		ReplacedText:    cc.Change.ReplacedText,
		NewText:         cc.Change.NewText,
		Undone:          cc.Undone,
		CreatedAt:       formatGameTime(cc.CreatedAt),
	}
}

func encodeGamePlayerChangeDTO(pc story.PlayerChange) gamePlayerChangeDTO {
	return gamePlayerChangeDTO{
		TargetKind:  pc.TargetKind,
		TargetID:    pc.TargetID,
		Field:       pc.Field,
		PartnerKind: pc.PartnerKind,
		PartnerID:   pc.PartnerID,
		UseWorld:    pc.UseWorld,
		NewText:     pc.NewText,
		WorldText:   pc.WorldText,
		CreatedAt:   formatGameTime(pc.CreatedAt),
	}
}

func formatGameTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func parseGameTime(raw, field string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, invalidWorldFile(fmt.Sprintf("invalid %s timestamp in game.json", field))
	}
	return t.UTC(), nil
}

func (GameFileCodec) DecodeGameFile(raw []byte) (games.GameFile, error) {
	memFS, err := readZipToMapFS(raw, games.MaxGameZipEntries, games.MaxGameUnpackedBytes, func(name string) int {
		if strings.HasPrefix(name, "images/") {
			return catalogue.MaxImageBytes
		}
		if name == "game.json" {
			return games.MaxGameStoryEntryBytes
		}
		return games.MaxGameJSONEntryBytes
	}, "Game file")
	if err != nil {
		return games.GameFile{}, err
	}

	fmtInfo, err := readFormatInfo(memFS)
	if err != nil {
		return games.GameFile{}, err
	}
	if fmtInfo.FormatKind != "game" {
		return games.GameFile{}, invalidWorldFile("this file is not a Game file")
	}
	if fmtInfo.FormatVersion != games.GameFileFormatVersion {
		return games.GameFile{}, invalidWorldFile(fmt.Sprintf(
			"unsupported Game file format version %d (this engine supports version %d)",
			fmtInfo.FormatVersion, games.GameFileFormatVersion,
		))
	}

	worldKey, err := extractSingleWorldKey(memFS, "Game file")
	if err != nil {
		return games.GameFile{}, err
	}
	if err := validateGameFileLayout(memFS, worldKey); err != nil {
		return games.GameFile{}, err
	}

	shipped, err := LoadShipped(memFS)
	if err != nil {
		return games.GameFile{}, invalidWorldFile(err.Error())
	}
	if len(shipped.Worlds) != 1 {
		return games.GameFile{}, invalidWorldFile("the Game file must contain exactly one World")
	}

	var worldPersonas []world.Persona
	var freePersona *world.Persona
	for _, p := range shipped.Personas {
		if p.WorldKey == "" {
			cp := p.Clone()
			freePersona = &cp
			continue
		}
		worldPersonas = append(worldPersonas, p)
	}

	var presetsList []preset.Preset
	if rawPresets, err := fs.ReadFile(memFS, "presets.json"); err == nil {
		if err := json.Unmarshal(rawPresets, &presetsList); err != nil {
			return games.GameFile{}, invalidWorldFile("invalid presets.json")
		}
	}

	var dto gameFileDTO
	if err := readJSON(memFS, "game.json", &dto); err != nil {
		return games.GameFile{}, invalidWorldFile("missing or invalid game.json")
	}
	gf, err := decodeGameFileDTO(dto)
	if err != nil {
		return games.GameFile{}, err
	}

	gf.FormatVersion = fmtInfo.FormatVersion
	gf.World = catalogue.WorldFile{
		FormatVersion: catalogue.WorldFileFormatVersion,
		World:         shipped.Worlds[0],
		Characters:    shipped.Characters,
		Personas:      worldPersonas,
		Images:        collectZipImages(memFS),
	}
	gf.FreePersona = freePersona
	gf.Presets = presetsList
	return gf, nil
}

func validateGameFileLayout(memFS fstest.MapFS, worldKey string) error {
	if err := validateWorldManifest(memFS, worldKey); err != nil {
		return err
	}
	if _, ok := memFS["game.json"]; !ok {
		return invalidWorldFile("missing game.json")
	}
	freePersonaCount := 0
	for _, name := range slices.Sorted(maps.Keys(memFS)) {
		switch {
		case name == "format.json" || name == "game.json" || name == "presets.json":
		case strings.HasPrefix(name, "worlds/"+worldKey+"/"):
		case strings.HasPrefix(name, "characters/"+worldKey+"/"):
		case strings.HasPrefix(name, "personas/"+worldKey+"/"):
		case strings.HasPrefix(name, "images/"):
		case strings.HasPrefix(name, "personas/") && strings.HasSuffix(name, ".json") && strings.Count(name, "/") == 1:
			freePersonaCount++
			if freePersonaCount > 1 {
				return invalidWorldFile("a Game file can include at most one Free Persona")
			}
		case strings.HasPrefix(name, "personas/"):
			return invalidWorldFile("a Game file cannot include Personas of another World")
		case strings.HasPrefix(name, "characters/"):
			return invalidWorldFile("a Game file cannot include Characters of another World")
		case name == "settings.json" || name == "connections.json" || name == "llm_messages.json" || strings.HasPrefix(name, "prompt_presets/"):
			return invalidWorldFile("a Game file cannot include settings, connections, prompt presets folder, or LLM messages")
		default:
			return invalidWorldFile(fmt.Sprintf("unexpected entry %q in Game file", name))
		}
	}
	return nil
}

func decodeGameFileDTO(dto gameFileDTO) (games.GameFile, error) {
	createdAt, err := parseGameTime(dto.CreatedAt, "created_at")
	if err != nil {
		return games.GameFile{}, err
	}
	updatedAt, err := parseGameTime(dto.UpdatedAt, "updated_at")
	if err != nil {
		return games.GameFile{}, err
	}

	msgs := make([]ports.ImportedMessage, len(dto.Messages))
	for i, m := range dto.Messages {
		ts, err := parseGameTime(m.Timestamp, "message.timestamp")
		if err != nil {
			return games.GameFile{}, err
		}
		swipes := make([]ports.ImportedSwipe, len(m.Swipes))
		for j, sw := range m.Swipes {
			if sw.Index != j {
				return games.GameFile{}, invalidWorldFile(fmt.Sprintf("message %d has non-contiguous swipe index %d", m.SourceID, sw.Index))
			}
			reqs := make([]story.RewriteRequest, len(sw.RewriteChat))
			for ri, r := range sw.RewriteChat {
				drafts := make([]story.Draft, len(r.Drafts))
				for di, d := range r.Drafts {
					dt, err := parseGameTime(d.CreatedAt, "draft.created_at")
					if err != nil {
						return games.GameFile{}, err
					}
					drafts[di] = story.Draft{
						Text:      d.Text,
						Used:      d.Used,
						CreatedAt: dt,
					}
				}
				reqs[ri] = story.RewriteRequest{
					Text:       r.Text,
					ShownDraft: r.ShownDraft,
					Drafts:     drafts,
				}
			}
			if len(reqs) == 0 {
				reqs = nil
			}

			var mems []story.NewMemoryEntry
			if len(sw.MemoryEntries) > 0 {
				mems = make([]story.NewMemoryEntry, len(sw.MemoryEntries))
				for mi, me := range sw.MemoryEntries {
					took := me.TookPart
					if took == nil {
						took = []string{}
					}
					others := me.Others
					if others == nil {
						others = []string{}
					}
					mems[mi] = story.NewMemoryEntry{
						FirstMessageID: me.FirstMessageID,
						LastMessageID:  me.LastMessageID,
						StoryTime:      me.StoryTime,
						Place:          me.Place,
						TookPart:       took,
						Others:         others,
						WhatHappened:   me.WhatHappened,
						Position:       me.Position,
					}
				}
			}

			var ccs []ports.ImportedCardChange
			if len(sw.CardChanges) > 0 {
				ccs = make([]ports.ImportedCardChange, len(sw.CardChanges))
				for ci, cc := range sw.CardChanges {
					decoded, err := decodeGameCardChangeDTO(cc)
					if err != nil {
						return games.GameFile{}, err
					}
					ccs[ci] = decoded
				}
			}

			var cuts []ports.ImportedHistoryCut
			if len(sw.HistoryCuts) > 0 {
				cuts = make([]ports.ImportedHistoryCut, len(sw.HistoryCuts))
				for hi, hc := range sw.HistoryCuts {
					ct, err := parseGameTime(hc.CreatedAt, "history_cut.created_at")
					if err != nil {
						return games.GameFile{}, err
					}
					var lore []ident.LoreKey
					if len(hc.DroppedLoreIDs) > 0 {
						lore = append([]ident.LoreKey(nil), hc.DroppedLoreIDs...)
					}
					var chars []ident.CharacterID
					if len(hc.DroppedCharacterIDs) > 0 {
						chars = append([]ident.CharacterID(nil), hc.DroppedCharacterIDs...)
					}
					cuts[hi] = ports.ImportedHistoryCut{
						CreatedAt: ct,
						Cut: story.NewHistoryCutRecord{
							FirstLeftMessageID:  hc.FirstLeftMessageID,
							LastLeftMessageID:   hc.LastLeftMessageID,
							DroppedLoreIDs:      lore,
							DroppedCharacterIDs: chars,
						},
					}
				}
			}

			swipes[j] = ports.ImportedSwipe{
				Swipe: story.NewSwipe{
					Text:                 sw.Text,
					StartPremise:         sw.StartPremise,
					Authored:             sw.Authored,
					EventRecord:          story.CloneEventRecord(sw.EventRecord),
					GuideDirection:       sw.GuideDirection,
					ImpersonateDirection: sw.ImpersonateDirection,
					State:                decodeGameSwipeStateDTO(sw.State),
				},
				Edited:        sw.Edited,
				RewriteChat:   reqs,
				MemoryEntries: mems,
				CardChanges:   ccs,
				HistoryCuts:   cuts,
			}
		}
		msgs[i] = ports.ImportedMessage{
			SourceID:         m.SourceID,
			Kind:             m.Kind,
			Timestamp:        ts,
			ActiveSwipeIndex: m.ActiveSwipeIndex,
			Swipes:           swipes,
		}
	}

	var playerChanges []story.PlayerChange
	if len(dto.PlayerChanges) > 0 {
		playerChanges = make([]story.PlayerChange, len(dto.PlayerChanges))
		for i, pc := range dto.PlayerChanges {
			decoded, err := decodeGamePlayerChangeDTO(pc)
			if err != nil {
				return games.GameFile{}, err
			}
			playerChanges[i] = decoded
		}
	}

	var dockOffered []string
	if len(dto.Dock.Offered) > 0 {
		dockOffered = append([]string(nil), dto.Dock.Offered...)
	}

	return games.GameFile{
		Game: story.Game{
			WorldKey:    dto.WorldKey,
			PersonaKey:  dto.PersonaKey,
			Name:        dto.Name,
			DisplayName: dto.DisplayName,
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
			Failure:     dto.Failure,
			Settings: story.GameSettings{
				NarratorMode:    dto.Settings.NarratorMode,
				Perspective:     dto.Settings.Perspective,
				Tense:           dto.Settings.Tense,
				Presets:         dto.Settings.Presets,
				OptionsAlwaysOn: dto.Settings.OptionsAlwaysOn,
				AllowRoomChange: dto.Settings.AllowRoomChange,
				Nudges:          dto.Settings.Nudges.OrDefault(),
				Events:          dto.Settings.Events.OrDefault(),
				AuthorsNote:     dto.Settings.AuthorsNote,
			},
		},
		Dock: story.Dock{
			Offered: dockOffered,
			Failure: dto.Dock.Failure,
		},
		Messages:      msgs,
		PlayerChanges: playerChanges,
	}, nil
}

func decodeGameSwipeStateDTO(dto gameSwipeStateDTO) story.SwipeState {
	st := story.SwipeState{
		CurrentRoomID:           dto.CurrentRoomID,
		AddedRooms:              dto.AddedRooms,
		PlayerChosenRoom:        dto.PlayerChosenRoom,
		CharactersPresent:       dto.CharactersPresent,
		Encounters:              dto.Encounters,
		FiredTriggers:           dto.FiredTriggers,
		EventRecord:             story.CloneEventRecord(dto.EventRecord),
		HeldByRepeatingTriggers: dto.HeldByRepeatingTriggers,
		Objectives:              dto.Objectives,
		NarrationCount:          dto.NarrationCount,
		NudgeFirstShown:         dto.NudgeFirstShown,
		LoadedEntries: story.LoadedEntries{
			Characters: dto.LoadedEntries.Characters,
			Lore:       dto.LoadedEntries.Lore,
		},
	}
	if st.AddedRooms == nil {
		st.AddedRooms = map[ident.RoomID]story.AddedRoom{}
	}
	if st.CharactersPresent == nil {
		st.CharactersPresent = []ident.CharacterID{}
	}
	if st.Encounters == nil {
		st.Encounters = map[ident.CharacterID]story.Encounter{}
	}
	if st.FiredTriggers == nil {
		st.FiredTriggers = []ident.TriggerKey{}
	}
	if st.LoadedEntries.Characters == nil {
		st.LoadedEntries.Characters = map[ident.CharacterID]ident.MessageID{}
	}
	if st.LoadedEntries.Lore == nil {
		st.LoadedEntries.Lore = map[ident.LoreKey]ident.MessageID{}
	}
	if st.Objectives == nil {
		st.Objectives = story.ObjectiveProgress{}
	}
	if st.NudgeFirstShown == nil {
		st.NudgeFirstShown = map[ident.TriggerKey]int{}
	}
	return story.CloneSwipeState(st)
}

func decodeGameCardChangeDTO(cc gameCardChangeDTO) (ports.ImportedCardChange, error) {
	ct, err := parseGameTime(cc.CreatedAt, "card_change.created_at")
	if err != nil {
		return ports.ImportedCardChange{}, err
	}
	return ports.ImportedCardChange{
		Undone:    cc.Undone,
		CreatedAt: ct,
		Change: story.NewCardChange{
			Origin:          cc.Origin,
			SourceMessageID: cc.SourceMessageID,
			TargetKind:      cc.TargetKind,
			TargetID:        cc.TargetID,
			TargetName:      cc.TargetName,
			Field:           cc.Field,
			PartnerKind:     cc.PartnerKind,
			PartnerID:       cc.PartnerID,
			PartnerName:     cc.PartnerName,
			ReplacedText:    cc.ReplacedText,
			NewText:         cc.NewText,
		},
	}, nil
}

func decodeGamePlayerChangeDTO(pc gamePlayerChangeDTO) (story.PlayerChange, error) {
	ct, err := parseGameTime(pc.CreatedAt, "player_change.created_at")
	if err != nil {
		return story.PlayerChange{}, err
	}
	return story.PlayerChange{
		TargetKind:  pc.TargetKind,
		TargetID:    pc.TargetID,
		Field:       pc.Field,
		PartnerKind: pc.PartnerKind,
		PartnerID:   pc.PartnerID,
		UseWorld:    pc.UseWorld,
		NewText:     pc.NewText,
		WorldText:   pc.WorldText,
		CreatedAt:   ct,
	}, nil
}
