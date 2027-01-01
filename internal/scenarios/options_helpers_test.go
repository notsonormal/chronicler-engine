package scenarios_test

import (
	"context"
	"encoding/json"
	"html"
	"regexp"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const (
	setA        = "<Option>Search the desk</Option><Option>Question the guard</Option><Option>Leave the hall</Option>"
	setB        = "<Option>Open the gate</Option><Option>Feed the horse</Option><Option>Climb the tower</Option>"
	setC        = "<Option>Set C One</Option><Option>Set C Two</Option>"
	numberedSet = "1. Search the desk\n2. Question the guard\n3. Leave the hall"
)

var (
	setAItems = []string{"Search the desk", "Question the guard", "Leave the hall"}
	setBItems = []string{"Open the gate", "Feed the horse", "Climb the tower"}
	setCItems = []string{"Set C One", "Set C Two"}

	noticeLineRe = regexp.MustCompile(`(?s)<span class="options-notice-line">(.*?)</span>`)
)

func alwaysOnSeed(s *ports.Shipped) {
	s.Worlds[0].OptionsAlwaysOn = true
}

func disableOptionsAgentSeed(s *ports.Shipped) {
	var kept []settings.Agent
	for _, a := range s.DefaultSettings.Agents {
		if a.AgentType != "options" {
			kept = append(kept, a)
		}
	}
	s.DefaultSettings.Agents = kept
}

func withIFModeSeed(s *ports.Shipped) {
	s.Worlds[0].NarratorMode = world.ModeInteractiveFiction
	s.Presets = append(s.Presets,
		preset.Preset{ID: "system_if_default", Name: "IF System", Type: preset.System, Role: "You narrate IF.", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
	)
	s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = settings.ModePresetBundle{
		System:      "system_if_default",
		Quantifier:  "quantifier_default",
		Impersonate: "impersonate_default",
		Options:     "options_default",
	}
}

func seedOffered(t *testing.T, a *harness.App, items []string) {
	t.Helper()
	err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Offered: items})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func currentDock(t *testing.T, a *harness.App) story.Dock {
	t.Helper()
	rec := a.Get("/debug/state")
	if rec.Code != 200 {
		t.Fatalf("GET /debug/state = %d: %s", rec.Code, rec.Body)
	}
	var dbg struct {
		CurrentOptions []string `json:"current_options"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dbg); err != nil {
		t.Fatalf("decode /debug/state: %v (%s)", err, rec.Body)
	}
	view, err := a.Reader.OptionsDock(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	return story.Dock{Offered: dbg.CurrentOptions, Failure: view.Failure}
}

func dockNotice(body string) string {
	m := noticeLineRe.FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return html.UnescapeString(m[1])
}

func waitOptionsCalls(a *harness.App, n int) {
	for a.RequestsOf("options") < n {
		<-a.Model.Started()
	}
}

func waitNarrationCalls(a *harness.App, n int) {
	for a.RequestsOf("narration") < n {
		<-a.Model.Started()
	}
}

func twoOptionsPresetSeed(s *ports.Shipped) {
	two := 2
	s.Presets = append(s.Presets, preset.Preset{
		ID:           "options_two",
		Name:         "Two Options",
		Type:         preset.Options,
		OptionCount:  &two,
		AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
	})
	b := s.DefaultSettings.ModeDefaults[world.ModeNovel]
	b.Options = ident.PresetID("options_two")
	s.DefaultSettings.ModeDefaults[world.ModeNovel] = b
}
