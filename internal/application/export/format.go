package export

import (
	"encoding/json"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const SchemaVersion = 2

// Non-omitempty slices and maps must be non-nil ([] or {}, never null); timestamps use UTC time.RFC3339Nano.
type GameExport struct {
	SchemaVersion int              `json:"schema_version"`
	ExportedAt    string           `json:"exported_at"`
	Game          GameInfo         `json:"game"`
	World         WorldSnapshot    `json:"world"`
	Story         []Message        `json:"story"`
	CardChanges   []CardChange     `json:"card_changes"`
	PlayerChanges []PlayerChange   `json:"player_changes"`
	LLMMessages   []LLMMessage     `json:"llm_messages"`
	Settings      SettingsSnapshot `json:"settings"`
}

type GameInfo struct {
	ID          ident.GameID     `json:"id"`
	WorldKey    ident.WorldKey   `json:"world_key"`
	PersonaKey  ident.PersonaKey `json:"persona_key"`
	Name        string           `json:"name"`
	DisplayName string           `json:"display_name"`
	CreatedAt   string           `json:"created_at"`
	UpdatedAt   string           `json:"updated_at"`
	Failure     *FailureLine     `json:"failure,omitempty"`
	Settings    GameSettings     `json:"settings"`
}

type FailureLine struct {
	Line string `json:"line"`
	Raw  string `json:"raw"`
}

type GameSettings struct {
	NarratorMode    world.NarratorMode `json:"narrator_mode"`
	Perspective     world.Perspective  `json:"perspective"`
	Tense           world.Tense        `json:"tense"`
	Presets         PresetBundle       `json:"presets"`
	OptionsAlwaysOn bool               `json:"options_always_on"`
	AllowRoomChange bool               `json:"allow_room_change"`
	Nudges          story.NudgesMode   `json:"nudges"`
	Events          story.EventsMode   `json:"events"`
	AuthorsNote     string             `json:"authors_note"`
}

type PresetBundle struct {
	System         ident.PresetID `json:"system"`
	Quantifier     ident.PresetID `json:"quantifier"`
	ObjectiveCheck ident.PresetID `json:"objective_check"`
	Impersonate    ident.PresetID `json:"impersonate"`
	Options        ident.PresetID `json:"options"`
}

type WorldSnapshot struct {
	WorldKey        ident.WorldKey `json:"world_key"`
	Name            string         `json:"name"`
	StoryFrame      string         `json:"story_frame"`
	WritingStyle    string         `json:"writing_style"`
	SystemPreset    ident.PresetID `json:"system_preset,omitempty"`
	OptionsAlwaysOn bool           `json:"options_always_on"`
	Scenarios       []Scenario     `json:"scenarios"`
	Objectives      []Objective    `json:"objectives"`
	Persona         Persona        `json:"persona"`
	Characters      []Character    `json:"characters"`
}

type Scenario struct {
	ID             ident.ScenarioID     `json:"id"`
	Name           string               `json:"name"`
	Description    string               `json:"description"`
	StartingRoomID ident.RoomID         `json:"starting_room_id"`
	Text           string               `json:"text"`
	StartPremise   string               `json:"start_premise,omitempty"`
	Characters     []ident.CharacterID  `json:"characters"`
	FiredTriggers  []ident.TriggerKey   `json:"fired_triggers,omitempty"`
	Objectives     []ident.ObjectiveKey `json:"objectives,omitempty"`
}

type Objective struct {
	Key       ident.ObjectiveKey   `json:"key"`
	Name      string               `json:"name,omitempty"`
	Direction string               `json:"direction"`
	DoneWhen  string               `json:"done_when,omitempty"`
	DoneBy    ident.TriggerKey     `json:"done_by,omitempty"`
	Place     string               `json:"place,omitempty"`
	Shows     []ident.RoomID       `json:"shows,omitempty"`
	Needs     []ident.ObjectiveKey `json:"needs,omitempty"`
	Material  []ident.LoreKey      `json:"material,omitempty"`
}

type Persona struct {
	Key             ident.PersonaKey `json:"key"`
	WorldKey        ident.WorldKey   `json:"world_key,omitempty"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	Personality     string           `json:"personality"`
	Scenario        string           `json:"scenario"`
	Secrets         string           `json:"secrets"`
	ExampleDialogue string           `json:"example_dialogue"`
	Inventory       []string         `json:"inventory"`
	Relationships   []Relationship   `json:"relationships,omitempty"`
	ProfileImage    string           `json:"profile_image,omitempty"`
	HeadshotImage   string           `json:"headshot_image,omitempty"`
	Colour          string           `json:"colour,omitempty"`
}

type Character struct {
	ID              ident.CharacterID `json:"id"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	Personality     string            `json:"personality"`
	Scenario        string            `json:"scenario"`
	Secrets         string            `json:"secrets"`
	ExampleDialogue string            `json:"example_dialogue"`
	Inventory       []string          `json:"inventory"`
	Relationships   []Relationship    `json:"relationships,omitempty"`
	ProfileImage    string            `json:"profile_image,omitempty"`
	HeadshotImage   string            `json:"headshot_image,omitempty"`
	Colour          string            `json:"colour,omitempty"`
}

type Relationship struct {
	With        ident.CharacterID `json:"with"`
	WithPersona bool              `json:"with_persona,omitempty"`
	Static      string            `json:"static"`
}

type Message struct {
	ID               ident.MessageID   `json:"id"`
	Kind             story.MessageKind `json:"kind"`
	Timestamp        string            `json:"timestamp"`
	ActiveSwipeIndex int               `json:"active_swipe_index"`
	Swipes           []Swipe           `json:"swipes"`
}

type Swipe struct {
	Index                int           `json:"index"`
	Active               bool          `json:"active"`
	Text                 string        `json:"text"`
	StartPremise         string        `json:"start_premise,omitempty"`
	Authored             bool          `json:"authored,omitempty"`
	EventRecord          *EventRecord  `json:"event_record,omitempty"`
	GuideDirection       string        `json:"guide_direction,omitempty"`
	ImpersonateDirection string        `json:"impersonate_direction,omitempty"`
	SwipeState           SwipeState    `json:"swipe_state"`
	MemoryEntries        []MemoryEntry `json:"memory_entries"`
	CardChanges          []CardChange  `json:"card_changes"`
	HistoryCuts          []HistoryCut  `json:"history_cuts"`
}

type EventRecord struct {
	TriggerKey ident.TriggerKey `json:"trigger_key"`
	Repeat     bool             `json:"repeat,omitempty"`
	Name       string           `json:"name"`
	Direction  string           `json:"direction"`
}

type LoadedEntryKey struct {
	Kind        world.EntryKind   `json:"kind"`
	CharacterID ident.CharacterID `json:"character_id,omitempty"`
	LoreKey     ident.LoreKey     `json:"lore_key,omitempty"`
}

type SwipeState struct {
	CurrentRoomID           ident.RoomID                          `json:"current_room_id"`
	AddedRooms              map[ident.RoomID]AddedRoom            `json:"added_rooms"`
	PlayerChosenRoom        bool                                  `json:"player_chosen_room"`
	CharactersPresent       []ident.CharacterID                   `json:"characters_present"`
	Encounters              map[ident.CharacterID]Encounter       `json:"encounters"`
	FiredTriggers           []ident.TriggerKey                    `json:"fired_triggers"`
	EventRecord             *EventRecord                          `json:"event_record,omitempty"`
	LoadedEntries           LoadedEntries                         `json:"loaded_entries"`
	HeldByRepeatingTriggers []LoadedEntryKey                      `json:"held_by_repeating_triggers,omitempty"`
	Objectives              map[ident.ObjectiveKey]ObjectiveState `json:"objectives"`
	NarrationCount          int                                   `json:"narration_count,omitempty"`
	NudgeFirstShown         map[ident.TriggerKey]int              `json:"nudge_first_shown,omitempty"`
}

type AddedRoom struct {
	ID          ident.RoomID   `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	RegionID    ident.RegionID `json:"region_id,omitempty"`
	Joins       ident.RoomID   `json:"joins,omitempty"`
	Direction   string         `json:"direction,omitempty"`
}

type Encounter struct {
	TimesMet int `json:"times_met"`
}

type LoadedEntries struct {
	Characters map[ident.CharacterID]ident.MessageID `json:"characters"`
	Lore       map[ident.LoreKey]ident.MessageID     `json:"lore"`
}

type ObjectiveState struct {
	State      story.ObjectiveStatus `json:"state"`
	Narrations int                   `json:"narrations,omitempty"`
	StartedAt  *ident.MessageID      `json:"started_at,omitempty"`
	EndedAt    *ident.MessageID      `json:"ended_at,omitempty"`
	Quote      string                `json:"quote,omitempty"`
}

type MemoryEntry struct {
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

type HistoryCut struct {
	ID                  ident.HistoryCutID  `json:"id"`
	GameID              ident.GameID        `json:"game_id"`
	OwningMessageID     ident.MessageID     `json:"owning_message_id"`
	OwningSwipeIndex    int                 `json:"owning_swipe_index"`
	FirstLeftMessageID  ident.MessageID     `json:"first_left_message_id"`
	LastLeftMessageID   ident.MessageID     `json:"last_left_message_id"`
	DroppedLoreIDs      []ident.LoreKey     `json:"dropped_lore_ids"`
	DroppedCharacterIDs []ident.CharacterID `json:"dropped_character_ids"`
	CreatedAt           string              `json:"created_at"`
}

type CardChange struct {
	ID               ident.CardChangeID     `json:"id"`
	GameID           ident.GameID           `json:"game_id"`
	OwningMessageID  *ident.MessageID       `json:"owning_message_id,omitempty"`
	OwningSwipeIndex *int                   `json:"owning_swipe_index,omitempty"`
	Origin           story.CardChangeOrigin `json:"origin"`
	SourceMessageID  ident.MessageID        `json:"source_message_id"`
	TargetKind       story.CardTargetKind   `json:"target_kind"`
	TargetID         ident.CharacterID      `json:"target_id"`
	TargetName       string                 `json:"target_name"`
	Field            story.CardField        `json:"field"`
	PartnerKind      story.CardTargetKind   `json:"partner_kind,omitempty"`
	PartnerID        ident.CharacterID      `json:"partner_id,omitempty"`
	PartnerName      string                 `json:"partner_name,omitempty"`
	ReplacedText     string                 `json:"replaced_text"`
	NewText          string                 `json:"new_text"`
	Undone           bool                   `json:"undone,omitempty"`
	CreatedAt        string                 `json:"created_at"`
}

type PlayerChange struct {
	ID          ident.PlayerChangeID `json:"id"`
	GameID      ident.GameID         `json:"game_id"`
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

type LLMMessage struct {
	ID                int64           `json:"id"`
	GameID            *ident.GameID   `json:"game_id,omitempty"`
	Role              failure.Role    `json:"role"`
	Kind              story.CallKind  `json:"kind"`
	ConnectionName    string          `json:"connection_name"`
	Provider          string          `json:"provider"`
	Model             string          `json:"model"`
	At                string          `json:"at"`
	DurationMS        int64           `json:"duration_ms"`
	RawRequest        json.RawMessage `json:"raw_request"`
	RawResponse       json.RawMessage `json:"raw_response"`
	ParsedText        string          `json:"parsed_text"`
	Error             string          `json:"error,omitempty"`
	UnpromptedEntries []string        `json:"unprompted_entries,omitempty"`
}

type SettingsSnapshot struct {
	Connections []Connection    `json:"connections"`
	Slots       ConnectionSlots `json:"slots"`
	Agents      []Agent         `json:"agents"`
	Presets     ChosenPresets   `json:"presets"`
}

type Connection struct {
	ID                ident.ConnectionID `json:"id"`
	Name              string             `json:"name"`
	Provider          string             `json:"provider"`
	Model             string             `json:"model"`
	BaseURL           string             `json:"base_url,omitempty"`
	SingleUserMessage bool               `json:"single_user_message"`
	MaxContextTokens  int                `json:"max_context_tokens,omitempty"`
	MaxHistoryTokens  int                `json:"max_history_tokens,omitempty"`
	MaxOutputTokens   int                `json:"max_output_tokens,omitempty"`
	CallTimeoutSecs   int                `json:"call_timeout_secs,omitempty"`
	ReasoningEffort   string             `json:"reasoning_effort,omitempty"`
	ProviderOrder     []string           `json:"provider_order,omitempty"`
	PinProviderOrder  bool               `json:"pin_provider_order,omitempty"`
	StructuredAnswers bool               `json:"structured_answers,omitempty"`
}

type ConnectionSlots struct {
	Narration      ident.ConnectionID `json:"narration"`
	Quantifier     ident.ConnectionID `json:"quantifier"`
	ObjectiveCheck ident.ConnectionID `json:"objective_check,omitempty"`
	Impersonate    ident.ConnectionID `json:"impersonate,omitempty"`
	Options        ident.ConnectionID `json:"options,omitempty"`
}

type Agent struct {
	Name      string `json:"name"`
	AgentType string `json:"agent_type"`
	Enabled   bool   `json:"enabled"`
}

type ChosenPresets struct {
	System         *Preset `json:"system,omitempty"`
	Quantifier     *Preset `json:"quantifier,omitempty"`
	ObjectiveCheck *Preset `json:"objective_check,omitempty"`
	Impersonate    *Preset `json:"impersonate,omitempty"`
	Options        *Preset `json:"options,omitempty"`
}

type GenerationParameters struct {
	Temperature *float64       `json:"temperature,omitempty"`
	TopP        *float64       `json:"top_p,omitempty"`
	Custom      map[string]any `json:"custom,omitempty"`
}

type Preset struct {
	ID             ident.PresetID        `json:"id"`
	Name           string                `json:"name"`
	Type           preset.Type           `json:"kind"`
	Role           string                `json:"role"`
	Instructions   string                `json:"instructions"`
	WritingStyle   string                `json:"writing_style"`
	OutputFormat   string                `json:"output_format"`
	AllowedModes   []world.NarratorMode  `json:"allowed_modes"`
	IsDefault      bool                  `json:"is_default"`
	Parameters     *GenerationParameters `json:"parameters,omitempty"`
	OptionCount    *int                  `json:"option_count,omitempty"`
	ResponseLength preset.ResponseLength `json:"response_length,omitempty"`
	SpeakerMarkup  bool                  `json:"speaker_markup,omitempty"`
}
