package world

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type NarratorMode string

const (
	ModeNovel              NarratorMode = "novel"
	ModeInteractiveFiction NarratorMode = "interactive_fiction"
)

func (m NarratorMode) Valid() bool { return m == ModeNovel || m == ModeInteractiveFiction }

type Perspective string

const (
	PerspectiveSecond Perspective = "second"
	PerspectiveThird  Perspective = "third"
)

type Tense string

const (
	TensePresent Tense = "present"
	TensePast    Tense = "past"
)

type LoadingMode string

const (
	LoadAlwaysOn LoadingMode = "always_on"
	LoadKeyed    LoadingMode = "keyed"
)

type RequirementOperator string

const (
	OperatorEq  RequirementOperator = "Eq"
	OperatorGte RequirementOperator = "Gte"
	OperatorLte RequirementOperator = "Lte"
	OperatorLt  RequirementOperator = "Lt"
	OperatorGt  RequirementOperator = "Gt"
)

// Objective becomes current when every Objective in Needs is done or skipped.
type Objective struct {
	Key ident.ObjectiveKey
	// Name is for the author of the World. No prompt shows it.
	Name      string
	Direction string
	// DoneWhen ends the Objective only while DoneBy is empty.
	DoneWhen string
	DoneBy   ident.TriggerKey
	// Place optionally names a Room or Region id that the Room map reveals and highlights.
	Place string
	// Shows are more Rooms that the Room map shows from the start of the Objective, without a highlight.
	Shows []ident.RoomID
	Needs []ident.ObjectiveKey
	// Material are the Lore entries shown with the Objective while it is current.
	Material []ident.LoreKey
}

// DisplayName is the name, or the words of the key when there is none.
func (o Objective) DisplayName() string {
	if o.Name != "" {
		return o.Name
	}
	return KeyWords(string(o.Key))
}

// KeyWords shows a key as words, for an item that has no name.
func KeyWords(key string) string {
	words := strings.ReplaceAll(key, "_", " ")
	if words == "" {
		return ""
	}
	return strings.ToUpper(words[:1]) + words[1:]
}

type TriggerRequirement struct {
	Operator  RequirementOperator
	Threshold int
}

type TriggerNarration struct {
	Name      string
	Direction string
}

type TriggerLoads struct {
	Characters []ident.CharacterID
	Lore       []ident.LoreKey
}

type Trigger struct {
	Key ident.TriggerKey
	// Name is what the author calls a Nudge. No prompt gets it. An Event keeps its name in Narration.
	Name        string
	CharacterID ident.CharacterID
	Requirement *TriggerRequirement
	Narration   *TriggerNarration
	Repeat      bool
	RoomID      ident.RoomID
	RegionID    ident.RegionID
	Loads       TriggerLoads
	Objective   ident.ObjectiveKey
	After       *int
	// Nudge is shown to the narrator when this Trigger is due. A Nudge Trigger has no Narration.
	Nudge string
	// Every is the repeat interval in Narrations for a Nudge Trigger.
	Every *int
}

func (t Trigger) DisplayName() string {
	if t.Narration != nil && t.Narration.Name != "" {
		return t.Narration.Name
	}
	if t.Name != "" {
		return t.Name
	}
	return KeyWords(string(t.Key))
}

// Text is the scene of an Event or the note of a Nudge, and "" for a Trigger that only brings in lore.
func (t Trigger) Text() string {
	if t.Nudge == "" && t.Narration != nil {
		return t.Narration.Direction
	}
	return t.Nudge
}

// Place is the id of the Room or the Region of the Trigger, or "" when it has neither.
func (t Trigger) Place() string {
	if t.RoomID != "" {
		return string(t.RoomID)
	}
	return string(t.RegionID)
}

type CharacterLoadRule struct {
	CharacterID ident.CharacterID
	Mode        LoadingMode
	Keys        []string
}

type LoreEntry struct {
	Key  ident.LoreKey
	Name string
	Text string
	Mode LoadingMode
	Keys []string
}

type Lorebook struct {
	CharacterModes []CharacterLoadRule
	Entries        []LoreEntry
}

// DisplayName is the name of the entry, or the words of its key when it has none.
func (e LoreEntry) DisplayName() string {
	if e.Name != "" {
		return e.Name
	}
	return KeyWords(string(e.Key))
}
