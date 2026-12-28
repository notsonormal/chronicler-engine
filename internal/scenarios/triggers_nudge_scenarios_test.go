package scenarios_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const (
	nudgeLead        = "The narrator may let the Characters or the world bring this up, and the player may decline it.\n"
	oneShotNudgeText = "One-shot nudge for {{user}}."
	every3NudgeText  = "Every-third nudge."
)

// [docs/specs/triggers.md] SCENARIO: 10
func TestEditingNudgeTriggerKeepsNudgeEveryObjectiveAndAfter(t *testing.T) {
	t.Parallel()
	every, after := 3, 2
	tr := world.Trigger{
		Key:         "arrive_nudge",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Nudge:       "Maren watches {{user}} from the bar.",
		Every:       &every,
		Objective:   "arrive",
		After:       &after,
		RegionID:    "outer",
		Repeat:      true,
	}
	a := appWithTriggerWorld(t, []world.Trigger{tr}, false)

	rec := a.Post("/worlds/keep/triggers/arrive_nudge", triggerFormValues(
		"arrive_nudge", "Changed Name", "bram", "Eq", "0", "", false, "Form direction text.",
	))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST edit nudge trigger = %d %q, want empty 200", rec.Code, rec.Body)
	}
	w := storedWorld(t, a, "keep")
	if len(w.Triggers) != 1 {
		t.Fatalf("stored triggers = %+v", w.Triggers)
	}
	got := w.Triggers[0]
	if got.Nudge != tr.Nudge || got.Every == nil || *got.Every != 3 {
		t.Fatalf("nudge/every not preserved: %+v", got)
	}
	if got.Objective != "arrive" || got.After == nil || *got.After != 2 {
		t.Fatalf("Objective/After not preserved: %+v", got)
	}
	if got.Narration != nil {
		t.Fatalf("nudge Trigger gained narration: %+v", got.Narration)
	}
	if got.CharacterID != "bram" || got.Requirement == nil || got.Requirement.Operator != world.OperatorEq || got.Requirement.Threshold != 0 || got.Repeat {
		t.Fatalf("edited condition fields not saved: %+v", got)
	}
	if got.RegionID != "outer" {
		t.Fatalf("RegionID not preserved without a Room: %+v", got)
	}
}

// [docs/specs/triggers.md] SCENARIO: 11
func TestNudgeShowsOnItsTurnsInRetryOptionsAndStaysOutOfImpersonate(t *testing.T) {
	t.Parallel()
	every := 3
	one := world.Trigger{
		Key:    "one_shot_nudge",
		Repeat: true,
		Nudge:  oneShotNudgeText,
	}
	repeat := world.Trigger{
		Key:    "every_three_nudge",
		Repeat: true,
		Every:  &every,
		Nudge:  every3NudgeText,
	}
	a := appWithTriggerWorld(t, []world.Trigger{one, repeat}, true, harness.WithSeed(func(s *ports.Shipped) {
		for i := range s.Presets {
			if s.Presets[i].Type == preset.System && s.Presets[i].WritingStyle == "" {
				s.Presets[i].WritingStyle = "Plain prose."
			}
		}
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Retried first narration."},
		mock.Reply{Text: "Second narration."},
		mock.Reply{Text: "Third narration."},
		mock.Reply{Text: "I nod to the keeper."},
		mock.Reply{Text: "Fourth narration."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
	).Queue("options", mock.Reply{
		Text: "<Suggestion>Wait.</Suggestion>\n<Suggestion>Speak.</Suggestion>\n<Suggestion>Watch.</Suggestion>",
	})

	a.Run("I look around.")
	retryLast(t, a)
	a.Run("I walk deeper.")
	a.Run("I wait.")
	a.Run("/options")
	a.Run("/impersonate I nod to the keeper.")
	a.Run("I look again.")

	calls := a.Model.Requests()
	var narrations, options []ports.ModelRequest
	for _, req := range calls {
		switch mock.KindOf(req) {
		case "narration":
			narrations = append(narrations, req)
		case "options":
			options = append(options, req)
		}
	}
	if len(narrations) != 6 || len(options) != 1 {
		t.Fatalf("got %d narration requests and %d options requests, want 6 and 1", len(narrations), len(options))
	}

	expectedBoth := "<Nudge>\n" + nudgeLead + "One-shot nudge for Knight.\n\nEvery-third nudge.\n</Nudge>"
	closingLine := "Each Character speaks only from what she has seen or been told in the story."
	firstUser := reqUserPrompt(narrations[0])
	objEnd := strings.Index(firstUser, "</Objective>")
	nudgeStart := strings.Index(firstUser, expectedBoth)
	afterNudge := strings.Index(firstUser, closingLine)
	styleStart := strings.Index(firstUser, "<WritingStyle>")
	if objEnd < 0 || nudgeStart < 0 || styleStart < 0 || afterNudge < 0 ||
		objEnd >= nudgeStart || nudgeStart+len(expectedBoth) > styleStart || styleStart >= afterNudge {
		t.Fatalf("Narration 1 Nudge block missing or out of order (obj=%d nudge=%d style=%d close=%d):\n%s", objEnd, nudgeStart, styleStart, afterNudge, firstUser)
	}
	if retryUser := reqUserPrompt(narrations[1]); !strings.Contains(retryUser, expectedBoth) {
		t.Fatalf("Retry Nudge block changed:\n%s", retryUser)
	}
	for i := 2; i <= 3; i++ {
		if strings.Contains(reqUserPrompt(narrations[i]), "<Nudge>") {
			t.Fatalf("Narration %d prompt held a Nudge:\n%s", i-1, reqUserPrompt(narrations[i]))
		}
	}
	optUser := reqUserPrompt(options[0])
	if !strings.Contains(optUser, every3NudgeText) || strings.Contains(optUser, oneShotNudgeText) {
		t.Fatalf("Options prompt held the wrong nudges:\n%s", optUser)
	}
	impUser := reqUserPrompt(narrations[4])
	if strings.Contains(impUser, "<Nudge>") || strings.Contains(impUser, "<Objective>") {
		t.Fatalf("Impersonate prompt held Nudge or Objective:\n%s", impUser)
	}
	fourth := reqUserPrompt(narrations[5])
	if !strings.Contains(fourth, every3NudgeText) || strings.Contains(fourth, oneShotNudgeText) {
		t.Fatalf("Narration 4 prompt held the wrong nudges:\n%s", fourth)
	}
}
