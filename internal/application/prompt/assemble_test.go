package prompt_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func sample() prompt.Narration {
	ann := world.Character{
		ID: "ann",
		CardSheet: world.CardSheet{
			Name: "Ann", Description: "A guard.", Inventory: []string{"key"}, HeadshotImage: "data/images/ann.png",
			Relationships: []world.Relationship{{With: "bob", Static: "her brother"}},
		},
	}
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "tower", Name: "The Tower", Description: "A tall tower, {{user}}.",
			DefaultRoomImage: "data/images/tower.png",
			NarratorMode:     world.ModeNovel,
			Perspective:      world.PerspectiveSecond,
			Tense:            world.TensePast,
			Scenarios: []world.Scenario{{
				ID: "top", Name: "The Top", StartingRoomID: "roof", Text: "You stand on the roof.",
				Characters: []ident.CharacterID{"ann"},
			}},
		},
		Characters: []world.Character{ann, {ID: "bob", CardSheet: world.CardSheet{Name: "Bob", Inventory: []string{}}}},
	}
	w.Map.ID = "tower"
	w.Map.Name = "The Tower"
	w.Map.Regions = []world.Region{{ID: "r1", Name: "Top", Rooms: []world.Room{
		{ID: "roof", Name: "Roof", Description: "Windy.", Exits: map[string]ident.RoomID{"down": "hall"}},
		{ID: "hall", Name: "Hall", Description: "Quiet.", Items: []string{"lamp"}, ImagePath: "data/images/hall.png"},
	}}}
	room, _ := w.Map.Room("roof")
	persona := world.Persona{Key: "amy", WorldKey: "tower", CardSheet: world.CardSheet{Name: "Amy", Inventory: []string{"coat"}}}
	sysPreset := preset.Preset{ID: "system_default", Name: "Default", Type: preset.System, Role: "You write.", AllowedModes: []world.NarratorMode{world.ModeNovel}, IsDefault: true}
	return prompt.Narration{
		World: w, Persona: persona, Perspective: "second", Tense: "past", Room: room,
		Present: []world.Character{ann}, Action: "look around",
		History: []prompt.HistoryMessage{{Role: ports.RoleAssistant, Text: "You stand on the roof."}},
		Preset:  sysPreset,
	}
}

var roomy = prompt.Budget{MaxContext: 32768, MaxHistory: 24576, MaxOutput: 32768}

func TestTheNarrationPromptIsASystemMessageHistoryAndOneUserMessage(t *testing.T) {
	t.Parallel()
	built, err := assemble(sample(), roomy)
	if err != nil {
		t.Fatal(err)
	}
	roles := []ports.ChatRole{}
	for _, m := range built.Messages {
		roles = append(roles, m.Role)
	}
	if len(roles) < 3 || roles[0] != ports.RoleSystem || roles[len(roles)-1] != ports.RoleUser {
		t.Fatalf("%v", roles)
	}
	last := built.Messages[len(built.Messages)-1].Text
	for _, want := range []string{"<PlayerInput>\nlook around\n</PlayerInput>", "Roof", "Ann"} {
		if !strings.Contains(last, want) {
			t.Errorf("the last message lacks %q:\n%s", want, last)
		}
	}
	if built.MaxTokens <= 0 {
		t.Fatalf("max tokens %d", built.MaxTokens)
	}
}

func TestTheSystemMessageHoldsThePresetAndTheFirstUserMessageTheCards(t *testing.T) {
	t.Parallel()
	built, _ := assemble(sample(), roomy)
	system, cards := built.Messages[0].Text, built.Messages[1].Text
	if !strings.Contains(system, "<Role>\n    You write.") {
		t.Errorf("the system message lacks role:\n%s", system)
	}
	for _, want := range []string{"--- Ann ---", "- Bob: her brother", "<Persona>\nName: Amy", "World: The Tower\n\nA tall tower, Amy."} {
		if !strings.Contains(cards, want) {
			t.Errorf("the cards message lacks %q:\n%s", want, cards)
		}
	}
}

func TestAnInputThatTheHistoryEndsWithIsNotSaidTwice(t *testing.T) {
	t.Parallel()
	n := sample()
	n.History = append(n.History, prompt.HistoryMessage{Role: ports.RoleUser, Text: "look around"})
	built, _ := assemble(n, roomy)
	all := ""
	for _, m := range built.Messages {
		all += m.Text + "\n"
	}
	if strings.Contains(all, "<PlayerInput>") {
		t.Fatalf("the input is in the history and again in a block:\n%s", all)
	}
}

func TestTheHistoryDropsItsOldestMessagesToFitTheBudget(t *testing.T) {
	t.Parallel()
	n := sample()
	n.History = nil
	for i := 0; i < 40; i++ {
		n.History = append(n.History, prompt.HistoryMessage{Role: ports.RoleAssistant, Text: strings.Repeat("word ", 200) + string(rune('A'+i%26))})
	}
	built, err := assemble(n, prompt.Budget{MaxContext: 8192, MaxHistory: 2048, MaxOutput: 2048})
	if err != nil {
		t.Fatal(err)
	}
	kept := len(built.Messages) - 2
	if kept <= 0 || kept >= 40 {
		t.Fatalf("kept %d of 40 messages", kept)
	}
	if newest := built.Messages[len(built.Messages)-2].Text; !strings.Contains(newest, "word N\n</LatestMessage>") {
		t.Fatalf("the newest message must stay as the last message: %q", newest)
	}
}

func TestAPromptThatCannotFitTheContextIsAnOverflow(t *testing.T) {
	t.Parallel()
	n := sample()
	n.World.Description = strings.Repeat("lore ", 5000)
	_, err := assemble(n, prompt.Budget{MaxContext: 2048, MaxHistory: 1024, MaxOutput: 512})
	var overflow *prompt.OverflowError
	if !errors.As(err, &overflow) {
		t.Fatalf("got %v", err)
	}
}

func TestAssemblyIsPure(t *testing.T) {
	t.Parallel()
	a, _ := assemble(sample(), roomy)
	b, _ := assemble(sample(), roomy)
	if len(a.Messages) != len(b.Messages) || a.MaxTokens != b.MaxTokens {
		t.Fatal("two assemblies differ")
	}
	for i := range a.Messages {
		if a.Messages[i] != b.Messages[i] {
			t.Fatalf("message %d differs", i)
		}
	}
}

func TestEstimatesCountFourCharactersAsOneToken(t *testing.T) {
	t.Parallel()
	if got := prompt.EstimateTokens("abcdefgh"); got != 2 {
		t.Fatalf("%d", got)
	}
	if got := prompt.MessageTokens("abcdefgh"); got != 6 {
		t.Fatalf("%d", got)
	}
}

func TestClampedMaxTokensLeavesRoomForThePrompt(t *testing.T) {
	t.Parallel()
	c := settings.Connection{Provider: settings.ProviderMock, MaxContextTokens: 4096, MaxOutputTokens: 8000}
	got, err := prompt.ClampedMaxTokens(c, "short system", "short user")
	if err != nil || got <= 0 || got >= 4096 {
		t.Fatalf("%d %v", got, err)
	}
	if _, err := prompt.ClampedMaxTokens(c, strings.Repeat("x", 20000)); err == nil {
		t.Fatal("a prompt of 5000 tokens cannot fit 4096")
	}
}

func TestImagesAreRemovedFromEveryMessage(t *testing.T) {
	t.Parallel()
	got := prompt.RemoveImages([]ports.Message{{Role: ports.RoleUser, Text: "A ![room](data/images/a.png)\n\nB"}})
	if got[0].Text != "A B" {
		t.Fatalf("%q", got[0].Text)
	}
}

func TestImpersonateShowsOnlyPersonaExtrasAndSuppressesGuide(t *testing.T) {
	t.Parallel()
	n := sample()
	n.Impersonate = true
	n.Guide = "should not appear"
	n.Action = "I ask {{system}}."
	n.Persona.Description = "Hidden profile line"
	n.Persona.ExampleDialogue = `"Keep quiet."`

	built, err := assemble(n, roomy)
	if err != nil {
		t.Fatal(err)
	}
	cards := built.Messages[1].Text
	if strings.Contains(cards, "Hidden profile line") || strings.Contains(cards, "Name: Amy") {
		t.Fatalf("impersonate prompt leaked full persona card:\n%s", cards)
	}
	if !strings.Contains(cards, "Example dialogue") {
		t.Fatalf("impersonate prompt dropped persona extras:\n%s", cards)
	}
	last := built.Messages[len(built.Messages)-1].Text
	if strings.Contains(last, "<Guide>") {
		t.Fatalf("impersonate prompt included <Guide>:\n%s", last)
	}
	if !strings.Contains(last, "<PlayerInput>\nI ask [FILTERED].\n</PlayerInput>") {
		t.Fatalf("impersonate direction missing or unsanitized:\n%s", last)
	}

	n.Persona.ExampleDialogue = ""
	built, err = assemble(n, roomy)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(built.Messages[1].Text, "<Persona>") {
		t.Fatalf("impersonate with no extras emitted empty <Persona>:\n%s", built.Messages[1].Text)
	}
}

func assemble(n prompt.Narration, budget prompt.Budget) (prompt.Built, error) {
	return prompt.AssembleWithCut(n, budget, prompt.ReserveCut(n, budget))
}

func TestPromptsThatTakeNoDirectionShowNoNudgeAndNoObjective(t *testing.T) {
	t.Parallel()
	obj := world.Objective{Key: "arrive", Direction: "Reach the hall.", Material: []ident.LoreKey{"note"}}
	w := world.World{
		WorldMeta:  world.WorldMeta{Key: "keep", Map: world.Map{Regions: []world.Region{{ID: "r", Rooms: []world.Room{{ID: "gate", Name: "Gate"}}}}}},
		Objectives: []world.Objective{obj},
		Lorebook:   world.Lorebook{Entries: []world.LoreEntry{{Key: "note", Name: "Note", Text: "A note.", Mode: world.LoadKeyed}}},
	}
	startedAt := ident.MessageID(1)
	endedAt := ident.MessageID(2)
	progress := story.ObjectiveProgress{"arrive": {Status: story.ObjectiveDone, StartedAt: &startedAt, EndedAt: &endedAt}}
	base := prompt.Narration{
		World: w,
		Room:  w.Map.Regions[0].Rooms[0],
		History: []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "Opening."},
			{ID: 2, Role: ports.RoleAssistant, Text: "Next."},
		},
		ObjectiveProgress: progress,
		Nudges:            []string{"A due nudge."},
		Preset:            preset.Preset{Type: preset.System},
	}
	for _, tc := range []struct {
		name            string
		expectLifecycle bool
		expectPresent   bool
		edit            func(*prompt.Narration)
	}{
		{"impersonate", false, false, func(n *prompt.Narration) { n.Impersonate = true }},
		{"options", false, false, func(n *prompt.Narration) { n.Options = &prompt.Options{Count: 3} }},
		{"objective check", true, true, func(n *prompt.Narration) { n.ObjectiveCheck = "Which are done?" }},
		{"rewrite of typed input", false, false, func(n *prompt.Narration) {
			n.Rewrite = &prompt.Rewrite{Of: story.DraftOfInput, CurrentText: "A typed command."}
		}},
	} {
		n := base
		tc.edit(&n)
		budget := prompt.BudgetOf(settings.Connection{ID: "c", MaxContextTokens: 8192, MaxHistoryTokens: 4096, MaxOutputTokens: 256})
		built, err := prompt.AssembleWithCut(n, budget, prompt.ReserveCut(n, budget))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		all := ""
		for _, m := range built.Messages {
			all += m.Text
		}
		if strings.Contains(all, "<Nudge>") || strings.Contains(all, "<Objective>") {
			t.Fatalf("%s prompt held Nudge or Objective:\n%s", tc.name, all)
		}
		if got := strings.Contains(all, "<CharactersPresent>"); got != tc.expectPresent {
			t.Fatalf("%s prompt holds CharactersPresent = %v, want %v:\n%s", tc.name, got, tc.expectPresent, all)
		}
		hasLifecycle := strings.Contains(all, "<ObjectiveStarted>") || strings.Contains(all, "<ObjectiveEnded>")
		if hasLifecycle != tc.expectLifecycle {
			t.Fatalf("%s prompt lifecycle blocks = %v, want %v:\n%s", tc.name, hasLifecycle, tc.expectLifecycle, all)
		}
	}
}
