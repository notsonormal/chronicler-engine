package world

import "github.com/notsonormal/chronicler-engine/internal/domain/ident"

// NarratorMode chooses the narrator's stance in a Game.
type NarratorMode string

const (
	ModeNovel              NarratorMode = "novel"
	ModeInteractiveFiction NarratorMode = "interactive_fiction"
)

// Valid reports whether m is one of the Narrator Modes.
func (m NarratorMode) Valid() bool { return m == ModeNovel || m == ModeInteractiveFiction }

// Perspective chooses the grammatical perspective of narration.
type Perspective string

const (
	PerspectiveSecond Perspective = "second"
	PerspectiveThird  Perspective = "third"
)

// Tense chooses the grammatical tense of narration.
type Tense string

const (
	TensePresent Tense = "present"
	TensePast    Tense = "past"
)

// LoadingMode chooses when a Lore entry or Character enters the prompt.
type LoadingMode string

const (
	LoadAlwaysOn LoadingMode = "always_on"
	LoadKeyed    LoadingMode = "keyed"
)

// RequirementOperator compares a Trigger's encounter count against its threshold.
type RequirementOperator string

const (
	OperatorEq  RequirementOperator = "Eq"
	OperatorGte RequirementOperator = "Gte"
	OperatorLte RequirementOperator = "Lte"
	OperatorLt  RequirementOperator = "Lt"
	OperatorGt  RequirementOperator = "Gt"
)

// Objective is one step of the story of a World. It becomes current when every Objective it
// needs is done or skipped.
type Objective struct {
	Key       ident.ObjectiveKey
	Direction string
	DoneWhen  string
	DoneBy    ident.TriggerKey
	// Place optionally names a Room or Region id that the Room map reveals and highlights.
	Place string
	// Shows are more Rooms that the Room map shows from the start of the Objective, without a highlight.
	Shows []ident.RoomID
	Needs []ident.ObjectiveKey
	// Material are the Lore entries shown with the Objective while it is current.
	Material []ident.LoreKey
}

// TriggerRequirement checks a Character's encounter count.
type TriggerRequirement struct {
	Operator  RequirementOperator
	Threshold int
}

// TriggerNarration holds the event header name and direction for a Trigger that narrates.
type TriggerNarration struct {
	Name      string
	Direction string
}

// TriggerLoads lists Characters and Lore entries loaded when a Trigger fires.
type TriggerLoads struct {
	Characters []ident.CharacterID
	Lore       []ident.LoreKey
}

// Trigger is an authored World condition that can load entries or cause an event Narration.
type Trigger struct {
	Key         ident.TriggerKey
	CharacterID ident.CharacterID
	Requirement *TriggerRequirement
	Narration   *TriggerNarration
	Repeat      bool
	RoomID      ident.RoomID
	RegionID    ident.RegionID
	Loads       TriggerLoads
	Objective   ident.ObjectiveKey
	After       *int
	// Nudge is a short note shown to the narrator when this Trigger matches. It excludes Narration.
	Nudge string
	// Every is the repeat interval in Narrations for a Nudge Trigger.
	Every *int
}

// DisplayName returns the Trigger's event header name, or its key when unnamed.
func (t Trigger) DisplayName() string {
	if t.Narration != nil && t.Narration.Name != "" {
		return t.Narration.Name
	}
	return string(t.Key)
}

// CharacterLoadRule configures when a Character card enters the prompt.
type CharacterLoadRule struct {
	CharacterID ident.CharacterID
	Mode        LoadingMode
	Keys        []string
}

// LoreEntry is a named piece of World lore in a Lorebook.
type LoreEntry struct {
	Key  ident.LoreKey
	Name string
	Text string
	Mode LoadingMode
	Keys []string
}

// Lorebook holds a World's lore entries and Character loading rules.
type Lorebook struct {
	CharacterModes []CharacterLoadRule
	Entries        []LoreEntry
}
