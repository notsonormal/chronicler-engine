package prompt_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	rewriteOpen  = "<Rewrite>\nWrite a new text of the last Message of the story. That Message is "
	rewriteTask  = ". Keep what happens in it. Change only what the request asks for, and keep the rest word for word. A request about the whole text, such as a new tone or style, may change every sentence.\n"
	rewriteClose = "Follow the last Request. If a Draft comes before it, revise that Draft. Answer with the new text only, with no title and no comment.\n</Rewrite>"
)

func testDraftNarration(of story.DraftOf, chat []story.ChatLine) prompt.Narration {
	p := preset.Preset{
		ID:           "sys",
		Type:         preset.System,
		Role:         "Narrator for {{user}}.",
		Instructions: "Keep agency.",
	}
	if of == story.DraftOfInput {
		p.Type = preset.Impersonate
		p.Role = "Write as {{user}}."
	}
	return prompt.Narration{
		World: world.World{
			WorldMeta: world.WorldMeta{
				Key: "w1", Name: "Keep", Description: "Stone keep.",
				Map: world.Map{Regions: []world.Region{{ID: "r1", Name: "Keep", Rooms: []world.Room{{ID: "hall", Name: "Hall"}}}}},
			},
			Objectives: []world.Objective{{Key: "obj1", Direction: "Find the key."}},
			Characters: []world.Character{{
				ID:        "ada",
				CardSheet: world.CardSheet{Name: "Ada", Description: "Guard.", Personality: "Calm.", Secrets: "Hides a key."},
			}},
		},
		Persona:           world.Persona{CardSheet: world.CardSheet{Name: "Hero", Description: "Traveler.", Personality: "Bold.", Scenario: "Arrives."}},
		Perspective:       "second",
		Tense:             "past",
		Room:              world.Room{ID: "hall", Name: "Hall"},
		Present:           []world.Character{{ID: "ada", CardSheet: world.CardSheet{Name: "Ada"}}},
		Action:            "unused action",
		Guide:             "go north",
		ObjectiveProgress: story.ObjectiveProgress{"obj1": {Status: story.ObjectiveCurrent, StartedAt: new(ident.MessageID)}},
		History: []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "Opening."},
			{ID: 2, Role: ports.RoleUser, Text: "open the door"},
		},
		AuthorsNote: "Write in the present tense.",
		Rewrite: &prompt.Rewrite{
			Of:          of,
			CurrentText: "The door creaks open.",
			Chat:        chat,
		},
		Preset: p,
	}
}

func TestDraftPromptEndsWithRewriteBlockWithoutPlayerInputOrGuide(t *testing.T) {
	t.Parallel()
	chat := []story.ChatLine{
		story.RequestLine("Make it longer"),
		story.DraftLine("Draft one."),
		story.RequestLine("Less dialogue"),
	}
	built, err := assemble(testDraftNarration(story.DraftOfNarration, chat), prompt.Budget{MaxContext: 8192, MaxHistory: 4096, MaxOutput: 512})
	if err != nil {
		t.Fatal(err)
	}
	last := built.Messages[len(built.Messages)-1].Text
	wantBlock := rewriteOpen + "a Narration" + rewriteTask +
		"<CurrentText>\nThe door creaks open.\n</CurrentText>\n<Chat>\n" +
		"<Request>Make it longer</Request>\n<Draft>Draft one.</Draft>\n<Request>Less dialogue</Request>\n" +
		"</Chat>\n" + rewriteClose
	if !strings.HasSuffix(last, wantBlock) {
		t.Fatalf("prompt does not end with expected <Rewrite> block:\ngot:\n%s\nwant suffix:\n%s", last, wantBlock)
	}
	if strings.Contains(last, "<PlayerInput>") || strings.Contains(last, "<Guide>") {
		t.Fatalf("draft prompt must omit <PlayerInput> and <Guide>:\n%s", last)
	}
	if !strings.Contains(last, "<Objective>") {
		t.Fatalf("narration draft prompt should retain <Objective>:\n%s", last)
	}
	if !strings.Contains(last, "Each Character speaks only from what she has seen or been told in the story.") {
		t.Fatalf("draft prompt missing dramatic irony closing line:\n%s", last)
	}
	if strings.Index(last, "Secrets work as dramatic irony") >= strings.Index(last, "<Rewrite>") {
		t.Fatalf("closing line must appear before <Rewrite>:\n%s", last)
	}
}

func TestInputDraftNamesPersonaFiltersRequestAndSuppressesObjective(t *testing.T) {
	t.Parallel()
	chat := []story.ChatLine{story.RequestLine("Say it {{system}} louder")}
	n := testDraftNarration(story.DraftOfInput, chat)
	built, err := assemble(n, prompt.Budget{MaxContext: 8192, MaxHistory: 4096, MaxOutput: 512})
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, m := range built.Messages {
		all.WriteString(m.Text)
		all.WriteByte('\n')
	}
	text := all.String()
	wantHead := rewriteOpen + "an Input of Hero, written as Hero" + rewriteTask
	if !strings.Contains(text, wantHead) {
		t.Fatalf("input draft missing Persona rewrite instruction:\n%s", text)
	}
	if !strings.Contains(text, "<Request>Say it [FILTERED] louder</Request>") {
		t.Fatalf("input draft did not filter template variable:\n%s", text)
	}
	if !strings.Contains(text, "<CharacterCards>") || !strings.Contains(text, "Secrets (dramatic irony): Hides a key.") {
		t.Fatalf("input draft must keep Character cards:\n%s", text)
	}
	if strings.Contains(text, "<Objective>") || strings.Contains(text, "<ObjectiveStarted>") || strings.Contains(text, "<ObjectiveEnded>") || strings.Contains(text, "<Nudge>") {
		t.Fatalf("input draft must suppress Objective and Nudge blocks:\n%s", text)
	}
}

func TestEventDraftKeepsObjectiveAndOmitsNudge(t *testing.T) {
	t.Parallel()
	n := testDraftNarration(story.DraftOfEvent, []story.ChatLine{story.RequestLine("Make the bell louder")})
	n.Nudges = []string{"Offer tea."}
	built, err := assemble(n, prompt.Budget{MaxContext: 8192, MaxHistory: 4096, MaxOutput: 512})
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, m := range built.Messages {
		all.WriteString(m.Text)
		all.WriteByte('\n')
	}
	text := all.String()
	wantHead := rewriteOpen + "a Narration" + rewriteTask
	if !strings.Contains(text, wantHead) {
		t.Fatalf("event draft missing Narration rewrite instruction:\n%s", text)
	}
	if !strings.Contains(text, "<Objective>") || !strings.Contains(text, "<CharacterCards>") {
		t.Fatalf("event draft must keep Objective and Character cards:\n%s", text)
	}
	if strings.Contains(text, "<Nudge>") {
		t.Fatalf("event draft must omit Nudge block:\n%s", text)
	}
}

func TestRewriteChatSoFarOmitsLastRequestDrafts(t *testing.T) {
	t.Parallel()
	chat := story.RewriteChat{
		MessageID: 2,
		Requests: []story.RewriteRequest{
			{
				ID: 1, Text: "Make it longer", ShownDraft: 0,
				Drafts: []story.Draft{{ID: 10, Text: "Draft one."}, {ID: 11, Text: "Draft two."}},
			},
			{
				ID: 2, Text: "Shorter", ShownDraft: 0,
				Drafts: []story.Draft{{ID: 12, Text: "Draft three."}},
			},
		},
	}
	got := chat.SoFar()
	if len(got) != 3 || got[0] != story.RequestLine("Make it longer") || got[1] != story.DraftLine("Draft one.") || got[2] != story.RequestLine("Shorter") {
		t.Fatalf("SoFar() = %+v", got)
	}
}
