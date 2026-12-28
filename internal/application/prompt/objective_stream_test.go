package prompt_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// The recorded requests hold no Material that a World names twice or lacks, and no blank direction.
func TestAnObjectiveShowsEachKeyedEntryOfItsMaterialOnceAndSaysNothingForABlankDirection(t *testing.T) {
	t.Parallel()
	n := sample()
	n.World.Lorebook.Entries = []world.LoreEntry{{Key: "bar", Name: "Bridge Bar", Text: "A neon sign.", Mode: world.LoadKeyed}}
	n.World.Objectives = []world.Objective{
		{Key: "blank", Direction: "  \n "},
		{Key: "bridge", Direction: "Reach the bridge.", Material: []ident.LoreKey{"missing", "bar", "bar"}},
	}
	atStart := n.History[0].ID
	n.ObjectiveProgress = story.ObjectiveProgress{
		"blank":  {Status: story.ObjectiveCurrent, StartedAt: &atStart},
		"bridge": {Status: story.ObjectiveCurrent, StartedAt: &atStart},
	}

	built, err := assemble(n, roomy)
	if err != nil {
		t.Fatal(err)
	}
	got := allText(built)
	if strings.Count(got, "--- Bridge Bar ---") != 1 {
		t.Errorf("material:\n%s", got)
	}
	if !strings.Contains(got, "shows it.\nReach the bridge.\n</Objective>") {
		t.Errorf("directions:\n%s", got)
	}
}

// [docs/specs/objectives.md] SCENARIO: 17
// The recorded requests hold no Objective that starts and ends at one Message.
func TestAnObjectiveStatusFollowsItsMaterialWhichCountsAsShown(t *testing.T) {
	t.Parallel()
	n := sample()
	n.World.Lorebook.Entries = []world.LoreEntry{{Key: "bar", Name: "Bridge Bar", Text: "A neon sign.", Mode: world.LoadKeyed}}
	n.World.Objectives = []world.Objective{{Key: "bridge", Material: []ident.LoreKey{"bar"}}}
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "You stand on the roof."},
		{ID: 2, Role: ports.RoleAssistant, Text: "The bridge glows."},
	}
	at := ident.MessageID(2)
	n.ObjectiveProgress = story.ObjectiveProgress{"bridge": {Status: story.ObjectiveDone, StartedAt: &at, EndedAt: &at}}

	built, err := assemble(n, roomy)
	if err != nil {
		t.Fatal(err)
	}
	got := allText(built)
	if start, end := strings.Index(got, "<ObjectiveStarted>"), strings.Index(got, "<ObjectiveEnded>"); start < 0 || end < start {
		t.Errorf("blocks:\n%s", got)
	}
	if !slices.Equal(built.PromptedEntries, []world.LoadedEntryKey{world.LoreEntryKey("bar")}) {
		t.Errorf("prompted = %v", built.PromptedEntries)
	}
}

func TestPlayerSpeakingCallsOmitObjectiveStreamBlocksAndPromptedMaterial(t *testing.T) {
	t.Parallel()
	base := sample()
	base.World.Lorebook.Entries = []world.LoreEntry{{Key: "bar", Name: "Bridge Bar", Text: "A neon sign.", Mode: world.LoadKeyed}}
	base.World.Objectives = []world.Objective{{Key: "bridge", Direction: "Reach the bridge.", Material: []ident.LoreKey{"bar"}}}
	base.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "You stand on the roof."},
		{ID: 2, Role: ports.RoleAssistant, Text: "The bridge glows."},
	}
	at := ident.MessageID(2)
	base.ObjectiveProgress = story.ObjectiveProgress{"bridge": {Status: story.ObjectiveDone, StartedAt: &at, EndedAt: &at}}

	for _, tc := range []struct {
		name string
		edit func(*prompt.Narration)
	}{
		{"options", func(n *prompt.Narration) { n.Options = &prompt.Options{Count: 3} }},
		{"impersonate", func(n *prompt.Narration) { n.Impersonate = true }},
		{"input_draft", func(n *prompt.Narration) { n.Rewrite = &prompt.Rewrite{Of: story.DraftOfInput, CurrentText: "I wait."} }},
	} {
		n := base
		tc.edit(&n)
		built, err := assemble(n, roomy)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got := allText(built)
		for _, tag := range []string{"<ObjectiveStarted>", "<ObjectiveEnded>", "<Objective>", "--- Bridge Bar ---"} {
			if strings.Contains(got, tag) {
				t.Errorf("%s prompt included %q:\n%s", tc.name, tag, got)
			}
		}
		if len(built.PromptedEntries) != 0 {
			t.Errorf("%s PromptedEntries = %v, want empty", tc.name, built.PromptedEntries)
		}
	}
}

func allText(built prompt.Built) string {
	var all strings.Builder
	for _, m := range built.Messages {
		all.WriteString(m.Text + "\n")
	}
	return all.String()
}
