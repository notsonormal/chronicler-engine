package story

import (
	"fmt"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// CallKind identifies the specific call kind recorded in an LLM message.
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

// Label returns the glossary label shown for a recorded call kind.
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

// CardChangeOrigin says who produced a Card change.
type CardChangeOrigin string

const (
	OriginMemoryWriter CardChangeOrigin = "memory_writer"
	OriginPlayer       CardChangeOrigin = "player"
)

// CardTargetKind says whether a Card change targets a Character or a Persona.
type CardTargetKind string

const (
	CardCharacter CardTargetKind = "character"
	CardPersona   CardTargetKind = "persona"
)

// CardField names the card field modified by a Card change.
type CardField string

const (
	FieldRole         CardField = "role"
	FieldScenario     CardField = "scenario"
	FieldSecrets      CardField = "secrets"
	FieldRelationship CardField = "relationship"
)

// Draft is one Rewrite text belonging to a RewriteRequest.
type Draft struct {
	ID        ident.DraftID
	Text      string
	Used      bool
	CreatedAt time.Time
}

// RewriteRequest is one player Rewrite request and its Drafts in order. ShownDraft is a 0-based
// index into Drafts, or -1 when Drafts is empty.
type RewriteRequest struct {
	ID         ident.RequestID
	Text       string
	ShownDraft int
	Drafts     []Draft
}

// RewriteChat is the ordered Rewrite requests for one Message.
type RewriteChat struct {
	MessageID ident.MessageID
	Requests  []RewriteRequest
}

// MemoryEntry is an immutable Story memory record owned by one Swipe.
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

// NewMemoryEntry carries the fields of an immutable Memory entry to save on a Swipe.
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

// CardChange is one lasting edit to a Character or Persona card within a single Game.
// OwningMessageID and OwningSwipeIndex are nil for unowned player edits.
type CardChange struct {
	ID               ident.CardChangeID
	GameID           ident.GameID
	OwningMessageID  *ident.MessageID
	OwningSwipeIndex *int
	Origin           CardChangeOrigin
	SourceMessageID  ident.MessageID
	TargetKind       CardTargetKind
	TargetID         string
	TargetName       string
	Field            CardField
	PartnerKind      CardTargetKind
	PartnerID        string
	PartnerName      string
	ReplacedText     string
	NewText          string
	CreatedAt        time.Time
}

// NewCardChange carries the fields of a Card change to save.
type NewCardChange struct {
	Origin          CardChangeOrigin
	SourceMessageID ident.MessageID
	TargetKind      CardTargetKind
	TargetID        string
	TargetName      string
	Field           CardField
	PartnerKind     CardTargetKind
	PartnerID       string
	PartnerName     string
	ReplacedText    string
	NewText         string
}

// Checked returns c with its Origin, or with fallback when c names none. It fails on an origin,
// target, field or partner that does not exist.
func (c NewCardChange) Checked(fallback CardChangeOrigin) (NewCardChange, error) {
	if c.Origin == "" {
		c.Origin = fallback
	}
	return c, checkCardChange(c.Origin, c.TargetKind, c.Field, c.PartnerKind)
}

// Validate fails on a stored change whose origin, target, field or partner does not exist.
func (c CardChange) Validate() error {
	return checkCardChange(c.Origin, c.TargetKind, c.Field, c.PartnerKind)
}

func checkCardChange(origin CardChangeOrigin, target CardTargetKind, field CardField, partner CardTargetKind) error {
	if origin != OriginMemoryWriter && origin != OriginPlayer {
		return fmt.Errorf("invalid card change origin %q", origin)
	}
	if target != CardCharacter && target != CardPersona {
		return fmt.Errorf("invalid card change target kind %q", target)
	}
	switch field {
	case FieldRole, FieldScenario, FieldSecrets, FieldRelationship:
	default:
		return fmt.Errorf("invalid card change field %q", field)
	}
	if partner != "" && partner != CardCharacter && partner != CardPersona {
		return fmt.Errorf("invalid card change partner kind %q", partner)
	}
	return nil
}

// LLMMessage is the stored record of one model call. RawRequest and RawResponse hold JSON bytes.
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
}

// Validate fails on a record whose Role or call kind does not exist or whose duration is negative.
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
