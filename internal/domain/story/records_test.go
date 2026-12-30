package story_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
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
		Origin: story.OriginMemoryWriter, TargetKind: story.CardCharacter, Field: story.FieldRelationship, PartnerKind: story.CardPersona,
	}
	for name, spoil := range map[string]func(*story.CardChange){
		"origin":  func(c *story.CardChange) { c.Origin = "ghost" },
		"target":  func(c *story.CardChange) { c.TargetKind = "" },
		"field":   func(c *story.CardChange) { c.Field = "ghost" },
		"partner": func(c *story.CardChange) { c.PartnerKind = "ghost" },
		"":        func(*story.CardChange) {},
	} {
		stored := valid
		spoil(&stored)
		if err := stored.Validate(); (err == nil) != (name == "") {
			t.Errorf("stored, unknown %q: %v", name, err)
		}
		added := story.NewCardChange{Origin: stored.Origin, TargetKind: stored.TargetKind, Field: stored.Field, PartnerKind: stored.PartnerKind}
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
