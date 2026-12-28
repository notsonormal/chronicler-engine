package action_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/action"
)

func TestParseRecognizesEngineCommandsAndFreeActions(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		input  string
		kind   action.Kind
		text   string
		engine bool
	}{
		{"free text", "look around", action.Typed, "look around", false},
		{"empty", "", action.Continue, "", false},
		{"blank", "   \t ", action.Continue, "", false},
		{"unknown slash", "/dance quickly", action.Typed, "/dance quickly", false},
		{"guide", "/guide be brief", action.Guide, "be brief", true},
		{"guide upper and tabs", "  /GUIDE\tbe brief  ", action.Guide, "be brief", true},
		{"guide empty", "/guide", action.Guide, "", true},
		{"impersonate empty", "/impersonate", action.Impersonate, "", true},
		{"impersonate with arg", "/impersonate say hello", action.Impersonate, "say hello", true},
		{"options empty", "/options", action.Options, "", true},
		{"options with arg", "/options stealth", action.Options, "stealth", true},
	}
	for _, tc := range cases {
		got := action.Parse(tc.input)
		if got.Kind != tc.kind || got.Text != tc.text || got.IsEngineCommand() != tc.engine {
			t.Errorf("%s: Parse(%q) = %+v (engine=%v), want kind=%q text=%q engine=%v",
				tc.name, tc.input, got, got.IsEngineCommand(), tc.kind, tc.text, tc.engine)
		}
	}
}
