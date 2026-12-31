package story

import (
	"fmt"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type CallKind string

const (
	CallNarration      CallKind = "narration"
	CallImpersonate    CallKind = "impersonate"
	CallEvent          CallKind = "event"
	CallQuantifier     CallKind = "quantifier"
	CallObjectiveCheck CallKind = "objective_check"
	CallOptions        CallKind = "options"
	CallStoryMemory    CallKind = "story_memory"
	CallRewrite        CallKind = "rewrite"
)

func (k CallKind) Label() string {
	switch k {
	case CallNarration:
		return "Narration"
	case CallImpersonate:
		return "Impersonate"
	case CallEvent:
		return "Event"
	case CallQuantifier:
		return "Quantifier"
	case CallObjectiveCheck:
		return "Objective check"
	case CallOptions:
		return "Options"
	case CallStoryMemory:
		return "Story memory"
	case CallRewrite:
		return "Rewrite"
	default:
		return string(k)
	}
}

type CardChangeOrigin string

const (
	OriginMemoryWriter CardChangeOrigin = "memory_writer"
)

type CardTargetKind string

const (
	CardCharacter CardTargetKind = "character"
	CardPersona   CardTargetKind = "persona"
)

type CardField string

const (
	FieldRole            CardField = "role"
	FieldDescription     CardField = "description"
	FieldPersonality     CardField = "personality"
	FieldScenario        CardField = "scenario"
	FieldExampleDialogue CardField = "example_dialogue"
	FieldSecrets         CardField = "secrets"
	FieldRelationship    CardField = "relationship"
)

func CanonicalCardField(f CardField) CardField {
	if f == FieldRole {
		return FieldDescription
	}
	return f
}

func IsPlayerEditableField(f CardField) bool {
	switch f {
	case FieldDescription, FieldPersonality, FieldScenario, FieldExampleDialogue, FieldSecrets, FieldRelationship:
		return true
	case FieldRole:
		return false
	default:
		return false
	}
}

type Draft struct {
	ID           ident.DraftID
	Text         string
	Used         bool
	LLMMessageID *int64
	CreatedAt    time.Time
}

// ShownDraft is a 0-based index into Drafts, or -1 when Drafts is empty.
type RewriteRequest struct {
	ID         ident.RequestID
	Text       string
	ShownDraft int
	Drafts     []Draft
}

type RewriteChat struct {
	MessageID ident.MessageID
	Requests  []RewriteRequest
}

type MemoryEntry struct {
	ID               ident.MemoryEntryID
	OwningMessageID  ident.MessageID
	OwningSwipeIndex int
	FirstMessageID   ident.MessageID
	LastMessageID    ident.MessageID
	StoryTime        string
	Place            string
	TookPart         []string
	Others           []string
	WhatHappened     string
	Position         int
}

type NewMemoryEntry struct {
	FirstMessageID ident.MessageID
	LastMessageID  ident.MessageID
	StoryTime      string
	Place          string
	TookPart       []string
	Others         []string
	WhatHappened   string
	Position       int
}

type HistoryCutRecord struct {
	ID                  ident.HistoryCutID
	GameID              ident.GameID
	OwningMessageID     ident.MessageID
	OwningSwipeIndex    int
	FirstLeftMessageID  ident.MessageID
	LastLeftMessageID   ident.MessageID
	DroppedLoreIDs      []ident.LoreKey
	DroppedCharacterIDs []ident.CharacterID
	CreatedAt           time.Time
}

type NewHistoryCutRecord struct {
	FirstLeftMessageID  ident.MessageID
	LastLeftMessageID   ident.MessageID
	DroppedLoreIDs      []ident.LoreKey
	DroppedCharacterIDs []ident.CharacterID
}

func (c NewHistoryCutRecord) Validate() error {
	return checkHistoryCut(c.FirstLeftMessageID, c.LastLeftMessageID)
}

func (c HistoryCutRecord) Validate() error {
	return checkHistoryCut(c.FirstLeftMessageID, c.LastLeftMessageID)
}

func checkHistoryCut(first, last ident.MessageID) error {
	if first <= 0 {
		return fmt.Errorf("history cut requires positive first_left_message_id, got %d", first)
	}
	if last < first {
		return fmt.Errorf("history cut last_left_message_id %d precedes first_left_message_id %d", last, first)
	}
	return nil
}

type CardChange struct {
	ID               ident.CardChangeID
	GameID           ident.GameID
	OwningMessageID  *ident.MessageID
	OwningSwipeIndex *int
	Origin           CardChangeOrigin
	SourceMessageID  ident.MessageID
	TargetKind       CardTargetKind
	TargetID         ident.CharacterID
	TargetName       string
	Field            CardField
	PartnerKind      CardTargetKind
	PartnerID        ident.CharacterID
	PartnerName      string
	ReplacedText     string
	NewText          string
	Undone           bool
	CreatedAt        time.Time
}

type NewCardChange struct {
	Origin          CardChangeOrigin
	SourceMessageID ident.MessageID
	TargetKind      CardTargetKind
	TargetID        ident.CharacterID
	TargetName      string
	Field           CardField
	PartnerKind     CardTargetKind
	PartnerID       ident.CharacterID
	PartnerName     string
	ReplacedText    string
	NewText         string
}

func (c NewCardChange) Checked(fallback CardChangeOrigin) (NewCardChange, error) {
	if c.Origin == "" {
		c.Origin = fallback
	}
	if c.TargetKind == CardPersona {
		c.TargetID = ""
	}
	if c.PartnerKind == CardPersona {
		c.PartnerID = ""
	}
	return c, checkCardChange(c.Origin, c.TargetKind, c.TargetID, c.Field, c.PartnerKind, c.PartnerID)
}

func (c CardChange) Validate() error {
	return checkCardChange(c.Origin, c.TargetKind, c.TargetID, c.Field, c.PartnerKind, c.PartnerID)
}

func checkCardChange(
	origin CardChangeOrigin,
	target CardTargetKind,
	targetID ident.CharacterID,
	field CardField,
	partner CardTargetKind,
	partnerID ident.CharacterID,
) error {
	if origin != OriginMemoryWriter {
		return fmt.Errorf("invalid card change origin %q", origin)
	}
	switch target {
	case CardCharacter:
		if targetID == "" {
			return fmt.Errorf("character card change requires a target id")
		}
	case CardPersona:
		if targetID != "" {
			return fmt.Errorf("persona card change must have empty target id, got %q", targetID)
		}
	default:
		return fmt.Errorf("invalid card change target kind %q", target)
	}
	switch field {
	case FieldRole, FieldScenario, FieldSecrets, FieldRelationship:
	case FieldDescription, FieldPersonality, FieldExampleDialogue:
		return fmt.Errorf("invalid card change field %q", field)
	default:
		return fmt.Errorf("invalid card change field %q", field)
	}
	if field == FieldRelationship {
		switch partner {
		case CardCharacter:
			if partnerID == "" {
				return fmt.Errorf("character relationship card change requires a partner id")
			}
		case CardPersona:
			if partnerID != "" {
				return fmt.Errorf("persona relationship card change must have empty partner id, got %q", partnerID)
			}
		default:
			return fmt.Errorf("invalid card change partner kind %q", partner)
		}
		if partner == target && partnerID == targetID {
			return fmt.Errorf("card change cannot target a relationship with itself")
		}
	} else if partner != "" || partnerID != "" {
		return fmt.Errorf("non-relationship card change must have empty partner")
	}
	return nil
}

// UseWorld true means "follow the World from here on", distinct from a blank NewText.
type PlayerChange struct {
	ID          ident.PlayerChangeID
	GameID      ident.GameID
	TargetKind  CardTargetKind
	TargetID    ident.CharacterID
	Field       CardField
	PartnerKind CardTargetKind
	PartnerID   ident.CharacterID
	UseWorld    bool
	NewText     string
	WorldText   string
	CreatedAt   time.Time
}

type NewPlayerChange struct {
	TargetKind  CardTargetKind
	TargetID    ident.CharacterID
	Field       CardField
	PartnerKind CardTargetKind
	PartnerID   ident.CharacterID
	UseWorld    bool
	NewText     string
	WorldText   string
}

func (c NewPlayerChange) Checked() (NewPlayerChange, error) {
	if c.TargetKind == CardPersona {
		c.TargetID = ""
	}
	if c.PartnerKind == CardPersona {
		c.PartnerID = ""
	}
	if err := checkPlayerChange(c.TargetKind, c.TargetID, c.Field, c.PartnerKind, c.PartnerID, c.UseWorld, c.NewText); err != nil {
		return NewPlayerChange{}, err
	}
	return c, nil
}

func (c PlayerChange) Validate() error {
	return checkPlayerChange(c.TargetKind, c.TargetID, c.Field, c.PartnerKind, c.PartnerID, c.UseWorld, c.NewText)
}

func checkPlayerChange(
	target CardTargetKind,
	targetID ident.CharacterID,
	field CardField,
	partner CardTargetKind,
	partnerID ident.CharacterID,
	useWorld bool,
	newText string,
) error {
	switch target {
	case CardCharacter:
		if targetID == "" {
			return fmt.Errorf("character player change requires a target id")
		}
	case CardPersona:
		if targetID != "" {
			return fmt.Errorf("persona player change must have empty target id, got %q", targetID)
		}
	default:
		return fmt.Errorf("invalid player change target kind %q", target)
	}
	if !IsPlayerEditableField(field) {
		return fmt.Errorf("invalid player change field %q", field)
	}
	if field == FieldRelationship {
		switch partner {
		case CardCharacter:
			if partnerID == "" {
				return fmt.Errorf("character relationship player change requires a partner id")
			}
		case CardPersona:
			if partnerID != "" {
				return fmt.Errorf("persona relationship player change must have empty partner id, got %q", partnerID)
			}
		default:
			return fmt.Errorf("relationship player change requires a valid partner kind, got %q", partner)
		}
		if partner == target && partnerID == targetID {
			return fmt.Errorf("player change cannot target a relationship with itself")
		}
	} else if partner != "" || partnerID != "" {
		return fmt.Errorf("non-relationship player change must have empty partner")
	}
	if useWorld && newText != "" {
		return fmt.Errorf("use-world player change must have empty new text")
	}
	return nil
}

type PromptPartKind string

type PromptPartSpan struct {
	Kind         PromptPartKind `json:"kind"`
	Item         string         `json:"item,omitempty"`
	Name         string         `json:"name,omitempty"`
	MessageIndex int            `json:"message_index"`
	Length       int            `json:"length"`
	Tokens       int            `json:"tokens"`
}

type LLMMessage struct {
	ID                int64
	GameID            *ident.GameID
	Role              failure.Role
	Kind              CallKind
	ConnectionName    string
	Provider          string
	Model             string
	At                time.Time
	DurationMS        int64
	RawRequest        []byte
	RawResponse       []byte
	ParsedText        string
	Error             string
	UnpromptedEntries []string
	PromptParts       []PromptPartSpan
	SingleUserMessage bool
}

func (m LLMMessage) Validate() error {
	switch m.Role {
	case failure.Narrator, failure.Quantifier, failure.ObjectiveCheck, failure.Options, failure.Trigger, failure.StoryMemory:
	default:
		return fmt.Errorf("invalid role %q", m.Role)
	}
	switch m.Kind {
	case CallNarration, CallImpersonate, CallEvent, CallQuantifier, CallObjectiveCheck, CallOptions,
		CallStoryMemory, CallRewrite:
	default:
		return fmt.Errorf("invalid call kind %q", m.Kind)
	}
	if m.DurationMS < 0 {
		return fmt.Errorf("invalid duration_ms %d", m.DurationMS)
	}
	return nil
}

func SanitizePurgedError(errText string, fn func(string) string) string {
	if errText == "" {
		return ""
	}
	var next string
	if fn != nil {
		next = fn(errText)
	}
	if next == "" {
		return "LLM call failed"
	}
	return next
}
