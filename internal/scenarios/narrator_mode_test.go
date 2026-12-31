package scenarios_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

type recordedPrompt struct {
	Messages []struct {
		Role string `json:"role"`
		Text string `json:"text"`
	} `json:"messages"`
}

func decodeRecordedMessages(t *testing.T, raw []byte) (system string, users []string) {
	t.Helper()
	var req recordedPrompt
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatalf("decode recorded RawRequest: %v\nraw: %s", err, raw)
	}
	for _, m := range req.Messages {
		switch m.Role {
		case string(ports.RoleSystem):
			system = m.Text
		case string(ports.RoleUser):
			users = append(users, m.Text)
		}
	}
	return system, users
}

func narratorModeSeed(s *ports.Shipped) {
	s.Presets = append(s.Presets,
		preset.Preset{
			ID:           "system_if_default",
			Name:         "IF Mode Default System",
			Type:         preset.System,
			Role:         "IF Bundle Role in {{narrative_perspective}} person and {{narrative_tense}} tense.",
			WritingStyle: "Style {{narrative_perspective}} {{narrative_tense}}.",
			AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
		},
		preset.Preset{
			ID:           "system_if_custom",
			Name:         "Custom IF System",
			Type:         preset.System,
			Role:         "Custom IF System Role.",
			WritingStyle: "Custom style in {{narrative_perspective}} person.",
			AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
		},
	)
	for i := range s.Presets {
		if s.Presets[i].ID == "system_default" {
			s.Presets[i].Role = "Novel Bundle Role."
		}
	}
	s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = settings.ModePresetBundle{
		System:      "system_if_default",
		Quantifier:  "quantifier_default",
		Impersonate: "impersonate_default",
		Options:     "options_default",
	}
}

// [docs/specs/narrator_mode.md] SCENARIO: 1
func TestCreatingGameInIFWorldInheritsModePerspectiveTenseAndBundle(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		narratorModeSeed(s)
		s.Worlds[0].NarratorMode = world.ModeInteractiveFiction
		s.Worlds[0].Perspective = world.PerspectiveSecond
		s.Worlds[0].Tense = world.TensePresent
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You push the heavy oak door open."})

	if rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy")); rec.Code != 200 {
		t.Fatalf("POST /games = %d %s", rec.Code, rec.Body)
	}
	a.Game = activeGame(t, a)
	a.Run("open the door")

	var narrCall *story.LLMMessage
	for i := range a.Calls() {
		c := a.Calls()[i]
		if c.Kind == story.CallNarration {
			narrCall = &c
			break
		}
	}
	if narrCall == nil {
		t.Fatal("missing recorded narration call")
	}
	sys, users := decodeRecordedMessages(t, narrCall.RawRequest)
	if !strings.Contains(sys, "IF Bundle Role in second person and present tense.") ||
		strings.Contains(sys, "{{narrative_perspective}}") ||
		strings.Contains(sys, "{{narrative_tense}}") {
		t.Errorf("recorded system prompt = %q", sys)
	}
	joinedUsers := strings.Join(users, "\n")
	if !strings.Contains(joinedUsers, "Style second present.") {
		t.Errorf("user messages did not resolve perspective/tense macros: %q", joinedUsers)
	}
	entries := storyLogEntries(a)
	var inputs, narrations int
	var gotInput string
	for _, e := range entries {
		switch e.Class {
		case "input":
			inputs++
			gotInput = e.Text
		case "narration":
			narrations++
		}
	}
	if inputs != 1 || gotInput != "<p>open the door</p>\n" || narrations < 1 {
		t.Errorf("entries = %+v", entries)
	}
	rows := a.Rows()
	if len(rows) < 3 || story.IsNarrationKind(rows[1].Kind) || rows[1].Text != "open the door" {
		t.Errorf("rows = %+v", rows)
	}
}

// [docs/specs/narrator_mode.md] SCENARIO: 2
func TestSaveSwitchingNovelToInteractiveFictionNarratesWithSavedPresetAndPerspective(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		narratorModeSeed(s)
		s.Worlds[0].NarratorMode = world.ModeNovel
		s.Worlds[0].Perspective = world.PerspectiveSecond
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "First novel narration."},
		mock.Reply{Text: "Second IF narration."},
	)
	a.Run("step inside")

	firstSys, _ := decodeRecordedMessages(t, a.Calls()[0].RawRequest)
	if !strings.Contains(firstSys, "Novel Bundle Role.") {
		t.Fatalf("initial narration did not use Novel system preset: %q", firstSys)
	}

	form := harness.CreateForm(t, a, "tower", "amy")
	form.Del("world_key")
	form.Del("persona_key")
	form.Set("display_name", "The Tower")
	form.Set("narrator_mode", "interactive_fiction")
	form.Set("narrative_perspective", "third")
	form.Set("system_preset_id", "system_if_custom")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
	}
	a.Run("look")

	var narrCalls []story.LLMMessage
	for _, c := range a.Calls() {
		if c.Kind == story.CallNarration {
			narrCalls = append(narrCalls, c)
		}
	}
	if len(narrCalls) != 2 {
		t.Fatalf("narration calls = %d, want 2", len(narrCalls))
	}
	sys, users := decodeRecordedMessages(t, narrCalls[1].RawRequest)
	if !strings.Contains(sys, "Custom IF System Role.") ||
		strings.Contains(sys, "Novel Bundle Role.") ||
		strings.Contains(sys, "IF Bundle Role") {
		t.Errorf("second narration system prompt = %q", sys)
	}
	joinedUsers := strings.Join(users, "\n")
	if !strings.Contains(joinedUsers, "Custom style in third person.") || strings.Contains(joinedUsers, "{{narrative_perspective}}") {
		t.Errorf("second narration user messages = %q", joinedUsers)
	}
}

// [docs/specs/narrator_mode.md] SCENARIO: 3
func TestImpersonateSteeringAvailableInInteractiveFictionGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		narratorModeSeed(s)
		s.Worlds[0].NarratorMode = world.ModeInteractiveFiction
	}))
	a.Model.Queue("narration", mock.Reply{Text: "Amy greets the guard."})

	a.Run("/impersonate hello")

	msgs, err := a.Store.Story(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	var inputs []story.Message
	for _, m := range msgs {
		if m.Kind == story.MessageTypedInput || m.Kind == story.MessageImpersonateInput {
			inputs = append(inputs, m)
			if strings.Contains(m.Swipes[m.ActiveSwipeIndex].Text, "/impersonate") {
				t.Errorf("raw /impersonate text persisted in %+v", m)
			}
		}
	}
	if len(inputs) != 1 || inputs[0].Kind != story.MessageImpersonateInput ||
		inputs[0].Swipes[inputs[0].ActiveSwipeIndex].ImpersonateDirection != "hello" {
		t.Fatalf("inputs = %+v", inputs)
	}
	reqs := a.Model.Requests()
	if len(reqs) == 0 || !strings.Contains(promptText(reqs[0]), "hello") {
		t.Fatalf("model requests did not receive impersonate steering: %+v", reqs)
	}
	entries := storyLogEntries(a)
	var gotInput string
	for _, e := range entries {
		if e.Class == "input" {
			gotInput = e.Text
		}
		if strings.Contains(e.Text, "/impersonate") {
			t.Errorf("story-log rendered raw /impersonate text: %+v", e)
		}
	}
	if !strings.Contains(gotInput, "Amy greets the guard.") {
		t.Fatalf("story-log missing Impersonate Input, entries = %+v", entries)
	}
}
