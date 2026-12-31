package story_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestACheckedCardChangeTakesTheFallbackOriginOnlyWhenItNamesNone(t *testing.T) {
	t.Parallel()
	change := story.NewCardChange{TargetKind: story.CardPersona, Field: story.FieldRole}
	if got, err := change.Checked(story.OriginMemoryWriter); err != nil || got.Origin != story.OriginMemoryWriter {
		t.Fatalf("no origin: %q, %v", got.Origin, err)
	}
	change.Origin = story.OriginMemoryWriter
	if got, err := change.Checked(story.OriginMemoryWriter); err != nil || got.Origin != story.OriginMemoryWriter {
		t.Fatalf("own origin: %q, %v", got.Origin, err)
	}
}

func TestACardChangeWithAnUnknownValueIsRefusedNewAndStored(t *testing.T) {
	t.Parallel()
	valid := story.CardChange{
		Origin: story.OriginMemoryWriter, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: story.CardPersona,
	}
	for name, spoil := range map[string]func(*story.CardChange){
		"origin":          func(c *story.CardChange) { c.Origin = "ghost" },
		"target":          func(c *story.CardChange) { c.TargetKind = "" },
		"missing_target":  func(c *story.CardChange) { c.TargetID = "" },
		"persona_target":  func(c *story.CardChange) { c.TargetKind = story.CardPersona; c.TargetID = "aria" },
		"field":           func(c *story.CardChange) { c.Field = "ghost" },
		"partner":         func(c *story.CardChange) { c.PartnerKind = "ghost" },
		"missing_partner": func(c *story.CardChange) { c.PartnerKind = story.CardCharacter; c.PartnerID = "" },
		"self_partner":    func(c *story.CardChange) { c.PartnerKind = story.CardCharacter; c.PartnerID = "aria" },
		"nonrel_partner":  func(c *story.CardChange) { c.Field = story.FieldScenario },
		"":                func(*story.CardChange) {},
	} {
		stored := valid
		spoil(&stored)
		if err := stored.Validate(); (err == nil) != (name == "") {
			t.Errorf("stored, unknown %q: %v", name, err)
		}
		added := story.NewCardChange{
			Origin: stored.Origin, TargetKind: stored.TargetKind, TargetID: stored.TargetID,
			Field: stored.Field, PartnerKind: stored.PartnerKind, PartnerID: stored.PartnerID,
		}
		if _, err := added.Checked(story.OriginMemoryWriter); (err == nil) != (name == "") {
			t.Errorf("new, unknown %q: %v", name, err)
		}
	}
}

func TestARecordedCallNeedsAKnownRoleAndKind(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		msg   story.LLMMessage
		valid bool
	}{
		{story.LLMMessage{Role: failure.StoryMemory, Kind: story.CallStoryMemory}, true},
		{story.LLMMessage{Role: "ghost", Kind: story.CallNarration}, false},
		{story.LLMMessage{Role: failure.Narrator, Kind: "ghost"}, false},
	} {
		if err := tc.msg.Validate(); (err == nil) != tc.valid {
			t.Errorf("role %q, kind %q: %v", tc.msg.Role, tc.msg.Kind, err)
		}
	}
}

func TestHistoryCutRecordValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		first, last ident.MessageID
		valid       bool
	}{
		{1, 1, true},
		{2, 8, true},
		{0, 1, false},
		{-1, 1, false},
		{5, 4, false},
	} {
		rec := story.HistoryCutRecord{FirstLeftMessageID: tc.first, LastLeftMessageID: tc.last}
		if err := rec.Validate(); (err == nil) != tc.valid {
			t.Errorf("stored (%d, %d): %v", tc.first, tc.last, err)
		}
		added := story.NewHistoryCutRecord{FirstLeftMessageID: tc.first, LastLeftMessageID: tc.last}
		if err := added.Validate(); (err == nil) != tc.valid {
			t.Errorf("new (%d, %d): %v", tc.first, tc.last, err)
		}
	}
}
