package export

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// Uses []T{} rather than slices.Clone so nil slices still marshal as [] instead of null.
func list[T any](in []T) []T { return append([]T{}, in...) }

type swipeKey struct {
	message ident.MessageID
	index   int
}

func Build(rec ports.GameRecords, at time.Time) (GameExport, error) {
	activeSwipe := make(map[ident.MessageID]int, len(rec.Story))
	for _, m := range rec.Story {
		activeSwipe[m.ID] = m.ActiveSwipeIndex
	}
	memBy := map[swipeKey][]MemoryEntry{}
	for _, e := range rec.MemoryEntries {
		k := swipeKey{e.OwningMessageID, e.OwningSwipeIndex}
		memBy[k] = append(memBy[k], MemoryEntry{
			ID: e.ID, OwningMessageID: e.OwningMessageID, OwningSwipeIndex: e.OwningSwipeIndex,
			FirstMessageID: e.FirstMessageID, LastMessageID: e.LastMessageID, StoryTime: e.StoryTime, Place: e.Place,
			TookPart: list(e.TookPart), Others: list(e.Others), WhatHappened: e.WhatHappened, Position: e.Position,
		})
	}
	cardBy := map[swipeKey][]CardChange{}
	activeCards := make([]CardChange, 0, len(rec.CardChanges))
	for _, c := range rec.CardChanges {
		ec := exportCard(c)
		if c.OwningMessageID != nil && c.OwningSwipeIndex != nil {
			k := swipeKey{*c.OwningMessageID, *c.OwningSwipeIndex}
			cardBy[k] = append(cardBy[k], ec)
			if idx, ok := activeSwipe[*c.OwningMessageID]; ok && idx == *c.OwningSwipeIndex {
				activeCards = append(activeCards, ec)
			}
			continue
		}
		activeCards = append(activeCards, ec)
	}
	cutBy := map[swipeKey][]HistoryCut{}
	for _, h := range rec.HistoryCuts {
		k := swipeKey{h.OwningMessageID, h.OwningSwipeIndex}
		cutBy[k] = append(cutBy[k], HistoryCut{
			ID: h.ID, GameID: h.GameID, OwningMessageID: h.OwningMessageID, OwningSwipeIndex: h.OwningSwipeIndex,
			FirstLeftMessageID: h.FirstLeftMessageID, LastLeftMessageID: h.LastLeftMessageID,
			DroppedLoreIDs: list(h.DroppedLoreIDs), DroppedCharacterIDs: list(h.DroppedCharacterIDs),
			CreatedAt: ts(h.CreatedAt),
		})
	}

	ex := GameExport{
		SchemaVersion: SchemaVersion,
		ExportedAt:    ts(at),
		Game:          exportGame(rec.Game),
		World:         exportWorld(rec.World, rec.Persona, rec.Characters),
		Story:         make([]Message, 0, len(rec.Story)),
		CardChanges:   activeCards,
		PlayerChanges: make([]PlayerChange, 0, len(rec.PlayerChanges)),
		LLMMessages:   make([]LLMMessage, 0, len(rec.LLMMessages)),
		Settings:      exportSettings(rec.Settings, chosenPresets(rec)),
	}
	for _, p := range rec.PlayerChanges {
		ex.PlayerChanges = append(ex.PlayerChanges, exportPlayerChange(p))
	}
	for _, m := range rec.Story {
		em := Message{
			ID: m.ID, Kind: m.Kind, Timestamp: ts(m.Timestamp), ActiveSwipeIndex: m.ActiveSwipeIndex,
			Swipes: make([]Swipe, 0, len(m.Swipes)),
		}
		for _, s := range m.Swipes {
			k := swipeKey{m.ID, s.Index}
			es := Swipe{
				Index: s.Index, Active: s.Index == m.ActiveSwipeIndex, Text: s.Text, StartPremise: s.StartPremise, Authored: s.Authored,
				GuideDirection: s.GuideDirection, ImpersonateDirection: s.ImpersonateDirection,
				SwipeState:    exportState(s.State),
				MemoryEntries: list(memBy[k]),
				CardChanges:   list(cardBy[k]),
				HistoryCuts:   list(cutBy[k]),
			}
			if s.EventRecord != nil {
				er := EventRecord(*s.EventRecord)
				es.EventRecord = &er
			}
			em.Swipes = append(em.Swipes, es)
		}
		ex.Story = append(ex.Story, em)
	}
	for _, c := range rec.LLMMessages {
		ec, err := exportCall(c)
		if err != nil {
			return GameExport{}, err
		}
		ex.LLMMessages = append(ex.LLMMessages, ec)
	}
	return ex, nil
}

func chosenPresets(rec ports.GameRecords) ChosenPresets {
	pick := func(id ident.PresetID) *Preset {
		for _, p := range rec.Presets {
			if p.ID == id {
				return exportPreset(p)
			}
		}
		return nil
	}
	chosen := rec.Game.Settings.Presets
	return ChosenPresets{
		System: pick(chosen.System), Quantifier: pick(chosen.Quantifier), ObjectiveCheck: pick(chosen.ObjectiveCheck),
		Impersonate: pick(chosen.Impersonate), Options: pick(chosen.Options),
	}
}

func exportGame(g story.Game) GameInfo {
	info := GameInfo{
		ID: g.ID, WorldKey: g.WorldKey, PersonaKey: g.PersonaKey, Name: g.Name, DisplayName: g.DisplayName,
		CreatedAt: ts(g.CreatedAt), UpdatedAt: ts(g.UpdatedAt),
		Settings: GameSettings{
			NarratorMode:    g.Settings.NarratorMode,
			Perspective:     g.Settings.Perspective,
			Tense:           g.Settings.Tense,
			Presets:         PresetBundle(g.Settings.Presets),
			OptionsAlwaysOn: g.Settings.OptionsAlwaysOn,
			AllowRoomChange: g.Settings.AllowRoomChange,
			Nudges:          g.Settings.Nudges,
			Events:          g.Settings.Events,
			AuthorsNote:     g.Settings.AuthorsNote,
		},
	}
	if g.Failure != nil {
		fl := FailureLine(*g.Failure)
		info.Failure = &fl
	}
	return info
}

func exportRels(in []world.Relationship) []Relationship {
	if len(in) == 0 {
		return nil
	}
	out := make([]Relationship, 0, len(in))
	for _, r := range in {
		out = append(out, Relationship(r))
	}
	return out
}

func exportWorld(w world.World, per world.Persona, chars []world.Character) WorldSnapshot {
	out := WorldSnapshot{
		WorldKey: w.Key, Name: w.Name, StoryFrame: w.StoryFrame, WritingStyle: w.WritingStyle, SystemPreset: w.SystemPreset, OptionsAlwaysOn: w.OptionsAlwaysOn,
		Scenarios:  make([]Scenario, 0, len(w.Scenarios)),
		Objectives: make([]Objective, 0, len(w.Objectives)),
		Persona: Persona{
			Key: per.Key, WorldKey: per.WorldKey, Name: per.Name, Description: per.Description, Personality: per.Personality,
			Scenario: per.Scenario, Secrets: per.Secrets, ExampleDialogue: per.ExampleDialogue, Inventory: list(per.Inventory),
			Relationships: exportRels(per.Relationships), ProfileImage: per.ProfileImage, HeadshotImage: per.HeadshotImage, Colour: per.Colour,
		},
		Characters: make([]Character, 0, len(chars)),
	}
	for _, s := range w.Scenarios {
		out.Scenarios = append(out.Scenarios, Scenario{
			ID: s.ID, Name: s.Name, Description: s.Description, StartingRoomID: s.StartingRoomID, Text: s.Text,
			StartPremise: s.StartPremise,
			Characters:   list(s.Characters), FiredTriggers: list(s.FiredTriggers), Objectives: list(s.Objectives),
		})
	}
	for _, o := range w.Objectives {
		out.Objectives = append(out.Objectives, Objective(o))
	}
	for _, c := range chars {
		out.Characters = append(out.Characters, Character{
			ID: c.ID, Name: c.Name, Description: c.Description, Personality: c.Personality, Scenario: c.Scenario,
			Secrets: c.Secrets, ExampleDialogue: c.ExampleDialogue, Inventory: list(c.Inventory),
			Relationships: exportRels(c.Relationships), ProfileImage: c.ProfileImage, HeadshotImage: c.HeadshotImage, Colour: c.Colour,
		})
	}
	return out
}

func exportState(s story.SwipeState) SwipeState {
	out := SwipeState{
		CurrentRoomID: s.CurrentRoomID, PlayerChosenRoom: s.PlayerChosenRoom,
		AddedRooms:        make(map[ident.RoomID]AddedRoom, len(s.AddedRooms)),
		CharactersPresent: list(s.CharactersPresent),
		Encounters:        make(map[ident.CharacterID]Encounter, len(s.Encounters)),
		FiredTriggers:     list(s.FiredTriggers),
		LoadedEntries: LoadedEntries{
			Characters: make(map[ident.CharacterID]ident.MessageID, len(s.LoadedEntries.Characters)),
			Lore:       make(map[ident.LoreKey]ident.MessageID, len(s.LoadedEntries.Lore)),
		},
		Objectives:      make(map[ident.ObjectiveKey]ObjectiveState, len(s.Objectives)),
		NarrationCount:  s.NarrationCount,
		NudgeFirstShown: make(map[ident.TriggerKey]int, len(s.NudgeFirstShown)),
	}
	if s.EventRecord != nil {
		er := EventRecord(*s.EventRecord)
		out.EventRecord = &er
	}
	for _, k := range s.HeldByRepeatingTriggers {
		out.HeldByRepeatingTriggers = append(out.HeldByRepeatingTriggers, LoadedEntryKey(k))
	}
	for k, o := range s.Objectives {
		out.Objectives[k] = ObjectiveState{State: o.Status, Narrations: o.Narrations, StartedAt: o.StartedAt, EndedAt: o.EndedAt, Quote: o.Quote}
	}
	for k, v := range s.NudgeFirstShown {
		out.NudgeFirstShown[k] = v
	}
	for k, r := range s.AddedRooms {
		out.AddedRooms[k] = AddedRoom(r)
	}
	for k, e := range s.Encounters {
		out.Encounters[k] = Encounter(e)
	}
	for k, v := range s.LoadedEntries.Characters {
		out.LoadedEntries.Characters[k] = v
	}
	for k, v := range s.LoadedEntries.Lore {
		out.LoadedEntries.Lore[k] = v
	}
	return out
}

func exportCard(c story.CardChange) CardChange {
	out := CardChange{
		ID: c.ID, GameID: c.GameID, Origin: c.Origin, SourceMessageID: c.SourceMessageID, TargetKind: c.TargetKind,
		TargetID: c.TargetID, TargetName: c.TargetName, Field: c.Field, PartnerKind: c.PartnerKind, PartnerID: c.PartnerID,
		PartnerName: c.PartnerName, ReplacedText: c.ReplacedText, NewText: c.NewText, Undone: c.Undone, CreatedAt: ts(c.CreatedAt),
	}
	if c.OwningMessageID != nil {
		m := *c.OwningMessageID
		out.OwningMessageID = &m
	}
	if c.OwningSwipeIndex != nil {
		i := *c.OwningSwipeIndex
		out.OwningSwipeIndex = &i
	}
	return out
}

func exportPlayerChange(p story.PlayerChange) PlayerChange {
	return PlayerChange{
		ID: p.ID, GameID: p.GameID, TargetKind: p.TargetKind, TargetID: p.TargetID, Field: p.Field,
		PartnerKind: p.PartnerKind, PartnerID: p.PartnerID, UseWorld: p.UseWorld, NewText: p.NewText,
		WorldText: p.WorldText, CreatedAt: ts(p.CreatedAt),
	}
}

func rawJSON(b []byte) (json.RawMessage, error) {
	if len(bytes.TrimSpace(b)) == 0 {
		return json.RawMessage("null"), nil
	}
	if json.Valid(b) {
		return json.RawMessage(append([]byte{}, b...)), nil
	}
	s, err := json.Marshal(string(b))
	if err != nil {
		return nil, err
	}
	return s, nil
}

func exportCall(m story.LLMMessage) (LLMMessage, error) {
	req, err := rawJSON(m.RawRequest)
	if err != nil {
		return LLMMessage{}, err
	}
	resp, err := rawJSON(m.RawResponse)
	if err != nil {
		return LLMMessage{}, err
	}
	out := LLMMessage{
		ID: m.ID, Role: m.Role, Kind: m.Kind, ConnectionName: m.ConnectionName, Provider: m.Provider, Model: m.Model,
		At: ts(m.At), DurationMS: m.DurationMS, RawRequest: req, RawResponse: resp, ParsedText: m.ParsedText,
		Error: m.Error, UnpromptedEntries: m.UnpromptedEntries,
	}
	if m.GameID != nil {
		g := *m.GameID
		out.GameID = &g
	}
	return out, nil
}

func exportPreset(p preset.Preset) *Preset {
	var oc *int
	if p.OptionCount != nil {
		v := *p.OptionCount
		oc = &v
	}
	var params *GenerationParameters
	if !p.Parameters.IsZero() {
		cp := p.Parameters.Clone()
		params = &GenerationParameters{
			Temperature: cp.Temperature,
			TopP:        cp.TopP,
			Custom:      cp.Custom,
		}
	}
	return &Preset{
		ID: p.ID, Name: p.Name, Type: p.Type, Role: p.Role, Instructions: p.Instructions, WritingStyle: p.WritingStyle,
		OutputFormat: p.OutputFormat, AllowedModes: list(p.AllowedModes), IsDefault: p.IsDefault,
		Parameters: params, OptionCount: oc, ResponseLength: p.ResponseLength, SpeakerMarkup: p.SpeakerMarkup,
	}
}

func exportSettings(s settings.Settings, chosen ChosenPresets) SettingsSnapshot {
	out := SettingsSnapshot{
		Connections: make([]Connection, 0, len(s.Connections)),
		Slots:       ConnectionSlots(s.Slots),
		Agents:      make([]Agent, 0, len(s.Agents)),
		Presets:     chosen,
	}
	for _, c := range s.Connections {
		out.Connections = append(out.Connections, Connection{
			ID: c.ID, Name: c.Name, Provider: c.Provider, Model: c.Model, BaseURL: c.BaseURL,
			SingleUserMessage: c.SingleUserMessage, MaxContextTokens: c.MaxContextTokens, MaxHistoryTokens: c.MaxHistoryTokens,
			MaxOutputTokens: c.MaxOutputTokens, CallTimeoutSecs: c.CallTimeoutSecs, ReasoningEffort: c.ReasoningEffort,
			ProviderOrder: list(c.ProviderOrder), PinProviderOrder: c.PinProviderOrder,
			StructuredAnswers: c.StructuredAnswers,
		})
	}
	for _, a := range s.Agents {
		out.Agents = append(out.Agents, Agent(a))
	}
	return out
}
