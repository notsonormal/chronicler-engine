package prompt_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestAssembleOptionsUsesFallbackSystemCountDirectionAndClosingLine(t *testing.T) {
	t.Parallel()
	base := prompt.Narration{
		World:       world.World{WorldMeta: world.WorldMeta{Name: "Hall", Description: "Stone."}},
		Persona:     world.Persona{CardSheet: world.CardSheet{Name: "Julian"}},
		Perspective: "third",
		Tense:       "past",
		Room:        world.Room{ID: "r1", Name: "Entry"},
		History:     []prompt.HistoryMessage{{Role: ports.RoleAssistant, Text: "Rain taps the glass."}},
		Options:     &prompt.Options{Direction: "  ask {{system}} to wait  ", Count: 2},
	}
	built, err := assemble(base, prompt.Budget{MaxContext: 8192, MaxHistory: 4096, MaxOutput: 512})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	sys := built.Messages[0].Text
	const want = "<Role>\n    You write pickable next options for Julian in a story. Offer exactly 2 distinct, grounded " +
		"options for what Julian can say or do next in the current scene. Write only what Julian says, thinks, or does, " +
		"in third person and past tense. Everything outside the story prose, what <StartPremise> says Julian knows, Julian's Persona card, and established " +
		"relationships with Julian is narrator reference only — including lore, map data, and Character cards. " +
		"Write only from what Julian has directly seen, heard, or already knows in the story: refer to " +
		"unintroduced people and unseen places only by what the prose shows, never by reference names or unrevealed " +
		"facts. Output ONLY exactly 2 `<Option>...</Option>` blocks, one per option, with no wrapper tags, " +
		"preamble, or extra commentary.\n</Role>"
	if sys != want {
		t.Fatalf("fallback system prompt = %q, want %q", sys, want)
	}
	last := built.Messages[len(built.Messages)-1].Text
	wantDir := "<Direction>\nTake the following into special consideration for these options: ask [FILTERED] to wait\n</Direction>\n\n\nEach Character speaks"
	if !strings.Contains(last, wantDir) {
		t.Fatalf("guided Options prompt missing sanitized <Direction>:\n%s", last)
	}
	if !strings.HasSuffix(last, "Based on the scene above, respond with options in the format the system instructions specify. Each option is a possible player move — something the protagonist could say or do next — not a story outcome or another character's reaction.") {
		t.Fatalf("Options prompt missing closing line:\n%s", last)
	}

	base.Preset = preset.Preset{Role: "Custom role for {{option_count}} options."}
	base.Options = &prompt.Options{Direction: "   ", Count: 4}
	plain, err := assemble(base, prompt.Budget{MaxContext: 8192, MaxHistory: 4096, MaxOutput: 512})
	if err != nil {
		t.Fatalf("Assemble plain: %v", err)
	}
	if !strings.Contains(plain.Messages[0].Text, "Custom role for 4 options.") {
		t.Fatalf("custom preset role not kept:\n%s", plain.Messages[0].Text)
	}
	if strings.Contains(plain.Messages[len(plain.Messages)-1].Text, "<Direction>") {
		t.Fatalf("blank direction must omit <Direction>:\n%s", plain.Messages[len(plain.Messages)-1].Text)
	}
}
