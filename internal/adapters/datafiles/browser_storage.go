package datafiles

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	BrowserStorageSchemaVersion = 1
	BrowserStorageImageMagic    = "CHRIMG\x01"
)

type BrowserStorageSeqs struct {
	Game       ident.GameID         `json:"game"`
	Msg        ident.MessageID      `json:"msg"`
	Req        ident.RequestID      `json:"req"`
	Draft      ident.DraftID        `json:"draft"`
	Mem        ident.MemoryEntryID  `json:"mem"`
	Card       ident.CardChangeID   `json:"card"`
	HistoryCut ident.HistoryCutID   `json:"history_cut"`
	PlayerCard ident.PlayerChangeID `json:"player_card"`
}

type BrowserStorageTombstone struct {
	Kind  string `json:"kind"`
	Scope string `json:"scope,omitempty"`
	ID    string `json:"id"`
}

type BrowserStorageChatKey struct {
	MessageID  ident.MessageID
	SwipeIndex int
}

type BrowserStorageState struct {
	HasActive   bool
	ActiveID    ident.GameID
	Seqs        BrowserStorageSeqs
	HasSettings bool
	Settings    settings.Settings
	Worlds      []world.World
	Characters  []world.Character
	Personas    []world.Persona
	Presets     []preset.Preset
	Tombstones  []BrowserStorageTombstone
	ImageHashes []string
	Histories   map[ident.WorldKey]world.History
}

type BrowserStorageGame struct {
	Game          story.Game
	Dock          story.Dock
	Messages      []story.Message
	Chats         map[BrowserStorageChatKey]story.RewriteChat
	Memories      []story.MemoryEntry
	Cards         []story.CardChange
	HistoryCuts   []story.HistoryCutRecord
	PlayerChanges []story.PlayerChange
}

type EncodedBrowserStorage struct {
	Data []byte
	Hash string
}

type browserStorageSchemaEnvelope struct {
	SchemaVersion int `json:"schema_version"`
}

type browserStorageStateDTO struct {
	SchemaVersion int                       `json:"schema_version"`
	HasActive     bool                      `json:"has_active"`
	ActiveGameID  ident.GameID              `json:"active_game_id,omitempty"`
	Seqs          BrowserStorageSeqs        `json:"seqs"`
	HasSettings   bool                      `json:"has_settings"`
	Settings      *settings.Settings        `json:"settings,omitempty"`
	Worlds        []browserStorageWorldDTO  `json:"worlds,omitempty"`
	Characters    []browserStorageCharDTO   `json:"characters,omitempty"`
	Personas      []browserStoragePersDTO   `json:"personas,omitempty"`
	Presets       []preset.Preset           `json:"presets,omitempty"`
	Tombstones    []BrowserStorageTombstone `json:"tombstones,omitempty"`
	ImageHashes   []string                  `json:"image_hashes,omitempty"`
	History       []byte                    `json:"history,omitempty"`
}

type browserStorageWorldDTO struct {
	Meta       world.WorldMeta `json:"meta"`
	Map        world.Map       `json:"map"`
	Triggers   []triggerDTO    `json:"triggers,omitempty"`
	Lorebook   lorebookDTO     `json:"lorebook"`
	Objectives []objectiveDTO  `json:"objectives,omitempty"`
}

type browserStorageCharDTO struct {
	WorldKey  ident.WorldKey    `json:"world_key"`
	ID        ident.CharacterID `json:"id"`
	CardSheet world.CardSheet   `json:"card_sheet"`
}

type browserStoragePersDTO struct {
	Key       ident.PersonaKey `json:"key"`
	WorldKey  ident.WorldKey   `json:"world_key,omitempty"`
	CardSheet world.CardSheet  `json:"card_sheet"`
}

type browserStorageGameDTO struct {
	SchemaVersion int                            `json:"schema_version"`
	ID            ident.GameID                   `json:"id"`
	WorldKey      ident.WorldKey                 `json:"world_key"`
	PersonaKey    ident.PersonaKey               `json:"persona_key"`
	Name          string                         `json:"name"`
	DisplayName   string                         `json:"display_name"`
	CreatedAt     string                         `json:"created_at"`
	UpdatedAt     string                         `json:"updated_at"`
	Failure       *failure.Failure               `json:"failure,omitempty"`
	Settings      gameSettingsDTO                `json:"settings"`
	Dock          gameDockDTO                    `json:"dock"`
	Messages      []browserStorageMessageDTO     `json:"messages"`
	Chats         []browserStorageChatDTO        `json:"chats,omitempty"`
	Memories      []browserStorageMemoryDTO      `json:"memories,omitempty"`
	Cards         []browserStorageCardChangeDTO  `json:"cards,omitempty"`
	HistoryCuts   []browserStorageHistoryCutDTO  `json:"history_cuts,omitempty"`
	PlayerChanges []browserStoragePlayerChangDTO `json:"player_changes,omitempty"`
}

type browserStorageMessageDTO struct {
	ID               ident.MessageID          `json:"id"`
	Kind             story.MessageKind        `json:"kind"`
	Timestamp        string                   `json:"timestamp"`
	ActiveSwipeIndex int                      `json:"active_swipe_index"`
	Swipes           []browserStorageSwipeDTO `json:"swipes"`
}

type browserStorageSwipeDTO struct {
	Index                int                `json:"index"`
	Text                 string             `json:"text"`
	StartPremise         string             `json:"start_premise,omitempty"`
	Authored             bool               `json:"authored,omitempty"`
	Edited               bool               `json:"edited,omitempty"`
	EventRecord          *story.EventRecord `json:"event_record,omitempty"`
	GuideDirection       string             `json:"guide_direction,omitempty"`
	ImpersonateDirection string             `json:"impersonate_direction,omitempty"`
	State                gameSwipeStateDTO  `json:"state"`
}

type browserStorageChatDTO struct {
	MessageID  ident.MessageID            `json:"message_id"`
	SwipeIndex int                        `json:"swipe_index"`
	Requests   []browserStorageRequestDTO `json:"requests"`
}

type browserStorageRequestDTO struct {
	ID         ident.RequestID          `json:"id"`
	Text       string                   `json:"text"`
	ShownDraft int                      `json:"shown_draft"`
	Drafts     []browserStorageDraftDTO `json:"drafts,omitempty"`
}

type browserStorageDraftDTO struct {
	ID        ident.DraftID `json:"id"`
	Text      string        `json:"text"`
	Used      bool          `json:"used"`
	CreatedAt string        `json:"created_at"`
}

type browserStorageMemoryDTO struct {
	ID               ident.MemoryEntryID `json:"id"`
	OwningMessageID  ident.MessageID     `json:"owning_message_id"`
	OwningSwipeIndex int                 `json:"owning_swipe_index"`
	FirstMessageID   ident.MessageID     `json:"first_message_id"`
	LastMessageID    ident.MessageID     `json:"last_message_id"`
	StoryTime        string              `json:"story_time"`
	Place            string              `json:"place"`
	TookPart         []string            `json:"took_part"`
	Others           []string            `json:"others"`
	WhatHappened     string              `json:"what_happened"`
	Position         int                 `json:"position"`
}

type browserStorageCardChangeDTO struct {
	ID               ident.CardChangeID `json:"id"`
	OwningMessageID  ident.MessageID    `json:"owning_message_id"`
	OwningSwipeIndex int                `json:"owning_swipe_index"`
	gameCardChangeDTO
}

type browserStorageHistoryCutDTO struct {
	ID                  ident.HistoryCutID  `json:"id"`
	OwningMessageID     ident.MessageID     `json:"owning_message_id"`
	OwningSwipeIndex    int                 `json:"owning_swipe_index"`
	FirstLeftMessageID  ident.MessageID     `json:"first_left_message_id"`
	LastLeftMessageID   ident.MessageID     `json:"last_left_message_id"`
	DroppedLoreIDs      []ident.LoreKey     `json:"dropped_lore_ids,omitempty"`
	DroppedCharacterIDs []ident.CharacterID `json:"dropped_character_ids,omitempty"`
	CreatedAt           string              `json:"created_at"`
}

type browserStoragePlayerChangDTO struct {
	ID ident.PlayerChangeID `json:"id"`
	gamePlayerChangeDTO
}

func EncodeBrowserStorageState(state BrowserStorageState) (EncodedBrowserStorage, error) {
	dto := browserStorageStateDTO{
		SchemaVersion: BrowserStorageSchemaVersion,
		HasActive:     state.HasActive,
		ActiveGameID:  state.ActiveID,
		Seqs:          state.Seqs,
		HasSettings:   state.HasSettings,
		ImageHashes:   slices.Clone(state.ImageHashes),
	}
	if state.HasSettings {
		cp := cloneSaveSettings(state.Settings)
		dto.Settings = &cp
	}
	if len(state.Worlds) > 0 {
		worlds := make([]world.World, len(state.Worlds))
		for i, w := range state.Worlds {
			worlds[i] = w.Clone()
		}
		sort.Slice(worlds, func(i, j int) bool { return worlds[i].Key < worlds[j].Key })
		dto.Worlds = make([]browserStorageWorldDTO, len(worlds))
		for i, w := range worlds {
			dto.Worlds[i] = browserStorageWorldDTO{
				Meta:       w.WorldMeta,
				Map:        w.Map,
				Triggers:   encodeTriggerDTOs(w.Triggers),
				Lorebook:   encodeLorebookDTO(w.Lorebook),
				Objectives: encodeObjectiveDTOs(w.Objectives),
			}
		}
	}
	if len(state.Characters) > 0 {
		chars := make([]world.Character, len(state.Characters))
		for i, ch := range state.Characters {
			chars[i] = ch.Clone()
		}
		sort.Slice(chars, func(i, j int) bool {
			if chars[i].WorldKey != chars[j].WorldKey {
				return chars[i].WorldKey < chars[j].WorldKey
			}
			return chars[i].ID < chars[j].ID
		})
		dto.Characters = make([]browserStorageCharDTO, len(chars))
		for i, ch := range chars {
			dto.Characters[i] = browserStorageCharDTO{
				WorldKey:  ch.WorldKey,
				ID:        ch.ID,
				CardSheet: ch.CardSheet,
			}
		}
	}
	if len(state.Personas) > 0 {
		pers := make([]world.Persona, len(state.Personas))
		for i, p := range state.Personas {
			pers[i] = p.Clone()
		}
		sort.Slice(pers, func(i, j int) bool { return pers[i].Key < pers[j].Key })
		dto.Personas = make([]browserStoragePersDTO, len(pers))
		for i, p := range pers {
			dto.Personas[i] = browserStoragePersDTO{
				Key:       p.Key,
				WorldKey:  p.WorldKey,
				CardSheet: p.CardSheet,
			}
		}
	}
	if len(state.Presets) > 0 {
		presets := make([]preset.Preset, len(state.Presets))
		for i, p := range state.Presets {
			presets[i] = p.Clone()
		}
		sort.Slice(presets, func(i, j int) bool { return presets[i].ID < presets[j].ID })
		dto.Presets = presets
	}
	if len(state.Tombstones) > 0 {
		tombs := slices.Clone(state.Tombstones)
		sort.Slice(tombs, func(i, j int) bool {
			if tombs[i].Kind != tombs[j].Kind {
				return tombs[i].Kind < tombs[j].Kind
			}
			if tombs[i].Scope != tombs[j].Scope {
				return tombs[i].Scope < tombs[j].Scope
			}
			return tombs[i].ID < tombs[j].ID
		})
		dto.Tombstones = tombs
	}
	history, err := encodeHistories(state.Histories)
	if err != nil {
		return EncodedBrowserStorage{}, err
	}
	dto.History = history
	return encodeCanonicalJSON(dto)
}

func DecodeBrowserStorageState(raw []byte, maxHistoryBytes int64) (BrowserStorageState, error) {
	var env browserStorageSchemaEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return BrowserStorageState{}, invalidSave("invalid browser storage state JSON")
	}
	migrated, err := migrateBrowserStorageState(env.SchemaVersion, raw)
	if err != nil {
		return BrowserStorageState{}, err
	}
	var dto browserStorageStateDTO
	if err := decodeStrictJSON(migrated, &dto); err != nil {
		return BrowserStorageState{}, invalidSave("invalid browser storage state: %v", err)
	}
	if dto.SchemaVersion != BrowserStorageSchemaVersion {
		return BrowserStorageState{}, invalidSave("unexpected schema_version %d", dto.SchemaVersion)
	}
	if dto.HasActive && dto.ActiveGameID <= 0 {
		return BrowserStorageState{}, invalidSave("active game id must be positive when has_active is true")
	}
	if !dto.HasActive && dto.ActiveGameID != 0 {
		return BrowserStorageState{}, invalidSave("active game id must be zero when has_active is false")
	}
	if dto.Seqs.Game < 0 || dto.Seqs.Msg < 0 || dto.Seqs.Req < 0 || dto.Seqs.Draft < 0 ||
		dto.Seqs.Mem < 0 || dto.Seqs.Card < 0 || dto.Seqs.HistoryCut < 0 || dto.Seqs.PlayerCard < 0 {
		return BrowserStorageState{}, invalidSave("seqs must be non-negative")
	}

	out := BrowserStorageState{
		HasActive:   dto.HasActive,
		ActiveID:    dto.ActiveGameID,
		Seqs:        dto.Seqs,
		HasSettings: dto.HasSettings,
		ImageHashes: slices.Clone(dto.ImageHashes),
	}
	histories, err := decodeHistories(dto.History, maxHistoryBytes)
	if err != nil {
		return BrowserStorageState{}, err
	}
	out.Histories = histories
	if dto.HasSettings {
		if dto.Settings == nil {
			return BrowserStorageState{}, invalidSave("missing settings when has_settings is true")
		}
		if err := dto.Settings.Check(); err != nil {
			return BrowserStorageState{}, invalidSave("invalid settings: %v", err)
		}
		out.Settings = cloneSaveSettings(*dto.Settings)
	} else if dto.Settings != nil {
		return BrowserStorageState{}, invalidSave("settings present when has_settings is false")
	}

	if len(dto.Worlds) > 0 {
		out.Worlds = make([]world.World, len(dto.Worlds))
		seen := make(map[ident.WorldKey]bool, len(dto.Worlds))
		for i, wd := range dto.Worlds {
			if !world.IsValidWorldFolderName(string(wd.Meta.Key)) || seen[wd.Meta.Key] {
				return BrowserStorageState{}, invalidSave("invalid or duplicate world key %q", wd.Meta.Key)
			}
			if strings.TrimSpace(wd.Meta.Name) == "" {
				return BrowserStorageState{}, invalidSave("world %q name cannot be empty", wd.Meta.Key)
			}
			if wd.Meta.NarratorMode != "" {
				if _, err := story.ParseNarratorMode(string(wd.Meta.NarratorMode)); err != nil {
					return BrowserStorageState{}, invalidSave("world %q: %v", wd.Meta.Key, err)
				}
			}
			if wd.Meta.Perspective != "" {
				if _, err := story.ParsePerspective(string(wd.Meta.Perspective)); err != nil {
					return BrowserStorageState{}, invalidSave("world %q: %v", wd.Meta.Key, err)
				}
			}
			if wd.Meta.Tense != "" {
				if _, err := story.ParseTense(string(wd.Meta.Tense)); err != nil {
					return BrowserStorageState{}, invalidSave("world %q: %v", wd.Meta.Key, err)
				}
			}
			seen[wd.Meta.Key] = true
			meta := wd.Meta
			meta.Map = wd.Map
			w := world.World{
				WorldMeta:  meta,
				Triggers:   triggersFromDTOs(wd.Triggers),
				Lorebook:   lorebookFromDTO(wd.Lorebook),
				Objectives: objectivesFromDTOs(wd.Objectives),
			}.Clone()
			for _, tr := range w.Triggers {
				if err := world.ValidateTriggerFields(tr); err != nil {
					return BrowserStorageState{}, invalidSave("world %q trigger %q: %v", w.Key, tr.Key, err)
				}
			}
			w.Characters = nil
			out.Worlds[i] = w
		}
	}

	if len(dto.Characters) > 0 {
		out.Characters = make([]world.Character, len(dto.Characters))
		type charKey struct {
			w ident.WorldKey
			c ident.CharacterID
		}
		seen := make(map[charKey]bool, len(dto.Characters))
		for i, cd := range dto.Characters {
			ck := charKey{cd.WorldKey, cd.ID}
			if !world.IsValidWorldFolderName(string(cd.WorldKey)) || seen[ck] {
				return BrowserStorageState{}, invalidSave("invalid or duplicate character %q/%q", cd.WorldKey, cd.ID)
			}
			if _, err := world.ValidateCardKey(string(cd.ID), "Character"); err != nil {
				return BrowserStorageState{}, invalidSave("%v", err)
			}
			if _, err := world.ValidateCardName(cd.CardSheet.Name); err != nil {
				return BrowserStorageState{}, invalidSave("character %q/%q: %v", cd.WorldKey, cd.ID, err)
			}
			seen[ck] = true
			out.Characters[i] = world.Character{
				WorldKey:  cd.WorldKey,
				ID:        cd.ID,
				CardSheet: cd.CardSheet,
			}.Clone()
		}
	}

	if len(dto.Personas) > 0 {
		out.Personas = make([]world.Persona, len(dto.Personas))
		seen := make(map[ident.PersonaKey]bool, len(dto.Personas))
		for i, pd := range dto.Personas {
			if seen[pd.Key] {
				return BrowserStorageState{}, invalidSave("duplicate persona key %q", pd.Key)
			}
			if _, err := world.ValidateCardKey(string(pd.Key), "Persona"); err != nil {
				return BrowserStorageState{}, invalidSave("%v", err)
			}
			if pd.WorldKey != "" && !world.IsValidWorldFolderName(string(pd.WorldKey)) {
				return BrowserStorageState{}, invalidSave("persona %q has invalid world key %q", pd.Key, pd.WorldKey)
			}
			if _, err := world.ValidateCardName(pd.CardSheet.Name); err != nil {
				return BrowserStorageState{}, invalidSave("persona %q: %v", pd.Key, err)
			}
			seen[pd.Key] = true
			out.Personas[i] = world.Persona{
				Key:       pd.Key,
				WorldKey:  pd.WorldKey,
				CardSheet: pd.CardSheet,
			}.Clone()
		}
	}

	if len(dto.Presets) > 0 {
		out.Presets = make([]preset.Preset, len(dto.Presets))
		seen := make(map[ident.PresetID]bool, len(dto.Presets))
		for i, pr := range dto.Presets {
			if pr.ID == "" || seen[pr.ID] || pr.IsDefault {
				return BrowserStorageState{}, invalidSave("invalid or duplicate custom preset %q", pr.ID)
			}
			if err := pr.Validate(); err != nil {
				return BrowserStorageState{}, invalidSave("invalid preset %q: %v", pr.ID, err)
			}
			seen[pr.ID] = true
			out.Presets[i] = pr.Clone()
		}
	}

	if len(dto.Tombstones) > 0 {
		seen := make(map[BrowserStorageTombstone]bool, len(dto.Tombstones))
		for _, tb := range dto.Tombstones {
			switch tb.Kind {
			case "world", "persona":
				if tb.Scope != "" || tb.ID == "" {
					return BrowserStorageState{}, invalidSave("invalid tombstone %+v", tb)
				}
			case "character":
				if tb.Scope == "" || tb.ID == "" {
					return BrowserStorageState{}, invalidSave("invalid tombstone %+v", tb)
				}
			default:
				return BrowserStorageState{}, invalidSave("invalid tombstone kind %q", tb.Kind)
			}
			if seen[tb] {
				return BrowserStorageState{}, invalidSave("duplicate tombstone %+v", tb)
			}
			seen[tb] = true
		}
		out.Tombstones = slices.Clone(dto.Tombstones)
	}

	if len(dto.ImageHashes) > 0 {
		seen := make(map[string]bool, len(dto.ImageHashes))
		for _, h := range dto.ImageHashes {
			if !IsValidImageHash(h) || seen[h] {
				return BrowserStorageState{}, invalidSave("invalid or duplicate image hash %q", h)
			}
			seen[h] = true
		}
	}

	return out, nil
}

func EncodeBrowserStorageGame(g BrowserStorageGame) (EncodedBrowserStorage, error) {
	msgs := make([]browserStorageMessageDTO, len(g.Messages))
	for i, m := range g.Messages {
		swipes := make([]browserStorageSwipeDTO, len(m.Swipes))
		for j, sw := range m.Swipes {
			swipes[j] = browserStorageSwipeDTO{
				Index:                sw.Index,
				Text:                 sw.Text,
				StartPremise:         sw.StartPremise,
				Authored:             sw.Authored,
				Edited:               sw.Edited,
				EventRecord:          story.CloneEventRecord(sw.EventRecord),
				GuideDirection:       sw.GuideDirection,
				ImpersonateDirection: sw.ImpersonateDirection,
				State:                encodeGameSwipeStateDTO(sw.State),
			}
		}
		msgs[i] = browserStorageMessageDTO{
			ID:               m.ID,
			Kind:             m.Kind,
			Timestamp:        formatGameTime(m.Timestamp),
			ActiveSwipeIndex: m.ActiveSwipeIndex,
			Swipes:           swipes,
		}
	}

	var chats []browserStorageChatDTO
	if len(g.Chats) > 0 {
		keys := make([]BrowserStorageChatKey, 0, len(g.Chats))
		for k := range g.Chats {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].MessageID != keys[j].MessageID {
				return keys[i].MessageID < keys[j].MessageID
			}
			return keys[i].SwipeIndex < keys[j].SwipeIndex
		})
		chats = make([]browserStorageChatDTO, len(keys))
		for i, k := range keys {
			c := g.Chats[k]
			reqs := make([]browserStorageRequestDTO, len(c.Requests))
			for ri, r := range c.Requests {
				var drafts []browserStorageDraftDTO
				if len(r.Drafts) > 0 {
					drafts = make([]browserStorageDraftDTO, len(r.Drafts))
					for di, d := range r.Drafts {
						drafts[di] = browserStorageDraftDTO{
							ID:        d.ID,
							Text:      d.Text,
							Used:      d.Used,
							CreatedAt: formatGameTime(d.CreatedAt),
						}
					}
				}
				reqs[ri] = browserStorageRequestDTO{
					ID:         r.ID,
					Text:       r.Text,
					ShownDraft: r.ShownDraft,
					Drafts:     drafts,
				}
			}
			chats[i] = browserStorageChatDTO{
				MessageID:  k.MessageID,
				SwipeIndex: k.SwipeIndex,
				Requests:   reqs,
			}
		}
	}

	var mems []browserStorageMemoryDTO
	if len(g.Memories) > 0 {
		sorted := slices.Clone(g.Memories)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
		mems = make([]browserStorageMemoryDTO, len(sorted))
		for i, me := range sorted {
			mems[i] = browserStorageMemoryDTO{
				ID:               me.ID,
				OwningMessageID:  me.OwningMessageID,
				OwningSwipeIndex: me.OwningSwipeIndex,
				FirstMessageID:   me.FirstMessageID,
				LastMessageID:    me.LastMessageID,
				StoryTime:        me.StoryTime,
				Place:            me.Place,
				TookPart:         slices.Clone(me.TookPart),
				Others:           slices.Clone(me.Others),
				WhatHappened:     me.WhatHappened,
				Position:         me.Position,
			}
		}
	}

	var cards []browserStorageCardChangeDTO
	if len(g.Cards) > 0 {
		sorted := slices.Clone(g.Cards)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
		cards = make([]browserStorageCardChangeDTO, len(sorted))
		for i, cc := range sorted {
			var ownMsg ident.MessageID
			var ownSwipe int
			if cc.OwningMessageID != nil {
				ownMsg = *cc.OwningMessageID
			}
			if cc.OwningSwipeIndex != nil {
				ownSwipe = *cc.OwningSwipeIndex
			}
			cards[i] = browserStorageCardChangeDTO{
				ID:               cc.ID,
				OwningMessageID:  ownMsg,
				OwningSwipeIndex: ownSwipe,
				gameCardChangeDTO: gameCardChangeDTO{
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
					Undone:          cc.Undone,
					CreatedAt:       formatGameTime(cc.CreatedAt),
				},
			}
		}
	}

	var cuts []browserStorageHistoryCutDTO
	if len(g.HistoryCuts) > 0 {
		sorted := slices.Clone(g.HistoryCuts)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
		cuts = make([]browserStorageHistoryCutDTO, len(sorted))
		for i, hc := range sorted {
			cuts[i] = browserStorageHistoryCutDTO{
				ID:                  hc.ID,
				OwningMessageID:     hc.OwningMessageID,
				OwningSwipeIndex:    hc.OwningSwipeIndex,
				FirstLeftMessageID:  hc.FirstLeftMessageID,
				LastLeftMessageID:   hc.LastLeftMessageID,
				DroppedLoreIDs:      slices.Clone(hc.DroppedLoreIDs),
				DroppedCharacterIDs: slices.Clone(hc.DroppedCharacterIDs),
				CreatedAt:           formatGameTime(hc.CreatedAt),
			}
		}
	}

	var playerChanges []browserStoragePlayerChangDTO
	if len(g.PlayerChanges) > 0 {
		sorted := slices.Clone(g.PlayerChanges)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
		playerChanges = make([]browserStoragePlayerChangDTO, len(sorted))
		for i, pc := range sorted {
			playerChanges[i] = browserStoragePlayerChangDTO{
				ID:                  pc.ID,
				gamePlayerChangeDTO: encodeGamePlayerChangeDTO(pc),
			}
		}
	}

	var failureCopy *failure.Failure
	if g.Game.Failure != nil {
		cp := *g.Game.Failure
		failureCopy = &cp
	}
	var dockFailure *failure.Failure
	if g.Dock.Failure != nil {
		cp := *g.Dock.Failure
		dockFailure = &cp
	}

	dto := browserStorageGameDTO{
		SchemaVersion: BrowserStorageSchemaVersion,
		ID:            g.Game.ID,
		WorldKey:      g.Game.WorldKey,
		PersonaKey:    g.Game.PersonaKey,
		Name:          g.Game.Name,
		DisplayName:   g.Game.DisplayName,
		CreatedAt:     formatGameTime(g.Game.CreatedAt),
		UpdatedAt:     formatGameTime(g.Game.UpdatedAt),
		Failure:       failureCopy,
		Settings: gameSettingsDTO{
			NarratorMode:    g.Game.Settings.NarratorMode,
			Perspective:     g.Game.Settings.Perspective,
			Tense:           g.Game.Settings.Tense,
			Presets:         g.Game.Settings.Presets,
			OptionsAlwaysOn: g.Game.Settings.OptionsAlwaysOn,
			AllowRoomChange: g.Game.Settings.AllowRoomChange,
			Nudges:          g.Game.Settings.Nudges.OrDefault(),
			Events:          g.Game.Settings.Events.OrDefault(),
			AuthorsNote:     g.Game.Settings.AuthorsNote,
		},
		Dock: gameDockDTO{
			Offered: slices.Clone(g.Dock.Offered),
			Failure: dockFailure,
		},
		Messages:      msgs,
		Chats:         chats,
		Memories:      mems,
		Cards:         cards,
		HistoryCuts:   cuts,
		PlayerChanges: playerChanges,
	}
	return encodeCanonicalJSON(dto)
}

func DecodeBrowserStorageGame(raw []byte) (BrowserStorageGame, error) {
	var env browserStorageSchemaEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return BrowserStorageGame{}, invalidSave("invalid browser storage game JSON")
	}
	migrated, err := migrateBrowserStorageGame(env.SchemaVersion, raw)
	if err != nil {
		return BrowserStorageGame{}, err
	}
	var dto browserStorageGameDTO
	if err := decodeStrictJSON(migrated, &dto); err != nil {
		return BrowserStorageGame{}, invalidSave("invalid browser storage game: %v", err)
	}
	if dto.SchemaVersion != BrowserStorageSchemaVersion {
		return BrowserStorageGame{}, invalidSave("unexpected schema_version %d", dto.SchemaVersion)
	}
	if dto.ID <= 0 {
		return BrowserStorageGame{}, invalidSave("game id must be positive")
	}
	if dto.WorldKey == "" || dto.PersonaKey == "" || strings.TrimSpace(dto.Name) == "" || strings.TrimSpace(dto.DisplayName) == "" {
		return BrowserStorageGame{}, invalidSave("game requires world_key, persona_key, name, and display_name")
	}
	if _, err := story.ParseNarratorMode(string(dto.Settings.NarratorMode)); err != nil {
		return BrowserStorageGame{}, invalidSave("%v", err)
	}
	if _, err := story.ParsePerspective(string(dto.Settings.Perspective)); err != nil {
		return BrowserStorageGame{}, invalidSave("%v", err)
	}
	if _, err := story.ParseTense(string(dto.Settings.Tense)); err != nil {
		return BrowserStorageGame{}, invalidSave("%v", err)
	}
	if dto.Settings.Nudges != "" {
		if _, err := story.ParseNudgesMode(string(dto.Settings.Nudges)); err != nil {
			return BrowserStorageGame{}, invalidSave("%v", err)
		}
	}
	if dto.Settings.Events != "" {
		if _, err := story.ParseEventsMode(string(dto.Settings.Events)); err != nil {
			return BrowserStorageGame{}, invalidSave("%v", err)
		}
	}
	createdAt, err := parseGameTime(dto.CreatedAt, "created_at")
	if err != nil {
		return BrowserStorageGame{}, invalidSave("%v", err)
	}
	updatedAt, err := parseGameTime(dto.UpdatedAt, "updated_at")
	if err != nil {
		return BrowserStorageGame{}, invalidSave("%v", err)
	}
	if len(dto.Messages) == 0 {
		return BrowserStorageGame{}, invalidSave("game %d has no messages", dto.ID)
	}

	type swipeRef struct {
		msgID ident.MessageID
		swipe int
	}
	validSwipes := make(map[swipeRef]bool, len(dto.Messages))
	msgIDs := make(map[ident.MessageID]bool, len(dto.Messages))
	msgs := make([]story.Message, len(dto.Messages))
	var lastMsgID ident.MessageID
	for i, m := range dto.Messages {
		if m.ID <= 0 || m.ID <= lastMsgID {
			return BrowserStorageGame{}, invalidSave("message id %d is out of order", m.ID)
		}
		lastMsgID = m.ID
		msgIDs[m.ID] = true
		if !story.ValidMessageKind(m.Kind) {
			return BrowserStorageGame{}, invalidSave("invalid message kind %q", m.Kind)
		}
		ts, err := parseGameTime(m.Timestamp, "message.timestamp")
		if err != nil {
			return BrowserStorageGame{}, invalidSave("%v", err)
		}
		if len(m.Swipes) == 0 || m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
			return BrowserStorageGame{}, invalidSave("message %d has invalid swipes or active_swipe_index", m.ID)
		}
		swipes := make([]story.Swipe, len(m.Swipes))
		for j, sw := range m.Swipes {
			if sw.Index != j {
				return BrowserStorageGame{}, invalidSave("message %d swipe %d has index %d", m.ID, j, sw.Index)
			}
			validSwipes[swipeRef{msgID: m.ID, swipe: j}] = true
			swipes[j] = story.Swipe{
				Index:                j,
				Text:                 sw.Text,
				StartPremise:         sw.StartPremise,
				Authored:             sw.Authored,
				Edited:               sw.Edited,
				EventRecord:          story.CloneEventRecord(sw.EventRecord),
				GuideDirection:       sw.GuideDirection,
				ImpersonateDirection: sw.ImpersonateDirection,
				State:                decodeGameSwipeStateDTO(sw.State),
			}
		}
		msgs[i] = story.Message{
			ID:               m.ID,
			GameID:           dto.ID,
			Kind:             m.Kind,
			Timestamp:        ts,
			ActiveSwipeIndex: m.ActiveSwipeIndex,
			Swipes:           swipes,
		}
	}
	for _, m := range msgs {
		for j, sw := range m.Swipes {
			if err := story.ValidateSwipeStateMessageRefs(m.ID, j, sw.State, msgIDs); err != nil {
				return BrowserStorageGame{}, invalidSave("%v", err)
			}
		}
	}

	chats := make(map[BrowserStorageChatKey]story.RewriteChat, len(dto.Chats))
	seenReq := map[ident.RequestID]bool{}
	seenDraft := map[ident.DraftID]bool{}
	for _, c := range dto.Chats {
		if !validSwipes[swipeRef{msgID: c.MessageID, swipe: c.SwipeIndex}] {
			return BrowserStorageGame{}, invalidSave("rewrite chat (%d, %d) references missing swipe", c.MessageID, c.SwipeIndex)
		}
		ck := BrowserStorageChatKey{MessageID: c.MessageID, SwipeIndex: c.SwipeIndex}
		if _, dup := chats[ck]; dup {
			return BrowserStorageGame{}, invalidSave("duplicate rewrite chat (%d, %d)", c.MessageID, c.SwipeIndex)
		}
		reqs := make([]story.RewriteRequest, len(c.Requests))
		for ri, r := range c.Requests {
			if r.ID <= 0 || seenReq[r.ID] {
				return BrowserStorageGame{}, invalidSave("invalid or duplicate request id %d", r.ID)
			}
			seenReq[r.ID] = true
			if len(r.Drafts) == 0 {
				if r.ShownDraft != -1 {
					return BrowserStorageGame{}, invalidSave("request %d has empty drafts with shown_draft %d", r.ID, r.ShownDraft)
				}
			} else if r.ShownDraft < 0 || r.ShownDraft >= len(r.Drafts) {
				return BrowserStorageGame{}, invalidSave("request %d has out-of-range shown_draft %d", r.ID, r.ShownDraft)
			}
			drafts := make([]story.Draft, len(r.Drafts))
			for di, d := range r.Drafts {
				if d.ID <= 0 || seenDraft[d.ID] {
					return BrowserStorageGame{}, invalidSave("invalid or duplicate draft id %d", d.ID)
				}
				seenDraft[d.ID] = true
				dt, err := parseGameTime(d.CreatedAt, "draft.created_at")
				if err != nil {
					return BrowserStorageGame{}, invalidSave("%v", err)
				}
				drafts[di] = story.Draft{
					ID:        d.ID,
					Text:      d.Text,
					Used:      d.Used,
					CreatedAt: dt,
				}
			}
			reqs[ri] = story.RewriteRequest{
				ID:         r.ID,
				Text:       r.Text,
				ShownDraft: r.ShownDraft,
				Drafts:     drafts,
			}
		}
		chats[ck] = story.RewriteChat{
			MessageID: c.MessageID,
			Requests:  reqs,
		}
	}

	var mems []story.MemoryEntry
	if len(dto.Memories) > 0 {
		mems = make([]story.MemoryEntry, len(dto.Memories))
		seenMem := make(map[ident.MemoryEntryID]bool, len(dto.Memories))
		for i, me := range dto.Memories {
			if me.ID <= 0 || seenMem[me.ID] {
				return BrowserStorageGame{}, invalidSave("invalid or duplicate memory entry id %d", me.ID)
			}
			if !validSwipes[swipeRef{msgID: me.OwningMessageID, swipe: me.OwningSwipeIndex}] {
				return BrowserStorageGame{}, invalidSave("memory entry %d references missing swipe (%d, %d)", me.ID, me.OwningMessageID, me.OwningSwipeIndex)
			}
			if me.FirstMessageID != 0 && !msgIDs[me.FirstMessageID] {
				return BrowserStorageGame{}, invalidSave("memory entry %d references unknown first_message_id %d", me.ID, me.FirstMessageID)
			}
			if me.LastMessageID != 0 && !msgIDs[me.LastMessageID] {
				return BrowserStorageGame{}, invalidSave("memory entry %d references unknown last_message_id %d", me.ID, me.LastMessageID)
			}
			seenMem[me.ID] = true
			var took []string
			if len(me.TookPart) > 0 {
				took = slices.Clone(me.TookPart)
			}
			var others []string
			if len(me.Others) > 0 {
				others = slices.Clone(me.Others)
			}
			mems[i] = story.MemoryEntry{
				ID:               me.ID,
				OwningMessageID:  me.OwningMessageID,
				OwningSwipeIndex: me.OwningSwipeIndex,
				FirstMessageID:   me.FirstMessageID,
				LastMessageID:    me.LastMessageID,
				StoryTime:        me.StoryTime,
				Place:            me.Place,
				TookPart:         took,
				Others:           others,
				WhatHappened:     me.WhatHappened,
				Position:         me.Position,
			}
		}
	}

	var cards []story.CardChange
	if len(dto.Cards) > 0 {
		cards = make([]story.CardChange, len(dto.Cards))
		seenCard := make(map[ident.CardChangeID]bool, len(dto.Cards))
		for i, cc := range dto.Cards {
			if cc.ID <= 0 || seenCard[cc.ID] {
				return BrowserStorageGame{}, invalidSave("invalid or duplicate card change id %d", cc.ID)
			}
			if !validSwipes[swipeRef{msgID: cc.OwningMessageID, swipe: cc.OwningSwipeIndex}] {
				return BrowserStorageGame{}, invalidSave("card change %d references missing swipe (%d, %d)", cc.ID, cc.OwningMessageID, cc.OwningSwipeIndex)
			}
			decoded, err := decodeGameCardChangeDTO(cc.gameCardChangeDTO)
			if err != nil {
				return BrowserStorageGame{}, invalidSave("%v", err)
			}
			seenCard[cc.ID] = true
			mid := cc.OwningMessageID
			sw := cc.OwningSwipeIndex
			rec := story.CardChange{
				ID:               cc.ID,
				GameID:           dto.ID,
				OwningMessageID:  &mid,
				OwningSwipeIndex: &sw,
				Origin:           decoded.Change.Origin,
				SourceMessageID:  decoded.Change.SourceMessageID,
				TargetKind:       decoded.Change.TargetKind,
				TargetID:         decoded.Change.TargetID,
				TargetName:       decoded.Change.TargetName,
				Field:            decoded.Change.Field,
				PartnerKind:      decoded.Change.PartnerKind,
				PartnerID:        decoded.Change.PartnerID,
				PartnerName:      decoded.Change.PartnerName,
				ReplacedText:     decoded.Change.ReplacedText,
				NewText:          decoded.Change.NewText,
				Undone:           decoded.Undone,
				CreatedAt:        decoded.CreatedAt,
			}
			if err := rec.Validate(); err != nil {
				return BrowserStorageGame{}, invalidSave("card change %d: %v", cc.ID, err)
			}
			if rec.SourceMessageID != 0 && !msgIDs[rec.SourceMessageID] {
				return BrowserStorageGame{}, invalidSave("card change %d references unknown source_message_id %d", cc.ID, rec.SourceMessageID)
			}
			cards[i] = rec
		}
	}

	var cuts []story.HistoryCutRecord
	if len(dto.HistoryCuts) > 0 {
		cuts = make([]story.HistoryCutRecord, len(dto.HistoryCuts))
		seenCut := make(map[ident.HistoryCutID]bool, len(dto.HistoryCuts))
		for i, hc := range dto.HistoryCuts {
			if hc.ID <= 0 || seenCut[hc.ID] {
				return BrowserStorageGame{}, invalidSave("invalid or duplicate history cut id %d", hc.ID)
			}
			if !validSwipes[swipeRef{msgID: hc.OwningMessageID, swipe: hc.OwningSwipeIndex}] {
				return BrowserStorageGame{}, invalidSave("history cut %d references missing swipe (%d, %d)", hc.ID, hc.OwningMessageID, hc.OwningSwipeIndex)
			}
			ct, err := parseGameTime(hc.CreatedAt, "history_cut.created_at")
			if err != nil {
				return BrowserStorageGame{}, invalidSave("%v", err)
			}
			seenCut[hc.ID] = true
			rec := story.HistoryCutRecord{
				ID:                  hc.ID,
				GameID:              dto.ID,
				OwningMessageID:     hc.OwningMessageID,
				OwningSwipeIndex:    hc.OwningSwipeIndex,
				FirstLeftMessageID:  hc.FirstLeftMessageID,
				LastLeftMessageID:   hc.LastLeftMessageID,
				DroppedLoreIDs:      slices.Clone(hc.DroppedLoreIDs),
				DroppedCharacterIDs: slices.Clone(hc.DroppedCharacterIDs),
				CreatedAt:           ct,
			}
			if err := rec.Validate(); err != nil {
				return BrowserStorageGame{}, invalidSave("history cut %d: %v", hc.ID, err)
			}
			if !msgIDs[rec.FirstLeftMessageID] {
				return BrowserStorageGame{}, invalidSave("history cut %d references unknown first_left_message_id %d", hc.ID, rec.FirstLeftMessageID)
			}
			if !msgIDs[rec.LastLeftMessageID] {
				return BrowserStorageGame{}, invalidSave("history cut %d references unknown last_left_message_id %d", hc.ID, rec.LastLeftMessageID)
			}
			cuts[i] = rec
		}
	}

	var playerChanges []story.PlayerChange
	if len(dto.PlayerChanges) > 0 {
		playerChanges = make([]story.PlayerChange, len(dto.PlayerChanges))
		seenPC := make(map[ident.PlayerChangeID]bool, len(dto.PlayerChanges))
		for i, pc := range dto.PlayerChanges {
			if pc.ID <= 0 || seenPC[pc.ID] {
				return BrowserStorageGame{}, invalidSave("invalid or duplicate player change id %d", pc.ID)
			}
			decoded, err := decodeGamePlayerChangeDTO(pc.gamePlayerChangeDTO)
			if err != nil {
				return BrowserStorageGame{}, invalidSave("%v", err)
			}
			seenPC[pc.ID] = true
			decoded.ID = pc.ID
			decoded.GameID = dto.ID
			if err := decoded.Validate(); err != nil {
				return BrowserStorageGame{}, invalidSave("player change %d: %v", pc.ID, err)
			}
			playerChanges[i] = decoded
		}
	}

	var dockOffered []string
	if dto.Dock.Offered != nil {
		dockOffered = slices.Clone(dto.Dock.Offered)
	}
	var failureCopy *failure.Failure
	if dto.Failure != nil {
		cp := *dto.Failure
		failureCopy = &cp
	}
	var dockFailure *failure.Failure
	if dto.Dock.Failure != nil {
		cp := *dto.Dock.Failure
		dockFailure = &cp
	}

	return BrowserStorageGame{
		Game: story.Game{
			ID:          dto.ID,
			WorldKey:    dto.WorldKey,
			PersonaKey:  dto.PersonaKey,
			Name:        dto.Name,
			DisplayName: strings.TrimSpace(dto.DisplayName),
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
			Failure:     failureCopy,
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
			Failure: dockFailure,
		},
		Messages:      msgs,
		Chats:         chats,
		Memories:      mems,
		Cards:         cards,
		HistoryCuts:   cuts,
		PlayerChanges: playerChanges,
	}, nil
}

func EncodeBrowserStorageImage(img world.Image) ([]byte, error) {
	if err := img.Validate(); err != nil {
		return nil, invalidSave("invalid image: %v", err)
	}
	if len(img.MIMEType) > math.MaxUint16 {
		return nil, invalidSave("mime type too long")
	}
	out := make([]byte, 0, len(BrowserStorageImageMagic)+2+len(img.MIMEType)+len(img.Data))
	out = append(out, BrowserStorageImageMagic...)
	out = binary.BigEndian.AppendUint16(out, uint16(len(img.MIMEType)))
	out = append(out, img.MIMEType...)
	out = append(out, img.Data...)
	return out, nil
}

func DecodeBrowserStorageImage(expectedHash string, raw []byte) (world.Image, error) {
	if !IsValidImageHash(expectedHash) {
		return world.Image{}, invalidSave("invalid expected image hash %q", expectedHash)
	}
	headerLen := len(BrowserStorageImageMagic) + 2
	if len(raw) <= headerLen || !bytes.HasPrefix(raw, []byte(BrowserStorageImageMagic)) {
		return world.Image{}, invalidSave("invalid browser storage image header")
	}
	mimeLen := int(binary.BigEndian.Uint16(raw[len(BrowserStorageImageMagic):headerLen]))
	if mimeLen == 0 || headerLen+mimeLen >= len(raw) {
		return world.Image{}, invalidSave("invalid browser storage image mime length")
	}
	mimeType := string(raw[headerLen : headerLen+mimeLen])
	data := raw[headerLen+mimeLen:]
	// The bytes come from the visitor's own session; HashImage only checks their hash and type and never cleans or encodes them.
	img, err := catalogue.HashImage(data, "browser storage image")
	if err != nil {
		return world.Image{}, invalidSave("invalid browser storage image: %v", err)
	}
	if img.MIMEType != mimeType {
		return world.Image{}, invalidSave("browser storage image content does not match mime type %q", mimeType)
	}
	if img.Hash != expectedHash {
		return world.Image{}, invalidSave("browser storage image hash mismatch")
	}
	img.Data = slices.Clone(img.Data)
	return img, nil
}

func migrateBrowserStorageState(version int, raw []byte) ([]byte, error) {
	if version <= 0 || version > BrowserStorageSchemaVersion {
		return nil, invalidSave("unsupported browser storage schema version %d (supported: %d)", version, BrowserStorageSchemaVersion)
	}
	return raw, nil
}

func migrateBrowserStorageGame(version int, raw []byte) ([]byte, error) {
	if version <= 0 || version > BrowserStorageSchemaVersion {
		return nil, invalidSave("unsupported browser storage schema version %d (supported: %d)", version, BrowserStorageSchemaVersion)
	}
	return raw, nil
}

func encodeCanonicalJSON(v any) (EncodedBrowserStorage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return EncodedBrowserStorage{}, err
	}
	data := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	sum := sha256.Sum256(data)
	return EncodedBrowserStorage{
		Data: data,
		Hash: hex.EncodeToString(sum[:]),
	}, nil
}

func decodeStrictJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("unexpected trailing JSON data")
	}
	return nil
}

func cloneSaveSettings(s settings.Settings) settings.Settings {
	conns := make([]settings.Connection, len(s.Connections))
	for i, c := range s.Connections {
		if c.ProviderOrder != nil {
			c.ProviderOrder = slices.Clone(c.ProviderOrder)
		}
		conns[i] = c
	}
	modes := make(map[world.NarratorMode]settings.ModePresetBundle, len(s.ModeDefaults))
	for k, v := range s.ModeDefaults {
		modes[k] = v
	}
	var ignored []string
	if s.TextCheck.IgnoredWords != nil {
		ignored = slices.Clone(s.TextCheck.IgnoredWords)
	}
	var agents []settings.Agent
	if s.Agents != nil {
		agents = slices.Clone(s.Agents)
	}
	return settings.Settings{
		Connections: conns,
		Slots:       s.Slots,
		TextCheck: settings.TextCheck{
			Mode:         s.TextCheck.Mode,
			IgnoredWords: ignored,
		},
		Agents:             agents,
		ModeDefaults:       modes,
		StopStoringPrompts: s.StopStoringPrompts,
	}
}

func IsValidImageHash(s string) bool {
	return world.IsValidImageHash(s)
}

func invalidSave(format string, a ...any) error {
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, fmt.Sprintf(format, a...))
}
