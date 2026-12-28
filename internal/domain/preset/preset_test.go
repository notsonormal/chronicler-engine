package preset_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestRenderFillsEveryVariableAndLeavesUnknownOnes(t *testing.T) {
	t.Parallel()
	v := preset.NewVars("Leon")
	v.PersonaDescription = "tall"
	v.NarrativePerspective = "second"
	got := v.Render("{{user}} is {{persona_description}}; {{narrative_perspective}}/{{narrative_tense}}/{{option_count}} {{other}}")
	if got != "Leon is tall; second/past/3 {{other}}" {
		t.Fatal(got)
	}
	if !strings.HasPrefix(preset.NewVars("x").Render("{{response_length}}"), "flexible, based on the current scene:\n  - In an active conversation") {
		t.Fatal("default response length")
	}
}

func TestParseTypeAndResponseLength(t *testing.T) {
	t.Parallel()
	for _, want := range preset.AllTypes {
		got, err := preset.ParseType(want.WireName())
		if err != nil || got != want {
			t.Fatalf("ParseType(%q) = (%q, %v), want %q", want.WireName(), got, err, want)
		}
	}
	if _, err := preset.ParseType("bogus"); err == nil {
		t.Fatal("expected error for bogus preset type")
	}
	for _, raw := range []string{"", "flexible", "short", "moderate", "long"} {
		got, err := preset.ParseResponseLength(raw)
		if err != nil || string(got) != raw {
			t.Fatalf("ParseResponseLength(%q) = (%q, %v)", raw, got, err)
		}
	}
	if _, err := preset.ParseResponseLength("huge"); err == nil {
		t.Fatal("expected error for huge response length")
	}
	wantLabels := map[preset.ResponseLength]string{
		preset.LengthFlexible: "Flexible",
		preset.LengthShort:    "Short (under 150 words)",
		preset.LengthModerate: "Moderate (150–300 words)",
		preset.LengthLong:     "Long (above 300 words)",
	}
	for _, length := range preset.AllResponseLengths {
		if got := length.Label(); got != wantLabels[length] {
			t.Fatalf("%q.Label() = %q, want %q", length, got, wantLabels[length])
		}
	}
}

func TestGenerationParameters(t *testing.T) {
	t.Parallel()
	var zero preset.GenerationParameters
	if !zero.IsZero() || zero.RefusedCustomKey() != "" {
		t.Fatalf("zero GenerationParameters = %+v", zero)
	}
	temp := 0.3
	topP := 0.9
	orig := preset.GenerationParameters{
		Temperature: &temp,
		TopP:        &topP,
		Custom: map[string]any{
			"top_k": float64(40),
			"stop":  []any{"END"},
		},
	}
	if orig.IsZero() {
		t.Fatal("populated GenerationParameters reported IsZero")
	}
	cloned := orig.Clone()
	*cloned.Temperature = 1.5
	cloned.Custom["top_k"] = float64(1)
	clonedStop, ok := cloned.Custom["stop"].([]any)
	if !ok {
		t.Fatalf("cloned stop type = %T, want []any", cloned.Custom["stop"])
	}
	clonedStop[0] = "MUT"
	origStop, ok := orig.Custom["stop"].([]any)
	if !ok {
		t.Fatalf("orig stop type = %T, want []any", orig.Custom["stop"])
	}
	if *orig.Temperature != 0.3 || orig.Custom["top_k"] != float64(40) || origStop[0] != "END" {
		t.Fatalf("Clone aliased original: %+v", orig)
	}
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	for _, key := range []string{"model", "messages", "stream", "max_tokens", "temperature", "top_p"} {
		p := preset.Preset{
			ID: "p1", Type: preset.System, AllowedModes: both,
			Parameters: preset.GenerationParameters{Custom: map[string]any{key: "x"}},
		}
		err := p.Validate()
		if err == nil || !strings.Contains(err.Error(), "`"+key+"`") {
			t.Fatalf("Validate custom key %q err = %v", key, err)
		}
	}
}

func TestNameAvailableAndValidate(t *testing.T) {
	t.Parallel()
	siblings := []preset.Preset{
		{ID: "a", Name: "Alpha", Type: preset.System},
		{ID: "b", Name: "Beta", Type: preset.Quantifier},
	}
	if preset.NameAvailable(siblings, preset.System, "  alpha  ", "") {
		t.Fatal("expected collision on trimmed case-insensitive name in same type")
	}
	if !preset.NameAvailable(siblings, preset.System, "  alpha  ", "a") {
		t.Fatal("expected self-rename to be allowed")
	}
	if !preset.NameAvailable(siblings, preset.Quantifier, "Alpha", "") {
		t.Fatal("expected same name in different type to be allowed")
	}

	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	zero := 0
	two := 2
	cases := []struct {
		name    string
		p       preset.Preset
		wantErr string
	}{
		{"valid system", preset.Preset{ID: "s", Type: preset.System, AllowedModes: both, ResponseLength: preset.LengthShort}, ""},
		{"valid options", preset.Preset{ID: "o", Type: preset.Options, AllowedModes: both, OptionCount: &two}, ""},
		{"bad type", preset.Preset{ID: "x", Type: "bogus", AllowedModes: both}, "Invalid preset type"},
		{"empty modes", preset.Preset{ID: "x", Type: preset.System}, "allowed mode"},
		{"bad mode", preset.Preset{ID: "x", Type: preset.System, AllowedModes: []world.NarratorMode{"bad"}}, "unknown narrator mode"},
		{"bad length", preset.Preset{ID: "x", Type: preset.System, AllowedModes: both, ResponseLength: "tiny"}, "Invalid response length"},
		{"non-system length", preset.Preset{ID: "q", Type: preset.Quantifier, AllowedModes: both, ResponseLength: preset.LengthShort}, "not a System preset"},
		{"zero options", preset.Preset{ID: "o", Type: preset.Options, AllowedModes: both, OptionCount: &zero}, "cannot offer 0 Options"},
		{"non-options count", preset.Preset{ID: "s", Type: preset.System, AllowedModes: both, OptionCount: &two}, "not an Options preset"},
	}
	for _, tc := range cases {
		err := tc.p.Validate()
		if tc.wantErr == "" && err != nil {
			t.Errorf("%s: unexpected error %v", tc.name, err)
		}
		if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
			t.Errorf("%s: err = %v, want substring %q", tc.name, err, tc.wantErr)
		}
	}
}

func TestAPresetCloneSharesNothing(t *testing.T) {
	t.Parallel()
	count, temperature, stop := 3, 0.5, []any{"x"}
	p := preset.Preset{
		AllowedModes: []world.NarratorMode{world.ModeNovel}, OptionCount: &count,
		Parameters: preset.GenerationParameters{Temperature: &temperature, Custom: map[string]any{"stop": stop}},
	}
	clone := p.Clone()
	if !reflect.DeepEqual(p, clone) {
		t.Fatalf("clone = %+v, want %+v", clone, p)
	}
	p.AllowedModes[0], count, temperature = world.ModeInteractiveFiction, 9, 1.5
	stop[0] = "y"
	if clone.AllowedModes[0] != world.ModeNovel || *clone.OptionCount != 3 || *clone.Parameters.Temperature != 0.5 ||
		!reflect.DeepEqual(clone.Parameters.Custom["stop"], []any{"x"}) {
		t.Fatalf("a change of the original changed the clone: %+v", clone)
	}
}

// [docs/specs/worlds.md] SCENARIO: 27
func TestStoryFrameAndWritingStyleRenderAndEmptyLeavesNoTrace(t *testing.T) {
	t.Parallel()
	vars := preset.NewVars("Julian")
	vars.StoryFrame = "  Keep pressure on {{user}}.  "
	vars.WritingStyle = "Sparse voice for {{user}}."
	got := vars.Render("{{story_frame}}\n\n{{writing_style}}")
	want := preset.StoryFrameLeadIn + "\n<StoryFrame>\nKeep pressure on Julian.\n</StoryFrame>\n\n" +
		"<WorldWritingStyle>\nSparse voice for Julian.\n</WorldWritingStyle>"
	if got != want {
		t.Fatalf("Render = %q, want %q", got, want)
	}

	blank := preset.NewVars("Julian")
	blank.StoryFrame, blank.WritingStyle = "   \n\t ", "  "
	if got := blank.Render("before\n\n{{story_frame}}\n\n{{writing_style}}\n\nafter"); got != "before\n\nafter" {
		t.Fatalf("blank standalone placeholders left %q", got)
	}
	if got := blank.Render("a{{story_frame}}b{{writing_style}}c"); got != "abc" {
		t.Fatalf("blank inline placeholders left %q", got)
	}
	if got := blank.Render("text\n{{story_frame}}\n\n"); got != "text" {
		t.Fatalf("trailing blank placeholder left %q", got)
	}
	if got := blank.Render("text\n{{story_frame}}\n\n\n"); got != "text\n" {
		t.Fatalf("trailing placeholder with two blank lines left %q", got)
	}
	if got := blank.Render("a\r\n{{story_frame}}\r\n\r\nb"); got != "a\nb" {
		t.Fatalf("CRLF standalone placeholder left %q", got)
	}
}
